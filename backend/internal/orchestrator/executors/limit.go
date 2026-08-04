package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// LimitExecutor limits the number of items passed down the workflow pipeline.
func LimitExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	items := params.InputItems
	if len(items) == 0 && params.Context != nil {
		items = []orchestrator.WorkflowContext{params.Context}
	}

	maxItems := 10
	if rawMax, ok := params.Data["maxItems"]; ok {
		switch m := rawMax.(type) {
		case float64:
			maxItems = int(m)
		case int:
			maxItems = m
		}
	}

	if maxItems <= 0 {
		maxItems = 1
	}

	keep, _ := params.Data["keep"].(string)

	var result []orchestrator.WorkflowContext
	if len(items) <= maxItems {
		result = items
	} else if keep == "last" {
		result = items[len(items)-maxItems:]
	} else {
		result = items[:maxItems]
	}

	return map[string]any{
		"items": result,
		"count": len(result),
	}, nil
}
