package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// CollectExecutor acumula valores entre re-execuções do mesmo node (ex: dentro de um LOOP).
func CollectExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	stateKey := "__collectState_" + params.NodeID

	var acc []any
	// Tenta carregar o estado acumulado de iterações anteriores
	if existing, ok := params.Context[stateKey].([]any); ok {
		acc = existing
	}

	fieldPath := cleanPath(getStr(params.Data, "fieldToCollect", ""))

	var toAppend any
	if len(params.InputItems) > 0 {
		if fieldPath != "" {
			toAppend = getValueByPath(params.InputItems[0], fieldPath)
		} else {
			toAppend = params.InputItems[0]
		}
	}

	if toAppend != nil {
		acc = append(acc, toAppend)
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "collected"
	}

	// Retornamos apenas a variável nomeada e o estado interno.
	// O estado interno é lido pelo motor (via params.Context) na próxima iteração,
	// mas não precisa de aparecer como output "limpo" do node.
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		stateKey:        acc, // Estado interno para a próxima iteração
		varName:         acc, // Lista atualizada acessível para os próximos nodes
	}, nil
}
