package orchestrator

import (
	"context"
	"log"
	"sync"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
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
	ExecOptions    ExecutionOptions // NOVO
}

type WorkerPool struct {
	db      *gorm.DB
	engine  *Engine
	wsHub   *realtime.Hub
	workers int
	quit    chan bool
	wg      sync.WaitGroup
}

func NewWorkerPool(workers int, db *gorm.DB, engine *Engine, wsHub *realtime.Hub) *WorkerPool {
	return &WorkerPool{
		db:      db,
		engine:  engine,
		wsHub:   wsHub,
		workers: workers,
		quit:    make(chan bool),
	}
}

func (p *WorkerPool) Start() {
	ctx := context.Background()

	// Reaper temporal: Garante que jobs de réplicas que morreram há mais de 5 min
	// sejam reenfileirados, sem roubar jobs de réplicas vivas durante um rolling deploy.
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-p.quit:
				return
			case <-ticker.C:
				redis.RequeueStaleProcessingJobs(ctx, 5*time.Minute)
			}
		}
	}()
	// ...

	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	log.Printf("Worker pool iniciada: %d workers a consumir da fila Redis", p.workers)
}

func (p *WorkerPool) Stop() {
	close(p.quit)
	p.wg.Wait()
	log.Println("Worker pool parada")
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
	}

	// Serializar ExecOptions para RawMessage
	// IMPORTANTE: serializar sempre que houver qualquer campo relevante (IsTest OU Mode).
	// Antes só serializava quando Mode != "" o que silenciosamente descartava IsTest=true.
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
		"queue_size": -1, // -1 indica que a lista Redis é ilimitada (cresce com a memória)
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
		trackCtx, trackCancel := context.WithTimeout(context.Background(), 5*time.Second)
		redis.MarkJobProcessing(trackCtx, job.ExecutionID)
		trackCancel()

		log.Printf("Worker %d processando execution %s", id, job.ExecutionID)
		p.processJob(job)

		ackCtx, ackCancel := context.WithTimeout(context.Background(), 5*time.Second)
		redis.AcknowledgeJob(ackCtx, job.ExecutionID, rawJob) // Passa o executionID agora
		ackCancel()

		log.Printf("Worker %d concluiu execution %s", id, job.ExecutionID)
	}
}

func (p *WorkerPool) processJob(job *redis.Job) {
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

	var exec model.Execution
	if err := p.db.WithContext(ctx).First(&exec, "id = ?", job.ExecutionID).Error; err == nil {
		if exec.Status == "SUCCESS" || exec.Status == "FAILED" || exec.Status == "CANCELLED" {
			log.Printf("Worker: execução %s já está num estado terminal (%s). A ignorar e fazer Ack.", job.ExecutionID, exec.Status)
			return
		}
	}

	var workflow model.Workflow
	if err := p.db.First(&workflow, "id = ?", job.WorkflowID).Error; err != nil {
		log.Printf("Worker: workflow %s não encontrado - %v", job.WorkflowID, err)
		if p.wsHub != nil {
			p.wsHub.BroadcastToUser(job.UserID, realtime.Event{
				Type:        "execution-completed",
				ExecutionID: job.ExecutionID,
				Status:      "failed",
				Message:     "Workflow não encontrado",
			})
		}
		return
	}

	// Pega o WorkspaceID do Job, ou do Workflow como fallback
	wsID := job.WorkspaceID
	if wsID == "" {
		wsID = workflow.WorkspaceID
	}

	version := job.Version
	if version == 0 {
		version = workflow.ActiveVersion
		if version == 0 {
			version = workflow.DraftVersion
		}
	}

	var wv model.WorkflowVersion
	if err := p.db.Where("workflow_id = ? AND version = ?", workflow.ID, version).Order("created_at DESC").First(&wv).Error; err != nil {
		log.Printf("Worker: versão %d do workflow %s não encontrada - %v", version, workflow.ID, err)
		if p.wsHub != nil {
			p.wsHub.BroadcastToUser(job.UserID, realtime.Event{
				Type:        "execution-completed",
				ExecutionID: job.ExecutionID,
				Status:      "failed",
				Message:     "Versão do workflow não encontrada",
			})
		}
		return
	}

	var snapshot model.WorkflowSnapshot
	json.Unmarshal(wv.Snapshot, &snapshot)

	var nodes []NodeData
	for _, n := range snapshot.Nodes {
		nodes = append(nodes, NodeData{ID: n.ID, Type: n.Type, Data: map[string]any(n.Data)})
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

	// === NOVO: Deserializar ExecOptions ===
	var execOptions ExecutionOptions
	if len(job.ExecOptions) > 0 {
		_ = json.Unmarshal(job.ExecOptions, &execOptions)
	}
	// ======================================

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	_, err := p.engine.ExecuteWithOptions(
		ctx, workflow.ID, job.ExecutionID, nodes, conns,
		job.UserID, wsID, p.wsHub, job.InitialContext,
		execOptions, // NOVO
	)


	// Só envia eventos WebSocket se a execução foi iniciada pelo editor (IsTest=true).
	// Execuções de produção (scheduler, webhooks automáticos) não poluem o canvas do editor.
	if p.wsHub != nil && execOptions.IsTest {
		if err != nil {
			log.Printf("Worker: falha ao executar workflow %s (exec %s): %v", workflow.ID, job.ExecutionID, err)
			p.wsHub.BroadcastToUser(job.UserID, realtime.Event{
				Type:        "execution-completed",
				ExecutionID: job.ExecutionID,
				Status:      "failed",
				Message:     err.Error(),
			})
		} else {
			var currentExec model.Execution
			if p.db.First(&currentExec, "id = ?", job.ExecutionID).Error == nil {
				if currentExec.Status == "WAITING" || currentExec.Status == "PAUSED" {
					log.Printf("Worker: execução %s suspensa (%s). Não dispara execution-completed: success.", job.ExecutionID, currentExec.Status)
					return
				}
			}

			p.wsHub.BroadcastToUser(job.UserID, realtime.Event{
				Type:        "execution-completed",
				ExecutionID: job.ExecutionID,
				Status:      "success",
			})
		}
	}
}

