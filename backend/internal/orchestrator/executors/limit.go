package executors

import (
	"context"
	"strconv"
	"strings"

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
		// The value arrives as float64 when it came from JSON and as an int when a node was built in
		// Go, and accepting only float64 meant any other type was silently ignored — the node then
		// returned the default 10 rows instead of the limit the user had set.
		switch typed := rawMax.(type) {
		case float64:
			maxItems = int(typed)
		case int:
			maxItems = typed
		case int64:
			maxItems = int(typed)
		case string:
			if parsed, err := strconv.Atoi(strings.TrimSpace(typed)); err == nil {
				maxItems = parsed
			}
		}
	}
	if maxItems <= 0 {
		maxItems = 1
	}

	keep, _ := params.Data["keep"].(string)

	var result []any
	if len(arr) <= maxItems {
		result = arr
	} else if keep == "last" {
		result = arr[len(arr)-maxItems:]
	} else {
		result = arr[:maxItems]
	}

	newCtx := setPathInContext(params.Context, arrayPath, result)
	return newCtx, nil
}
