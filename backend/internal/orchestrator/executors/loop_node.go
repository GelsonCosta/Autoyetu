package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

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

		// Usa o nosso utilitário seguro para obter o array
		arr, err := getArrayFromContext(params.Context, inputPath)
		if err != nil || len(arr) == 0 {
			// Se não houver array ou for vazio, vai direto para o "done"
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

		var parsedItems []any
		for _, itemRes := range arr {
			var rawVal any
			json.Unmarshal([]byte(itemRes.Raw), &rawVal)
			parsedItems = append(parsedItems, rawVal)
		}

		state = map[string]any{
			"items": parsedItems,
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

	// Se ainda há itens para processar, ativa a porta "loop"
	if index < len(itemsRaw) {
		item := itemsRaw[index]
		state["index"] = index + 1

		return orchestrator.WorkflowContext{
			"__activePorts": []string{"loop"},
			"item":          item, // O item atual fica disponível em {{ item.campo }}
			"index":         index,
			stateKey:        state,
		}, nil
	}

	// Se terminou de iterar, ativa a porta "done"
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"done"},
		"items":         itemsRaw, // Devolve o array original intacto
	}, nil
}
