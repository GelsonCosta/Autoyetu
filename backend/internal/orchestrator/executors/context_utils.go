package executors

import (
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/pkg/template"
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
			// Nodes publish typed slices ([]map[string]any); indexing only []any silently broke every
			// path with an explicit index.
			indexed := template.IndexValue(current, idx)
			if indexed == nil {
				return nil, nil
			}
			current = indexed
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
			indexed := template.IndexValue(current, idx)
			if indexed == nil {
				return nil
			}
			current = indexed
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

// setPathInContext insere um valor num path do contexto usando Copy-on-Write (COW) para os mapas aninhados.
// Isso previne "fatal error: concurrent map writes" em mapas de contexto (ex: SWITCH).
func setPathInContext(ctx map[string]any, path string, value any) map[string]any {
	if path == "" {
		path = "items"
	}
	path = cleanPath(path)

	// Otimização: Tenta atravessar o mapa nativamente para evitar json.Marshal
	parts := strings.Split(path, ".")
	if len(parts) > 0 {
		// current sempre aponta para o mapa que estamos modificando no momento
		current := ctx

		for i := 0; i < len(parts)-1; i++ {
			part := parts[i]
			if part == "" {
				continue
			}

			// Se for índice de array, o sjson lida melhor
			if _, err := strconv.Atoi(part); err == nil {
				return sjsonSet(ctx, path, value)
			}

			// Pega o próximo nível
			next, ok := current[part].(map[string]any)
			if !ok {
				// Não existe, cria um novo mapa vazio
				newMap := make(map[string]any)
				current[part] = newMap
				current = newMap
			} else {
				// ==========================================================
				// COPY-ON-WRITE (COW) REAL:
				// Existe! Mas em vez de usar o mesmo ponteiro (que é compartilhado
				// com o estado global), CLONAMOS o mapa para isolar a escrita.
				// Isso previne race conditions e crashes no Go (concurrent map writes).
				// ==========================================================
				copiedMap := make(map[string]any, len(next))
				for k, v := range next {
					copiedMap[k] = v
				}

				// O pai agora aponta para a CÓPIA, não mais para o original
				current[part] = copiedMap

				// Descemos para a cópia, isolando o caminho
				current = copiedMap
			}
		}

		lastPart := parts[len(parts)-1]
		if _, err := strconv.Atoi(lastPart); err == nil {
			return sjsonSet(ctx, path, value)
		}

		// Finalmente, seta o valor no mapa clonado e isolado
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

	// Remove espaços em branco ao redor dos pontos para evitar chaves inválidas
	path = strings.ReplaceAll(path, " . ", ".")
	path = strings.ReplaceAll(path, " .", ".")
	path = strings.ReplaceAll(path, ". ", ".")

	return path
}
