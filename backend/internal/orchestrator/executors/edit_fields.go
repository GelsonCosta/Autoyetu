package executors

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

func EditFieldsExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath, _ := params.Data["arrayPath"].(string)
	if arrayPath == "" {
		arrayPath = "items"
	}

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil {
		return params.Context, nil
	}

	// Função para tentar converter strings "true", "false", "123" para tipos nativos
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
		// Tenta número inteiro
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
		// Tenta número decimal
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
		// Tenta JSON (objetos ou arrays)
		if strings.HasPrefix(val, "{") || strings.HasPrefix(val, "[") {
			var j any
			if json.Unmarshal([]byte(val), &j) == nil {
				return j
			}
		}
		// Se não for nenhum, mantém como string
		return val
	}

	processField := func(fMap map[string]any, itemCtx map[string]any) {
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
				// Aplica o Smart Cast ao valor renderizado
				itemCtx[fieldName] = smartCast(rendered)
			} else {
				itemCtx[fieldName] = val
			}
		} else {
			// Se o frontend enviar um tipo nativo (ex: booleano de um toggle), mantém
			itemCtx[fieldName] = val
		}
	}

	var result []any

	for _, itemRes := range arr {
		var item map[string]any
		if err := json.Unmarshal([]byte(itemRes.Raw), &item); err != nil {
			result = append(result, itemRes.Value())
			continue
		}

		renderCtx := make(map[string]any)
		for k, v := range params.Context {
			if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
				renderCtx[k] = v
			}
		}
		for k, v := range item {
			renderCtx[k] = v
		}

		if rawFields, ok := params.Data["fields"]; ok {
			switch fields := rawFields.(type) {
			case []any:
				for _, fItem := range fields {
					if fMap, ok := fItem.(map[string]any); ok {
						processField(fMap, item)
					}
				}
			case map[string]any:
				_, hasName := fields["name"]
				_, hasKey := fields["key"]
				if hasName || hasKey {
					processField(fields, item)
				} else {
					for _, v := range fields {
						if fMap, ok := v.(map[string]any); ok {
							processField(fMap, item)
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
