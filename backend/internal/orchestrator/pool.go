package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	goredis "github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

type Job struct {
	ExecutionID    string
	WorkflowID     string
	UserID         uint
	WorkspaceID    string
	Version        int
	InitialContext map[string]any
	ExecOptions    ExecutionOptions
	IsFreshJob     bool
}

type WorkerPool struct {
	db              *gorm.DB
	engine          *Engine
	wsHub           *realtime.Hub
	workers         int
	queueStaleAfter time.Duration
	quit            chan bool
	wg              sync.WaitGroup
	stopOnce        sync.Once
}

func NewWorkerPool(workers int, db *gorm.DB, engine *Engine, wsHub *realtime.Hub) *WorkerPool {
	return &WorkerPool{
		db:              db,
		engine:          engine,
		wsHub:           wsHub,
		workers:         workers,
		queueStaleAfter: redis.DefaultQueueStaleAfter,
		quit:            make(chan bool),
	}
}

// SetQueueStaleAfter define o tempo a partir do qual uma tarefa presa na lista
// de processamento, e sem bloqueio ativo, é recolocada na fila de trabalho.
// Um valor não positivo deixa o valor predefinido.
func (p *WorkerPool) SetQueueStaleAfter(d time.Duration) {
	if d > 0 {
		p.queueStaleAfter = d
	}
}

func (p *WorkerPool) Start() {
	ctx := context.Background()

	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-p.quit:
				return
			case <-ticker.C:
				redis.RequeueStaleProcessingJobs(ctx, p.queueStaleAfter)
			}
		}
	}()

	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	log.Printf("Worker pool iniciada: %d workers a consumir da fila Redis", p.workers)
}

func (p *WorkerPool) Stop() {
	p.stopOnce.Do(func() {
		close(p.quit)
		p.wg.Wait()
		log.Println("Worker pool parada")
	})
}

func (p *WorkerPool) Submit(job Job) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	redisJob := redis.Job{
		ExecutionID:    job.ExecutionID,
		WorkflowID:     job.WorkflowID,
		UserID:         job.UserID,
		WorkspaceID:    job.WorkspaceID,
		Version:        job.Version,
		InitialContext: job.InitialContext,
		IsFreshJob:     job.IsFreshJob,
	}

	if job.ExecOptions.Mode != "" || job.ExecOptions.IsTest {
		optsBytes, _ := json.Marshal(job.ExecOptions)
		redisJob.ExecOptions = optsBytes
	}

	err := redis.EnqueueJob(ctx, redisJob)
	if err != nil {
		log.Printf("WorkerPool: Erro ao submeter job no Redis: %v", err)
		return false
	}
	return true
}

func (p *WorkerPool) Stats() map[string]int {
	ctx := context.Background()
	size := int(redis.QueueSize(ctx))
	return map[string]int{
		"workers":    p.workers,
		"queue_size": -1,
		"queue_used": size,
	}
}

func (p *WorkerPool) worker(id int) {
	defer p.wg.Done()

	for {
		select {
		case <-p.quit:
			log.Printf("Worker %d parando", id)
			return
		default:
		}

		if redis.Client == nil {
			time.Sleep(1 * time.Second)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		job, rawJob, err := redis.DequeueJob(ctx)
		cancel()

		if err != nil || job == nil {
			continue
		}

		p.processJob(job)

		ackCtx, ackCancel := context.WithTimeout(context.Background(), 5*time.Second)
		redis.AcknowledgeJob(ackCtx, job.ExecutionID, rawJob)
		ackCancel()
	}
}

func (p *WorkerPool) processJob(job *redis.Job) {
	// CORREÇÃO CRÍTICA: Recover para garantir que um pânico no Engine não mate o worker
	// e deixe a execução presa em RUNNING para sempre.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("WorkerPool: Pânico ao processar job %s: %v", job.ExecutionID, r)
			p.markExecutionFailed(job.ExecutionID, job.UserID, fmt.Sprintf("Erro interno do sistema (panic): %v", r))
		}
	}()

	if p.db == nil || p.engine == nil {
		log.Printf("Worker: DB ou Engine indisponível para processar job %s", job.ExecutionID)
		return
	}

	ctx := context.Background()
	if job.TraceContext != nil {
		carrier := propagation.MapCarrier(job.TraceContext)
		ctx = otel.GetTextMapPropagator().Extract(ctx, carrier)
	}

	tracer := otel.Tracer("autoyetu")
	ctx, span := tracer.Start(ctx, "WorkerPool.processJob", trace.WithAttributes(
		attribute.String("execution_id", job.ExecutionID),
		attribute.String("workflow_id", job.WorkflowID),
	))
	defer span.End()

	// CORREÇÃO CRÍTICA: Sempre verificar se a execução já terminou.
	// Isso previne que jobs re-enfileirados pelo Redis (após crash ou falha de ACK)
	// sejam executados novamente e sobrescrevam o status final no banco de dados.
	var exec model.Execution
	err := p.db.WithContext(ctx).First(&exec, "id = ?", job.ExecutionID).Error
	if err == nil {
		if exec.Status == "SUCCESS" || exec.Status == "FAILED" || exec.Status == "CANCELLED" {
			log.Printf("Worker: Job %s já está no estado terminal %s. Ignorando processamento.", job.ExecutionID, exec.Status)
			return
		}
		if exec.Status == "RUNNING" || exec.ResumeApproved {
			// Execução já iniciada anteriormente (ex.: re-enfileirada após crash do worker).
			// Desactiva IsFreshJob e assegura resume_approved=true para que o motor
			// consulte a cache idempotente SHA-256 e não repita nós já concluídos.
			job.IsFreshJob = false
			if !exec.ResumeApproved {
				p.db.WithContext(ctx).Model(&model.Execution{}).Where("id = ?", exec.ID).Update("resume_approved", true)
				p.db.WithContext(ctx).Where("execution_id = ?", exec.ID).Delete(&model.ExecutionLog{})
				log.Printf("Worker: Execução %s re-enfileirada em estado RUNNING; retoma idempotente activada.", job.ExecutionID)
			}
		}
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		// O job veio do webhook de forma assíncrona. Criamos a execução agora.
		exec = model.Execution{
			ID:         job.ExecutionID,
			WorkflowID: job.WorkflowID,
			UserID:     job.UserID,
			Version:    job.Version,
			Status:     "QUEUED",
			StartedAt:  time.Now(),
		}
		if createErr := p.db.WithContext(ctx).Create(&exec).Error; createErr != nil {
			log.Printf("Worker: Erro ao criar a execução (recuperação assíncrona) %s: %v", job.ExecutionID, createErr)
		}
	} else {
		log.Printf("Worker: Erro ao verificar status da execução %s: %v", job.ExecutionID, err)
	}

	version := job.Version
	if version == 0 {
		var workflow model.Workflow
		if err := p.db.First(&workflow, "id = ?", job.WorkflowID).Error; err != nil {
			errMsg := "Workflow não encontrado"
			p.markExecutionFailed(job.ExecutionID, job.UserID, errMsg)
			return
		}
		version = workflow.ActiveVersion
		if version == 0 {
			version = workflow.DraftVersion
		}
	}

	var snapshotBytes []byte
	var snapshot model.WorkflowSnapshot

	redisKey := fmt.Sprintf("wf:snapshot:%s:%d", job.WorkflowID, version)
	if redis.Client != nil {
		pipe := redis.Client.Pipeline()
		pipe.ZAdd(ctx, "workflow:processing:times", goredis.Z{
			Score:  float64(time.Now().Unix()),
			Member: job.ExecutionID,
		})
		getCmd := pipe.Get(ctx, redisKey)

		_, _ = pipe.Exec(ctx)

		if getCmd.Err() == nil && len(getCmd.Val()) > 0 {
			snapshotBytes = []byte(getCmd.Val())
			if err := json.Unmarshal(snapshotBytes, &snapshot); err != nil {
				log.Printf("Worker: Erro ao fazer unmarshal de snapshot do Redis (Exec: %s): %v", job.ExecutionID, err)
			}
		}
	}

	if len(snapshot.Nodes) == 0 {
		var wv model.WorkflowVersion
		if err := p.db.Where("workflow_id = ? AND version = ?", job.WorkflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
			errMsg := "Versão do workflow não encontrada"
			p.markExecutionFailed(job.ExecutionID, job.UserID, errMsg)
			return
		}
		snapshotBytes = wv.Snapshot
		if err := json.Unmarshal(snapshotBytes, &snapshot); err != nil {
			log.Printf("Worker: Erro ao fazer unmarshal de snapshot do BD (Exec: %s): %v", job.ExecutionID, err)
			p.markExecutionFailed(job.ExecutionID, job.UserID, "Erro ao decodificar a versão do workflow")
			return
		}

		if redis.Client != nil {
			redis.Client.Set(ctx, redisKey, snapshotBytes, 1*time.Hour)
		}
	}

	var nodes []NodeData
	for _, n := range snapshot.Nodes {
		nodes = append(nodes, NodeData{ID: n.ID, Type: ResolveDeprecatedNodeType(n.Type), Data: map[string]any(n.Data)})
	}

	var conns []ConnectionData
	for _, c := range snapshot.Connections {
		fp := c.FromOutput
		if fp == "" {
			fp = "main"
		}
		tp := c.ToInput
		if tp == "" {
			tp = "main"
		}
		conns = append(conns, ConnectionData{FromNodeID: c.FromNodeID, FromPort: fp, ToNodeID: c.ToNodeID, ToPort: tp})
	}

	var execOptions ExecutionOptions
	if len(job.ExecOptions) > 0 {
		if err := json.Unmarshal(job.ExecOptions, &execOptions); err != nil {
			log.Printf("Worker: Erro ao fazer unmarshal de ExecOptions (Exec: %s): %v", job.ExecutionID, err)
		}
	}
	execOptions.IsFreshJob = job.IsFreshJob
	execOptions.Version = version

	wsID := job.WorkspaceID
	if wsID == "" {
		var wf model.Workflow
		p.db.Select("workspace_id").First(&wf, "id = ?", job.WorkflowID)
		wsID = wf.WorkspaceID
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	_, err = p.engine.ExecuteWithOptions(
		ctx, job.WorkflowID, job.ExecutionID, nodes, conns,
		job.UserID, wsID, p.wsHub, job.InitialContext,
		execOptions,
	)

	// CORREÇÃO CRÍTICA: Se o Engine retornar um erro logo de cara (ex: Ciclo detectado,
	// Target node não encontrado, ou "já está a ser processada" por causa de Lock),
	// nós garantimos que a execução é marcada como FAILED no banco de dados.
	if err != nil {
		errMsg := err.Error()
		if !strings.Contains(errMsg, "já está a ser processada") {
			p.markExecutionFailed(job.ExecutionID, job.UserID, errMsg)
		} else {
			// Se já está sendo processada por outro worker, apenas logamos e não fazemos nada.
			log.Printf("Worker: Execução %s já está a ser processada por outro worker. Ignorando.", job.ExecutionID)
		}
	} else {
		// Se não houve erro, verificamos se é um teste para notificar o frontend via WebSocket
		if p.wsHub != nil && execOptions.IsTest {
			var currentExec model.Execution
			if p.db.First(&currentExec, "id = ?", job.ExecutionID).Error == nil {
				if currentExec.Status == "WAITING" || currentExec.Status == "PAUSED" {
					return
				}
			}
			p.wsHub.BroadcastToUser(job.UserID, realtime.Event{Type: "execution-completed", ExecutionID: job.ExecutionID, Status: "success", DurationMs: currentExec.DurationMs})
		}
	}
}

// markExecutionFailed é um helper para garantir que o banco de dados seja atualizado
// e o usuário seja notificado caso o job falhe antes mesmo do Engine começar a processar os nodes.
func (p *WorkerPool) markExecutionFailed(execID string, userID uint, errMsg string) {
	if p.db == nil || execID == "" {
		return
	}
	now := time.Now()
	p.db.Model(&model.Execution{}).Where("id = ?", execID).Updates(map[string]any{
		"status":       "FAILED",
		"error":        errMsg,
		"completed_at": &now,
		"updated_at":   now,
	})

	if p.wsHub != nil {
		p.wsHub.BroadcastToUser(userID, realtime.Event{
			Type:        "execution-completed",
			ExecutionID: execID,
			Status:      "failed",
			Message:     errMsg,
		})
	}
}
