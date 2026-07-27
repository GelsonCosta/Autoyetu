package executors

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// SwitchExecutor evaluates a single value against multiple cases.
// Returns "__activePorts": ["case_0"] or ["default"].
func SwitchExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	switchValueTpl := getStr(data, "switchValue", "")
	switchValue, err := template.Render(switchValueTpl, params.Context)
	if err != nil {
		return nil, fmt.Errorf("SWITCH node: failed to render switchValue: %w", err)
	}

	casesRaw, ok := data["cases"]
	if !ok {
		// Fallback to default if no cases
		return orchestrator.WorkflowContext{"__activePorts": []string{"default"}, "switchValue": switchValue}, nil
	}

	cases, ok := casesRaw.([]any)
	if !ok {
		return nil, fmt.Errorf("SWITCH node: cases must be an array")
	}

	for i, caseRaw := range cases {
		caseMap, ok := caseRaw.(map[string]any)
		if !ok {
			continue
		}
		
		caseValTpl := getStr(caseMap, "value", "")
		caseVal, err := template.Render(caseValTpl, params.Context)
		if err != nil {
			continue // Skip failing renders for cases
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
