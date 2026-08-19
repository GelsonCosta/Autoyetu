package google_drive

import (
	"bytes"
	"context"
	"fmt"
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
// Descriptor for Download File
// -----------------------------------------------------------------------------

func GetDownloadFileDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_DOWNLOAD_FILE",
		DisplayName:    "Google Drive: Download File",
		Description:    "Descarrega um ficheiro do Google Drive e armazena em memória binária ($binary).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_files",
		Tags:           []string{"google", "drive", "file", "download", "binary"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "File",
				Name:        "fileId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione o ficheiro para download ou informe o nome/ID.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_files",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Put Output File in Field",
				Name:        "binaryPropertyName",
				Type:        "string",
				Default:     "data",
				Placeholder: "data",
				Description: "Nome do campo em $binary onde o ficheiro descarregado será guardado.",
			},
			VariableNameProperty("downloadFile"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Download File
// -----------------------------------------------------------------------------

func ExecuteDownloadFile(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileID, _ := template.Render(getString(params.Data, "fileId", ""), params.Context)
	binaryProp, _ := template.Render(getString(params.Data, "binaryPropertyName", "data"), params.Context)
	varName := getString(params.Data, "variableName", "downloadFile")

	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}
	if binaryProp == "" {
		binaryProp = "data"
	}

	// Se fileID for um nome de arquivo (ex: "resumesistema.pdf"), busca o ID correspondente
	if strings.Contains(fileID, ".") || len(fileID) < 15 {
		searchParams := url.Values{}
		searchParams.Set("q", fmt.Sprintf("name = '%s' and trashed = false", strings.ReplaceAll(fileID, "'", "\\'")))
		searchParams.Set("fields", "files(id, name, mimeType, size)")
		searchBytes, _, err := driveRequest(ctx, token, "GET", "/files", searchParams, nil)
		if err == nil {
			var searchResp struct {
				Files []struct {
					ID string `json:"id"`
				} `json:"files"`
			}
			if json.Unmarshal(searchBytes, &searchResp) == nil && len(searchResp.Files) > 0 {
				fileID = searchResp.Files[0].ID
			}
		}
	}

	// 1. Get file metadata
	metaParams := url.Values{}
	metaParams.Set("fields", "id, name, mimeType, size")
	metaBytes, _, err := driveRequest(ctx, token, "GET", fmt.Sprintf("/files/%s", fileID), metaParams, nil)
	if err != nil {
		return nil, err
	}

	var meta struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		MimeType string `json:"mimeType"`
		Size     string `json:"size"`
	}
	_ = json.Unmarshal(metaBytes, &meta)

	// 2. Download media content
	downloadParams := url.Values{}
	downloadParams.Set("alt", "media")
	fileBytes, _, err := driveRequest(ctx, token, "GET", fmt.Sprintf("/files/%s", fileID), downloadParams, nil)
	if err != nil {
		return nil, err
	}

	adapter := storage.GetDefaultAdapter()
	if adapter == nil {
		return nil, fmt.Errorf("storage adapter não inicializado no backend")
	}

	storageFileID := uuid.New().String()
	storagePath, size, err := adapter.Write(ctx, params.Meta.ExecutionID, storageFileID, bytes.NewReader(fileBytes))
	if err != nil {
		return nil, fmt.Errorf("falha ao salvar ficheiro no storage: %w", err)
	}

	binObj := storage.NewBinaryObject(meta.Name, meta.MimeType, size, adapter.Name(), storagePath, params.Meta.ExecutionID)

	binMap := make(map[string]any)
	if existingBin, ok := params.Context["$binary"].(map[string]any); ok {
		for k, v := range existingBin {
			binMap[k] = v
		}
	}
	binMap[binaryProp] = binObj

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"id":       meta.ID,
			"name":     meta.Name,
			"mimeType": meta.MimeType,
			"size":     size,
		},
		"$binary": binMap,
	}, nil
}
