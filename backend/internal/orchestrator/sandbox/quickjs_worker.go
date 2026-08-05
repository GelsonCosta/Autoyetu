package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/buke/quickjs-go"
)

const (
	DefaultMemoryLimit  = 128 * 1024 * 1024
	DefaultMaxStackSize = 8 * 1024 * 1024
	DefaultTimeout      = 10 * time.Second
	MaxOutputItems      = 5000
	MaxOutputBytes      = 10 * 1024 * 1024
	MaxInputBytes       = 10 * 1024 * 1024
	MaxCodeBytes        = 256 * 1024
)

type quickjsWorker struct {
	id      int
	jobs    chan jobRequest
	uses    int32
	maxUses int
	closed  int32
	mu      sync.Mutex

	currentHTTPFunc HTTPRequestFunc
	currentContext  map[string]any
}

type jobRequest struct {
	opts   ExecOptions
	ctx    context.Context
	result chan jobResponse
}

type jobResponse struct {
	result ExecutionResult
	err    error
}

func newQuickJSWorker(id, maxUses, queueSize int) (*quickjsWorker, error) {
	// Apenas inicializamos a estrutura base. O Runtime QuickJS será criado DENTRO da goroutine run()
	w := &quickjsWorker{
		id:      id,
		jobs:    make(chan jobRequest, queueSize),
		maxUses: maxUses,
	}
	return w, nil
}

func (w *quickjsWorker) run(wg *sync.WaitGroup) {
	defer wg.Done()

	// ─── 1. Criar o Runtime e Contexto AQUI, dentro da goroutine dona ───
	rt := quickjs.NewRuntime()
	if rt == nil {
		// Logar erro crítico: não foi possível iniciar o runtime
		return
	}
	defer rt.Close()

	rt.SetMemoryLimit(uint64(DefaultMemoryLimit))
	rt.SetMaxStackSize(uint64(DefaultMaxStackSize))

	ctx := rt.NewContext()
	if ctx == nil {
		rt.Close()
		return
	}
	defer ctx.Close()

	// ─── 2. Registrar a função HTTP Bridge ───
	httpFn := ctx.NewFunction(func(qctx *quickjs.Context, this *quickjs.Value, args []*quickjs.Value) *quickjs.Value {
		if w.currentHTTPFunc == nil {
			return qctx.NewString(`{"error":"HTTP engine not available in this context"}`)
		}
		if len(args) < 1 {
			return qctx.NewString(`{"error":"missing config JSON"}`)
		}

		var httpConfig map[string]any
		if err := json.Unmarshal([]byte(args[0].ToString()), &httpConfig); err != nil {
			return qctx.NewString(fmt.Sprintf(`{"error":"invalid config: %s"}`, err.Error()))
		}

		res, err := w.currentHTTPFunc(context.Background(), httpConfig, w.currentContext)
		if err != nil {
			return qctx.NewString(fmt.Sprintf(`{"error":"HTTP call failed: %s"}`, err.Error()))
		}

		out, _ := json.Marshal(res)
		return qctx.NewString(string(out))
	})

	if httpFn != nil {
		globals := ctx.Globals()
		if globals != nil {
			globals.Set("__goHTTPRequest", httpFn)
			globals.Free()
		}
	}

	// ─── 3. Loop principal de processamento de jobs ───
	for job := range w.jobs {
		select {
		case <-job.ctx.Done():
			job.result <- jobResponse{err: job.ctx.Err()}
			continue
		default:
		}

		res, err := w.execute(ctx, rt, job.ctx, job.opts)
		job.result <- jobResponse{result: res, err: err}
	}
}

func (w *quickjsWorker) shutdown() {
	if !atomic.CompareAndSwapInt32(&w.closed, 0, 1) {
		return
	}
	close(w.jobs)
}

func (w *quickjsWorker) ShouldBeRecycled() bool {
	return atomic.LoadInt32(&w.uses) >= int32(w.maxUses) ||
		atomic.LoadInt32(&w.closed) == 1
}

// Note que agora passamos o ctx e rt como parâmetros, pois pertencem à goroutine run()
func (w *quickjsWorker) execute(ctx *quickjs.Context, rt *quickjs.Runtime, jobCtx context.Context, opts ExecOptions) (ExecutionResult, error) {
	atomic.AddInt32(&w.uses, 1)

	if atomic.LoadInt32(&w.closed) == 1 {
		return ExecutionResult{}, errors.New("worker closed")
	}

	if len(opts.Code) > MaxCodeBytes {
		return ExecutionResult{}, ErrCodeTooLarge
	}
	inputBytes, _ := json.Marshal(opts.Input)
	if len(inputBytes) > MaxInputBytes {
		return ExecutionResult{}, ErrInputTooLarge
	}

	w.mu.Lock()
	w.currentHTTPFunc = opts.NativeHTTPRequest
	w.currentContext = opts.Context
	w.mu.Unlock()

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	rt.SetExecuteTimeout(uint64(timeout.Seconds()))

	memLimit := opts.MemoryLimit
	if memLimit <= 0 {
		memLimit = DefaultMemoryLimit
	}
	rt.SetMemoryLimit(uint64(memLimit))

	var logs []string
	var output []map[string]any
	var execErr error

	func() {
		defer func() {
			if r := recover(); r != nil {
				atomic.StoreInt32(&w.closed, 1)
				execErr = fmt.Errorf("sandbox panic (runtime recycled): %v", r)
			}
			w.mu.Lock()
			w.currentHTTPFunc = nil
			w.currentContext = nil
			w.mu.Unlock()
		}()

		contextBytes, _ := json.Marshal(opts.Context)
		wrapper := buildJSWrapper(opts.Code, string(inputBytes), string(contextBytes), opts)

		val := ctx.Eval(wrapper)
		if val == nil {
			execErr = fmt.Errorf("quickjs eval returned nil pointer (context might be closed)")
			return
		}
		defer val.Free()

		if val.IsException() || ctx.HasException() {
			err := ctx.Exception()
			if err != nil {
				execErr = fmt.Errorf("javascript error: %w", err)
			} else {
				execErr = errors.New("javascript error: unknown exception")
			}
			return
		}

		if !val.IsString() {
			execErr = ErrInvalidReturn
			return
		}

		jsonStr := val.ToString()
		if len(jsonStr) > MaxOutputBytes {
			execErr = ErrOutputTooLarge
			return
		}

		var parsed struct {
			Output []map[string]any `json:"output"`
			Logs   []string         `json:"logs"`
			Error  string           `json:"error"`
		}
		if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
			execErr = fmt.Errorf("failed to parse sandbox output: %w (json was: %s)", err, jsonStr)
			return
		}

		if parsed.Error != "" {
			execErr = fmt.Errorf("sandboxed code error: %s", parsed.Error)
			logs = parsed.Logs
			return
		}

		if len(parsed.Output) > MaxOutputItems {
			execErr = ErrTooManyItems
			logs = parsed.Logs
			return
		}

		logs = parsed.Logs
		output = parsed.Output
	}()

	if execErr != nil {
		return ExecutionResult{Logs: logs}, execErr
	}

	return ExecutionResult{
		Output: output,
		Logs:   logs,
	}, nil
}
