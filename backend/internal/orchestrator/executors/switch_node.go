package executors

import (
	"context"
	"fmt"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
)

func SwitchExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	switchValueStr, _ := data["switchValue"].(string)

	// Otimização: Renderiza o valor via template. Só recorre ao gjson (json.Marshal) se a renderização falhar.
	finalValue, _ := template.Render(switchValueStr, params.Context)
	finalValue = strings.TrimSpace(finalValue)

	if finalValue == "" && switchValueStr != "" {
		ctxBytes, _ := json.Marshal(params.Context)
		gjsonPath := cleanPath(switchValueStr)
		gjsonPath = strings.ReplaceAll(gjsonPath, "[", ".")
		gjsonPath = strings.ReplaceAll(gjsonPath, "]", "")
		gjsonPath = strings.TrimPrefix(gjsonPath, ".")

		res := gjson.GetBytes(ctxBytes, gjsonPath)
		if res.Exists() {
			finalValue = res.String()
		} else {
			finalValue = switchValueStr
		}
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
			casePath := cleanPath(caseStr)
			if strings.Contains(caseStr, "{{") || strings.Contains(caseStr, ".") {
				ctxBytes, _ := json.Marshal(params.Context)
				caseRes := gjson.GetBytes(ctxBytes, casePath)
				if caseRes.Exists() {
					caseVal = caseRes.String()
				} else {
					caseVal = caseStr
				}
			} else {
				caseVal = caseStr
			}
		} else {
			caseVal = fmt.Sprintf("%v", caseValRaw)
		}

		if finalValue == caseVal {
			// Both the case's name and its positional handle are announced.
			//
			// The name is what a person reads on the canvas ("alta" rather than "case_0") and what
			// the copilot writes naturally. The index is kept so a workflow saved before this
			// change — whose edges still say case_0 — keeps running. Announcing both costs nothing
			// and means neither convention has to be migrated under duress.
			ports := []string{fmt.Sprintf("case_%d", i)}
			if name, ok := caseMap["name"].(string); ok && strings.TrimSpace(name) != "" {
				ports = append([]string{strings.TrimSpace(name)}, ports...)
			}
			return orchestrator.WorkflowContext{
				"__activePorts": ports,
				"switchValue":   finalValue,
				"matchedCase":   caseVal,
			}, nil
		}
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"default"},
		"switchValue":   finalValue,
	}, nil
}
