package executors

import (
	"context"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func LimitExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath, _ := params.Data["arrayPath"].(string)
	if arrayPath == "" {
		arrayPath = "items"
	}

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil || len(arr) == 0 {
		return params.Context, nil
	}

	maxItems := 10
	if rawMax, ok := params.Data["maxItems"]; ok {
		if m, ok := rawMax.(float64); ok {
			maxItems = int(m)
		}
	}
	if maxItems <= 0 {
		maxItems = 1
	}

	keep, _ := params.Data["keep"].(string)

	var result []any
	if len(arr) <= maxItems {
		for _, item := range arr {
			var rawVal any
			json.Unmarshal([]byte(item.Raw), &rawVal)
			result = append(result, rawVal)
		}
	} else if keep == "last" {
		for _, item := range arr[len(arr)-maxItems:] {
			var rawVal any
			json.Unmarshal([]byte(item.Raw), &rawVal)
			result = append(result, rawVal)
		}
	} else {
		for _, item := range arr[:maxItems] {
			var rawVal any
			json.Unmarshal([]byte(item.Raw), &rawVal)
			result = append(result, rawVal)
		}
	}

	newCtx := setPathInContext(params.Context, arrayPath, result)
	return newCtx, nil
}
