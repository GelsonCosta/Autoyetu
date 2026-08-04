package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// SortExecutor orders input items based on a target property field.
func SortExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	items := make([]orchestrator.WorkflowContext, len(params.InputItems))
	copy(items, params.InputItems)

	if len(items) == 0 && params.Context != nil {
		items = []orchestrator.WorkflowContext{params.Context}
	}

	sortField, _ := params.Data["sortField"].(string)
	order, _ := params.Data["order"].(string)
	if order == "" {
		order = "ascending"
	}

	if sortField == "" {
		return map[string]any{
			"items": items,
			"count": len(items),
		}, nil
	}

	// Simple bubble sort for general item lists
	n := len(items)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			valA := items[j][sortField]
			valB := items[j+1][sortField]

			shouldSwap := false

			switch vA := valA.(type) {
			case float64:
				if vB, ok := valB.(float64); ok {
					if order == "ascending" {
						shouldSwap = vA > vB
					} else {
						shouldSwap = vA < vB
					}
				}
			case string:
				if vB, ok := valB.(string); ok {
					if order == "ascending" {
						shouldSwap = vA > vB
					} else {
						shouldSwap = vA < vB
					}
				}
			}

			if shouldSwap {
				items[j], items[j+1] = items[j+1], items[j]
			}
		}
	}

	return map[string]any{
		"items": items,
		"count": len(items),
	}, nil
}
