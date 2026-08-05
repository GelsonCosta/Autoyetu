package sandbox

import (
	"context"
	"errors"
	"time"
)

// Erros padronizados
var (
	ErrTimeout        = errors.New("code execution timed out")
	ErrMemoryExceeded = errors.New("memory limit exceeded")
	ErrOutputTooLarge = errors.New("code output exceeds maximum size")
	ErrTooManyItems   = errors.New("code output exceeds maximum item count")
	ErrInvalidReturn  = errors.New("code must return an array or a single object")
	ErrCodeTooLarge   = errors.New("code exceeds maximum size")
	ErrInputTooLarge  = errors.New("input exceeds maximum size")
)

// HTTPRequestFunc é a assinatura da função que o Sandbox vai chamar
// quando o utilizador usar o $http.request() no JavaScript.
// O `config` contém o URL, método, headers, credentialId, etc.
// O `context` contém o contexto atual do workflow.
type HTTPRequestFunc func(ctx context.Context, config map[string]any, context map[string]any) (map[string]any, error)

// ExecOptions define os parâmetros de uma execução.
type ExecOptions struct {
	Code        string
	Input       []map[string]any
	Context     map[string]any
	WorkflowID  string
	ExecutionID string
	NodeID      string
	UserID      uint
	WorkspaceID string
	Timeout     time.Duration
	MemoryLimit int64

	// Ponteiro para a função HTTP nativa do Autoyetu
	NativeHTTPRequest HTTPRequestFunc
}

// ExecutionResult é o resultado padronizado vindo do sandbox.
type ExecutionResult struct {
	Output []map[string]any
	Logs   []string
}

// SandboxEngine é a interface que o Autoyetu usa para rodar código.
type SandboxEngine interface {
	Execute(ctx context.Context, opts ExecOptions) (ExecutionResult, error)
	Close()
	Stats() map[string]int
}

// QuickJSEngine é a implementação da interface SandboxEngine usando buke/quickjs-go.
type QuickJSEngine struct {
	pool *quickjsPool
}

// NewQuickJSEngine cria uma nova instância do motor QuickJS.
// Retorna a interface SandboxEngine para desacoplar o resto do sistema.
func NewQuickJSEngine(cfg PoolConfig) SandboxEngine {
	return &QuickJSEngine{
		pool: newQuickJSPool(cfg),
	}
}

func (e *QuickJSEngine) Execute(ctx context.Context, opts ExecOptions) (ExecutionResult, error) {
	return e.pool.Execute(ctx, opts)
}

func (e *QuickJSEngine) Close() {
	e.pool.Close()
}

func (e *QuickJSEngine) Stats() map[string]int {
	return e.pool.Stats()
}
