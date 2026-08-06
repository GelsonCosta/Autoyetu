package executors

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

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
				key = safeKey(val)
			} else {
				key = safeKey(item)
			}
		} else {
			key = safeKey(item)
		}

		if key != "" && !seen[key] {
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

// safeKey serializes values safely avoiding infinite loops on circular references
func safeKey(val any) string {
	if val == nil {
		return "null"
	}
	bytes, err := json.Marshal(val)
	if err != nil {
		// Se falhar o JSON (ex: referência circular), usa o ponteiro como chave única
		return fmt.Sprintf("%p", val)
	}
	return string(bytes)
}
