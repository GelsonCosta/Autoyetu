package orchestrator

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"gorm.io/gorm"
)

type Job struct {
    ExecutionID string
    WorkflowID  string
    UserID      uint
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

// Submit agora envia o job para a fila Redis em vez de um canal em memória.
// Isto garante que se a API cair, o job não se perde.
func (p *WorkerPool) Submit(job Job) bool {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := redis.EnqueueJob(ctx, redis.Job{
        ExecutionID: job.ExecutionID,
        WorkflowID:  job.WorkflowID,
        UserID:      job.UserID,
    }); err != nil {
        log.Printf("Falha ao enfileirar job %s no Redis: %v", job.ExecutionID, err)
        return false
    }
    return true
}

func (p *WorkerPool) Stats() map[string]int {
    ctx := context.Background()
    size := int(redis.QueueSize(ctx))
    return map[string]int{
        "workers":    p.workers,
        "queue_size": 10000, // Redis é ilimitado, mas mantemos este valor para compatibilidade da UI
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

        // Se Redis não estiver disponível, esperamos para não consumir CPU
        if redis.Client == nil {
            time.Sleep(1 * time.Second)
            continue
        }

        // BLPop com timeout de 2 segundos no contexto para podermos verificar o `quit` channel
        ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
        job, err := redis.DequeueJob(ctx)
        cancel()

        if err != nil || job == nil {
            continue
        }

        log.Printf("Worker %d processando execution %s", id, job.ExecutionID)
        p.processJob(job)
        log.Printf("Worker %d concluiu execution %s", id, job.ExecutionID)
    }
}

func (p *WorkerPool) processJob(job *redis.Job) {
    if p.db == nil || p.engine == nil {
        log.Printf("Worker: DB ou Engine indisponível para processar job %s", job.ExecutionID)
        return
    }

    // O worker é quem carrega o workflow do DB. Isto garante que usamos a versão mais recente
    // do workflow e separa a submissão da execução.
    var workflow model.Workflow
    if err := p.db.Preload("Nodes").Preload("Connections").First(&workflow, "id = ?", job.WorkflowID).Error; err != nil {
        log.Printf("Worker: workflow %s não encontrado - %v", job.WorkflowID, err)
        return
    }

    var nodes []NodeData
    for _, n := range workflow.Nodes {
        nodes = append(nodes, NodeData{ID: n.ID, Type: n.Type, Data: map[string]any(n.Data)})
    }

    var conns []ConnectionData
    for _, c := range workflow.Connections {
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

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
    defer cancel()

    _, err := p.engine.Execute(ctx, workflow.ID, job.ExecutionID, nodes, conns, job.UserID, p.wsHub)
    if err != nil {
        log.Printf("Worker: falha ao executar workflow %s (exec %s): %v", workflow.ID, job.ExecutionID, err)
    }
}