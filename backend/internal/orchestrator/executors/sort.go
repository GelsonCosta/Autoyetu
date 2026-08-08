package executors

import (
	"context"
	"sort"

	json "github.com/goccy/go-json"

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
			itemA = itemA.Get(sortField)
			itemB = itemB.Get(sortField)
		}

		// Extrai o valor primitivo para comparar
		valA := itemA.Value()
		valB := itemB.Value()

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
		return !less
	})

	var result []any
	for _, item := range arr {
		var rawVal any
		json.Unmarshal([]byte(item.Raw), &rawVal)
		result = append(result, rawVal)
	}

	newCtx := setPathInContext(params.Context, arrayPath, result)
	return newCtx, nil
}
