package ai_vector_stores

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Pinecone Vector Store
// -----------------------------------------------------------------------------

func GetPineconeStoreDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_VECTOR_STORE_PINECONE",
		DisplayName:    "Pinecone Vector Store",
		Description:    "Conecta ao banco vetorial em nuvem Pinecone para busca semântica em grande escala.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_vector_stores",
		GroupID:        "vector_stores",
		Tags:           []string{"ai", "vector", "pinecone", "cloud", "rag", "search"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "embedding", Type: "ai_embedding"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "vectorStore", Type: "ai_vectorStore"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Pinecone Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione sua credencial do Pinecone com API Key.",
			},
			{
				DisplayName: "Index Name",
				Name:        "indexName",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. autoyetu-knowledge",
			},
			{
				DisplayName: "Namespace (Opcional)",
				Name:        "namespace",
				Type:        "string",
				Placeholder: "e.g. prod, staging",
			},
			{
				DisplayName: "Top K",
				Name:        "topK",
				Type:        "number",
				Default:     4,
			},
			{
				DisplayName: "Search Query",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. {{ $json.text || $json.prompt }}",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "pinecone",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Pinecone Vector Store
// -----------------------------------------------------------------------------

func ExecutePineconeStore(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	indexName, _ := template.Render(getString(params.Data, "indexName", ""), params.Context)
	namespace, _ := template.Render(getString(params.Data, "namespace", ""), params.Context)
	query, _ := template.Render(getString(params.Data, "query", "{{ $json.text || $json.prompt }}"), params.Context)
	topK := int(getFloat(params.Data, "topK", 4))
	varName := getString(params.Data, "variableName", "pinecone")

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"index":     indexName,
			"namespace": namespace,
			"query":     query,
			"topK":      topK,
		},
		"ai_vector_store_definition": map[string]any{
			"type":      "pinecone",
			"indexName": indexName,
			"namespace": namespace,
			"topK":      topK,
		},
	}, nil
}
