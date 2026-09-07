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
		Description:    "Conecta os modelos Google Gemini de última geração (Gemini 3.8 Flash, 3.7 Flash, 3.1 Pro, 2.5 Pro) ao AI Agent.",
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
				Default:     "gemini-3.8-flash",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Gemini 3.8 Flash (Última geração, raciocínio avançado com thinking e tools)", Value: "gemini-3.8-flash"},
					{Name: "Gemini 3.7 Flash (Referência em programação e agentes autônomos)", Value: "gemini-3.7-flash"},
					{Name: "Gemini 3.1 Pro (Raciocínio complexo e análise profunda)", Value: "gemini-3.1-pro"},
					{Name: "Gemini 3.1 Flash-Lite (Altíssima velocidade e máxima economia)", Value: "gemini-3.1-flash-lite"},
					{Name: "Gemini 2.5 Pro (Modelo premium de alta estabilidade)", Value: "gemini-2.5-pro"},
					{Name: "Gemini 2.5 Flash (Equilíbrio entre velocidade e capacidade)", Value: "gemini-2.5-flash"},
					{Name: "Gemini 2.5 Flash-Lite (Baixa latência para tarefas leves)", Value: "gemini-2.5-flash-lite"},
					{Name: "Gemini 2.0 Flash (Legado / retrocompatibilidade)", Value: "gemini-2.0-flash"},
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

	modelName := getString(params.Data, "model", "gemini-3.8-flash")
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
