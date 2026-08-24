package ai_models

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Google Gemini Chat Model
// -----------------------------------------------------------------------------

func GetGeminiChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GEMINI_CHAT_MODEL",
		DisplayName:    "Google Gemini Chat Model",
		Description:    "Conecta os modelos Google Gemini (Gemini 2.0 Flash, 1.5 Pro) ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "google", "gemini", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Google Gemini Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key do Google AI Studio.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "gemini-2.0-flash",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Gemini 2.0 Flash (Última geração, ultra rápido)", Value: "gemini-2.0-flash"},
					{Name: "Gemini 1.5 Pro (Raciocínio complexo e contexto longo)", Value: "gemini-1.5-pro"},
					{Name: "Gemini 1.5 Flash (Equilibrado e rápido)", Value: "gemini-1.5-flash"},
				},
				Description: "Modelo do Google Gemini a utilizar.",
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
// Executor for Google Gemini Chat Model
// -----------------------------------------------------------------------------

func ExecuteGeminiChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key do Google Gemini não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "gemini-2.0-flash")
	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "gemini",
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
		},
	}, nil
}
