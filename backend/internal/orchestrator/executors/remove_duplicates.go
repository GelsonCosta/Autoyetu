package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func RemoveDuplicatesExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil || len(arr) == 0 {
		return params.Context, nil
	}

	compareField := cleanPath(getStr(params.Data, "field", ""))

	seen := make(map[string]bool)
	var uniqueItems []any

	for _, itemRes := range arr {
		var val any = itemRes.Value()
		if compareField != "" {
			val = itemRes.Get(compareField).Value()
		}

		key := safeKey(val)
		if !seen[key] {
			seen[key] = true
			var rawVal any
			json.Unmarshal([]byte(itemRes.Raw), &rawVal)
			uniqueItems = append(uniqueItems, rawVal)
		}
	}

	newCtx := setPathInContext(params.Context, arrayPath, uniqueItems)
	return newCtx, nil
}

// safeKey serializes values safely avoiding infinite loops on circular references
func safeKey(val any) string {
	if val == nil {
		return "null"
	}
	bytes, err := json.Marshal(val)
	if err != nil {
		return fmt.Sprintf("%p", val)
	}
	return string(bytes)
}
