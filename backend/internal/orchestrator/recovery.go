package orchestrator

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"gorm.io/gorm"
)

type RecoveryAgent struct {
	db       *gorm.DB
	engine   *Engine
	pool     *WorkerPool
	wsHub    *realtime.Hub
	interval time.Duration
	stopped  bool
}

func NewRecoveryAgent(db *gorm.DB, engine *Engine, pool *WorkerPool, wsHub *realtime.Hub) *RecoveryAgent {
	return &RecoveryAgent{
		db:       db,
		engine:   engine,
		pool:     pool,
		wsHub:    wsHub,
		interval: 30 * time.Second,
	}
}

func (r *RecoveryAgent) Start() {
	go func() {
		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()
		log.Println("Recovery agent iniciado")

		for range ticker.C {
			if r.stopped {
				return
			}
			r.RecoverStuckExecutions()
		}
	}()
}

func (r *RecoveryAgent) Stop() {
	r.stopped = true
}

func (r *RecoveryAgent) RecoverStuckExecutions() {
	if r.db == nil {
		return
	}
	threshold := time.Now().Add(-5 * time.Minute)

	var stuckExecutions []model.Execution
	r.db.Where("status = ? AND started_at < ?", "RUNNING", threshold).
		Find(&stuckExecutions)

	if len(stuckExecutions) == 0 {
		return
	}

	log.Printf("Recovery: encontradas %d execuções interrompidas", len(stuckExecutions))

	for _, exec := range stuckExecutions {
		r.recoverExecution(exec)
	}
}

func (r *RecoveryAgent) recoverExecution(exec model.Execution) {
	ctx := context.Background()
	log.Printf("Recovery: a recuperar execução %s", exec.ID)

	checker := NewIntegrityChecker(r.db)
	ok, reason := checker.CheckExecutionIntegrity(ctx, exec.ID)
	if !ok {
		log.Printf("Recovery: integridade falhou - %s", reason)
		r.markAsFailed(exec.ID, reason)
		return
	}

	if r.pool == nil || r.engine == nil {
		r.markAsFailed(exec.ID, "Worker pool ou engine indisponível")
		return
	}

	// Carregar workflow com nodes e connections
	var workflow model.Workflow
	if err := r.db.
		Preload("Nodes").
		Preload("Connections").
		Where("id = ?", exec.WorkflowID).
		First(&workflow).Error; err != nil {
		log.Printf("Recovery: workflow %s não encontrado - %v", exec.WorkflowID, err)
		r.markAsFailed(exec.ID, "Workflow associado não encontrado")
		return
	}

	// Converter para tipos do engine
	var nodes []NodeData
	for _, n := range workflow.Nodes {
		nodes = append(nodes, NodeData{
			ID:   n.ID,
			Type: n.Type,
			Data: map[string]any(n.Data),
		})
	}

	var connections []ConnectionData
	for _, conn := range workflow.Connections {
		fromPort := conn.FromOutput
		if fromPort == "" {
			fromPort = "main"
		}
		toPort := conn.ToInput
		if toPort == "" {
			toPort = "main"
		}
		connections = append(connections, ConnectionData{
			FromNodeID: conn.FromNodeID,
			FromPort:   fromPort,
			ToNodeID:   conn.ToNodeID,
			ToPort:     toPort,
		})
	}

	// Submeter job com callback que realmente executa
	submitted := r.pool.Submit(Job{
		ExecutionID: exec.ID,
		WorkflowID:  exec.WorkflowID,
		UserID:      exec.UserID,
		Callback: func(ctx context.Context) {
			log.Printf("Recovery: a re-executar workflow %s (execução %s)", exec.WorkflowID, exec.ID)

			// O engine.Execute verifica idempotência e pula steps já executados
			_, err := r.engine.Execute(ctx, exec.WorkflowID, exec.ID, nodes, connections, exec.UserID, r.wsHub)
			if err != nil {
				log.Printf("Recovery: falha ao re-executar %s - %v", exec.ID, err)
				return
			}

			log.Printf("Recovery: execução %s concluída com sucesso", exec.ID)
		},
	})

	if submitted {
		log.Printf("Recovery: execução %s re-submetida para processamento", exec.ID)
	} else {
		r.markAsFailed(exec.ID, "Fila cheia durante recuperação")
	}
}

func (r *RecoveryAgent) markAsFailed(execID, reason string) {
	if r.db == nil {
		return
	}
	now := time.Now()
	r.db.Model(&model.Execution{}).Where("id = ?", execID).Updates(map[string]any{
		"status":       "FAILED",
		"error":        reason,
		"completed_at": now,
		"updated_at":   now,
	})
}
