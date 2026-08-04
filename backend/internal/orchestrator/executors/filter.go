package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// FilterExecutor evaluates condition rules or expression scripts against current context.
func FilterExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// If an expression mode condition exists, evaluate via IfExecutor pattern
	mode, _ := params.Data["mode"].(string)

	if mode == "expression" || params.Data["condition"] != nil {
		// Leverage existing IfExecutor rule matching
		res, err := IfExecutor(ctx, params)
		if err != nil {
			return nil, err
		}
		// Wrap output with filter metadata
		passed, _ := res["passed"].(bool)
		return map[string]any{
			"passed":   passed,
			"kept":     passed,
			"data":     params.Context,
			"result":   res,
		}, nil
	}

	// Default fallback to passing data through
	return map[string]any{
		"passed": true,
		"data":   params.Context,
	}, nil
}
