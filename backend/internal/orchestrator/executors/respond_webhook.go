package executors

import (
	"context"
	"fmt"
	"log"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

func RespondToWebhookExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	execID := params.Meta.ExecutionID
	if execID == "" {
		execID = getStr(params.Context, "__executionId", "")
	}
	log.Printf("[RESPOND_TO_WEBHOOK] execID=%q redis=%v", execID, redis.Client != nil)
	if execID == "" {
		return nil, fmt.Errorf("RESPOND_TO_WEBHOOK: execution ID not found in context or Meta")
	}

	respondWith := getStr(params.Data, "respondWith", "firstItem")
	statusCode := int(getFloat(params.Data, "statusCode", 200))
	if statusCode < 200 || statusCode > 599 {
		statusCode = 200
	}

	var responseData = map[string]any{
		"statusCode":   statusCode,
		"responseType": "text",
	}

	// 1. Process custom response headers
	var headers []map[string]string
	if rawHeaders, ok := params.Data["headers"].([]any); ok {
		for _, h := range rawHeaders {
			if hMap, ok := h.(map[string]any); ok {
				name := getStr(hMap, "name", "")
				val := getStr(hMap, "value", "")
				if name != "" {
					renderedVal, _ := template.Render(val, params.Context)
					headers = append(headers, map[string]string{
						"name":  name,
						"value": renderedVal,
					})
				}
			}
		}
	}

	// 2. Build Response Payload based on respondWith mode
	switch respondWith {
	case "firstItem":
		var bodyObj any
		if len(params.InputItems) > 0 {
			bodyObj = params.InputItems[0]
		} else {
			bodyObj = params.Context
		}
		jsonBytes, err := json.Marshal(bodyObj)
		if err != nil {
			responseData["body"] = fmt.Sprintf(`{"error": "failed to serialize item: %s"}`, err.Error())
		} else {
			responseData["body"] = string(jsonBytes)
			responseData["contentType"] = "application/json; charset=utf-8"
		}

	case "allItems":
		jsonBytes, err := json.Marshal(params.InputItems)
		if err != nil {
			responseData["body"] = fmt.Sprintf(`{"error": "failed to serialize items: %s"}`, err.Error())
		} else {
			responseData["body"] = string(jsonBytes)
			responseData["contentType"] = "application/json; charset=utf-8"
		}

	case "binary":
		propName := getStr(params.Data, "binaryPropertyName", "data")
		binObj, found := getBinaryObjectFromContext(params.Context, propName)
		if !found || binObj.StoragePath == "" {
			return nil, fmt.Errorf("RESPOND_TO_WEBHOOK: binary file $binary.%s not found in workflow context", propName)
		}

		responseData["responseType"] = "binary"
		responseData["storagePath"] = binObj.StoragePath
		responseData["mimeType"] = binObj.MimeType
		responseData["fileName"] = binObj.FileName
		responseData["fileSize"] = binObj.FileSize

	case "redirect":
		rawRedirectUrl := getStr(params.Data, "redirectUrl", "")
		renderedUrl, _ := template.Render(rawRedirectUrl, params.Context)
		if statusCode == 200 {
			statusCode = 302
			responseData["statusCode"] = 302
		}
		responseData["responseType"] = "redirect"
		responseData["redirectUrl"] = renderedUrl
		headers = append(headers, map[string]string{
			"name":  "Location",
			"value": renderedUrl,
		})

	case "stream":
		responseData["responseType"] = "stream"
		responseData["statusCode"] = statusCode
		body := getStr(params.Data, "body", "")
		if body != "" {
			renderedBody, _ := template.Render(body, params.Context)
			responseData["body"] = renderedBody
		}

	case "custom":
		fallthrough
	default:
		body := getStr(params.Data, "body", `{ "message": "Success" }`)
		renderedBody, err := template.Render(body, params.Context)
		if err != nil {
			log.Printf("[RESPOND_TO_WEBHOOK] erro ao renderizar body: %v", err)
		}
		responseData["body"] = renderedBody
	}

	responseData["headers"] = headers

	// 3. Publica a resposta no Redis para o Webhook Handler
	if redis.Client != nil {
		data, _ := json.Marshal(responseData)
		channel := fmt.Sprintf("webhook:response:%s", execID)
		result := redis.Client.Publish(ctx, channel, data)
		log.Printf("[RESPOND_TO_WEBHOOK] Publicado no canal %q, receivers=%d err=%v", channel, result.Val(), result.Err())
	} else {
		log.Printf("[RESPOND_TO_WEBHOOK] AVISO: redis.Client é nil, não foi possível publicar resposta!")
	}

	// 4. Passa adiante o item que recebeu, para o workflow poder continuar em background.
	//
	// Devolvia o contexto inteiro. Como a saída de cada nó é gravada no registo e na cache de
	// passos, um fluxo com dados grandes gravava aqui várias cópias deles (o contexto expõe o
	// mesmo item em json, $json, prev, $prev e items): 14 MB para um CSV de 280 KB.
	if len(params.InputItems) > 0 && params.InputItems[0] != nil {
		return orchestrator.WorkflowContext(params.InputItems[0]), nil
	}
	// Sem item de entrada (execução isolada do nó), o contexto é tudo o que há para passar.
	if params.Context == nil {
		return make(orchestrator.WorkflowContext), nil
	}
	return params.Context, nil
}
