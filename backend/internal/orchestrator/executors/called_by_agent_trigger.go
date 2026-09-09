package executors

import (
	"context"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
)

// CalledByAgentTrigger serve como porta de entrada quando o workflow é executado
// como sub-agente ou ferramenta por outro AI Agent ou nó de orquestração.
func CalledByAgentTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	varName := maputil.GetString(params.Data, "variableName", "input")
	if varName == "" {
		varName = "input"
	}

	query := maputil.GetString(params.Context, "query", "")
	if query == "" {
		query = maputil.GetString(params.Context, "prompt", "")
	}
	if query == "" {
		query = maputil.GetString(params.Context, "message", "")
	}
	if query == "" {
		query = maputil.GetString(params.Context, "text", "")
	}

	// Se houver inputItems do pai, extrai query caso ainda esteja vazia
	if query == "" && len(params.InputItems) > 0 {
		first := params.InputItems[0]
		query = maputil.GetString(first, "query", "")
		if query == "" {
			query = maputil.GetString(first, "prompt", "")
		}
		if query == "" {
			query = maputil.GetString(first, "message", "")
		}
		if query == "" {
			query = maputil.GetString(first, "text", "")
		}
	}

	caller := params.Context["caller"]
	if caller == nil && len(params.InputItems) > 0 {
		caller = params.InputItems[0]["caller"]
	}

	output := map[string]any{
		"query":     query,
		"text":      query,
		"message":   query,
		"caller":    caller,
		"timestamp": time.Now().UnixMilli(),
	}

	for k, v := range params.Context {
		if !strings.HasPrefix(k, "__") {
			output[k] = v
		}
	}

	return orchestrator.WorkflowContext{
		"query":   query,
		"text":    query,
		"message": query,
		varName:   output,
	}, nil
}
