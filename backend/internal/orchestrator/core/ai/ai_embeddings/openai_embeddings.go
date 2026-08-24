package ai_embeddings

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for OpenAI Embeddings Model
// -----------------------------------------------------------------------------

func GetOpenAIEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "OPENAI_EMBEDDINGS",
		DisplayName:    "OpenAI Embeddings",
		Description:    "Gera embeddings vetoriais densos para busca semântica e RAG utilizando os modelos da OpenAI.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "openai", "rag", "search"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "OpenAI Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial da OpenAI.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "text-embedding-3-small",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "text-embedding-3-small (Rápido, econômico, 1536 dim)", Value: "text-embedding-3-small"},
					{Name: "text-embedding-3-large (Maior precisão, 3072 dim)", Value: "text-embedding-3-large"},
					{Name: "text-embedding-ada-002 (Legado)", Value: "text-embedding-ada-002"},
				},
				Description: "Modelo de embeddings a utilizar.",
			},
			{
				DisplayName: "Dimensions (Opcional)",
				Name:        "dimensions",
				Type:        "number",
				Default:     1536,
				Description: "Dimensões do vetor de saída (suportado nos modelos text-embedding-3).",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for OpenAI Embeddings
// -----------------------------------------------------------------------------

func ExecuteOpenAIEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da OpenAI não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "text-embedding-3-small")
	dimensions := int(getFloat(params.Data, "dimensions", 1536))

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider":   "openai",
			"apiKey":     apiKey,
			"model":      modelName,
			"dimensions": dimensions,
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
