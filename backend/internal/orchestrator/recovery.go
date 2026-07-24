package orchestrator

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"gorm.io/gorm"
)

type RecoveryAgent struct {
	db       *gorm.DB
	pool     *WorkerPool
	interval time.Duration
	stopped  bool
}

func NewRecoveryAgent(db *gorm.DB, pool *WorkerPool) *RecoveryAgent {
	return &RecoveryAgent{
		db:       db,
		pool:     pool,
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

	if r.pool == nil {
		r.markAsFailed(exec.ID, "Worker pool indisponível")
		return
	}

	submitted := r.pool.Submit(Job{
		ExecutionID: exec.ID,
		WorkflowID:  exec.WorkflowID,
		UserID:      exec.UserID,
		Callback: func(ctx context.Context) {
			// Engine re-executa a execução
		},
	})

	if submitted {
		log.Printf("Recovery: execução %s re-submetida", exec.ID)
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
