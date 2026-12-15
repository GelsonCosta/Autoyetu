package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/app"
	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/logger"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/tracing"
)

func main() {
	cfg := config.Load()
	// Antes de tudo: uma configuração insegura tem de impedir o arranque, não passar despercebida.
	if err := cfg.Validate(); err != nil {
		log.Fatalf("%v", err)
	}

	tp := tracing.Init()
	defer func() {
		if tp != nil {
			tracing.Shutdown(tp)
		}
	}()

	logger.Setup(logger.LogLevelInfo)
	log.Printf("Autoyetu Worker iniciando...")

	components, cleanup, err := app.Bootstrap(cfg, true)
	if err != nil {
		log.Fatalf("Erro fatal ao inicializar worker: %v", err)
	}
	defer cleanup()

	// Hot-reload de nós customizados via Redis PubSub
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

			components.NodeRegistry.UnregisterCustom(nodeType)
			components.Engine.InvalidateCustomNode(nodeType)
			log.Printf("[Hot-Reload] Custom node %s atualizado no Worker.", nodeType)
		}
	}()

	components.WorkerPool.Start()

	integrity := orchestrator.NewIntegrityChecker(components.DB)
	integrity.RepairOrphanedExecutions(context.Background())

	recovery := orchestrator.NewRecoveryAgent(
		components.DB, components.Engine, components.WorkerPool, components.WsHub,
		cfg.RecoveryStaleAfter, cfg.RecoveryInterval,
	)
	recovery.Start()
	defer recovery.Stop()
	recovery.RecoverStuckExecutions()

	retention := orchestrator.NewRetentionService(components.DB)
	retention.Start()
	defer retention.Stop()

	log.Println("Worker pronto para processar jobs.")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Sinal de desligamento recebido. Aguardando término dos workers...")

	done := make(chan struct{})
	go func() {
		components.WorkerPool.Stop()
		close(done)
	}()

	select {
	case <-done:
		log.Println("Worker parado graciosamente.")
	case <-time.After(30 * time.Second):
		log.Println("Timeout atingido. Encerramento forçado.")
	}
}
