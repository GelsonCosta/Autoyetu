package google_drive

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Create Shortcut
// -----------------------------------------------------------------------------

func GetCreateShortcutDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_CREATE_SHORTCUT",
		DisplayName:    "Google Drive: Create Shortcut",
		Description:    "Cria um atalho / link para um arquivo ou pasta dentro de outra pasta no Drive.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_files",
		Tags:           []string{"google", "drive", "file", "shortcut", "link"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Target File / Folder",
				Name:        "targetId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "O arquivo ou pasta original para o qual o atalho apontará.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_files",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Shortcut Name (Opcional)",
				Name:        "name",
				Type:        "string",
				Placeholder: "ex: Atalho para Relatório ou {{ $json.name }}",
				Description: "Nome do atalho (se vazio, usa o nome do arquivo original).",
			},
			{
				DisplayName: "Destination Folder",
				Name:        "parentFolderId",
				Type:        "resourceLocator",
				Required:    false,
				Description: "Pasta onde o atalho será criado (raiz se vazio).",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("createShortcut"),
		},
	}
}

func ExecuteCreateShortcut(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	targetIDRaw := getString(params.Data, "targetId", "")
	targetID, _ := template.Render(targetIDRaw, params.Context)
	targetID = strings.TrimSpace(targetID)
	if targetID == "" {
		return nil, fmt.Errorf("targetId é obrigatório")
	}

	nameRaw := getString(params.Data, "name", "")
	name, _ := template.Render(nameRaw, params.Context)
	name = strings.TrimSpace(name)

	parentRaw := getString(params.Data, "parentFolderId", "")
	parentFolderID, _ := template.Render(parentRaw, params.Context)
	parentFolderID = strings.TrimSpace(parentFolderID)

	bodyMap := map[string]any{
		"mimeType": "application/vnd.google-apps.shortcut",
		"shortcutDetails": map[string]any{
			"targetId": targetID,
		},
	}

	if name != "" {
		bodyMap["name"] = name
	}

	if parentFolderID != "" {
		bodyMap["parents"] = []string{parentFolderID}
	}

	queryParams := url.Values{}
	queryParams.Set("fields", "id,name,mimeType,shortcutDetails,webViewLink,parents")
	queryParams.Set("supportsAllDrives", "true")

	respBytes, _, err := driveRequest(ctx, token, "POST", "/files", queryParams, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName := getString(params.Data, "variableName", "createShortcut")
	if varName == "" {
		varName = "createShortcut"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}
