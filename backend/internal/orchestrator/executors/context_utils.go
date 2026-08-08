package executors

import (
	"strings"

	json "github.com/goccy/go-json"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// getArrayFromContext busca um array num path do contexto usando gjson
func getArrayFromContext(ctx map[string]any, path string) ([]gjson.Result, error) {
	if path == "" {
		path = "items"
	}

	ctxBytes, _ := json.Marshal(ctx)
	res := gjson.GetBytes(ctxBytes, path)
	if !res.Exists() {
		return nil, nil
	}
	if !res.IsArray() {
		return nil, nil
	}
	return res.Array(), nil
}

// setPathInContext insere um valor num path do contexto usando sjson
func setPathInContext(ctx map[string]any, path string, value any) map[string]any {
	if path == "" {
		path = "items"
	}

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

// cleanPath limpa {{ }} e converte colchetes [0] para pontos .0 (formato gjson)
func cleanPath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "{{", "")
	path = strings.ReplaceAll(path, "}}", "")
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "[", ".")
	path = strings.ReplaceAll(path, "]", "")
	return path
}
