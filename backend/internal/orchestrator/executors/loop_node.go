package executors

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/tidwall/gjson"
)

func LoopExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
    data := params.Data
    stateKey := "__loopState_" + params.NodeID

    var state map[string]any
    if existingState, ok := params.Context[stateKey].(map[string]any); ok {
        state = existingState
    } else {
        inputPath := getStr(data, "inputPath", "")
        if inputPath == "" {
            return nil, fmt.Errorf("LOOP node: inputPath is empty")
        }

        contextJSON, _ := json.Marshal(params.Context)

        inputPath = strings.TrimSpace(inputPath)
        inputPath = strings.TrimPrefix(inputPath, "{{")
        inputPath = strings.TrimSuffix(inputPath, "}}")
        inputPath = strings.TrimSpace(inputPath)
        inputPath = strings.TrimPrefix(inputPath, "$.")
        inputPath = strings.TrimPrefix(inputPath, "$")

        result := gjson.GetBytes(contextJSON, inputPath)
        if !result.IsArray() {
            if result.Type == gjson.String {
                parsed := gjson.Parse(result.String())
                if parsed.IsArray() {
                    result = parsed
                } else {
                    return nil, fmt.Errorf("LOOP node: data at path '%s' is not an array (type: %s, value: %v)", inputPath, result.Type.String(), result.Value())
                }
            } else {
                return nil, fmt.Errorf("LOOP node: data at path '%s' is not an array (type: %s)", inputPath, result.Type.String())
            }
        }

        items := result.Array()
        
        // ── Limite de Iterações ────────────────────────────────
        // Protege contra arrays gigantes que pudessem encher a memória ou a fila
        maxIterations := int(getFloat(data, "maxIterations", 1000))
        if maxIterations <= 0 {
            maxIterations = 1000 // Fallback seguro
        }
        if len(items) > maxIterations {
            return nil, fmt.Errorf("LOOP node: array de entrada tem %d itens, mas o limite máximo de iterações é %d", len(items), maxIterations)
        }

        var parsedItems []any
        for _, item := range items {
            parsedItems = append(parsedItems, item.Value())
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

    return orchestrator.WorkflowContext{
        "__activePorts": []string{"done"},
        "items":         itemsRaw,
        stateKey:        state,
    }, nil
}