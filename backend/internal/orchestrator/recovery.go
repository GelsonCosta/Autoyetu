package orchestrator

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"gorm.io/gorm"
)

// Valores predefinidos da recuperação. O limiar decide o que é considerado
// parado, o intervalo decide quando é que alguém olha, e o bloqueio da execução
// em Redis (TTL de 2 minutos, renovado a cada minuto pelo Worker vivo) impede a
// retoma de uma execução que ainda tem dono. Depois da morte do Worker, a
// detecção ocorre no pior caso ao fim de max(limiar, TTL do bloqueio) mais um
// intervalo: com estes valores, 2 minutos e 15 segundos, dentro dos 5 minutos
// do RNF-03.
const (
	DefaultRecoveryStaleAfter = 2 * time.Minute
	DefaultRecoveryInterval   = 15 * time.Second

	// orphanedWaitGrace é a folga, para além do instante de retoma, a partir da
	// qual uma execução em espera é considerada órfã.
	//
	// A retoma normal das esperas é do agendador, que vive no processo da API.
	// Esta folga existe para o caso de o agendador não estar a correr, e é
	// deliberadamente larga para não competir com ele em operação normal.
	orphanedWaitGrace = 10 * time.Minute
)

type RecoveryAgent struct {
	db         *gorm.DB
	engine     *Engine
	pool       *WorkerPool
	wsHub      *realtime.Hub
	interval   time.Duration
	staleAfter time.Duration
	stopped    bool
}

func NewRecoveryAgent(db *gorm.DB, engine *Engine, pool *WorkerPool, wsHub *realtime.Hub, staleAfter, interval time.Duration) *RecoveryAgent {
	if staleAfter <= 0 {
		staleAfter = DefaultRecoveryStaleAfter
	}
	if interval <= 0 {
		interval = DefaultRecoveryInterval
	}
	return &RecoveryAgent{
		db:         db,
		engine:     engine,
		pool:       pool,
		wsHub:      wsHub,
		interval:   interval,
		staleAfter: staleAfter,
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
	now := time.Now()
	threshold := now.Add(-r.staleAfter)

	var stuckExecutions []model.Execution
	// Execuções que ficaram em RUNNING ou QUEUED sem ninguém a avançá-las.
	r.db.Where("(status = ? OR status = ?) AND started_at < ?", "RUNNING", "QUEUED", threshold).
		Find(&stuckExecutions)

	// Execuções em espera cujo instante de retoma já passou há muito.
	//
	// A retoma das esperas pertence ao agendador. Este segundo conjunto só
	// apanha as que ficaram órfãs, por exemplo numa instalação em que o processo
	// da API não esteja a correr: sem isto, uma execução suspensa ficaria em
	// WAITING para sempre, porque o varrimento acima procura apenas RUNNING e
	// QUEUED.
	var orphanedWaits []model.Execution
	r.db.Where("status = ? AND resume_at IS NOT NULL AND resume_at < ?",
		"WAITING", now.Add(-orphanedWaitGrace)).
		Find(&orphanedWaits)

	stuckExecutions = append(stuckExecutions, orphanedWaits...)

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
	log.Printf("Recovery: a verificar execução presa %s (status=%s)", exec.ID, exec.Status)

	// Se existir um lock no Redis para esta execução, significa que o Worker está ativamente a processá-la.
	if redis.Client != nil {
		exists, err := redis.Client.Exists(ctx, "lock:"+exec.ID).Result()
		if err == nil && exists > 0 {
			log.Printf("Recovery: execução %s tem lock ativo no Redis. O Worker está a processar. A ignorar.", exec.ID)
			return
		}
	}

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

	// === CORREÇÃO CRÍTICA (Bug 2) ===
	// 1. Ativar ResumeApproved para que o engine consulte o cache idempotente
	// e pule nodes já concluídos com sucesso, em vez de reexecutar tudo do zero.
	r.db.Model(&model.Execution{}).Where("id = ?", exec.ID).Update("resume_approved", true)

	// 2. Limpar ExecutionLogs da tentativa anterior para evitar timeline duplicada
	r.db.Where("execution_id = ?", exec.ID).Delete(&model.ExecutionLog{})

	submitted := r.pool.Submit(Job{
		ExecutionID: exec.ID,
		WorkflowID:  exec.WorkflowID,
		UserID:      exec.UserID,
	})

	if submitted {
		log.Printf("Recovery: execução %s re-submetida (resume_approved=true, logs antigos limpos)", exec.ID)
	} else {
		r.markAsFailed(exec.ID, "Fila Redis cheia ou indisponível durante recuperação")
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
