package ai_documents

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Document Loader
// -----------------------------------------------------------------------------

func GetDocumentLoaderDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_DOCUMENT_LOADER",
		DisplayName:    "Document Loader (from $binary / Text)",
		Description:    "Carrega e extrai o texto de arquivos armazenados no $binary (PDF, TXT, CSV, Markdown) para processamento em RAG.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_documents",
		GroupID:        "documents",
		Tags:           []string{"ai", "document", "loader", "pdf", "text", "binary", "rag"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "document", Type: "ai_document"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Binary Property Name",
				Name:        "binaryProperty",
				Type:        "string",
				Default:     "data",
				Placeholder: "e.g. data ou attachment_1",
				Description: "Nome do campo em $binary onde o arquivo está armazenado.",
			},
			{
				DisplayName: "Custom Text Input (Fallback)",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Placeholder: "Ou insira o texto diretamente aqui...",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "documentLoader",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Document Loader
// -----------------------------------------------------------------------------

func ExecuteDocumentLoader(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	binKey := getString(params.Data, "binaryProperty", "data")
	customText, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	varName := getString(params.Data, "variableName", "documentLoader")

	extractedText := customText
	fileName := "document.txt"

	if binMap, ok := params.Context["$binary"].(map[string]any); ok && binMap != nil {
		if rawBin, exists := binMap[binKey]; exists {
			adapter := storage.GetDefaultAdapter()
			if adapter != nil {
				binBytes, _ := json.Marshal(rawBin)
				var binObj storage.BinaryObject
				_ = json.Unmarshal(binBytes, &binObj)

				if binObj.StoragePath != "" {
					reader, err := adapter.Read(ctx, binObj.StoragePath)
					if err == nil {
						defer reader.Close()
						b, _ := io.ReadAll(reader)
						extractedText = string(b)
						if binObj.FileName != "" {
							fileName = binObj.FileName
						}
					}
				}
			}
		}
	}

	if strings.TrimSpace(extractedText) == "" {
		return nil, fmt.Errorf("nenhum conteúdo de texto ou arquivo encontrado para carregar")
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"text":     extractedText,
			"content":  extractedText,
			"fileName": fileName,
			"length":   len(extractedText),
		},
		"ai_document": map[string]any{
			"content":  extractedText,
			"fileName": fileName,
		},
	}, nil
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}
