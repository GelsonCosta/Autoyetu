package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Vector Store Retriever Tool
// -----------------------------------------------------------------------------

func GetVectorRetrieverToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_VECTOR_STORE_RETRIEVER",
		DisplayName:    "Vector Store Retriever Tool",
		Description:    "Disponibiliza um banco vetorial ou base de conhecimento como ferramenta de consulta semântica para o AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "retriever", "rag", "vector", "search", "knowledge"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "vectorStore", Type: "ai_vectorStore"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Default:     "knowledge_retriever",
				Placeholder: "knowledge_retriever",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Default:     "Retrieves relevant document excerpts and factual knowledge for a given semantic search query.",
			},
			{
				DisplayName: "Collection Name",
				Name:        "collectionName",
				Type:        "string",
				Default:     "knowledge_base",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Vector Store Retriever Tool
// -----------------------------------------------------------------------------

func ExecuteVectorRetrieverTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "knowledge_retriever"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	collection, _ := template.Render(getString(params.Data, "collectionName", "knowledge_base"), params.Context)

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":      params.NodeID,
			"type":        "retriever",
			"name":        name,
			"description": desc,
			"collection":  collection,
		},
	}, nil
}
