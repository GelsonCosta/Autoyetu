package whatsapp

import (
	"context"
	"fmt"
	"mime"
	"path/filepath"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Upload Media Action
// -----------------------------------------------------------------------------

func GetUploadMediaDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_UPLOAD_MEDIA",
		DisplayName:    "WhatsApp: Upload Media",
		Description:    "Faz o upload de arquivos de mídia (imagens, vídeos, áudios, documentos) para os servidores do WhatsApp.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_media",
		Tags:           []string{"whatsapp", "media", "upload", "file", "image"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			PhoneNumberIdProperty,
			{
				DisplayName: "Input Data Field Name ($binary)",
				Name:        "binaryPropertyName",
				Type:        "string",
				Default:     "data",
				Placeholder: "data",
				Description: "Nome do campo em $binary contendo o ficheiro a enviar.",
			},
			{
				DisplayName: "MIME Type (Opcional)",
				Name:        "mimeType",
				Type:        "string",
				Placeholder: "e.g. image/jpeg ou application/pdf",
				Description: "Tipo MIME do ficheiro (detectado automaticamente se vazio).",
			},
			VariableNameProperty("uploadMedia"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Upload Media Action
// -----------------------------------------------------------------------------

func ExecuteUploadMedia(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAccessToken(params)
	if err != nil {
		return nil, err
	}

	phoneID, _ := template.Render(getString(params.Data, "phoneNumberId", ""), params.Context)
	binaryProp, _ := template.Render(getString(params.Data, "binaryPropertyName", "data"), params.Context)
	customMime, _ := template.Render(getString(params.Data, "mimeType", ""), params.Context)
	varName := getString(params.Data, "variableName", "uploadMedia")

	if phoneID == "" {
		return nil, fmt.Errorf("phoneNumberId é obrigatório")
	}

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

	adapter := storage.GetDefaultAdapter()
	if adapter == nil {
		return nil, fmt.Errorf("storage adapter não inicializado no backend")
	}

	fileReader, err := adapter.Read(ctx, binObj.StoragePath)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler ficheiro binário do storage: %w", err)
	}
	defer fileReader.Close()

	fileName := binObj.FileName
	if fileName == "" {
		fileName = "media.bin"
	}

	mimeType := customMime
	if mimeType == "" {
		mimeType = binObj.MimeType
	}
	if mimeType == "" {
		mimeType = mime.TypeByExtension(filepath.Ext(fileName))
	}
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	respBytes, err := whatsappMultipartUpload(ctx, token, phoneID, mimeType, fileName, fileReader)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
