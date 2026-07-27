package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// MergeExecutor combines outputs from multiple incoming branches.
func MergeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	strategy := getStr(data, "combinationStrategy", "append")

	var mergedResult []any

	if strategy == "append" {
		// Just append all input items into an array
		for _, item := range params.InputItems {
			mergedResult = append(mergedResult, item)
		}
	} else if strategy == "merge" {
		// Merge objects (shallow merge)
		mergedObj := make(map[string]any)
		for _, item := range params.InputItems {
			for k, v := range item {
				mergedObj[k] = v
			}
		}
		mergedResult = append(mergedResult, mergedObj)
	} else if strategy == "first" {
		if len(params.InputItems) > 0 {
			mergedResult = append(mergedResult, params.InputItems[0])
		}
	}

	return orchestrator.WorkflowContext{
		"merged": mergedResult,
	}, nil
}
