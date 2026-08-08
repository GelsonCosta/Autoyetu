package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/logger"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/tracing"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()

	tp := tracing.Init()
	defer func() {
		if tp != nil {
			tracing.Shutdown(tp)
		}
	}()

	logger.Setup(logger.LogLevelInfo)
	log.Printf("Autoyetu Worker iniciando...")

	// 1. Database Setup
	gormCfg := &gorm.Config{
		Logger:      gormLogger.Default.LogMode(gormLogger.Silent),
		PrepareStmt: true,
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), gormCfg)
	if err != nil {
		log.Fatalf("Falha ao conectar ao banco PostgreSQL: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.DBConnMaxLifetimeHrs) * time.Hour)

	encryption.Init(cfg.EncryptionKey)
	redis.Init(cfg.RedisURL, cfg.RedisPoolSize)

	// 2. Inicializa o Sandbox QuickJS
	executors.InitCodeSandboxPool(sandbox.DefaultPoolConfig(cfg.SandboxPoolSize))
	defer executors.ShutdownCodeSandboxPool()

	// 3. WebSocket Hub (Apenas para publicar no Redis, não aceita conexões diretas)
	wsHub := realtime.NewHub()
	go wsHub.Run()

	// 4. Node Registry
	nodeRegistry := node_definition.NewNodeRegistry()
	node_definition.RegisterBuiltinNodes(nodeRegistry)

	var customNodes []model.CustomNode
	if err := db.Find(&customNodes).Error; err == nil {
		for _, cn := range customNodes {
			var desc node_definition.NodeDescriptor
			b, _ := json.Marshal(cn.Descriptor)
			_ = json.Unmarshal(b, &desc)

			bConfig, _ := json.Marshal(cn.ExecutionConfig)
			var exec orchestrator.Executor
			if cn.Type == model.CustomNodeExpr {
				exec = executors.NewExprTransformExecutor(bConfig)
			} else {
				exec = executors.NewCustomHTTPExecutor(bConfig)
			}
			nodeRegistry.RegisterCustom(desc, exec)
		}
	}

	// 5. Engine e AsyncLogger
	engine := orchestrator.NewEngine(db, cfg.EngineWorkerPoolSize, cfg.MaxNodeRunsLogged)
	for nodeType, execFn := range nodeRegistry.AllExecutors() {
		engine.Register(nodeType, execFn)
	}
	engine.GetAsyncLogger().Start()
	defer engine.GetAsyncLogger().Stop()

	// 6. Worker Pool (Aqui os workers reais começam a consumir a fila)
	pool := orchestrator.NewWorkerPool(cfg.WorkerPoolSize, db, engine, wsHub)
	pool.Start()
	defer pool.Stop()

	// 7. Background Tasks (Devem rodar no Worker, não na API)
	integrity := orchestrator.NewIntegrityChecker(db)
	integrity.RepairOrphanedExecutions(context.Background())

	recovery := orchestrator.NewRecoveryAgent(db, engine, pool, wsHub)
	recovery.Start()
	defer recovery.Stop()
	recovery.RecoverStuckExecutions()

	retention := orchestrator.NewRetentionService(db)
	retention.Start()
	defer retention.Stop()

	log.Println("Worker pronto para processar jobs.")

	// Bloqueia o main thread aguardando sinal de desligamento graceful
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Desligando Worker graciosamente...")
}
