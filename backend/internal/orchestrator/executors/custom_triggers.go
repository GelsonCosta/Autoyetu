package executors

import (
	"context"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// NewCustomWebhookTriggerExecutor envia o contexto do webhook adiante
func NewCustomWebhookTriggerExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		// O webhook handler já injeta os dados no contexto antes de chamar o engine.
		// Aqui poderíamos injetar defaults do config estático se necessário.
		return WebhookTrigger(ctx, params)
	}
}

// NewCustomPollingTriggerExecutor funde a config estática com a dinâmica do usuário
func NewCustomPollingTriggerExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		if params.Data == nil {
			params.Data = make(map[string]any)
		}
		// Faz o merge da config estática (definida pelo criador do node)
		// com a dinâmica (preenchida pelo usuário no canvas)
		for k, v := range config {
			if _, exists := params.Data[k]; !exists {
				params.Data[k] = v
			}
		}
		return PollingTrigger(ctx, params)
	}
}
