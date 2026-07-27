package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// SplitExecutor signals the engine to execute all successors in parallel.
func SplitExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// The node itself does not process data, it just flags parallel execution for its outgoing branches.
	// Since the number of branches is dynamic, we don't explicitly list active ports here.
	// We'll let the engine default to all connected ports when __activePorts is nil, OR we set __parallel.
	return orchestrator.WorkflowContext{
		"__parallel": true,
	}, nil
}
