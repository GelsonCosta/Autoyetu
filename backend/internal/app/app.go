package app

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/integrations"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

// Components holds all core infrastructure and application singletons
type Components struct {
	Config       *config.Config
	DB           *gorm.DB
	WsHub        *realtime.Hub
	NodeRegistry *node_definition.NodeRegistry
	Engine       *orchestrator.Engine
	WorkerPool   *orchestrator.WorkerPool
	Scheduler    *scheduler.Scheduler
}

// Bootstrap initializes the database, redis, sandboxes, engine, and registries
func Bootstrap(cfg *config.Config, isWorker bool) (*Components, func(), error) {
	// 1. Database connection & pooling
	gormCfg := &gorm.Config{
		Logger:      gormLogger.Default.LogMode(gormLogger.Silent),
		PrepareStmt: cfg.DBPrepareStmt,
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), gormCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("falha ao conectar ao banco PostgreSQL: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("falha ao obter sql.DB do GORM: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.DBConnMaxLifetimeHrs) * time.Hour)

	log.Printf("Pool do Postgres configurado: MaxOpen=%d, MaxIdle=%d, Lifetime=%dh",
		cfg.DBMaxOpenConns, cfg.DBMaxIdleConns, cfg.DBConnMaxLifetimeHrs)

	// 2. Esquema. A lista de modelos e o DDL do Postgres vivem em schema.go, para o `cmd/migrate`
	// e o `cmd/seed` os poderem aplicar sem levantar o servidor.
	if err := ApplySchema(db); err != nil {
		return nil, nil, err
	}

	// 3. Encryption & Redis
	if err := encryption.Init(cfg.EncryptionKey); err != nil {
		return nil, nil, fmt.Errorf("falha ao inicializar chave de encriptação: %w", err)
	}

	if err := redis.Init(cfg.RedisURL, cfg.RedisPoolSize); err != nil {
		log.Printf("Aviso: Redis indisponível. Durabilidade cross-processo desativada.")
	}

	// 4. QuickJS Sandbox pool
	executors.InitCodeSandboxPool(sandbox.DefaultPoolConfig(cfg.SandboxPoolSize))

	// 5. Realtime Hub — a lista de origens é a mesma do CORS: o handshake de WebSocket não passa
	// pelo CORS, por isso tem de ser verificado aqui com a mesma lista.
	wsHub := realtime.NewHub(cfg.CORSAllowedOrigins, db, cfg.RequireEmailVerification)
	go wsHub.Run()

	// 6. Node Registry & Native Integrations
	nodeRegistry := node_definition.NewNodeRegistry()
	integrations.RegisterAll(nodeRegistry)

	// 7. Orchestrator Engine
	engine := orchestrator.NewEngine(db, cfg.MaxNodeRunsLogged, cfg.MaxNodeOutputsRetained)
	engine.SetDurableSteps(cfg.DurableSteps)
	engine.SetLightExecutions(cfg.LightExecutions)
	engine.SetCustomExecutorFactory(func(cnType model.CustomNodeType, config []byte) orchestrator.Executor {
		sType := strings.ToUpper(strings.TrimSpace(string(cnType)))
		switch sType {
		case "CODE":
			return executors.NewCustomCodeExecutor(config)
		case "EXPR":
			return executors.NewExprTransformExecutor(config)
		case "WEBHOOK":
			return executors.NewCustomWebhookTriggerExecutor(config)
		case "POLLING":
			return executors.NewCustomPollingTriggerExecutor(config)
		default:
			return executors.NewCustomHTTPExecutor(config)
		}
	})

	for nodeType, execFn := range nodeRegistry.AllExecutors() {
		engine.Register(nodeType, execFn)
	}

	orchestrator.SetGlobalWorkflowSyncRunner(engine.ExecuteSubWorkflowSync)

	engine.GetAsyncLogger().Start()

	// 8. Worker Pool
	var pool *orchestrator.WorkerPool
	if isWorker {
		pool = orchestrator.NewWorkerPool(cfg.WorkerPoolSize, db, engine, wsHub)
		pool.SetQueueStaleAfter(cfg.QueueStaleAfter)
	} else {
		pool = orchestrator.NewWorkerPool(0, nil, nil, wsHub)
	}

	// 9. Scheduler (only for API / primary instance)
	var sched *scheduler.Scheduler
	if !isWorker {
		sched = scheduler.NewScheduler(db, func(ctx context.Context, workflowID string) error {
			var wf model.Workflow
			if err := db.First(&wf, "id = ?", workflowID).Error; err != nil {
				return err
			}

			execution := model.Execution{
				ID:         uuid.New().String(),
				WorkflowID: workflowID,
				UserID:     wf.CreatedByUserID,
				Status:     "QUEUED",
				StartedAt:  time.Now(),
			}
			if err := db.Create(&execution).Error; err != nil {
				return err
			}

			if !pool.Submit(orchestrator.Job{
				ExecutionID: execution.ID,
				WorkflowID:  workflowID,
				UserID:      wf.CreatedByUserID,
				WorkspaceID: wf.WorkspaceID,
				IsFreshJob:  true,
			}) {
				return fmt.Errorf("fila cheia ou redis indisponível")
			}
			return nil
		})
		sched.Start()
	}

	components := &Components{
		Config:       cfg,
		DB:           db,
		WsHub:        wsHub,
		NodeRegistry: nodeRegistry,
		Engine:       engine,
		WorkerPool:   pool,
		Scheduler:    sched,
	}

	cleanup := func() {
		log.Println("Encerrando componentes do Autoyetu...")
		if sched != nil {
			sched.Stop()
		}
		if pool != nil && isWorker {
			pool.Stop()
		}
		engine.GetAsyncLogger().Stop()
		executors.ShutdownCodeSandboxPool()
	}

	return components, cleanup, nil
}
