package ai_models

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for NVIDIA NIM Chat Model (build.nvidia.com)
// -----------------------------------------------------------------------------

func GetNvidiaChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NVIDIA_CHAT_MODEL",
		DisplayName:    "NVIDIA NIM Chat Model",
		Description:    "Conecta os modelos de ponta acelerados da NVIDIA NIM (Llama 3.3, DeepSeek R1, Nemotron, Mistral) ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "nvidia", "nim", "llama", "deepseek", "nemotron", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "NVIDIA API Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key da NVIDIA NIM (nvapi-...).",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "meta/llama-3.2-90b-vision-instruct",
				Required:    true,
				Options: []node_definition.OptionValue{
					// Meta Llama 3.2 Series (100% Ativos, Suportam Function Calling / Tools)
					{Name: "Meta Llama 3.2 90B Vision Instruct [⭐ Recomendado - 100% Ativo & Suporta Tools]", Value: "meta/llama-3.2-90b-vision-instruct"},
					{Name: "Meta Llama 3.2 11B Vision Instruct [⚡ Ultra Rápido & Suporta Tools]", Value: "meta/llama-3.2-11b-vision-instruct"},

					// OpenAI Open Models on NVIDIA
					{Name: "GPT-OSS 120B [OpenAI / NVIDIA]", Value: "openai/gpt-oss-120b"},
					{Name: "GPT-OSS 20B [OpenAI / NVIDIA]", Value: "openai/gpt-oss-20b"},

					// DeepSeek Series
					{Name: "DeepSeek V4 Pro [NVIDIA NIM]", Value: "deepseek-ai/deepseek-v4-pro-0813"},
					{Name: "DeepSeek V4 Flash [NVIDIA NIM]", Value: "deepseek-ai/deepseek-v4-flash-0731"},

					// Custom
					{Name: "Modelo Personalizado (Digitar ID do Catálogo build.nvidia.com)", Value: "custom"},
				},
				Description: "Selecione um modelo ativo da NVIDIA NIM. Os modelos Meta Llama 3.2 (90B e 11B) suportam execução de ferramentas (Tools) e são 100% liberados para todas as contas.",
			},
			{
				DisplayName: "Custom Model Name",
				Name:        "customModel",
				Type:        "string",
				Placeholder: "ex: meta/llama-3.2-90b-vision-instruct",
				Description: "Nome do identificador do modelo se escolheu 'Modelo Personalizado'.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"model": {"custom"},
					},
				},
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.6,
				Description: "Criatividade da resposta (0.0 = determinístico, 1.0 = criativo).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens na resposta.",
			},
			{
				DisplayName: "Base URL",
				Name:        "baseUrl",
				Type:        "string",
				Default:     "https://integrate.api.nvidia.com/v1",
				Description: "Endpoint da API compatível da NVIDIA NIM.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for NVIDIA NIM Chat Model
// -----------------------------------------------------------------------------

func ExecuteNvidiaChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da NVIDIA NIM (nvapi-...) não encontrada na credencial selecionada")
	}

	modelChoice := getString(params.Data, "model", "meta/llama-3.2-90b-vision-instruct")
	var modelName string
	if modelChoice == "custom" {
		modelName = getString(params.Data, "customModel", "meta/llama-3.2-90b-vision-instruct")
	} else {
		modelName = modelChoice
	}

	// Auto-upgrade retired/unavailable models to active Llama 3.2 90B
	if modelName == "meta/llama-3.1-70b-instruct" || modelName == "meta/llama-3.3-70b-instruct" || modelName == "" {
		modelName = "meta/llama-3.2-90b-vision-instruct"
	}

	temperature := getFloat(params.Data, "temperature", 0.6)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", "https://integrate.api.nvidia.com/v1"), params.Context)
	if baseURL == "" {
		baseURL = "https://integrate.api.nvidia.com/v1"
	}

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "openai", // NVIDIA NIM uses 100% standard OpenAI API format
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
			"baseUrl":     baseURL,
		},
	}, nil
}
