package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

func EditFieldsExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	output := make(map[string]any)

	keepOtherFields := true
	if keepVal, ok := params.Data["includeOtherFields"].(bool); ok {
		keepOtherFields = keepVal
	}

	if keepOtherFields && params.Context != nil {
		for k, v := range params.Context {
			output[k] = v
		}
	}

	if rawFields, ok := params.Data["fields"]; ok {
		switch fields := rawFields.(type) {
		case []any:
			for _, item := range fields {
				if fMap, ok := item.(map[string]any); ok {
					name, _ := fMap["name"].(string)
					val := fMap["value"]
					if name != "" {
						// Renderiza se for string
						if strVal, isStr := val.(string); isStr {
							if rendered, err := template.Render(strVal, params.Context); err == nil {
								output[name] = rendered
							} else {
								output[name] = val
							}
						} else {
							output[name] = val
						}
					}
				}
			}
		case map[string]any:
			for k, v := range fields {
				if strVal, isStr := v.(string); isStr {
					if rendered, err := template.Render(strVal, params.Context); err == nil {
						output[k] = rendered
					} else {
						output[k] = v
					}
				} else {
					output[k] = v
				}
			}
		}
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
	}, nil
}
