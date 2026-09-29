package google_gmail

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"path/filepath"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// ── 14. GET ATTACHMENT ─────────────────────────────────────────

var GetAttachmentDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_GET_ATTACHMENT",
	DisplayName:    "Get Attachment",
	Description:    "Downloads an email attachment from Gmail and saves it to binary storage",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_attachments",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
		VariableNameProperty("gmailAttachment"),
		{
			DisplayName: "Message ID",
			Name:        "messageId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.messageId}}",
			Description: "ID of the email containing the attachment.",
		},
		{
			DisplayName: "Attachment ID",
			Name:        "attachmentId",
			Type:        "string",
			Required:    true,
			Placeholder: "{{$json.attachmentId}}",
			Description: "Specific attachment ID from the email payload.",
		},
		{
			DisplayName: "Binary Property Name",
			Name:        "propertyName",
			Type:        "string",
			Default:     "data",
			Placeholder: "data",
			Description: "Name of the binary property under $binary where the file will be saved.",
		},
		{
			DisplayName: "File Name",
			Name:        "fileName",
			Type:        "string",
			Placeholder: "document.pdf",
			Description: "Optional custom filename for the downloaded attachment.",
			Group:       "setting",
		},
	},
}

func GetAttachmentExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	msgID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	attID, _ := template.Render(getString(params.Data, "attachmentId", ""), params.Context)
	propName, _ := template.Render(getString(params.Data, "propertyName", "data"), params.Context)
	fileName, _ := template.Render(getString(params.Data, "fileName", ""), params.Context)

	if msgID == "" || attID == "" {
		return nil, fmt.Errorf("messageId e attachmentId são obrigatórios")
	}
	if propName == "" {
		propName = "data"
	}
	if fileName == "" {
		fileName = fmt.Sprintf("attachment_%s.bin", attID[:min(8, len(attID))])
	}

	respBytes, _, err := gmailRequest(ctx, token, "GET", fmt.Sprintf("/messages/%s/attachments/%s", msgID, attID), nil, nil)
	if err != nil {
		return nil, err
	}

	var attResp map[string]any
	if err := json.Unmarshal(respBytes, &attResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar resposta do anexo: %w", err)
	}

	dataBase64, _ := attResp["data"].(string)
	if dataBase64 == "" {
		return nil, fmt.Errorf("anexo retornado vazio ou sem campo 'data'")
	}

	// Gmail uses base64url encoding
	decodedBytes, err := base64.URLEncoding.DecodeString(dataBase64)
	if err != nil {
		decodedBytes, err = base64.StdEncoding.DecodeString(dataBase64)
		if err != nil {
			return nil, fmt.Errorf("falha ao decodificar base64 do anexo: %w", err)
		}
	}

	// Save to Storage Adapter
	adapter := storage.GetDefaultAdapter()
	if adapter == nil {
		return nil, fmt.Errorf("storage adapter não inicializado no backend")
	}

	fileID := uuid.New().String()
	storagePath, size, err := adapter.Write(ctx, params.Meta.ExecutionID, fileID, bytes.NewReader(decodedBytes))
	if err != nil {
		return nil, fmt.Errorf("falha ao salvar anexo no storage: %w", err)
	}

	mimeType := mime.TypeByExtension(filepath.Ext(fileName))
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	binObj := storage.NewBinaryObject(fileName, mimeType, size, adapter.Name(), storagePath, params.Meta.ExecutionID)

	// Inject into $binary map
	binMap := make(map[string]any)
	if existingBin, ok := params.Context["$binary"].(map[string]any); ok {
		for k, v := range existingBin {
			binMap[k] = v
		}
	}
	binMap[propName] = binObj

	varName := getString(params.Data, "variableName", "gmailAttachment")
	return orchestrator.WorkflowContext{
		"$binary": binMap,
		varName: map[string]any{
			"fileName": fileName,
			"mimeType": mimeType,
			"fileSize": len(decodedBytes),
			"saved":    true,
		},
	}, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
