package executors

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/tidwall/gjson"
)

// PollingTrigger executa uma requisição HTTP periódica e filtra apenas itens novos via Redis.
func PollingTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	// 1. Reutilizar o executor HTTPRequest para fazer a requisição HTTP com auth e headers
	httpResult, err := HTTPRequest(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("polling http request failed: %w", err)
	}

	// 2. Extrair configurações de Polling
	itemsPath := getStr(data, "itemsPath", "@this")
	idPath := getStr(data, "idPath", "id")
	varName := getStr(data, "variableName", "polling")

	httpDataRaw, ok := httpResult[varName]
	if !ok {
		// Tenta fallback com "httpRequest" se o variableName original foi substituído
		httpDataRaw, ok = httpResult["httpRequest"]
	}

	if !ok {
		return nil, fmt.Errorf("http response not found in context for variable '%s'", varName)
	}

	httpData, ok := httpDataRaw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid http response format")
	}

	httpResp, ok := httpData["httpResponse"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("httpResponse object not found")
	}

	respData := httpResp["data"]
	if respData == nil {
		log.Printf("Polling Trigger: Resposta HTTP vazia.")
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	// Converte para JSON para extração com gjson
	jsonBytes, err := json.Marshal(respData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal http response for jsonpath: %w", err)
	}

	// 3. Extrair o array de itens usando gjson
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
		log.Printf("Polling Trigger: Nenhum item retornado pela API.")
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	isTest, _ := params.Context["$isTest"].(bool)
	if isTest {
		log.Printf("Polling Trigger (%s): Modo de teste ativo (isTest=true). Retornando todos os %d itens sem filtrar via Redis.", params.NodeID, len(items))
		var testItems []map[string]any
		for _, item := range items {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				testItems = append(testItems, itemMap)
			}
		}
		return orchestrator.WorkflowContext{
			"__activePorts": []string{"main"},
			"polling_items": testItems,
			"count":         len(testItems),
			varName: map[string]any{
				"polling_items": testItems,
				"count":         len(testItems),
			},
		}, nil
	}

	// 4. Verificar Redis para filtrar quais IDs já foram processados
	redisKey := fmt.Sprintf("polling:%s:%s", params.WorkflowID, params.NodeID)

	var newItems []map[string]any
	var newIDs []string

	for _, item := range items {
		// Extrai o ID do item
		idRes := item.Get(idPath)
		if !idRes.Exists() {
			// Se o idPath não existir no objeto, processa-o por garantia
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				newItems = append(newItems, itemMap)
			}
			continue
		}

		itemID := idRes.String()

		// Checa no Redis se o ID já existe
		exists := false
		if redis.Client != nil {
			var redisErr error
			exists, redisErr = redis.Client.SIsMember(ctx, redisKey, itemID).Result()
			if redisErr != nil {
				log.Printf("Polling Trigger: Erro ao acessar Redis: %v. Processando item.", redisErr)
				exists = false
			}
		}

		if !exists {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				newItems = append(newItems, itemMap)
				newIDs = append(newIDs, itemID)
			}
		}
	}

	// 5. Se não houver itens novos, encerra a execução da ramificação
	if len(newItems) == 0 {
		log.Printf("Polling Trigger: Nenhum item novo encontrado para o node %s.", params.NodeID)
		return orchestrator.WorkflowContext{
			"__activePorts": []string{}, // Pausa o fluxo sem disparar erros
			"polling_empty": true,
		}, nil
	}

	// 6. Registra os novos IDs no Redis com expiração de 30 dias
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

	// 7. Retorna os itens novos no contexto ativando a porta "main"
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		"polling_items": newItems,
		"count":         len(newItems),
		varName: map[string]any{
			"polling_items": newItems,
			"count":         len(newItems),
		},
	}, nil
}
