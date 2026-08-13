package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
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
		PrepareStmt: cfg.DBPrepareStmt,
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), gormCfg)
	if err != nil {
		log.Fatalf("Falha ao conectar ao banco PostgreSQL: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.DBConnMaxLifetimeHrs) * time.Hour)

	_ = db.AutoMigrate(&orchestrator.StepResult{})

	if err := encryption.Init(cfg.EncryptionKey); err != nil {
		log.Fatalf("Falha ao inicializar chave de encriptação: %v", err)
	}
	if err := redis.Init(cfg.RedisURL, cfg.RedisPoolSize); err != nil {
		log.Printf("Aviso: Redis indisponível. Durabilidade cross-processo desativada.")
	}

	// 2. Inicializa o Sandbox QuickJS
	executors.InitCodeSandboxPool(sandbox.DefaultPoolConfig(cfg.SandboxPoolSize))
	defer executors.ShutdownCodeSandboxPool()

	// 3. WebSocket Hub (Apenas para publicar no Redis, não aceita conexões diretas)
	wsHub := realtime.NewHub()
	go wsHub.Run()

	// 4. Node Registry
	nodeRegistry := node_definition.NewNodeRegistry()
	node_definition.RegisterBuiltinNodes(nodeRegistry)

	engine := orchestrator.NewEngine(db, cfg.MaxNodeRunsLogged, cfg.MaxNodeOutputsRetained)
	engine.SetCustomExecutorFactory(func(cnType model.CustomNodeType, config []byte) orchestrator.Executor {
		sType := strings.ToUpper(strings.TrimSpace(string(cnType)))
		sConfig := string(config)
		if sType == "CODE" || strings.Contains(sType, "CODE") || strings.Contains(sConfig, `"code"`) {
			return executors.NewCustomCodeExecutor(config)
		} else if sType == "EXPR" || strings.Contains(sType, "EXPR") {
			return executors.NewExprTransformExecutor(config)
		}
		return executors.NewCustomHTTPExecutor(config)
	})

	// 5. Engine e AsyncLogger
	for nodeType, execFn := range nodeRegistry.AllExecutors() {
		engine.Register(nodeType, execFn)
	}
	engine.GetAsyncLogger().Start()
	defer engine.GetAsyncLogger().Stop()

	// =========================================================
	// HOT-RELOAD: Ouve mudanças da API em tempo real via Redis
	// =========================================================
	go func() {
		pubsub := redis.SubscribeCustomNodeUpdates(context.Background())
		if pubsub == nil {
			log.Println("Aviso: Redis PubSub indisponível. Hot-reload de custom nodes desativado.")
			return
		}
		defer pubsub.Close()

		ch := pubsub.Channel()
		for msg := range ch {
			var event struct {
				Action     string           `json:"action"`
				CustomNode model.CustomNode `json:"custom_node"`
			}
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				continue
			}

			var desc node_definition.NodeDescriptor
			b, _ := json.Marshal(event.CustomNode.Descriptor)
			_ = json.Unmarshal(b, &desc)
			nodeType := desc.Type
			if nodeType == "" {
				nodeType = string(event.CustomNode.Type)
			}

			if event.Action == "hard_delete" {
				nodeRegistry.UnregisterCustom(nodeType)
				engine.InvalidateCustomNode(nodeType)
				log.Printf("[Hot-Reload] Custom node %s removido do Worker.", nodeType)
			} else if event.Action == "soft_delete" {
				nodeRegistry.UnregisterCustom(nodeType)
				engine.InvalidateCustomNode(nodeType)
				log.Printf("[Hot-Reload] Custom node %s arquivado no Worker.", nodeType)
			} else {
				nodeRegistry.UnregisterCustom(nodeType)
				engine.InvalidateCustomNode(nodeType)
				log.Printf("[Hot-Reload] Custom node %s invalidado no Worker (recarregamento dinâmico da BD).", desc.Type)
			}
		}
	}()
	// =========================================================

	// 6. Worker Pool (Aqui os workers reais começam a consumir a fila)
	pool := orchestrator.NewWorkerPool(cfg.WorkerPoolSize, db, engine, wsHub)
	pool.Start()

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

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Sinal de desligamento recebido. Aguardando execuções em andamento (máx 60s)...")

	done := make(chan struct{})
	go func() {
		pool.Stop()
		close(done)
	}()

	select {
	case <-done:
		log.Println("Worker parado graciosamente. Todas as execuções concluídas.")
	case <-time.After(60 * time.Second):
		log.Println("Timeout de 60s atingido. Forçando encerramento do Worker (execuções em andamento podem ser interrompidas).")
	}
}
