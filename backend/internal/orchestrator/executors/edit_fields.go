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

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil {
		return params.Context, nil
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

	// Recebe o contexto mesclado (item + globais) para ler, e o item para escrever.
	// Escreve em ambos para permitir que campos subsequentes no mesmo node leiam o valor calculado anteriormente.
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

	for _, itemAny := range arr {
		item, ok := itemAny.(map[string]any)
		if !ok {
			result = append(result, itemAny)
			continue
		}

		// Copia o contexto base e mescla com o item atual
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

	cleanOutput := make(map[string]any)
	cleanOutput = setPathInContext(cleanOutput, arrayPath, result)
	cleanOutput["__activePorts"] = []string{"main"}

	return cleanOutput, nil
}
