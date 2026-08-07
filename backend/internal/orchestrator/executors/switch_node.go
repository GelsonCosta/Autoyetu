package executors

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/tidwall/gjson"
)

// SwitchExecutor evaluates a single value against multiple cases.
// Returns "__activePorts": ["case_0"] or ["default"].
func SwitchExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	switchValueStr, _ := data["switchValue"].(string)

	// Limpa a string para usar gjson puro (remove {{ }} e espaços)
	gjsonPath := strings.TrimSpace(switchValueStr)
	gjsonPath = strings.TrimPrefix(gjsonPath, "{{")
	gjsonPath = strings.TrimSuffix(gjsonPath, "}}")
	gjsonPath = strings.TrimSpace(gjsonPath)

	// Converte items[0].status para items.0.status (formato do gjson)
	gjsonPath = strings.ReplaceAll(gjsonPath, "[", ".")
	gjsonPath = strings.ReplaceAll(gjsonPath, "]", "")

	// Lê o valor do contexto usando gjson
	ctxBytes, _ := json.Marshal(params.Context)
	res := gjson.GetBytes(ctxBytes, gjsonPath)

	var finalValue string
	if res.Exists() {
		finalValue = res.String()
	} else {
		// Se o path não existir, assume que o usuário escreveu um valor literal (ex: "pending")
		finalValue = switchValueStr
	}

	casesRaw, ok := data["cases"]
	if !ok {
		return orchestrator.WorkflowContext{"__activePorts": []string{"default"}, "switchValue": finalValue}, nil
	}

	var cases []any
	switch v := casesRaw.(type) {
	case []any:
		cases = v
	case string:
		if err := json.Unmarshal([]byte(v), &cases); err != nil {
			return nil, fmt.Errorf("SWITCH node: cases JSON inválido: %w", err)
		}
	default:
		return nil, fmt.Errorf("SWITCH node: cases must be an array or valid JSON array string")
	}

	for i, caseRaw := range cases {
		caseMap, ok := caseRaw.(map[string]any)
		if !ok {
			continue
		}

		caseValRaw, exists := caseMap["value"]
		if !exists {
			continue
		}

		var caseVal string
		if caseStr, isStr := caseValRaw.(string); isStr {
			// Avalia o case com gjson também (para suportar variáveis nos cases)
			caseGjsonPath := strings.TrimSpace(caseStr)
			caseGjsonPath = strings.TrimPrefix(caseGjsonPath, "{{")
			caseGjsonPath = strings.TrimSuffix(caseGjsonPath, "}}")
			caseGjsonPath = strings.TrimSpace(caseGjsonPath)
			caseGjsonPath = strings.ReplaceAll(caseGjsonPath, "[", ".")
			caseGjsonPath = strings.ReplaceAll(caseGjsonPath, "]", "")

			caseRes := gjson.GetBytes(ctxBytes, caseGjsonPath)
			if caseRes.Exists() {
				caseVal = caseRes.String()
			} else {
				caseVal = caseStr // String literal
			}
		} else {
			caseVal = fmt.Sprintf("%v", caseValRaw)
		}

		// Compara o valor extraído com o case
		if finalValue == caseVal {
			portName := fmt.Sprintf("case_%d", i)
			return orchestrator.WorkflowContext{
				"__activePorts": []string{portName},
				"switchValue":   finalValue,
				"matchedCase":   caseVal,
			}, nil
		}
	}

	// No matches, go to default
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"default"},
		"switchValue":   finalValue,
	}, nil
}
