package executors

import (
	"context"
	"encoding/json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// NewCustomHTTPExecutor creates a wrapper around the existing HTTP request executor.
// It merges the node's static ExecutionConfig (which contains the base URL, auth method, etc.)
// with the dynamic parameters provided by the user in the UI.
func NewCustomHTTPExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		// Initialize params.Data if nil
		if params.Data == nil {
			params.Data = make(map[string]any)
		}

		// Merge static config into params.Data, prioritizing params.Data (dynamic user inputs)
		for k, v := range config {
			if _, exists := params.Data[k]; !exists {
				params.Data[k] = v
			}
		}

		// Inject the current node's properties into the context under "self"
		// so that URL and Body templates can reference them (e.g. {{ .self.model }})
		enrichedContext := make(orchestrator.WorkflowContext)
		for k, v := range params.Context {
			enrichedContext[k] = v
		}
		enrichedContext["self"] = params.Data
		params.Context = enrichedContext

		// Defer to the standard robust HTTP request executor
		return HTTPRequest(ctx, params)
	}
}
