package executors

import (
	"context"
	"fmt"
	"log"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	goredis "github.com/redis/go-redis/v9"
	"github.com/tidwall/gjson"
)

func PollingTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	httpResult, err := HTTPRequest(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("polling http request failed: %w", err)
	}

	itemsPath := cleanPath(getStr(data, "itemsPath", "@this"))
	idPath := cleanPath(getStr(data, "idPath", "id"))
	varName := getStr(data, "variableName", "polling")

	httpResp, ok := httpResult["httpResponse"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("httpResponse object not found in polling http result")
	}

	respData := httpResp["data"]
	if respData == nil {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	jsonBytes, err := json.Marshal(respData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal http response for jsonpath: %w", err)
	}

	var itemsResult gjson.Result
	if itemsPath == "@this" || itemsPath == "" {
		itemsResult = gjson.ParseBytes(jsonBytes)
	} else {
		itemsResult = gjson.GetBytes(jsonBytes, itemsPath)
	}

	if !itemsResult.IsArray() {
		return nil, fmt.Errorf("data at path '%s' is not an array", itemsPath)
	}

	items := itemsResult.Array()
	if len(items) == 0 {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	isTest, _ := params.Context["__isTest"].(bool)
	if isTest {
		var testItems []map[string]any
		for _, item := range items {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				testItems = append(testItems, itemMap)
			}
		}
		return orchestrator.WorkflowContext{
			"__activePorts": []string{"main"},
			varName: map[string]any{
				"items": testItems,
				"count": len(testItems),
			},
		}, nil
	}

	redisKey := fmt.Sprintf("polling:%s:%s", params.WorkflowID, params.NodeID)

	var newItems []map[string]any
	var newIDs []string

	if redis.Client != nil {
		idsToCheck := make([]string, 0, len(items))
		itemsWithIDs := make([]gjson.Result, 0, len(items))
		itemsWithoutIDs := make([]gjson.Result, 0)

		for _, item := range items {
			idRes := item.Get(idPath)
			if !idRes.Exists() {
				itemsWithoutIDs = append(itemsWithoutIDs, item)
				continue
			}
			idsToCheck = append(idsToCheck, idRes.String())
			itemsWithIDs = append(itemsWithIDs, item)
		}

		// Processa itens sem ID diretamente (não dá para deduplicar)
		for _, item := range itemsWithoutIDs {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				newItems = append(newItems, itemMap)
			}
		}

		// Otimização: Checa todos os IDs no Redis de uma vez usando Pipeline
		if len(idsToCheck) > 0 {
			pipe := redis.Client.Pipeline()
			cmds := make([]*goredis.BoolCmd, len(idsToCheck))
			for i, id := range idsToCheck {
				cmds[i] = pipe.SIsMember(ctx, redisKey, id)
			}
			_, err := pipe.Exec(ctx)
			if err != nil && err != goredis.Nil {
				log.Printf("Polling Trigger: Erro ao acessar Redis em lote: %v. Processando todos.", err)
				for _, item := range itemsWithIDs {
					var itemMap map[string]any
					if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
						newItems = append(newItems, itemMap)
						newIDs = append(newIDs, item.Get(idPath).String())
					}
				}
			} else {
				for i, cmd := range cmds {
					if !cmd.Val() {
						var itemMap map[string]any
						if err := json.Unmarshal([]byte(itemsWithIDs[i].Raw), &itemMap); err == nil {
							newItems = append(newItems, itemMap)
							newIDs = append(newIDs, idsToCheck[i])
						}
					}
				}
			}
		}
	} else {
		// Redis indisponível, processa tudo
		for _, item := range items {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				newItems = append(newItems, itemMap)
			}
		}
	}

	if len(newItems) == 0 {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	if len(newIDs) > 0 && redis.Client != nil {
		pipe := redis.Client.Pipeline()
		for _, id := range newIDs {
			pipe.SAdd(ctx, redisKey, id)
		}
		pipe.Expire(ctx, redisKey, 30*24*time.Hour)
		if _, err := pipe.Exec(ctx); err != nil {
			log.Printf("Polling Trigger: Aviso: Falha ao guardar IDs no Redis: %v", err)
		}
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		varName: map[string]any{
			"items": newItems,
			"count": len(newItems),
		},
	}, nil
}
