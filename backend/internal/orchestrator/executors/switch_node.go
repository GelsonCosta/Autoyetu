package executors

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// SwitchExecutor evaluates a single value against multiple cases.
// Returns "__activePorts": ["case_0"] or ["default"].
func SwitchExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	var switchValue string
	if switchValRaw, ok := data["switchValue"]; ok {
		if switchStr, isStr := switchValRaw.(string); isStr {
			var err error
			switchValue, err = template.Render(switchStr, params.Context)
			if err != nil {
				return nil, fmt.Errorf("SWITCH node: failed to render switchValue: %w", err)
			}
		} else {
			switchValue = fmt.Sprintf("%v", switchValRaw)
		}
	}

	casesRaw, ok := data["cases"]
	if !ok {
		// Fallback to default if no cases
		return orchestrator.WorkflowContext{"__activePorts": []string{"default"}, "switchValue": switchValue}, nil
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
			var err error
			caseVal, err = template.Render(caseStr, params.Context)
			if err != nil {
				continue // Skip failing renders for cases
			}
		} else {
			caseVal = fmt.Sprintf("%v", caseValRaw)
		}

		if switchValue == caseVal {
			// Found a match
			portName := fmt.Sprintf("case_%d", i)
			return orchestrator.WorkflowContext{
				"__activePorts": []string{portName},
				"switchValue":   switchValue,
				"matchedCase":   caseVal,
			}, nil
		}
	}

	// No matches, go to default
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"default"},
		"switchValue":   switchValue,
	}, nil
}
