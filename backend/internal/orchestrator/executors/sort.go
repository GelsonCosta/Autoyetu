package executors

import (
	"context"
	"sort"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func SortExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil || len(arr) == 0 {
		return params.Context, nil
	}

	sortField := cleanPath(getStr(params.Data, "sortField", ""))
	order, _ := params.Data["order"].(string)
	if order == "" {
		order = "ascending"
	}

	sort.Slice(arr, func(i, j int) bool {
		itemA := arr[i]
		itemB := arr[j]

		if sortField != "" {
			itemA = getValueByPath(itemA, sortField)
			itemB = getValueByPath(itemB, sortField)
		}

		less := false
		fA, okA := toFloat64(itemA)
		fB, okB := toFloat64(itemB)

		if okA && okB {
			less = fA < fB
		} else if strA, ok := itemA.(string); ok {
			if strB, ok2 := itemB.(string); ok2 {
				less = strA < strB
			}
		}

		if order == "ascending" {
			return less
		}
		return !less
	})

	newCtx := setPathInContext(params.Context, arrayPath, arr)
	return newCtx, nil
}
