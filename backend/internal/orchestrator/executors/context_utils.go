package executors

import (
	"encoding/json"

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
