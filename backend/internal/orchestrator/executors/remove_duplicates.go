package executors

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// RemoveDuplicatesExecutor removes duplicate item entries based on target properties or full object equality.
func RemoveDuplicatesExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	items := params.InputItems
	if len(items) == 0 && params.Context != nil {
		items = []orchestrator.WorkflowContext{params.Context}
	}

	compareField, _ := params.Data["field"].(string)

	seen := make(map[string]bool)
	var uniqueItems []orchestrator.WorkflowContext

	for _, item := range items {
		var key string
		if compareField != "" {
			if val, ok := item[compareField]; ok {
				key = fmt.Sprintf("%v", val)
			} else {
				key = fmt.Sprintf("%v", item)
			}
		} else {
			key = fmt.Sprintf("%v", item)
		}

		if !seen[key] {
			seen[key] = true
			uniqueItems = append(uniqueItems, item)
		}
	}

	return map[string]any{
		"items":        uniqueItems,
		"count":        len(uniqueItems),
		"removedCount": len(items) - len(uniqueItems),
	}, nil
}
