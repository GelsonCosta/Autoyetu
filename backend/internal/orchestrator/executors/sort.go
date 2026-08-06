package executors

import (
	"context"
	"sort"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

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

	sort.Slice(items, func(i, j int) bool {
		valA := items[i][sortField]
		valB := items[j][sortField]

		less := false

		fA, okA := toFloat64(valA)
		fB, okB := toFloat64(valB)

		if okA && okB {
			less = fA < fB
		} else if strA, ok := valA.(string); ok {
			if strB, ok2 := valB.(string); ok2 {
				less = strA < strB
			}
		}

		if order == "ascending" {
			return less
		}
		return !less // descending
	})

	return map[string]any{
		"items": items,
		"count": len(items),
	}, nil
}
