package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func FilterExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	mode, _ := params.Data["mode"].(string)

	if mode == "expression" || params.Data["condition"] != nil || params.Data["rules"] != nil {
		res, err := IfExecutor(ctx, params)
		if err != nil {
			return nil, err
		}

		passed, _ := res["ifResult"].(bool)

		port := "discarded"
		if passed {
			port = "kept"
		}

		return orchestrator.WorkflowContext{
			"__activePorts": []string{port},
			"passed":        passed,
			// REMOVIDO: "data": params.Context
			// Isso causava referência circular no mapa __byNode e fazia o fmt.Sprintf estourar a pilha
		}, nil
	}

	// Fallback
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"kept"},
		"passed":        true,
	}, nil
}
