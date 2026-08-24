package ai_models

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Universal Custom OpenAI-Compatible Model (LM Studio, Ollama, Groq, OpenRouter, vLLM, DeepSeek, etc.)
// -----------------------------------------------------------------------------

func GetCustomOpenAIChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "CUSTOM_OPENAI_CHAT_MODEL",
		DisplayName:    "OpenAI-Compatible / Custom AI Provider",
		Description:    "Conecte qualquer provedor ou servidor LLM compatível com a API OpenAI (LM Studio, Ollama, OpenRouter, Groq, DeepSeek, vLLM, LocalAI, etc.).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "custom", "local", "lmstudio", "ollama", "openrouter", "groq", "deepseek", "vllm", "openai", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Provider Preset (Preenchimento Rápido)",
				Name:        "preset",
				Type:        "options",
				Default:     "lm_studio",
				Options: []node_definition.OptionValue{
					{Name: "LM Studio (http://localhost:1234/v1)", Value: "lm_studio"},
					{Name: "Ollama (http://localhost:11434/v1)", Value: "ollama"},
					{Name: "LocalAI (http://localhost:8080/v1)", Value: "localai"},
					{Name: "vLLM / TGI (http://localhost:8000/v1)", Value: "vllm"},
					{Name: "OpenRouter (https://openrouter.ai/api/v1)", Value: "openrouter"},
					{Name: "Groq Cloud (https://api.groq.com/openai/v1)", Value: "groq"},
					{Name: "DeepSeek (https://api.deepseek.com/v1)", Value: "deepseek"},
					{Name: "Together AI (https://api.together.xyz/v1)", Value: "together"},
					{Name: "Mistral AI (https://api.mistral.ai/v1)", Value: "mistral"},
					{Name: "Custom URL (Servidor Próprio / IP Remoto)", Value: "custom"},
				},
				Description: "Escolha um preset conhecido ou use uma URL customizada.",
			},
			{
				DisplayName: "Base URL (Endpoint da API)",
				Name:        "baseUrl",
				Type:        "string",
				Required:    true,
				Default:     "http://localhost:1234/v1",
				Placeholder: "http://localhost:1234/v1 ou https://openrouter.ai/api/v1",
				Description: "URL base do servidor (ex: http://localhost:1234/v1 para LM Studio).",
			},
			{
				DisplayName: "Model Name (Identificador do Modelo)",
				Name:        "model",
				Type:        "string",
				Required:    true,
				Default:     "local-model",
				Placeholder: "ex: qwen2.5-coder-32b, meta-llama-3.1-8b, deepseek-chat, llama3.2:latest",
				Description: "Nome ou ID exato do modelo carregado no seu servidor / provedor.",
			},
			{
				DisplayName: "Credential (Opcional)",
				Name:        "credentialId",
				Type:        "credential",
				Description: "Selecione uma credencial salva ou deixe em branco se o servidor for local (LM Studio / Ollama).",
			},
			{
				DisplayName: "Custom Headers (JSON Template Opcional)",
				Name:        "customHeaders",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3, "editor": "json"},
				Placeholder: "{\n  \"HTTP-Referer\": \"https://autoyetu.com\",\n  \"X-Title\": \"Autoyetu Agent\"\n}",
				Description: "Cabeçalhos HTTP adicionais para provedores como OpenRouter.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "Criatividade da resposta (0.0 = preciso, 1.0 = criativo).",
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
// Executor for Custom OpenAI-Compatible Model
// -----------------------------------------------------------------------------

func ExecuteCustomOpenAIChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)

	preset := getString(params.Data, "preset", "custom")
	baseURL := getString(params.Data, "baseUrl", "")

	if baseURL == "" {
		switch preset {
		case "lm_studio":
			baseURL = "http://localhost:1234/v1"
		case "ollama":
			baseURL = "http://localhost:11434/v1"
		case "localai":
			baseURL = "http://localhost:8080/v1"
		case "vllm":
			baseURL = "http://localhost:8000/v1"
		case "openrouter":
			baseURL = "https://openrouter.ai/api/v1"
		case "groq":
			baseURL = "https://api.groq.com/openai/v1"
		case "deepseek":
			baseURL = "https://api.deepseek.com/v1"
		case "together":
			baseURL = "https://api.together.xyz/v1"
		case "mistral":
			baseURL = "https://api.mistral.ai/v1"
		default:
			baseURL = "http://localhost:1234/v1"
		}
	}

	renderedBaseURL, _ := template.Render(baseURL, params.Context)
	if renderedBaseURL != "" {
		baseURL = renderedBaseURL
	}

	modelName, _ := template.Render(getString(params.Data, "model", "local-model"), params.Context)
	if modelName == "" {
		modelName = "default"
	}

	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))
	customHeaders := getString(params.Data, "customHeaders", "")

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":      "openai", // Uses universal OpenAI chat completions format
			"apiKey":        apiKey,
			"model":         modelName,
			"temperature":   temperature,
			"maxTokens":     maxTokens,
			"baseUrl":       baseURL,
			"customHeaders": customHeaders,
		},
	}, nil
}
