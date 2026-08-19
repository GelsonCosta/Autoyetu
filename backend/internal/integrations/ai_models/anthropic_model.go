package ai_models

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Anthropic Claude Chat Model
// -----------------------------------------------------------------------------

func GetAnthropicChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ANTHROPIC_CHAT_MODEL",
		DisplayName:    "Anthropic Claude Chat Model",
		Description:    "Conecta os modelos Claude 3.5 Sonnet e Claude 3.5 Haiku ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "anthropic", "claude", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Anthropic Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key da Anthropic.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "claude-3-5-sonnet-20241022",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Claude 3.5 Sonnet (Recomendado, raciocínio de ponta)", Value: "claude-3-5-sonnet-20241022"},
					{Name: "Claude 3.5 Haiku (Rápido e leve)", Value: "claude-3-5-haiku-20241022"},
					{Name: "Claude 3 Opus", Value: "claude-3-opus-20240229"},
				},
				Description: "Modelo Claude a utilizar.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "Criatividade da resposta (0.0 a 1.0).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens gerados.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Anthropic Claude Chat Model
// -----------------------------------------------------------------------------

func ExecuteAnthropicChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da Anthropic não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "claude-3-5-sonnet-20241022")
	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "anthropic",
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
		},
	}, nil
}
