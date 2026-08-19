package ai_embeddings

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Google Gemini Embeddings Model
// -----------------------------------------------------------------------------

func GetGeminiEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GEMINI_EMBEDDINGS",
		DisplayName:    "Google Gemini Embeddings",
		Description:    "Gera vetores de embeddings utilizando o modelo text-embedding-004 do Google Gemini.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "google", "gemini", "rag"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Google Gemini Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial do Google AI Studio.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "text-embedding-004",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "text-embedding-004 (768 dimensões)", Value: "text-embedding-004"},
				},
				Description: "Modelo de embeddings do Gemini a utilizar.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Google Gemini Embeddings
// -----------------------------------------------------------------------------

func ExecuteGeminiEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key do Google Gemini não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "text-embedding-004")

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider": "gemini",
			"apiKey":   apiKey,
			"model":    modelName,
		},
	}, nil
}
