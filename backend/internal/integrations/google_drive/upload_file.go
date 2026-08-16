package google_drive

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path/filepath"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Upload File
// -----------------------------------------------------------------------------

func GetUploadFileDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_UPLOAD_FILE",
		DisplayName:    "Google Drive: Upload File",
		Description:    "Faz upload de um ficheiro binário do fluxo ($binary) para o Google Drive.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_files",
		Tags:           []string{"google", "drive", "file", "upload", "binary"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Input Data Field Name ($binary)",
				Name:        "binaryPropertyName",
				Type:        "string",
				Default:     "data",
				Placeholder: "data",
				Description: "Nome do campo em $binary contendo o ficheiro a enviar.",
			},
			{
				DisplayName: "File Name",
				Name:        "fileName",
				Type:        "string",
				Placeholder: "e.g. fatura_102.pdf (opcional, herda do binário)",
				Description: "Nome com o qual o ficheiro será salvo no Drive.",
			},
			{
				DisplayName: "Destination Folder",
				Name:        "folderId",
				Type:        "resourceLocator",
				Required:    false,
				Description: "Pasta de destino no Drive.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("uploadFile"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Upload File
// -----------------------------------------------------------------------------

func ExecuteUploadFile(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	binaryProp := getString(params.Data, "binaryPropertyName", "data")
	fileName, _ := template.Render(getString(params.Data, "fileName", ""), params.Context)
	folderID, _ := template.Render(getString(params.Data, "folderId", ""), params.Context)
	varName := getString(params.Data, "variableName", "uploadFile")

	binMap, ok := params.Context["$binary"].(map[string]any)
	if !ok || binMap == nil {
		return nil, fmt.Errorf("nenhum dado binário ($binary) encontrado no contexto")
	}

	rawBin, exists := binMap[binaryProp]
	if !exists {
		return nil, fmt.Errorf("propriedade binária '$binary.%s' não encontrada", binaryProp)
	}

	binBytes, _ := json.Marshal(rawBin)
	var binObj storage.BinaryObject
	_ = json.Unmarshal(binBytes, &binObj)

	if binObj.FileName != "" && fileName == "" {
		fileName = binObj.FileName
	}
	if fileName == "" {
		fileName = "uploaded_file.bin"
	}

	adapter := storage.GetDefaultAdapter()
	if adapter == nil {
		return nil, fmt.Errorf("storage adapter não inicializado")
	}

	fileReader, err := adapter.Read(ctx, binObj.StoragePath)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler ficheiro binário do storage: %w", err)
	}
	defer fileReader.Close()

	metadata := map[string]any{
		"name": fileName,
	}
	if folderID != "" && folderID != "root" {
		metadata["parents"] = []string{folderID}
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
	mimeType := binObj.MimeType
	if mimeType == "" {
		mimeType = mime.TypeByExtension(filepath.Ext(fileName))
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}
	}
	mediaHeader.Set("Content-Type", mimeType)
	mediaPart, err := writer.CreatePart(mediaHeader)
	if err != nil {
		return nil, err
	}
	_, _ = io.Copy(mediaPart, fileReader)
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
