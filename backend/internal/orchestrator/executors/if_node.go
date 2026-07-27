package executors

import (
	"context"
	"fmt"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// IfExecutor evaluates a condition and signals which output port should be activated.
// Returns "__activePorts": ["true"] or ["false"] to tell the engine which branch to take.
func IfExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	mode := getStr(data, "mode", "expression") // "expression" or "rules"

	var conditionResult bool

	switch mode {
	case "expression":
		condExpr := getStr(data, "condition", "")
		condExpr = strings.TrimSpace(condExpr)
		
		// If the user wrapped the condition in backticks (e.g. from a copy-paste or markdown habit), strip them.
		if strings.HasPrefix(condExpr, "`") && strings.HasSuffix(condExpr, "`") && len(condExpr) >= 2 {
			condExpr = condExpr[1 : len(condExpr)-1]
		}

		if condExpr == "" {
			return nil, fmt.Errorf("IF node: condition expression is empty")
		}

		// Render any template variables in the condition
		rendered, err := template.Render(condExpr, params.Context)
		if err != nil {
			return nil, fmt.Errorf("IF node: failed to render condition: %w", err)
		}

		// Evaluate with expr-lang
		env := map[string]any{
			"$context": params.Context,
		}
		// Also flatten context keys into env for easier access
		for k, v := range params.Context {
			env[k] = v
		}

		program, err := expr.Compile(rendered, expr.Env(env))
		if err != nil {
			return nil, fmt.Errorf("IF node: failed to compile condition '%s': %w", rendered, err)
		}

		output, err := expr.Run(program, env)
		if err != nil {
			return nil, fmt.Errorf("IF node: failed to evaluate condition: %w", err)
		}

		conditionResult = isTruthy(output)

	case "rules":
		// Rule-based: all rules must pass (AND logic)
		rulesRaw, ok := data["rules"]
		if !ok {
			return nil, fmt.Errorf("IF node: no rules defined")
		}
		rules, ok := rulesRaw.([]any)
		if !ok {
			return nil, fmt.Errorf("IF node: rules must be an array")
		}

		conditionResult = true
		for _, ruleRaw := range rules {
			rule, ok := ruleRaw.(map[string]any)
			if !ok {
				continue
			}
			field := getStr(rule, "field", "")
			operator := getStr(rule, "operator", "eq")
			value := getStr(rule, "value", "")

			// Render field path to get actual value
			renderedField, _ := template.Render("{{"+field+"}}", params.Context)
			renderedValue, _ := template.Render(value, params.Context)

			if !evaluateRule(renderedField, operator, renderedValue) {
				conditionResult = false
				break
			}
		}

	default:
		return nil, fmt.Errorf("IF node: unknown mode '%s'", mode)
	}

	port := "false"
	if conditionResult {
		port = "true"
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{port},
		"ifResult":      conditionResult,
	}, nil
}

// evaluateRule compares two string values using the given operator.
func evaluateRule(fieldValue, operator, compareValue string) bool {
	switch operator {
	case "eq", "equals":
		return fieldValue == compareValue
	case "ne", "notEquals":
		return fieldValue != compareValue
	case "contains":
		return strings.Contains(fieldValue, compareValue)
	case "notContains":
		return !strings.Contains(fieldValue, compareValue)
	case "startsWith":
		return strings.HasPrefix(fieldValue, compareValue)
	case "endsWith":
		return strings.HasSuffix(fieldValue, compareValue)
	case "isEmpty":
		return fieldValue == ""
	case "isNotEmpty":
		return fieldValue != ""
	default:
		return fieldValue == compareValue
	}
}

// isTruthy evaluates the truthiness of any value.
func isTruthy(val any) bool {
	if val == nil {
		return false
	}
	switch v := val.(type) {
	case bool:
		return v
	case int:
		return v != 0
	case int64:
		return v != 0
	case float64:
		return v != 0
	case string:
		return v != "" && v != "false" && v != "0"
	case []any:
		return len(v) > 0
	case map[string]any:
		return len(v) > 0
	default:
		return true
	}
}
