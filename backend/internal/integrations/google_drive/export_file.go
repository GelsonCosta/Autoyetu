package google_drive

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// -----------------------------------------------------------------------------
// Descriptor for Export File
// -----------------------------------------------------------------------------

func GetExportFileDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_EXPORT_FILE",
		DisplayName:    "Google Drive: Export Document",
		Description:    "Converte Google Docs, Sheets ou Slides para PDF, DOCX, XLSX, TXT ou CSV com download automático em $binary.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_files",
		Tags:           []string{"google", "drive", "file", "export", "pdf", "docx", "xlsx", "csv"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Document to Export",
				Name:        "fileId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione o Google Doc, Sheet ou Slide para exportar.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_files",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Format to Export To",
				Name:        "exportMimeType",
				Type:        "options",
				Default:     "application/pdf",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "PDF Document (.pdf)", Value: "application/pdf"},
					{Name: "Microsoft Word (.docx)", Value: "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
					{Name: "Microsoft Excel (.xlsx)", Value: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
					{Name: "Comma Separated Values (.csv)", Value: "text/csv"},
					{Name: "Plain Text (.txt)", Value: "text/plain"},
					{Name: "OpenDocument Text (.odt)", Value: "application/vnd.oasis.opendocument.text"},
					{Name: "EPUB Publication (.epub)", Value: "application/epub+zip"},
					{Name: "ZIP Archive (.zip)", Value: "application/zip"},
				},
				Description: "Formato de conversão desejado.",
			},
			{
				DisplayName: "Put Output File in Field",
				Name:        "binaryPropertyName",
				Type:        "string",
				Default:     "data",
				Placeholder: "data",
				Description: "Nome do campo em $binary onde o ficheiro exportado será armazenado.",
			},
			VariableNameProperty("exportFile"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Export File
// -----------------------------------------------------------------------------

func ExecuteExportFile(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileIDRaw := getString(params.Data, "fileId", "")
	fileID, _ := template.Render(fileIDRaw, params.Context)
	fileID = strings.TrimSpace(fileID)
	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}

	exportMimeType := getString(params.Data, "exportMimeType", "application/pdf")
	binaryPropName := getString(params.Data, "binaryPropertyName", "data")
	if binaryPropName == "" {
		binaryPropName = "data"
	}

	// 1. Fetch file metadata for original name
	metaBytes, _, err := driveRequest(ctx, token, "GET", fmt.Sprintf("/files/%s", fileID), url.Values{"fields": {"id,name,mimeType"}}, nil)
	fileName := "exported_document"
	if err == nil {
		var meta struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(metaBytes, &meta); err == nil && meta.Name != "" {
			fileName = meta.Name
		}
	}

	ext := getExtensionForMime(exportMimeType)
	fileName = strings.TrimSuffix(fileName, ".gdoc")
	fileName = strings.TrimSuffix(fileName, ".gsheet")
	fileName = strings.TrimSuffix(fileName, ".gslides")
	if !strings.HasSuffix(fileName, ext) {
		fileName += ext
	}

	// 2. Export file content
	exportURL := fmt.Sprintf("%s/files/%s/export?mimeType=%s", driveAPIBaseURL, fileID, url.QueryEscape(exportMimeType))
	req, err := http.NewRequestWithContext(ctx, "GET", exportURL, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição de exportação: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := driveHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao exportar ficheiro do Drive: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Drive export falhou [%d]: %s", resp.StatusCode, string(errBody))
	}

	dataBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler bytes exportados: %w", err)
	}

	// 3. Persist to storage adapter
	adapter := storage.GetDefaultAdapter()
	if adapter == nil {
		return nil, fmt.Errorf("storage adapter não inicializado no backend")
	}

	storageFileID := uuid.New().String()
	storagePath, size, err := adapter.Write(ctx, params.Meta.ExecutionID, storageFileID, bytes.NewReader(dataBytes))
	if err != nil {
		return nil, fmt.Errorf("falha ao salvar ficheiro no storage: %w", err)
	}

	binObj := storage.NewBinaryObject(fileName, exportMimeType, size, adapter.Name(), storagePath, params.Meta.ExecutionID)

	binMap := make(map[string]any)
	if existingBin, ok := params.Context["$binary"].(map[string]any); ok {
		for k, v := range existingBin {
			binMap[k] = v
		}
	}
	binMap[binaryPropName] = binObj

	varName := getString(params.Data, "variableName", "exportFile")
	if varName == "" {
		varName = "exportFile"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"id":             fileID,
			"name":           fileName,
			"mimeType":       exportMimeType,
			"size":           size,
			"exportedFormat": exportMimeType,
		},
		"$binary": binMap,
	}, nil
}

func getExtensionForMime(mime string) string {
	switch mime {
	case "application/pdf":
		return ".pdf"
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return ".docx"
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return ".xlsx"
	case "text/csv":
		return ".csv"
	case "text/plain":
		return ".txt"
	case "application/vnd.oasis.opendocument.text":
		return ".odt"
	case "application/epub+zip":
		return ".epub"
	case "application/zip":
		return ".zip"
	default:
		return ".bin"
	}
}
