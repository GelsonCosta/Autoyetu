package executors

import "github.com/gelsoncosta/autoyetu/internal/orchestrator"

// Registry is a lightweight executor-only registry.
// It is kept for backward compatibility with existing code that uses it.
// The primary registry is now node_definition.NodeRegistry which stores
// both descriptors and executors together.
type Registry struct {
	executors map[string]orchestrator.Executor
}

func NewRegistry() *Registry {
	r := &Registry{
		executors: make(map[string]orchestrator.Executor),
	}
	// Register default node executors
	r.Register("MANUAL_TRIGGER", ManualTrigger)
	r.Register("WEBHOOK_TRIGGER", WebhookTrigger)
	r.Register("HTTP_REQUEST", HTTPRequest)
	return r
}

func (r *Registry) Register(nodeType string, executor orchestrator.Executor) {
	r.executors[nodeType] = executor
}

func (r *Registry) Get(nodeType string) (orchestrator.Executor, bool) {
	ex, ok := r.executors[nodeType]
	return ex, ok
}

func (r *Registry) All() map[string]orchestrator.Executor {
	return r.executors
}
