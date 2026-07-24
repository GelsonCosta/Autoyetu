package orchestrator

import (
	"context"
	"log"
	"sync"
	"time"
)

type Job struct {
	ExecutionID string
	WorkflowID  string
	UserID      uint
	Callback    func(ctx context.Context)
}

type WorkerPool struct {
	jobs    chan Job
	workers int
	quit    chan bool
	wg      sync.WaitGroup
}

func NewWorkerPool(workers int, queueSize int) *WorkerPool {
	return &WorkerPool{
		jobs:    make(chan Job, queueSize),
		workers: workers,
		quit:    make(chan bool),
	}
}

func (p *WorkerPool) Start() {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	log.Printf("Worker pool iniciada: %d workers, fila de %d jobs", p.workers, cap(p.jobs))
}

func (p *WorkerPool) Stop() {
	close(p.quit)
	p.wg.Wait()
	log.Println("Worker pool parada")
}

func (p *WorkerPool) Submit(job Job) bool {
	select {
	case p.jobs <- job:
		return true
	default:
		log.Printf("Fila cheia, job recusado: %s", job.ExecutionID)
		return false
	}
}

func (p *WorkerPool) Stats() map[string]int {
	return map[string]int{
		"workers":    p.workers,
		"queue_size": cap(p.jobs),
		"queue_used": len(p.jobs),
	}
}

func (p *WorkerPool) worker(id int) {
	defer p.wg.Done()

	for {
		select {
		case job := <-p.jobs:
			log.Printf("Worker %d processando execution %s", id, job.ExecutionID)

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			job.Callback(ctx)
			cancel()

			log.Printf("Worker %d concluiu execution %s", id, job.ExecutionID)

		case <-p.quit:
			log.Printf("Worker %d parando", id)
			return
		}
	}
}
