package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// ExprTransformExecutor parses the executionConfig of a CustomNode which contains the expr script,
// and evaluates it against the current context.
func ExprTransformExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// executionConfig expected to have {"script": "..."}
	var scriptStr string
	if scriptVal, ok := params.Data["script"]; ok {
		if s, isStr := scriptVal.(string); isStr {
			scriptStr = s
		}
	}

	if scriptStr == "" {
		return nil, fmt.Errorf("script expression is empty")
	}

	// Prepare environment for expr
	env := map[string]interface{}{
		"$json": params.Context, // For backward compatibility or general access
		"$node": params.Context, // Usually node outputs
	}

	// If there are input items from previous nodes, provide them easily
	if len(params.InputItems) > 0 {
		env["$prev"] = params.InputItems[0]
		env["$inputItems"] = params.InputItems
	}

	program, err := expr.Compile(scriptStr, expr.Env(env))
	if err != nil {
		return nil, fmt.Errorf("failed to compile expression: %w", err)
	}

	output, err := expr.Run(program, env)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate expression: %w", err)
	}

	// Output must be a map[string]any to fit the execution engine pattern.
	// If it returns a map, use it.
	if outMap, ok := output.(map[string]any); ok {
		return outMap, nil
	}

	// If it returns something else, wrap it in a map
	return map[string]any{
		"result": output,
	}, nil
}

// Ensure the executor implements the interface if we define one,
// but for now Executor is func(orchestrator.ExecutorParams) (map[string]any, error)

// Helper to convert execution config bytes to a generic executor function
func NewExprTransformExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	script, _ := config["script"].(string)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		// Override params.Data with script from config if not passed dynamically
		if params.Data == nil {
			params.Data = make(map[string]any)
		}
		if _, ok := params.Data["script"]; !ok {
			params.Data["script"] = script
		}
		return ExprTransformExecutor(ctx, params)
	}
}
