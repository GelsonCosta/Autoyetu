package executors

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

func IfExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	mode := getStr(data, "mode", "expression")

	var conditionResult bool

	switch mode {
	case "expression":
		condExpr := getStr(data, "condition", "")
		condExpr = strings.TrimSpace(condExpr)

		if strings.HasPrefix(condExpr, "`") && strings.HasSuffix(condExpr, "`") && len(condExpr) >= 2 {
			condExpr = condExpr[1 : len(condExpr)-1]
		}

		if condExpr == "" {
			return nil, fmt.Errorf("IF node: condition expression is empty")
		}

		// Se o usuário usar syntax de template, resolve para string (útil para comparações diretas de strings)
		// Caso contrário, passa o contexto direto para o expr-lang preservar os tipos nativos
		rendered := condExpr
		if strings.Contains(condExpr, "{{") {
			rendered, _ = template.Render(condExpr, params.Context)
		}

		env := map[string]any{
			"$context": params.Context,
		}
		for k, v := range params.Context {
			env[k] = v
		}

		program, err := expr.Compile(rendered, expr.Env(env), expr.AsBool())
		if err != nil {
			return nil, fmt.Errorf("IF node: failed to compile condition '%s': %w", rendered, err)
		}

		output, err := expr.Run(program, env)
		if err != nil {
			return nil, fmt.Errorf("IF node: failed to evaluate condition: %w", err)
		}

		conditionResult = output.(bool)

	case "rules":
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

func evaluateRule(fieldValue, operator, compareValue string) bool {
	// Tenta converter para número se possível para comparações matemáticas
	fa, errA := strconv.ParseFloat(fieldValue, 64)
	fb, errB := strconv.ParseFloat(compareValue, 64)
	isNumeric := errA == nil && errB == nil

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
	case "gt":
		if isNumeric {
			return fa > fb
		}
		return fieldValue > compareValue
	case "lt":
		if isNumeric {
			return fa < fb
		}
		return fieldValue < compareValue
	case "gte":
		if isNumeric {
			return fa >= fb
		}
		return fieldValue >= compareValue
	case "lte":
		if isNumeric {
			return fa <= fb
		}
		return fieldValue <= compareValue
	default:
		return fieldValue == compareValue
	}
}
