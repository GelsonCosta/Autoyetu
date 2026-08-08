package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/tidwall/gjson"
)

func FilterExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	arrayPath := cleanPath(getStr(data, "arrayPath", "items"))

	// Se não houver arrayPath, age como um IF simples (decide o fluxo do contexto inteiro)
	if arrayPath == "" {
		return filterSingleContext(ctx, params)
	}

	// Busca o array no contexto usando gjson para suportar paths aninhados
	contextBytes, _ := json.Marshal(params.Context)
	res := gjson.GetBytes(contextBytes, arrayPath)

	if !res.IsArray() {
		return nil, fmt.Errorf("FILTER node: data at path '%s' is not an array or does not exist", arrayPath)
	}

	// Prepara o ambiente para avaliar a expressão
	condExpr := cleanExpr(getStr(data, "condition", ""))
	if condExpr == "" {
		return nil, fmt.Errorf("FILTER node: condition is empty")
	}

	env := map[string]any{
		"$context": params.Context,
		"item":     map[string]any{}, // Placeholder para o expr-lang
	}
	program, err := expr.Compile(condExpr, expr.Env(env), expr.AsBool())
	if err != nil {
		return nil, fmt.Errorf("FILTER node: invalid expression '%s': %v", condExpr, err)
	}

	var keptItems []any
	var discardedItems []any

	// Itera sobre o array original
	for _, itemRes := range res.Array() {
		var item any
		if err := json.Unmarshal([]byte(itemRes.Raw), &item); err != nil {
			item = itemRes.Value()
		}

		env["item"] = item

		output, err := expr.Run(program, env)
		if err != nil {
			return nil, fmt.Errorf("FILTER node: error evaluating condition: %v", err)
		}

		passed, _ := output.(bool)
		if passed {
			keptItems = append(keptItems, item)
		} else {
			discardedItems = append(discardedItems, item)
		}
	}

	// Se NENHUM item passou no filtro -> Vai para a porta 'discarded'
	if len(keptItems) == 0 {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{"discarded"},
			arrayPath:       discardedItems, // O array original é substituído pelos descartados
		}, nil
	}

	// Se ALGUM item passou no filtro -> Vai para a porta 'kept'
	// O array original é substituído APENAS pelos itens que passaram. Os descartados somem!
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"kept"},
		arrayPath:       keptItems,
	}, nil
}

// filterSingleContext mantém o comportamento de IF se o usuário não escolher um array
func filterSingleContext(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	res, err := IfExecutor(ctx, params)
	if err != nil {
		return nil, err
	}

	passed, _ := res["ifResult"].(bool)
	port := "discarded"
	if passed {
		port = "kept"
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{port},
		"passed":        passed,
	}, nil
}
