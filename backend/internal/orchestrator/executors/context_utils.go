package executors

import (
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/tidwall/sjson"
)

// getArrayFromContext busca um array num path do contexto sem usar json.Marshal (Otimização de Performance)
func getArrayFromContext(ctx map[string]any, path string) ([]any, error) {
	if path == "" {
		path = "items"
	}
	path = cleanPath(path)
	parts := strings.Split(path, ".")

	var current any = ctx
	for _, part := range parts {
		if part == "" || current == nil {
			return nil, nil
		}
		if idx, err := strconv.Atoi(part); err == nil {
			if arr, ok := current.([]any); ok && idx >= 0 && idx < len(arr) {
				current = arr[idx]
			} else {
				return nil, nil
			}
		} else {
			if m, ok := current.(map[string]any); ok {
				current = m[part]
			} else {
				return nil, nil
			}
		}
	}

	if arr, ok := current.([]any); ok {
		return arr, nil
	}
	// Fallback para arrays que foram desserializados como []map[string]any
	if arr, ok := current.([]map[string]any); ok {
		res := make([]any, len(arr))
		for i, v := range arr {
			res[i] = v
		}
		return res, nil
	}
	return nil, nil
}

// getValueByPath busca um valor primitivo/objeto num path sem usar json.Marshal
func getValueByPath(current any, path string) any {
	if path == "" {
		return current
	}
	path = cleanPath(path)
	parts := strings.Split(path, ".")

	for _, part := range parts {
		if part == "" || current == nil {
			return nil
		}
		if idx, err := strconv.Atoi(part); err == nil {
			if arr, ok := current.([]any); ok && idx >= 0 && idx < len(arr) {
				current = arr[idx]
			} else {
				return nil
			}
		} else {
			if m, ok := current.(map[string]any); ok {
				current = m[part]
			} else {
				return nil
			}
		}
	}
	return current
}

// setPathInContext insere um valor num path do contexto usando sjson (mais rápido que marshal/unmarshal de maps nativos)
func setPathInContext(ctx map[string]any, path string, value any) map[string]any {
	if path == "" {
		path = "items"
	}
	path = cleanPath(path)

	// Otimização: Tenta atravessar o mapa nativamente para evitar json.Marshal
	parts := strings.Split(path, ".")
	if len(parts) > 0 {
		current := ctx
		for i := 0; i < len(parts)-1; i++ {
			part := parts[i]
			if part == "" {
				continue
			}
			if _, err := strconv.Atoi(part); err == nil {
				// Se for índice de array, o sjson lida melhor
				return sjsonSet(ctx, path, value)
			}
			next, ok := current[part].(map[string]any)
			if !ok {
				newMap := make(map[string]any)
				current[part] = newMap
				current = newMap
			} else {
				current = next
			}
		}

		lastPart := parts[len(parts)-1]
		if _, err := strconv.Atoi(lastPart); err == nil {
			return sjsonSet(ctx, path, value)
		}
		current[lastPart] = value
		return ctx
	}

	return sjsonSet(ctx, path, value)
}

func sjsonSet(ctx map[string]any, path string, value any) map[string]any {
	ctxBytes, _ := json.Marshal(ctx)
	ctxBytes, err := sjson.SetBytes(ctxBytes, path, value)
	if err != nil {
		return ctx
	}
	var newCtx map[string]any
	json.Unmarshal(ctxBytes, &newCtx)
	return newCtx
}

// cleanExpr remove {{ }} de expressões lógicas para o expr-lang avaliar tipos nativos
func cleanExpr(expr string) string {
	expr = strings.TrimSpace(expr)
	if strings.Contains(expr, "{{") {
		expr = strings.ReplaceAll(expr, "{{", "")
		expr = strings.ReplaceAll(expr, "}}", "")
		expr = strings.TrimSpace(expr)
	}
	return expr
}

// cleanPath limpa {{ }} e converte colchetes [0] para pontos .0
func cleanPath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "{{", "")
	path = strings.ReplaceAll(path, "}}", "")
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "[", ".")
	path = strings.ReplaceAll(path, "]", "")
	return path
}
