package ai_vector_stores

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// -----------------------------------------------------------------------------
// Descriptor for PostgreSQL / PGVector Vector Store
// -----------------------------------------------------------------------------

func GetPGVectorStoreDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_VECTOR_STORE_PGVECTOR",
		DisplayName:    "PostgreSQL Vector Store (PGVector)",
		Description:    "Armazena e realiza buscas semânticas por similaridade de cosseno em documentos diretamente no PostgreSQL.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_vector_stores",
		GroupID:        "vector_stores",
		Tags:           []string{"ai", "vector", "pgvector", "postgres", "rag", "search", "embeddings"},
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
				DisplayName: "Operation",
				Name:        "operation",
				Type:        "options",
				Default:     "search",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Search / Retrieve (Busca Semântica)", Value: "search"},
					{Name: "Insert Documents (Indexar Documentos)", Value: "insert"},
				},
				Description: "Selecione se deseja buscar trechos relevantes ou inserir novos documentos.",
			},
			{
				DisplayName: "Collection Name",
				Name:        "collectionName",
				Type:        "string",
				Required:    true,
				Default:     "knowledge_base",
				Placeholder: "e.g. faq, manuals, contracts",
				Description: "Nome da coleção ou partição de documentos.",
			},
			{
				DisplayName: "Search Query",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. {{ $json.text || $json.prompt }}",
				Description: "Texto de consulta para a busca semântica.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"search"}},
				},
			},
			{
				DisplayName: "Top K (Resultados mais próximos)",
				Name:        "topK",
				Type:        "number",
				Default:     4,
				Description: "Quantidade de documentos mais similares a retornar.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"search"}},
				},
			},
			{
				DisplayName: "Document Content to Insert",
				Name:        "documentText",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Placeholder: "e.g. {{ $json.text || $json.content }}",
				Description: "Texto do documento ou chunk a indexar.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"insert"}},
				},
			},
			{
				DisplayName: "Metadata (JSON)",
				Name:        "metadata",
				Type:        "json",
				Placeholder: "{\"source\": \"manual.pdf\", \"page\": 1}",
				Description: "Metadados opcionais associados ao documento.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"insert"}},
				},
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "vectorStore",
				Placeholder: "e.g. vectorStore",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for PostgreSQL Vector Store
// -----------------------------------------------------------------------------

func ExecutePGVectorStore(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	operation := getString(params.Data, "operation", "search")
	collection, _ := template.Render(getString(params.Data, "collectionName", "knowledge_base"), params.Context)
	varName := getString(params.Data, "variableName", "vectorStore")

	if collection == "" {
		collection = "knowledge_base"
	}

	embModel := resolveEmbeddingModel(params)

	if operation == "insert" {
		docTextRaw := getString(params.Data, "documentText", "{{ $json.text || $json.content }}")
		docText, _ := template.Render(docTextRaw, params.Context)
		if docText == "" {
			return nil, fmt.Errorf("o conteúdo do documento ('documentText') é obrigatório para inserção")
		}

		if embModel == nil {
			return nil, fmt.Errorf("um modelo de Embeddings (OpenAI ou Gemini) precisa estar conectado à porta 'embedding'")
		}

		vec, err := generateEmbeddingVector(ctx, docText, embModel)
		if err != nil {
			return nil, fmt.Errorf("falha ao gerar embedding: %w", err)
		}

		vecJSON, _ := json.Marshal(vec)
		metaJSON := datatypes.JSON([]byte("{}"))
		if metaRaw, ok := params.Data["metadata"]; ok && metaRaw != nil {
			if mb, err := json.Marshal(metaRaw); err == nil {
				metaJSON = datatypes.JSON(mb)
			}
		}

		docRecord := model.VectorDocument{
			ID:         uuid.New().String(),
			Collection: collection,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Content:    docText,
			Embedding:  datatypes.JSON(vecJSON),
			Metadata:   metaJSON,
			CreatedAt:  time.Now(),
		}

		if params.DB != nil {
			if err := params.DB.Create(&docRecord).Error; err != nil {
				return nil, fmt.Errorf("falha ao salvar documento vetorial no banco de dados: %w", err)
			}
		}

		return orchestrator.WorkflowContext{
			varName: map[string]any{
				"id":         docRecord.ID,
				"collection": collection,
				"inserted":   true,
				"dimensions": len(vec),
			},
			"ai_vector_store_definition": map[string]any{
				"type":       "pgvector",
				"collection": collection,
			},
		}, nil
	}

	// Search / Retrieve Mode
	queryRaw := getString(params.Data, "query", "{{ $json.text || $json.prompt }}")
	query, _ := template.Render(queryRaw, params.Context)
	topK := int(getFloat(params.Data, "topK", 4))
	if topK <= 0 {
		topK = 4
	}

	if query == "" {
		if q, ok := params.Context["query"].(string); ok {
			query = q
		} else if p, ok := params.Context["prompt"].(string); ok {
			query = p
		}
	}

	var results []map[string]any

	if query != "" && embModel != nil && params.DB != nil {
		queryVec, err := generateEmbeddingVector(ctx, query, embModel)
		if err == nil {
			var docs []model.VectorDocument
			params.DB.Where("collection = ?", collection).Find(&docs)

			type scoredDoc struct {
				doc   model.VectorDocument
				score float64
			}
			scored := make([]scoredDoc, 0, len(docs))
			for _, d := range docs {
				var docVec []float64
				if err := json.Unmarshal([]byte(d.Embedding), &docVec); err == nil {
					sim := cosineSimilarity(queryVec, docVec)
					scored = append(scored, scoredDoc{doc: d, score: sim})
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
					"id":         s.doc.ID,
					"content":    s.doc.Content,
					"score":      s.score,
					"collection": s.doc.Collection,
					"metadata":   s.doc.Metadata,
				})
			}
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"collection": collection,
			"query":      query,
			"items":      results,
			"count":      len(results),
		},
		"ai_vector_store_definition": map[string]any{
			"type":       "pgvector",
			"collection": collection,
			"topK":       topK,
		},
	}, nil
}

// resolveEmbeddingModel resolves embedding config from context or input items
func resolveEmbeddingModel(params orchestrator.ExecutorParams) map[string]any {
	if m, ok := params.Context["ai_embedding_model"].(map[string]any); ok && m != nil {
		return m
	}
	for _, item := range params.InputItems {
		if m, ok := item["ai_embedding_model"].(map[string]any); ok && m != nil {
			return m
		}
	}
	return nil
}

// generateEmbeddingVector calls OpenAI or Gemini Embeddings API to produce a []float64 vector
func generateEmbeddingVector(ctx context.Context, text string, embModel map[string]any) ([]float64, error) {
	provider, _ := embModel["provider"].(string)
	apiKey, _ := embModel["apiKey"].(string)
	modelName, _ := embModel["model"].(string)

	client := &http.Client{Timeout: 30 * time.Second}

	if provider == "gemini" {
		if modelName == "" {
			modelName = "text-embedding-004"
		}
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:embedContent?key=%s", modelName, apiKey)
		reqBody := map[string]any{
			"model": "models/" + modelName,
			"content": map[string]any{
				"parts": []any{
					map[string]any{"text": text},
				},
			},
		}
		b, _ := json.Marshal(reqBody)
		httpReq, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
		httpReq.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(httpReq)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		respBytes, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("erro da Gemini Embeddings API (%d): %s", resp.StatusCode, string(respBytes))
		}
		var geminiResp struct {
			Embedding struct {
				Values []float64 `json:"values"`
			} `json:"embedding"`
		}
		if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
			return nil, err
		}
		return geminiResp.Embedding.Values, nil
	}

	// Default: OpenAI
	if modelName == "" {
		modelName = "text-embedding-3-small"
	}
	reqBody := map[string]any{
		"model": modelName,
		"input": text,
	}
	b, _ := json.Marshal(reqBody)
	httpReq, _ := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/embeddings", bytes.NewReader(b))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("erro da OpenAI Embeddings API (%d): %s", resp.StatusCode, string(respBytes))
	}
	var openAIResp struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBytes, &openAIResp); err != nil {
		return nil, err
	}
	if len(openAIResp.Data) == 0 {
		return nil, fmt.Errorf("OpenAI retornou embeddings vazio")
	}
	return openAIResp.Data[0].Embedding, nil
}

// cosineSimilarity computes cosine similarity between two vector slices
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0.0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0.0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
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
