package telegram

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// -----------------------------------------------------------------------------
// Descriptor for Get File Action
// -----------------------------------------------------------------------------

func GetGetFileDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_GET_FILE",
		DisplayName:    "Telegram: Get a File",
		Description:    "Descarrega um ficheiro do Telegram (foto, áudio, vídeo, documento) e guarda no storage binário ($binary).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_file_actions",
		Tags:           []string{"telegram", "file", "download", "get", "binary"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "File ID",
				Name:        "fileId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. BAgAAQI... ou {{ $json.message.document.file_id }}",
				Description: "Identificador único do ficheiro no Telegram.",
			},
			{
				DisplayName: "Put Output File in Field",
				Name:        "binaryPropertyName",
				Type:        "string",
				Default:     "data",
				Placeholder: "data",
				Description: "Nome do campo em $binary onde o ficheiro descarregado será guardado.",
			},
			VariableNameProperty("getFile"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Get File Action
// -----------------------------------------------------------------------------

func ExecuteGetFile(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	fileID, _ := template.Render(getString(params.Data, "fileId", ""), params.Context)
	binaryProp, _ := template.Render(getString(params.Data, "binaryPropertyName", "data"), params.Context)
	varName := getString(params.Data, "variableName", "getFile")

	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}
	if binaryProp == "" {
		binaryProp = "data"
	}

	// 1. Get File Path metadata
	body := map[string]any{"file_id": fileID}
	respBytes, err := telegramRequest(ctx, token, "getFile", body)
	if err != nil {
		return nil, err
	}

	var tgResp struct {
		Result struct {
			FileID       string `json:"file_id"`
			FileUniqueID string `json:"file_unique_id"`
			FileSize     int64  `json:"file_size"`
			FilePath     string `json:"file_path"`
		} `json:"result"`
	}
	_ = json.Unmarshal(respBytes, &tgResp)

	if tgResp.Result.FilePath == "" {
		return nil, fmt.Errorf("o Telegram não retornou um caminho válido para o ficheiro")
	}

	// 2. Download File binary from Telegram file server
	downloadURL := fmt.Sprintf("%s%s/%s", telegramFileBaseURL, token, tgResp.Result.FilePath)
	req, err := http.NewRequestWithContext(ctx, "GET", downloadURL, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição de download: %w", err)
	}

	dlResp, err := telegramHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao descarregar ficheiro do Telegram: %w", err)
	}
	defer dlResp.Body.Close()

	fileBytes, err := io.ReadAll(dlResp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler bytes do ficheiro descarregado: %w", err)
	}

	adapter := storage.GetDefaultAdapter()
	if adapter == nil {
		return nil, fmt.Errorf("storage adapter não inicializado no backend")
	}

	fileName := filepath.Base(tgResp.Result.FilePath)
	if fileName == "" || fileName == "." {
		fileName = fmt.Sprintf("telegram_file_%s.bin", tgResp.Result.FileUniqueID)
	}

	mimeType := mime.TypeByExtension(filepath.Ext(fileName))
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	storageFileID := uuid.New().String()
	storagePath, size, err := adapter.Write(ctx, params.Meta.ExecutionID, storageFileID, bytes.NewReader(fileBytes))
	if err != nil {
		return nil, fmt.Errorf("falha ao salvar ficheiro no storage: %w", err)
	}

	binObj := storage.NewBinaryObject(fileName, mimeType, size, adapter.Name(), storagePath, params.Meta.ExecutionID)

	binMap := make(map[string]any)
	if existingBin, ok := params.Context["$binary"].(map[string]any); ok {
		for k, v := range existingBin {
			binMap[k] = v
		}
	}
	binMap[binaryProp] = binObj

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"file_id":        tgResp.Result.FileID,
			"file_unique_id": tgResp.Result.FileUniqueID,
			"file_size":      size,
			"file_path":      tgResp.Result.FilePath,
			"file_name":      fileName,
		},
		"$binary": binMap,
	}, nil
}
