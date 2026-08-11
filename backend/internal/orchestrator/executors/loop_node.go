package executors

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func LoopExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	stateKey := "__loopState_" + params.NodeID

	var state map[string]any
	if existingState, ok := params.Context[stateKey].(map[string]any); ok {
		state = existingState
	} else {
		inputPath, _ := data["inputPath"].(string)
		if inputPath == "" {
			return nil, fmt.Errorf("LOOP node: inputPath is empty")
		}

		arr, err := getArrayFromContext(params.Context, inputPath)
		if err != nil || len(arr) == 0 {
			return orchestrator.WorkflowContext{
				"__activePorts": []string{"done"},
				"items":         []any{},
			}, nil
		}

		maxIterations := int(getFloat(data, "maxIterations", 1000))
		if maxIterations <= 0 {
			maxIterations = 1000
		}
		if len(arr) > maxIterations {
			return nil, fmt.Errorf("LOOP node: array has %d items, but max iterations is %d", len(arr), maxIterations)
		}

		state = map[string]any{
			"items": arr,
			"index": 0,
		}
	}

	itemsRaw, ok := state["items"].([]any)
	if !ok {
		return nil, fmt.Errorf("LOOP node: internal state items corrupted")
	}

	indexFloat, ok := state["index"].(float64)
	var index int
	if ok {
		index = int(indexFloat)
	} else {
		index, _ = state["index"].(int)
	}

	if index < len(itemsRaw) {
		item := itemsRaw[index]
		state["index"] = index + 1

		return orchestrator.WorkflowContext{
			"__activePorts": []string{"loop"},
			"item":          item,
			"index":         index,
			stateKey:        state,
		}, nil
	}

	// Se terminou de iterar, ativa a porta "done".
	// Não devolvemos o array original para não poluir/sobrescrever o contexto global.
	// O array original já está acessível na sua variável de origem (ex: {{$users}}).
	// Quaisquer dados agregados durante o loop já foram guardados pelo node COLLECT.
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"done"},
	}, nil
}
