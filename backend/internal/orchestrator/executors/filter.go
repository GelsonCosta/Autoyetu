package executors

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// FilterExecutor separa o array que está em arrayPath em dois: os itens que passam na condição e
// os que não passam. Os aprovados ficam no próprio arrayPath (como SORT e LIMIT já fazem) e os
// reprovados vão para uma chave irmã — por omissão o mesmo caminho com o sufixo "_discarded".
//
// A versão anterior anunciava duas portas, "kept" e "discarded", e mandava por cada uma o
// subconjunto respectivo. Isso não é exprimível neste motor: cada execução de nó produz UM único
// contexto, partilhado por todas as portas ativas — não existe payload por porta. Para contornar,
// o nó só ativava "discarded" quando NENHUM item passava. Num filtro sobre dados reais isso quase
// nunca acontece: bastava uma linha passar para que todos os reprovados fossem destruídos em
// silêncio e a porta "discarded" parecesse morta. Pior, a forma do grafo passava a depender do
// dado — o mesmo workflow tomava caminhos diferentes conforme quantas linhas voltavam da API.
//
// Com uma porta e dois arrays o resultado é determinístico: os mesmos nós correm sempre, muda só
// o conteúdo dos arrays. Quem só quer os aprovados usa arrayPath e ignora a chave dos reprovados.
func FilterExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	arrayPath := cleanPath(getStr(data, "arrayPath", "items"))
	if arrayPath == "" {
		arrayPath = "items"
	}

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil {
		return nil, fmt.Errorf("FILTER node: %v", err)
	}
	if arr == nil {
		return nil, fmt.Errorf("FILTER node: '%s' is not an array in the context (or does not exist)", arrayPath)
	}

	discardedPath := cleanPath(getStr(data, "discardedPath", ""))
	if discardedPath == "" {
		discardedPath = discardedSiblingPath(arrayPath)
	}
	if discardedPath == arrayPath {
		return nil, fmt.Errorf("FILTER node: the rejected items path must differ from the filtered path ('%s')", arrayPath)
	}

	// A condição é validada mesmo com o array vazio: um filtro sem condição tem de falhar na hora,
	// não devolver dois arrays vazios que parecem um filtro a funcionar.
	passes, err := buildItemPredicate(params)
	if err != nil {
		return nil, err
	}

	kept := make([]any, 0, len(arr))
	discarded := make([]any, 0, len(arr))

	var evalFailures int
	var firstEvalErr error
	for i, item := range arr {
		passed, evalErr := passes(item, i)
		if evalErr != nil {
			// Um item que a expressão não consegue avaliar conta como reprovado — dados
			// heterogéneos (um campo que falta numa linha) não devem derrubar o filtro inteiro.
			evalFailures++
			if firstEvalErr == nil {
				firstEvalErr = evalErr
			}
			discarded = append(discarded, item)
			continue
		}
		if passed {
			kept = append(kept, item)
		} else {
			discarded = append(discarded, item)
		}
	}

	// Falhar em todos os itens não é um filtro agressivo, é uma expressão errada (um campo mal
	// escrito, por exemplo). Devolver tudo como reprovado esvaziava o array em silêncio e o
	// workflow seguia como se tivesse corrido bem.
	if len(arr) > 0 && evalFailures == len(arr) {
		return nil, fmt.Errorf("FILTER node: the condition failed on all %d items (first error: %v) — it probably does not match this data", len(arr), firstEvalErr)
	}

	out := setPathInContext(params.Context, arrayPath, kept)
	out = setPathInContext(out, discardedPath, discarded)

	// O nó tem uma porta só. "kept" continua anunciado por compatibilidade: fluxos gravados antes
	// desta mudança ligaram ramos a partir dessa porta, e o array em arrayPath continua a ser o
	// mesmo conjunto que esses ramos já recebiam. Ramos ligados a "discarded" deixam de correr —
	// o editor mostra a ligação órfã, e o conjunto reprovado está em discardedPath.
	//
	// Cópia rasa: setPathInContext devolve o próprio mapa de contexto em alguns caminhos, e as
	// chaves de controlo do motor não devem ficar escritas nele.
	result := make(orchestrator.WorkflowContext, len(out)+1)
	for k, v := range out {
		result[k] = v
	}
	result["__activePorts"] = []string{"main", "kept"}

	return result, nil
}

// buildItemPredicate devolve a função que decide, item a item, se ele passa no filtro. O segundo
// argumento é a posição do item no array original.
// Os dois modos já existentes no IF continuam a existir aqui: expressão expr-lang ou regras
// campo/operador/valor. O modo "rules" estava declarado no descriptor mas nunca era lido — quem
// escolhesse "Rules" na UI não via efeito nenhum.
func buildItemPredicate(params orchestrator.ExecutorParams) (func(any, int) (bool, error), error) {
	mode := getStr(params.Data, "mode", "expression")

	switch mode {
	case "rules":
		rules, err := parseFilterRules(params.Data, params.Context)
		if err != nil {
			return nil, err
		}
		return func(item any, _ int) (bool, error) {
			for _, rule := range rules {
				fieldValue := ruleFieldString(getValueByPath(item, rule.field))
				if !evaluateRule(fieldValue, rule.operator, rule.value) {
					return false, nil
				}
			}
			return true, nil
		}, nil

	case "", "expression":
		condExpr := cleanExpr(getStr(params.Data, "condition", ""))
		if condExpr == "" {
			return nil, fmt.Errorf("FILTER node: condition is empty")
		}

		// "index" é a posição do elemento no array original. O validador do copilot já dizia ao
		// modelo que o FILTER expõe "index" (como o LOOP faz), mas o executor nunca o injetava —
		// então uma condição que o usasse não compilava e o nó falhava.
		env := map[string]any{
			"$context": params.Context,
			"item":     map[string]any{}, // Placeholder para o expr-lang inferir o tipo
			"index":    0,
		}
		program, err := CompileCached(condExpr, env, expr.AsBool())
		if err != nil {
			return nil, fmt.Errorf("FILTER node: invalid expression '%s': %v", condExpr, err)
		}

		return func(item any, index int) (bool, error) {
			env["item"] = item
			env["index"] = index
			output, err := expr.Run(program, env)
			if err != nil {
				return false, err
			}
			passed, ok := output.(bool)
			if !ok {
				return false, fmt.Errorf("the condition returned %T, not a boolean", output)
			}
			return passed, nil
		}, nil

	default:
		return nil, fmt.Errorf("FILTER node: unknown mode '%s'", mode)
	}
}

type filterRule struct {
	field    string
	operator string
	value    string
}

// parseFilterRules lê as regras do nó. O campo é relativo ao item (ao contrário do IF, onde é um
// caminho no contexto), e o valor aceita templates para poder comparar com variáveis do fluxo.
func parseFilterRules(data map[string]any, ctx orchestrator.WorkflowContext) ([]filterRule, error) {
	raw, ok := data["rules"]
	if !ok || raw == nil {
		return nil, fmt.Errorf("FILTER node: mode 'rules' is selected but no rules are defined")
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("FILTER node: rules must be an array")
	}

	rules := make([]filterRule, 0, len(list))
	for _, entry := range list {
		rule, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		field := cleanPath(getStr(rule, "field", ""))
		if field == "" {
			return nil, fmt.Errorf("FILTER node: every rule needs a field path")
		}
		// Silencioso se falhar: um valor fixo não tem template nenhum para renderizar.
		value, _ := template.Render(getStr(rule, "value", ""), ctx)

		rules = append(rules, filterRule{
			field:    field,
			operator: getStr(rule, "operator", "eq"),
			value:    value,
		})
	}

	if len(rules) == 0 {
		return nil, fmt.Errorf("FILTER node: mode 'rules' is selected but no rules are defined")
	}
	return rules, nil
}

// discardedSiblingPath deriva a chave dos reprovados a partir do caminho filtrado:
// "items" -> "items_discarded"; "api.users" -> "api.users_discarded".
func discardedSiblingPath(arrayPath string) string {
	if arrayPath == "" {
		return "items_discarded"
	}
	parts := strings.Split(arrayPath, ".")
	parts[len(parts)-1] += "_discarded"
	return strings.Join(parts, ".")
}

// ruleFieldString traduz o valor de um campo para o texto que evaluateRule compara. A saída segue
// a forma como o JSON escreveria o valor, para as regras do FILTER coincidirem com as do IF.
func ruleFieldString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(t), 'f', -1, 32)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case json.Number:
		return t.String()
	default:
		return fmt.Sprint(t)
	}
}
