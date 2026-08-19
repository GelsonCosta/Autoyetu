package ai_embeddings

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Universal Custom OpenAI-Compatible Embeddings
// -----------------------------------------------------------------------------

func GetCustomOpenAIEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "CUSTOM_OPENAI_EMBEDDINGS",
		DisplayName:    "OpenAI-Compatible Embeddings / Custom",
		Description:    "Gera embeddings vetoriais com qualquer servidor local ou provedor compatível com OpenAI (Ollama, LM Studio, vLLM, TEI, etc.).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "custom", "local", "ollama", "lmstudio", "vllm", "rag", "search"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Base URL (Endpoint do Servidor)",
				Name:        "baseUrl",
				Type:        "string",
				Required:    true,
				Default:     "http://localhost:11434/v1",
				Placeholder: "http://localhost:11434/v1 ou http://localhost:1234/v1",
				Description: "URL base do endpoint de embeddings (ex: Ollama http://localhost:11434/v1).",
			},
			{
				DisplayName: "Model Name",
				Name:        "model",
				Type:        "string",
				Required:    true,
				Default:     "nomic-embed-text",
				Placeholder: "ex: nomic-embed-text, all-minilm, bge-large-en-v1.5",
				Description: "Nome do modelo de embeddings configurado no seu servidor.",
			},
			{
				DisplayName: "Credential (Opcional)",
				Name:        "credentialId",
				Type:        "credential",
				Description: "Selecione uma credencial ou deixe em branco para servidores locais sem autenticação.",
			},
			{
				DisplayName: "Dimensions (Dimensões do Vetor)",
				Name:        "dimensions",
				Type:        "number",
				Default:     1536,
				Description: "Número de dimensões do vetor gerado pelo modelo.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Custom OpenAI-Compatible Embeddings
// -----------------------------------------------------------------------------

func ExecuteCustomOpenAIEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)

	baseURL, _ := template.Render(getString(params.Data, "baseUrl", "http://localhost:11434/v1"), params.Context)
	if baseURL == "" {
		baseURL = "http://localhost:11434/v1"
	}

	modelName, _ := template.Render(getString(params.Data, "model", "nomic-embed-text"), params.Context)
	if modelName == "" {
		modelName = "nomic-embed-text"
	}

	dimensions := int(getFloat(params.Data, "dimensions", 1536))

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider":   "openai",
			"apiKey":     apiKey,
			"model":      modelName,
			"dimensions": dimensions,
			"baseUrl":    baseURL,
		},
	}, nil
}
