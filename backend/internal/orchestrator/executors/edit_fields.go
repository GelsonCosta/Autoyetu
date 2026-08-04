package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// EditFieldsExecutor modifies or sets key-value pairs on item data.
func EditFieldsExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	output := make(map[string]any)

	// Check if we should keep existing input fields
	keepOtherFields := true
	if keepVal, ok := params.Data["includeOtherFields"].(bool); ok {
		keepOtherFields = keepVal
	}

	if keepOtherFields && params.Context != nil {
		for k, v := range params.Context {
			output[k] = v
		}
	}

	// Process fields list if passed as slice of maps or single map
	if rawFields, ok := params.Data["fields"]; ok {
		switch fields := rawFields.(type) {
		case []any:
			for _, item := range fields {
				if fMap, ok := item.(map[string]any); ok {
					name, _ := fMap["name"].(string)
					val := fMap["value"]
					if name != "" {
						output[name] = val
					}
				}
			}
		case map[string]any:
			for k, v := range fields {
				output[k] = v
			}
		}
	}

	// Also support explicit "values" map
	if values, ok := params.Data["values"].(map[string]any); ok {
		for k, v := range values {
			output[k] = v
		}
	}

	return output, nil
}
