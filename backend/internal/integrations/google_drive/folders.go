package google_drive

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Folder Operations
// -----------------------------------------------------------------------------

func GetCreateFolderDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_CREATE_FOLDER",
		DisplayName:    "Google Drive: Create Folder",
		Description:    "Cria uma nova pasta no Google Drive dentro de um diretório pai opcional.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_folders",
		Tags:           []string{"google", "drive", "folder", "create", "mkdir"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Folder Name",
				Name:        "folderName",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. Relatórios Financeiros 2026",
			},
			{
				DisplayName: "Parent Folder",
				Name:        "parentFolderId",
				Type:        "resourceLocator",
				Required:    false,
				Description: "Pasta pai onde a nova pasta será criada (padrão: Root).",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("createFolder"),
		},
	}
}

func GetDeleteFolderDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_DELETE_FOLDER",
		DisplayName:    "Google Drive: Delete Folder",
		Description:    "Remove uma pasta do Google Drive (lixeira ou eliminação permanente).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_folders",
		Tags:           []string{"google", "drive", "folder", "delete", "trash"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Folder",
				Name:        "folderId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione a pasta a apagar.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Move to Trash (Lixeira)",
				Name:        "trash",
				Type:        "boolean",
				Default:     true,
			},
			VariableNameProperty("deleteFolder"),
		},
	}
}

func GetShareFolderDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_SHARE_FOLDER",
		DisplayName:    "Google Drive: Share Folder",
		Description:    "Partilha uma pasta com um utilizador, grupo, domínio ou qualquer pessoa com o link.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_folders",
		Tags:           []string{"google", "drive", "folder", "share", "permissions"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Folder",
				Name:        "folderId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione a pasta a partilhar.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Role",
				Name:        "role",
				Type:        "options",
				Default:     "reader",
				Options: []node_definition.OptionValue{
					{Name: "Reader (Visualizador)", Value: "reader"},
					{Name: "Commenter (Comentador)", Value: "commenter"},
					{Name: "Writer (Editor)", Value: "writer"},
				},
			},
			{
				DisplayName: "Type",
				Name:        "type",
				Type:        "options",
				Default:     "user",
				Options: []node_definition.OptionValue{
					{Name: "User (Utilizador)", Value: "user"},
					{Name: "Group (Grupo)", Value: "group"},
					{Name: "Domain (Domínio)", Value: "domain"},
					{Name: "Anyone (Qualquer pessoa com link)", Value: "anyone"},
				},
			},
			{
				DisplayName: "Email Address",
				Name:        "emailAddress",
				Type:        "string",
				Placeholder: "utilizador@example.com",
				Description: "Obrigatório para types 'user' e 'group'.",
			},
			VariableNameProperty("shareFolder"),
		},
	}
}

// -----------------------------------------------------------------------------
// Folder Action Executors
// -----------------------------------------------------------------------------

func ExecuteCreateFolder(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	folderName, _ := template.Render(getString(params.Data, "folderName", "Nova Pasta"), params.Context)
	parentFolder, _ := template.Render(getString(params.Data, "parentFolderId", ""), params.Context)
	varName := getString(params.Data, "variableName", "createFolder")

	body := map[string]any{
		"name":     folderName,
		"mimeType": "application/vnd.google-apps.folder",
	}
	if parentFolder != "" && parentFolder != "root" {
		body["parents"] = []string{parentFolder}
	}

	respBytes, _, err := driveRequest(ctx, token, "POST", "/files", nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteDeleteFolder(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	folderID, _ := template.Render(getString(params.Data, "folderId", ""), params.Context)
	trash := getBool(params.Data, "trash", true)
	varName := getString(params.Data, "variableName", "deleteFolder")

	if folderID == "" || folderID == "root" {
		return nil, fmt.Errorf("folderId é obrigatório e não pode ser 'root'")
	}

	if trash {
		body := map[string]any{"trashed": true}
		respBytes, _, err := driveRequest(ctx, token, "PATCH", fmt.Sprintf("/files/%s", folderID), nil, body)
		if err != nil {
			return nil, err
		}
		var res map[string]any
		_ = json.Unmarshal(respBytes, &res)
		return orchestrator.WorkflowContext{varName: res}, nil
	}

	// Permanent delete
	_, _, err = driveRequest(ctx, token, "DELETE", fmt.Sprintf("/files/%s", folderID), nil, nil)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{"id": folderID, "deleted": true},
	}, nil
}

func ExecuteShareFolder(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	folderID, _ := template.Render(getString(params.Data, "folderId", ""), params.Context)
	role := getString(params.Data, "role", "reader")
	permType := getString(params.Data, "type", "user")
	emailAddress, _ := template.Render(getString(params.Data, "emailAddress", ""), params.Context)
	varName := getString(params.Data, "variableName", "shareFolder")

	if folderID == "" {
		return nil, fmt.Errorf("folderId é obrigatório")
	}

	body := map[string]any{
		"role": role,
		"type": permType,
	}
	if emailAddress != "" {
		body["emailAddress"] = emailAddress
	}

	respBytes, _, err := driveRequest(ctx, token, "POST", fmt.Sprintf("/files/%s/permissions", folderID), nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
