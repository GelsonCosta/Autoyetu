package executors

import (
	"context"
	"strings"

	json "github.com/goccy/go-json"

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

		// INJEÇÃO MÁGICA: Expõe os campos dinâmicos do node no Contexto Global
		// Isto permite que o usuário use {{ myCustomField }} no URL ou no Body
		if params.Context != nil {
			for k, v := range params.Data {
				// Ignora chaves de sistema e o próprio "self" para evitar poluição
				if !strings.HasPrefix(k, "__") && k != "self" && k != "name" && k != "variableName" {
					params.Context[k] = v
				}
			}
		}

		// Defer to the standard robust HTTP request executor
		return HTTPRequest(ctx, params)
	}
}
