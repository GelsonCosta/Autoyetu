package executors

import (
	"context"
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

func EditFieldsExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	// 1. Busca o valor bruto no caminho especificado
	rawVal := getValueByPath(params.Context, arrayPath)

	var itemsToProcess []map[string]any
	var isSingleObject bool = false

	// 2. Descobre se é Array, Objeto Único ou Nulo (A MÁGICA DA UX AQUI)
	if arr, ok := rawVal.([]any); ok {
		// É um Array: processa normalmente cada item
		for _, itemAny := range arr {
			if item, ok := itemAny.(map[string]any); ok {
				itemsToProcess = append(itemsToProcess, item)
			} else {
				// Se for um primitivo dentro do array, envolve num objeto para não quebrar
				itemsToProcess = append(itemsToProcess, map[string]any{"value": itemAny})
			}
		}
	} else if obj, ok := rawVal.(map[string]any); ok {
		// É um Objeto Único (O CASO DO SEU USUÁRIO)!
		// Transformamos em um array de 1 posição apenas para reutilizar a lógica abaixo
		isSingleObject = true
		itemsToProcess = append(itemsToProcess, obj)
	} else if rawVal == nil {
		// O caminho não existe, vamos criar um objeto novo para receber os campos
		isSingleObject = true
		itemsToProcess = append(itemsToProcess, make(map[string]any))
	} else {
		// É um valor primitivo (string, número, booleano)
		isSingleObject = true
		itemsToProcess = append(itemsToProcess, map[string]any{"value": rawVal})
	}

	// Prepara o contexto base seguro UMA ÚNICA VEZ fora do loop de itens
	baseCtx := make(map[string]any)
	for k, v := range params.Context {
		if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
			baseCtx[k] = v
		}
	}

	smartCast := func(val string) any {
		val = strings.TrimSpace(val)
		if val == "true" {
			return true
		}
		if val == "false" {
			return false
		}
		if val == "null" {
			return nil
		}
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
		if strings.HasPrefix(val, "{") || strings.HasPrefix(val, "[") {
			var j any
			if json.Unmarshal([]byte(val), &j) == nil {
				return j
			}
		}
		return val
	}

	processField := func(fMap map[string]any, itemCtx map[string]any, targetItem map[string]any) {
		nameStr, _ := fMap["name"].(string)
		keyStr, _ := fMap["key"].(string)

		fieldName := ""
		if keyStr != "" {
			fieldName = keyStr
		} else if nameStr != "" {
			fieldName = nameStr
		}
		if fieldName == "" {
			return
		}

		val := fMap["value"]
		if strVal, isStr := val.(string); isStr {
			if rendered, err := template.Render(strVal, itemCtx); err == nil {
				castedVal := smartCast(rendered)
				targetItem[fieldName] = castedVal
				itemCtx[fieldName] = castedVal // Permite encadeamento campo→campo
			} else {
				targetItem[fieldName] = val
				itemCtx[fieldName] = val
			}
		} else {
			targetItem[fieldName] = val
			itemCtx[fieldName] = val
		}
	}

	var result []any

	// Processa todos os itens (seja 1 objeto ou um array de N objetos)
	for _, item := range itemsToProcess {
		itemCtx := make(map[string]any, len(baseCtx)+len(item))
		for k, v := range baseCtx {
			itemCtx[k] = v
		}
		for k, v := range item {
			itemCtx[k] = v
		}

		if rawFields, ok := params.Data["fields"]; ok {
			switch fields := rawFields.(type) {
			case []any:
				for _, fItem := range fields {
					if fMap, ok := fItem.(map[string]any); ok {
						processField(fMap, itemCtx, item)
					}
				}
			case map[string]any:
				_, hasName := fields["name"]
				_, hasKey := fields["key"]
				if hasName || hasKey {
					processField(fields, itemCtx, item)
				} else {
					for _, v := range fields {
						if fMap, ok := v.(map[string]any); ok {
							processField(fMap, itemCtx, item)
						}
					}
				}
			}
		}

		result = append(result, item)
	}

	// 3. Monta o contexto final preservando o que já existia (Evita a catástrofe)
	newCtx := make(map[string]any)
	for k, v := range params.Context {
		if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
			newCtx[k] = v
		}
	}

	// 4. Decide como devolver o resultado (Array ou Objeto Único)
	var finalValue any
	if isSingleObject {
		if len(result) > 0 {
			finalValue = result[0] // Desempacota de volta para Objeto Único
		} else {
			finalValue = nil
		}
	} else {
		finalValue = result // Mantém como Array
	}

	newCtx = setPathInContext(newCtx, arrayPath, finalValue)
	newCtx["__activePorts"] = []string{"main"}

	return newCtx, nil
}
