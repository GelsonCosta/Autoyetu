package google_drive

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Google Drive Triggers
// -----------------------------------------------------------------------------

func GetOnFileChangedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_ON_FILE_CHANGED",
		DisplayName:    "Google Drive: On File Changed",
		Description:    "Dispara quando um ficheiro específico do Google Drive sofre alterações ou atualizações.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_drive",
		GroupID:        "drive_triggers",
		Tags:           []string{"google", "drive", "file", "trigger", "changed", "updated"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "File",
				Name:        "fileId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione o ficheiro a monitorar no Google Drive.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_files",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Event",
				Name:        "event",
				Type:        "options",
				Default:     "file_updated",
				Options: []node_definition.OptionValue{
					{Name: "File Updated", Value: "file_updated"},
					{Name: "Any Change", Value: "any_change"},
				},
				Description: "Tipo de evento a escutar.",
			},
			{
				DisplayName: "Poll Interval (Seconds)",
				Name:        "pollInterval",
				Type:        "number",
				Default:     30,
				Description: "Frequência de verificação em segundos.",
			},
			VariableNameProperty("fileChangedTrigger"),
		},
	}
}

func GetOnFolderChangedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_ON_FOLDER_CHANGED",
		DisplayName:    "Google Drive: On Folder Changed",
		Description:    "Dispara quando ocorrem alterações (ficheiro criado, atualizado, etc.) dentro de uma pasta específica.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_drive",
		GroupID:        "drive_triggers",
		Tags:           []string{"google", "drive", "folder", "trigger", "created", "updated"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Folder",
				Name:        "folderId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione a pasta a monitorar no Google Drive.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Event",
				Name:        "event",
				Type:        "options",
				Default:     "file_created_or_updated",
				Options: []node_definition.OptionValue{
					{Name: "File Created or Updated", Value: "file_created_or_updated"},
					{Name: "File Created", Value: "file_created"},
					{Name: "File Updated", Value: "file_updated"},
				},
				Description: "Evento monitorado na pasta.",
			},
			{
				DisplayName: "Include Subfolders",
				Name:        "includeSubfolders",
				Type:        "boolean",
				Default:     false,
				Description: "Se ativado, monitora também alterações em subpastas.",
			},
			{
				DisplayName: "Poll Interval (Seconds)",
				Name:        "pollInterval",
				Type:        "number",
				Default:     30,
				Description: "Frequência de verificação em segundos.",
			},
			VariableNameProperty("folderChangedTrigger"),
		},
	}
}

// -----------------------------------------------------------------------------
// Trigger Executors
// -----------------------------------------------------------------------------

func ExecuteOnFileChanged(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileID, _ := template.Render(getString(params.Data, "fileId", ""), params.Context)
	varName := getString(params.Data, "variableName", "fileChangedTrigger")

	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}

	queryParams := url.Values{}
	queryParams.Set("fields", "id, name, mimeType, modifiedTime, size, trashed, parents, webViewLink")

	respBytes, _, err := driveRequest(ctx, token, "GET", fmt.Sprintf("/files/%s", fileID), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var fileMeta map[string]any
	_ = json.Unmarshal(respBytes, &fileMeta)

	return orchestrator.WorkflowContext{
		varName: fileMeta,
	}, nil
}

func ExecuteOnFolderChanged(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	folderID, _ := template.Render(getString(params.Data, "folderId", "root"), params.Context)
	varName := getString(params.Data, "variableName", "folderChangedTrigger")

	if folderID == "" {
		folderID = "root"
	}

	queryParams := url.Values{}
	queryParams.Set("q", fmt.Sprintf("'%s' in parents and trashed = false", folderID))
	queryParams.Set("fields", "files(id, name, mimeType, modifiedTime, createdTime, size, webViewLink)")
	queryParams.Set("pageSize", "50")
	queryParams.Set("orderBy", "modifiedTime desc")

	respBytes, _, err := driveRequest(ctx, token, "GET", "/files", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var driveResp struct {
		Files []map[string]any `json:"files"`
	}
	_ = json.Unmarshal(respBytes, &driveResp)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": driveResp.Files,
			"count": len(driveResp.Files),
		},
	}, nil
}
