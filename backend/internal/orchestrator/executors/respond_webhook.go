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
	execID, _ := params.Context["$executionID"].(string)
	log.Printf("[RESPOND_TO_WEBHOOK] execID=%q redis=%v", execID, redis.Client != nil)

	if execID == "" {
		return nil, fmt.Errorf("RESPOND_TO_WEBHOOK: execution ID not found")
	}

	statusCode := int(getFloat(params.Data, "statusCode", 200))
	// Rejeitar 1xx (informational) e out-of-range: não têm corpo em HTTP
	if statusCode < 200 || statusCode > 599 {
		statusCode = 200
	}

	body := getStr(params.Data, "body", `{ "message": "Success" }`)
	renderedBody, err := template.Render(body, params.Context)
	if err != nil {
		log.Printf("[RESPOND_TO_WEBHOOK] erro ao renderizar body: %v", err)
	}
	log.Printf("[RESPOND_TO_WEBHOOK] statusCode=%d body=%q", statusCode, renderedBody)

	// Process Headers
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

	responseData := map[string]any{
		"statusCode": statusCode,
		"body":       renderedBody,
		"headers":    headers,
	}

	// Publica no canal do Redis à espera que o HTTP Handler escute
	if redis.Client != nil {
		data, _ := json.Marshal(responseData)
		channel := fmt.Sprintf("webhook:response:%s", execID)
		result := redis.Client.Publish(ctx, channel, data)
		log.Printf("[RESPOND_TO_WEBHOOK] Publicado no canal %q, receivers=%d err=%v", channel, result.Val(), result.Err())
	} else {
		log.Printf("[RESPOND_TO_WEBHOOK] AVISO: redis.Client é nil, não foi possível publicar resposta!")
	}

	// Para o fluxo de execução do workflow (não há portas de saída)
	return orchestrator.WorkflowContext{
		"__activePorts": []string{},
	}, nil
}
