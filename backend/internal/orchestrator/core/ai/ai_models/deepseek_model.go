package ai_models

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for DeepSeek Chat Model
// -----------------------------------------------------------------------------

func GetDeepSeekChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DEEPSEEK_CHAT_MODEL",
		DisplayName:    "DeepSeek Chat Model",
		Description:    "Conecta os modelos de última geração da DeepSeek (DeepSeek-V4 Pro, V4 Flash, V4 Vision, V3 e R1) ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "deepseek", "v4", "v3", "r1", "reasoner", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "DeepSeek Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key da DeepSeek (sk-...).",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "deepseek-v4-pro",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "DeepSeek-V4 Pro (Flagship 1.6T, raciocínio avançado, agentes e código)", Value: "deepseek-v4-pro"},
					{Name: "DeepSeek-V4 Flash (284B ultra-rápido, 1M contexto, alta eficiência)", Value: "deepseek-v4-flash"},
					{Name: "DeepSeek-V4 Flash Vision (Experimental multimodal - Imagem & Texto)", Value: "deepseek-v4-flash-vision-exp"},
					{Name: "DeepSeek-V3 / Chat (deepseek-chat, suporte total a Function Calling)", Value: "deepseek-chat"},
					{Name: "DeepSeek-R1 / Reasoner (deepseek-reasoner, Chain-of-Thought profundo)", Value: "deepseek-reasoner"},
				},
				Description: "Modelo da DeepSeek a utilizar.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "Criatividade da resposta (0.0 = código/matemática preciso, 0.7 = geral, 1.3+ = escrita criativa).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens gerados na resposta (até 8192).",
			},
			{
				DisplayName: "Base URL (Opcional)",
				Name:        "baseUrl",
				Type:        "string",
				Placeholder: "https://api.deepseek.com",
				Description: "URL base da API DeepSeek (padrão: https://api.deepseek.com).",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for DeepSeek Chat Model
// -----------------------------------------------------------------------------

func ExecuteDeepSeekChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da DeepSeek não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "deepseek-v4-pro")
	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", "https://api.deepseek.com"), params.Context)
	if baseURL == "" {
		baseURL = "https://api.deepseek.com"
	}

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "deepseek",
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
			"baseUrl":     baseURL,
		},
	}, nil
}
