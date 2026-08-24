package ai_documents

import (
	"context"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Text Splitter
// -----------------------------------------------------------------------------

func GetTextSplitterDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TEXT_SPLITTER",
		DisplayName:    "Recursive Text Splitter",
		Description:    "Divide textos extensos em trechos (chunks) semânticos com sobreposição para indexação precisa em Vector Stores.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_documents",
		GroupID:        "documents",
		Tags:           []string{"ai", "text", "splitter", "chunk", "rag", "overlap"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Text to Split",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Default:     "{{ $json.text || $json.content }}",
				Placeholder: "e.g. {{ $json.text }}",
				Required:    true,
			},
			{
				DisplayName: "Chunk Size (Caracteres)",
				Name:        "chunkSize",
				Type:        "number",
				Default:     1000,
				Description: "Tamanho máximo aproximado de cada pedaço de texto.",
			},
			{
				DisplayName: "Chunk Overlap (Sobreposição)",
				Name:        "chunkOverlap",
				Type:        "number",
				Default:     200,
				Description: "Caracteres repetidos entre chunks consecutivos para preservar coerência semântica.",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "textSplitter",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Text Splitter
// -----------------------------------------------------------------------------

func ExecuteTextSplitter(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	textRaw := getString(params.Data, "text", "{{ $json.text || $json.content }}")
	text, _ := template.Render(textRaw, params.Context)
	chunkSize := int(getFloat(params.Data, "chunkSize", 1000))
	chunkOverlap := int(getFloat(params.Data, "chunkOverlap", 200))
	varName := getString(params.Data, "variableName", "textSplitter")

	if chunkSize <= 0 {
		chunkSize = 1000
	}
	if chunkOverlap < 0 || chunkOverlap >= chunkSize {
		chunkOverlap = 200
	}

	chunks := recursiveSplit(text, chunkSize, chunkOverlap)
	items := make([]map[string]any, 0, len(chunks))
	for i, c := range chunks {
		items = append(items, map[string]any{
			"index":   i,
			"content": c,
			"text":    c,
			"length":  len(c),
		})
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items":      items,
			"total":      len(chunks),
			"chunkSize":  chunkSize,
			"overlap":    chunkOverlap,
		},
		"items": items,
	}, nil
}

func recursiveSplit(text string, chunkSize, overlap int) []string {
	if len(text) <= chunkSize {
		return []string{text}
	}

	var chunks []string
	step := chunkSize - overlap
	if step <= 0 {
		step = chunkSize
	}

	for i := 0; i < len(text); i += step {
		end := i + chunkSize
		if end > len(text) {
			end = len(text)
		}
		chunk := strings.TrimSpace(text[i:end])
		if chunk != "" {
			chunks = append(chunks, chunk)
		}
		if end == len(text) {
			break
		}
	}
	return chunks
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
