package whatsapp

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)


// -----------------------------------------------------------------------------
// Descriptor for Download Media Action
// -----------------------------------------------------------------------------

func GetDownloadMediaDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_DOWNLOAD_MEDIA",
		DisplayName:    "WhatsApp: Download Media",
		Description:    "Baixa arquivos de mídia recebidos de usuários no WhatsApp e armazena no storage binário ($binary).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_media",
		Tags:           []string{"whatsapp", "media", "download", "binary", "get"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Media ID",
				Name:        "mediaId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 192847291829102 ou {{ $json.messages[0].image.id }}",
				Description: "ID único da mídia retornado pela Meta nos eventos de mensagens.",
			},
			{
				DisplayName: "Put Output File in Field",
				Name:        "binaryPropertyName",
				Type:        "string",
				Default:     "data",
				Placeholder: "data",
				Description: "Nome do campo em $binary onde o ficheiro descarregado será guardado.",
			},
			VariableNameProperty("downloadMedia"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Download Media Action
// -----------------------------------------------------------------------------

func ExecuteDownloadMedia(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAccessToken(params)
	if err != nil {
		return nil, err
	}

	mediaID, _ := template.Render(getString(params.Data, "mediaId", ""), params.Context)
	binaryProp, _ := template.Render(getString(params.Data, "binaryPropertyName", "data"), params.Context)
	varName := getString(params.Data, "variableName", "downloadMedia")

	if mediaID == "" {
		return nil, fmt.Errorf("mediaId é obrigatório")
	}
	if binaryProp == "" {
		binaryProp = "data"
	}

	// 1. Get media URL metadata from Meta Graph API
	metaBytes, err := whatsappRequest(ctx, token, "GET", fmt.Sprintf("/%s", mediaID), nil)
	if err != nil {
		return nil, err
	}

	var mediaMeta struct {
		ID       string `json:"id"`
		URL      string `json:"url"`
		MimeType string `json:"mime_type"`
		SHA256   string `json:"sha256"`
		FileSize int64  `json:"file_size"`
	}
	_ = json.Unmarshal(metaBytes, &mediaMeta)

	if mediaMeta.URL == "" {
		return nil, fmt.Errorf("a Meta não retornou uma URL válida para download da mídia")
	}

	// 2. Download binary bytes from media URL
	req, err := http.NewRequestWithContext(ctx, "GET", mediaMeta.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição para download da mídia: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	dlResp, err := whatsappHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao descarregar mídia do WhatsApp: %w", err)
	}
	defer dlResp.Body.Close()

	fileBytes, err := io.ReadAll(dlResp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler bytes da mídia: %w", err)
	}

	adapter := storage.GetDefaultAdapter()
	if adapter == nil {
		return nil, fmt.Errorf("storage adapter não inicializado no backend")
	}

	exts, _ := mime.ExtensionsByType(mediaMeta.MimeType)
	ext := ".bin"
	if len(exts) > 0 {
		ext = exts[0]
	}
	fileName := fmt.Sprintf("whatsapp_media_%s%s", mediaMeta.ID, ext)

	storageFileID := uuid.New().String()
	storagePath, size, err := adapter.Write(ctx, params.Meta.ExecutionID, storageFileID, bytes.NewReader(fileBytes))
	if err != nil {
		return nil, fmt.Errorf("falha ao salvar mídia no storage: %w", err)
	}

	binObj := storage.NewBinaryObject(fileName, mediaMeta.MimeType, size, adapter.Name(), storagePath, params.Meta.ExecutionID)

	binMap := make(map[string]any)
	if existingBin, ok := params.Context["$binary"].(map[string]any); ok {
		for k, v := range existingBin {
			binMap[k] = v
		}
	}
	binMap[binaryProp] = binObj

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"id":        mediaMeta.ID,
			"mime_type": mediaMeta.MimeType,
			"file_size": size,
			"file_name": fileName,
		},
		"$binary": binMap,
	}, nil
}
