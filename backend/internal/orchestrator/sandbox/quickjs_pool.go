package sandbox

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrPoolExhausted = errors.New("sandbox pool exhausted: timeout acquiring VM worker")

// PoolConfig configura o comportamento do pool de runtimes.
type PoolConfig struct {
	Workers        int
	AcquireTimeout time.Duration
	MaxUsesPerVM   int
	QueueSize      int
}

// DefaultPoolConfig retorna configurações seguras e performáticas.
func DefaultPoolConfig(workers int) PoolConfig {
	if workers <= 0 {
		workers = 8
	}
	return PoolConfig{
		Workers:        workers,
		AcquireTimeout: 30 * time.Second,
		MaxUsesPerVM:   100,
		QueueSize:      16,
	}
}

// quickjsPool mantém o conjunto de runtimes QuickJS isolados.
type quickjsPool struct {
	cfg     PoolConfig
	workers chan *quickjsWorker
	wg      sync.WaitGroup
	mu      sync.Mutex
	closed  bool
}

// newQuickJSPool pré-aquece o pool de runtimes.
func newQuickJSPool(cfg PoolConfig) *quickjsPool {
	if cfg.Workers <= 0 {
		cfg = DefaultPoolConfig(8) // Passa 8 como fallback padrão
	}
	p := &quickjsPool{
		cfg:     cfg,
		workers: make(chan *quickjsWorker, cfg.Workers),
	}

	for i := 0; i < cfg.Workers; i++ {
		w, err := newQuickJSWorker(i, cfg.MaxUsesPerVM, cfg.QueueSize)
		if err != nil {
			continue // Pool degradado
		}
		p.workers <- w
		p.wg.Add(1)
		go w.run(&p.wg)
	}

	return p
}

// Execute roda código no sandbox de forma segura.
func (p *quickjsPool) Execute(ctx context.Context, opts ExecOptions) (ExecutionResult, error) {
	select {
	case w := <-p.workers:
		// Em vez de chamar w.execute() diretamente (o que correria na goroutine do Pool),
		// enviamos o trabalho pelo canal para a goroutine dona do worker processar.
		resultChan := make(chan jobResponse, 1)

		w.jobs <- jobRequest{
			opts:   opts,
			ctx:    ctx,
			result: resultChan,
		}

		// Aguardamos a resposta do worker
		res := <-resultChan

		// Lida com a reciclagem ou devolução ao pool
		if w.ShouldBeRecycled() {
			p.replaceWorker(w)
		} else {
			p.workers <- w
		}

		return res.result, res.err

	case <-time.After(p.cfg.AcquireTimeout):
		return ExecutionResult{}, ErrPoolExhausted

	case <-ctx.Done():
		return ExecutionResult{}, ctx.Err()
	}
}

// replaceWorker destrói o worker antigo e cria um novo no lugar.
func (p *quickjsPool) replaceWorker(old *quickjsWorker) {
	old.shutdown()

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	w, err := newQuickJSWorker(old.id, p.cfg.MaxUsesPerVM, p.cfg.QueueSize)
	if err != nil {
		return // Pool degradado temporariamente
	}
	p.workers <- w
	p.wg.Add(1)
	go w.run(&p.wg)
}

// Close encerra todos os runtimes graciosamente.
func (p *quickjsPool) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.mu.Unlock()

	close(p.workers)
	for w := range p.workers {
		w.shutdown()
	}
	p.wg.Wait()
}

// Stats retorna métricas operacionais para monitoramento.
func (p *quickjsPool) Stats() map[string]int {
	return map[string]int{
		"workers_total": p.cfg.Workers,
		"workers_free":  len(p.workers),
	}
}
