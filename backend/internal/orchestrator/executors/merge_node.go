package executors

import (
	"context"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func MergeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	strategy := getStr(data, "combinationStrategy", "append")

	var mergedResult []any

	// Helper para limpar chaves de sistema de cada item antes de juntar
	cleanItem := func(item map[string]any) map[string]any {
		clean := make(map[string]any)
		for k, v := range item {
			if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
				clean[k] = v
			}
		}
		return clean
	}

	switch strategy {
	case "append":
		for _, item := range params.InputItems {
			mergedResult = append(mergedResult, cleanItem(item))
		}
	case "merge":
		mergedObj := make(map[string]any)
		for _, item := range params.InputItems {
			for k, v := range cleanItem(item) {
				mergedObj[k] = v
			}
		}
		mergedResult = append(mergedResult, mergedObj)
	case "first":
		if len(params.InputItems) > 0 {
			mergedResult = append(mergedResult, cleanItem(params.InputItems[0]))
		}
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		"merged":        mergedResult,
	}, nil
}
