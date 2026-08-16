package google_drive

import (
	"bytes"
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path/filepath"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Create File From Text
// -----------------------------------------------------------------------------

func GetCreateFileFromTextDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_CREATE_FILE_FROM_TEXT",
		DisplayName:    "Google Drive: Create File From Text",
		Description:    "Cria um novo ficheiro a partir de texto puro ou HTML no Google Drive.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_files",
		Tags:           []string{"google", "drive", "file", "create", "text"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "File Name",
				Name:        "fileName",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. notas.txt ou documento.html",
				Description: "Nome do ficheiro a ser criado com a respectiva extensão.",
			},
			{
				DisplayName: "File Content",
				Name:        "content",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 5},
				Required:    true,
				Placeholder: "Escreva o texto ou passe variáveis {{ $json.texto }}...",
				Description: "Conteúdo em texto do ficheiro.",
			},
			{
				DisplayName: "Folder",
				Name:        "folderId",
				Type:        "resourceLocator",
				Required:    false,
				Description: "Pasta onde o ficheiro será guardado.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("createFileFromText"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Create File From Text
// -----------------------------------------------------------------------------

func ExecuteCreateFileFromText(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileName, _ := template.Render(getString(params.Data, "fileName", "documento.txt"), params.Context)
	content, _ := template.Render(getString(params.Data, "content", ""), params.Context)
	folderID, _ := template.Render(getString(params.Data, "folderId", ""), params.Context)
	varName := getString(params.Data, "variableName", "createFileFromText")

	metadata := map[string]any{
		"name": fileName,
	}
	if folderID != "" && folderID != "root" {
		metadata["parents"] = []string{folderID}
	}

	mimeType := mime.TypeByExtension(filepath.Ext(fileName))
	if mimeType == "" {
		mimeType = "text/plain"
	}

	bodyBuffer := &bytes.Buffer{}
	writer := multipart.NewWriter(bodyBuffer)

	// 1. Metadata part
	metaHeader := make(textproto.MIMEHeader)
	metaHeader.Set("Content-Type", "application/json; charset=UTF-8")
	metaPart, err := writer.CreatePart(metaHeader)
	if err != nil {
		return nil, err
	}
	metaBytes, _ := json.Marshal(metadata)
	_, _ = metaPart.Write(metaBytes)

	// 2. Media part
	mediaHeader := make(textproto.MIMEHeader)
	mediaHeader.Set("Content-Type", mimeType)
	mediaPart, err := writer.CreatePart(mediaHeader)
	if err != nil {
		return nil, err
	}
	_, _ = mediaPart.Write([]byte(content))
	_ = writer.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", driveUploadURL+"?uploadType=multipart", bodyBuffer)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := driveHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
