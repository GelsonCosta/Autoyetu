package ai_vector_stores

import (
	"context"
	"sort"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for In-Memory Vector Store
// -----------------------------------------------------------------------------

func GetInMemoryStoreDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_VECTOR_STORE_IN_MEMORY",
		DisplayName:    "In-Memory Vector Store",
		Description:    "Banco vetorial temporário em memória para análise e busca semântica em documentos dentro do fluxo.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_vector_stores",
		GroupID:        "vector_stores",
		Tags:           []string{"ai", "vector", "memory", "ephemeral", "rag", "search"},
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
				DisplayName: "Search Query",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. {{ $json.text || $json.prompt }}",
			},
			{
				DisplayName: "Top K",
				Name:        "topK",
				Type:        "number",
				Default:     4,
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "inMemoryVectorStore",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for In-Memory Vector Store
// -----------------------------------------------------------------------------

func ExecuteInMemoryStore(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	query, _ := template.Render(getString(params.Data, "query", "{{ $json.text || $json.prompt }}"), params.Context)
	topK := int(getFloat(params.Data, "topK", 4))
	varName := getString(params.Data, "variableName", "inMemoryVectorStore")

	embModel := resolveEmbeddingModel(params)

	var results []map[string]any

	if query != "" && embModel != nil {
		queryVec, err := generateEmbeddingVector(ctx, query, embModel)
		if err == nil {
			type itemWithScore struct {
				content string
				score   float64
			}
			var scored []itemWithScore
			for _, item := range params.InputItems {
				if content, ok := item["content"].(string); ok && content != "" {
					itemVec, err := generateEmbeddingVector(ctx, content, embModel)
					if err == nil {
						sim := cosineSimilarity(queryVec, itemVec)
						scored = append(scored, itemWithScore{content: content, score: sim})
					}
				}
			}

			sort.Slice(scored, func(i, j int) bool {
				return scored[i].score > scored[j].score
			})

			if len(scored) > topK {
				scored = scored[:topK]
			}

			for _, s := range scored {
				results = append(results, map[string]any{
					"content": s.content,
					"score":   s.score,
				})
			}
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"query": query,
			"items": results,
			"count": len(results),
		},
		"ai_vector_store_definition": map[string]any{
			"type": "in_memory",
			"topK": topK,
		},
	}, nil
}
