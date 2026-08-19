package ai_embeddings

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for NVIDIA NIM Embeddings Model
// -----------------------------------------------------------------------------

func GetNvidiaEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NVIDIA_EMBEDDINGS",
		DisplayName:    "NVIDIA NIM Embeddings",
		Description:    "Gera embeddings densos acelerados para RAG e busca semântica através da NVIDIA NIM API.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "nvidia", "nim", "rag", "search"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "NVIDIA API Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial da NVIDIA NIM.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "nvidia/nv-embedqa-e5-v5",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "NVIDIA NV-EmbedQA E5 v5 (1024 dim)", Value: "nvidia/nv-embedqa-e5-v5"},
					{Name: "BAAI BGE-M3 Multilingual (1024 dim)", Value: "baai/bge-m3"},
					{Name: "Snowflake Arctic Embed L (1024 dim)", Value: "snowflake/arctic-embed-l"},
				},
				Description: "Modelo de embeddings no catálogo da NVIDIA.",
			},
			{
				DisplayName: "Base URL",
				Name:        "baseUrl",
				Type:        "string",
				Default:     "https://integrate.api.nvidia.com/v1",
			},
			{
				DisplayName: "Dimensions",
				Name:        "dimensions",
				Type:        "number",
				Default:     1024,
				Description: "Dimensões do vetor gerado.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for NVIDIA NIM Embeddings
// -----------------------------------------------------------------------------

func ExecuteNvidiaEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da NVIDIA NIM não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "nvidia/nv-embedqa-e5-v5")
	dimensions := int(getFloat(params.Data, "dimensions", 1024))
	baseURL := getString(params.Data, "baseUrl", "https://integrate.api.nvidia.com/v1")

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider":   "openai", // NVIDIA uses standard OpenAI compatible embeddings endpoint
			"apiKey":     apiKey,
			"model":      modelName,
			"dimensions": dimensions,
			"baseUrl":    baseURL,
		},
	}, nil
}
