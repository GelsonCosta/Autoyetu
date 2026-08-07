package executors

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func RemoveDuplicatesExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath, _ := params.Data["arrayPath"].(string)
	if arrayPath == "" {
		arrayPath = "items"
	}

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil || len(arr) == 0 {
		return params.Context, nil
	}

	compareField, _ := params.Data["field"].(string)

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
