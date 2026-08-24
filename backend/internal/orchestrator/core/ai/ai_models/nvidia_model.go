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
				Default:     "meta/llama-3.3-70b-instruct",
				Required:    true,
				Options: []node_definition.OptionValue{
					// Meta Llama Series (100% Públicos e Liberados para todas as contas)
					{Name: "Meta Llama 3.3 70B Instruct [⭐ Recomendado - 100% Liberado]", Value: "meta/llama-3.3-70b-instruct"},
					{Name: "Meta Llama 3.1 70B Instruct [100% Liberado - Suporta Tools]", Value: "meta/llama-3.1-70b-instruct"},
					{Name: "Meta Llama 3.1 8B Instruct [100% Liberado - Ultra Rápido]", Value: "meta/llama-3.1-8b-instruct"},
					{Name: "Meta Llama 3.1 405B Instruct [100% Liberado - Maior Modelo]", Value: "meta/llama-3.1-405b-instruct"},
					{Name: "Meta Llama 3.2 3B Instruct [100% Liberado - Compacto]", Value: "meta/llama-3.2-3b-instruct"},
					{Name: "Meta Llama 3.2 1B Instruct [100% Liberado - Micro]", Value: "meta/llama-3.2-1b-instruct"},

					// NVIDIA Nemotron Series
					{Name: "NVIDIA Llama 3.1 Nemotron 70B Instruct", Value: "nvidia/llama-3.1-nemotron-70b-instruct"},
					{Name: "NVIDIA Llama 3.3 Nemotron Super 49B v1", Value: "nvidia/llama-3.3-nemotron-super-49b-v1"},
					{Name: "NVIDIA Nemotron-4 340B Instruct", Value: "nvidia/nemotron-4-340b-instruct"},

					// Mistral AI (Pode exigir permissões extras na conta NVIDIA)
					{Name: "Mistral Large 2 Instruct (123B) [Requer permissão de conta]", Value: "mistralai/mistral-large-2-instruct"},
					{Name: "Mistral NeMo 12B Instruct [Requer permissão de conta]", Value: "mistralai/mistral-nemo-12b-instruct"},
					{Name: "Mistral 7B Instruct v0.3 [Requer permissão de conta]", Value: "mistralai/mistral-7b-instruct-v0.3"},
					{Name: "Mixtral 8x7B Instruct v0.1 [Requer permissão de conta]", Value: "mistralai/mixtral-8x7b-instruct-v0.1"},
					{Name: "Mixtral 8x22B Instruct v0.1 [Requer permissão de conta]", Value: "mistralai/mixtral-8x22b-instruct-v0.1"},

					// DeepSeek Series
					{Name: "DeepSeek R1 [Raciocínio / Chain of Thought]", Value: "deepseek-ai/deepseek-r1"},
					{Name: "DeepSeek V3 [671B MoE Chat]", Value: "deepseek-ai/deepseek-v3"},

					// Qwen Series
					{Name: "Qwen 2.5 72B Instruct", Value: "qwen/qwen2.5-72b-instruct"},
					{Name: "Qwen 2.5 Coder 32B Instruct", Value: "qwen/qwen2.5-coder-32b-instruct"},
					{Name: "Qwen 2.5 7B Instruct", Value: "qwen/qwen2.5-7b-instruct"},

					// Custom
					{Name: "Modelo Personalizado (Digitar ID do Catálogo build.nvidia.com)", Value: "custom"},
				},
				Description: "Selecione um modelo da NVIDIA NIM. Os modelos Meta Llama são 100% liberados publicamente para qualquer conta NVIDIA.",
			},
			{
				DisplayName: "Custom Model Name",
				Name:        "customModel",
				Type:        "string",
				Placeholder: "ex: meta/llama-3.2-3b-instruct",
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
		return nil, fmt.Errorf("API Key da NVIDIA NIM não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "meta/llama-3.3-70b-instruct")
	if modelName == "custom" {
		custom := getString(params.Data, "customModel", "")
		if custom != "" {
			modelName = custom
		}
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
