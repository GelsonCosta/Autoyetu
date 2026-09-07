package ai_models

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for OpenAI Chat Model
// -----------------------------------------------------------------------------

func GetOpenAIChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "OPENAI_CHAT_MODEL",
		DisplayName:    "OpenAI Chat Model",
		Description:    "Conecta os modelos de linguagem avançados da OpenAI (GPT-4.1, GPT-4.1 Mini, o3-mini, o1, GPT-4o) ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "openai", "gpt4", "gpt4.1", "o3", "o1", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "OpenAI Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key da OpenAI.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "gpt-4.1",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "GPT-4.1 (Novo carro-chefe de 1M contexto, alta precisão e código)", Value: "gpt-4.1"},
					{Name: "GPT-4.1 Mini (Versão compacta e rápida com 1M contexto)", Value: "gpt-4.1-mini"},
					{Name: "o3-mini (Raciocínio avançado ultra-rápido para STEM, código e lógica)", Value: "o3-mini"},
					{Name: "o1 (Raciocínio profundo e reflexivo para problemas complexos)", Value: "o1"},
					{Name: "o1-mini (Raciocínio ágil focado em matemática e ciência)", Value: "o1-mini"},
					{Name: "GPT-4o (Flagship multimodal de alta performance)", Value: "gpt-4o"},
					{Name: "GPT-4o Mini (Econômico, leve e ágil)", Value: "gpt-4o-mini"},
					{Name: "ChatGPT-4o Latest (Versão dinâmica mais recente do ChatGPT)", Value: "chatgpt-4o-latest"},
					{Name: "GPT-4 Turbo (Modelo legado para retrocompatibilidade)", Value: "gpt-4-turbo"},
				},
				Description: "Modelo de linguagem da OpenAI a utilizar.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "Criatividade da resposta (0.0 = preciso e determinístico, 1.0 = criativo).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens gerados na resposta.",
			},
			{
				DisplayName: "Base URL (Opcional)",
				Name:        "baseUrl",
				Type:        "string",
				Placeholder: "https://api.openai.com/v1",
				Description: "URL base alternativa (ex: OpenRouter, LM Studio, Azure OpenAI).",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for OpenAI Chat Model
// -----------------------------------------------------------------------------

func ExecuteOpenAIChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da OpenAI não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "gpt-4.1")
	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", "https://api.openai.com/v1"), params.Context)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "openai",
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
			"baseUrl":     baseURL,
		},
	}, nil
}

func resolveApiKey(params orchestrator.ExecutorParams) string {
	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return ""
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return strings.TrimSpace(decrypted)
				}
			}
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"apiKey", "token", "accessToken", "key"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return strings.TrimSpace(val)
							}
						}
					}
					return strings.TrimSpace(decrypted)
				}
			}
		}
	}
	return ""
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
