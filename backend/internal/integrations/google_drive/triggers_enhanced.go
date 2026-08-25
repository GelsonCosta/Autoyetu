package google_drive

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// 1. Trigger: On File Created in Specific Folder
// -----------------------------------------------------------------------------

func GetOnFolderFileDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_TRIGGER_ON_FOLDER_FILE",
		DisplayName:    "Google Drive: Novo Arquivo em Pasta Específica",
		Description:    "Dispara exclusivamente quando um novo arquivo é carregado ou criado dentro de uma pasta monitorada do Drive.",
		Icon:           icon,
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_drive_trigger",
		GroupID:        "drive_triggers",
		Tags:           []string{"google", "drive", "trigger", "folder", "new_file"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Pasta Monitorada",
				Name:        "folderId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione a pasta do Google Drive a ser monitorada.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Frequência de Verificação (Minutos)",
				Name:        "pollIntervalMinutes",
				Type:        "number",
				Default:     5,
				Required:    false,
				Description: "Intervalo entre verificações de novos arquivos na pasta.",
			},
			VariableNameProperty("driveFolderNewFile"),
		},
	}
}

func ExecuteOnFolderFile(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	folderIDRaw := getString(params.Data, "folderId", "")
	folderID, _ := template.Render(folderIDRaw, params.Context)
	folderID = strings.TrimSpace(folderID)
	if folderID == "" {
		return nil, fmt.Errorf("folderId é obrigatório")
	}

	qParts := []string{
		fmt.Sprintf("'%s' in parents", folderID),
		"trashed = false",
		"mimeType != 'application/vnd.google-apps.folder'",
	}

	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		qParts = append(qParts, fmt.Sprintf("createdTime > '%s'", lastChecked))
	}

	finalQ := strings.Join(qParts, " and ")

	queryParams := url.Values{}
	queryParams.Set("q", finalQ)
	queryParams.Set("orderBy", "createdTime desc")
	queryParams.Set("pageSize", "10")
	queryParams.Set("fields", "files(id,name,mimeType,size,createdTime,modifiedTime,webViewLink,webContentLink,parents)")
	queryParams.Set("supportsAllDrives", "true")
	queryParams.Set("includeItemsFromAllDrives", "true")

	respBytes, _, err := driveRequest(ctx, token, "GET", "/files", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Files []map[string]any `json:"files"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar resposta do Google Drive: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName := getString(params.Data, "variableName", "driveFolderNewFile")
	if varName == "" {
		varName = "driveFolderNewFile"
	}

	var firstFile map[string]any
	if len(parsedResp.Files) > 0 {
		firstFile = parsedResp.Files[0]
	} else {
		firstFile = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"file":        firstFile,
			"files":       parsedResp.Files,
			"total_found": len(parsedResp.Files),
			"checked_at":  currentTimeISO,
			"folder_id":   folderID,
		},
	}, nil
}

// -----------------------------------------------------------------------------
// 2. Trigger: On File Deleted / Trashed
// -----------------------------------------------------------------------------

func GetOnFileDeletedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_TRIGGER_ON_FILE_DELETED",
		DisplayName:    "Google Drive: Arquivo Excluído",
		Description:    "Dispara quando um arquivo é movido para a lixeira do Google Drive.",
		Icon:           icon,
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_drive_trigger",
		GroupID:        "drive_triggers",
		Tags:           []string{"google", "drive", "trigger", "file", "deleted", "trash"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("driveFileDeleted"),
		},
	}
}

func ExecuteOnFileDeleted(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	qParts := []string{
		"trashed = true",
	}

	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		qParts = append(qParts, fmt.Sprintf("modifiedTime > '%s'", lastChecked))
	}

	finalQ := strings.Join(qParts, " and ")

	queryParams := url.Values{}
	queryParams.Set("q", finalQ)
	queryParams.Set("orderBy", "modifiedTime desc")
	queryParams.Set("pageSize", "10")
	queryParams.Set("fields", "files(id,name,mimeType,size,modifiedTime,trashed,trashingUser)")
	queryParams.Set("supportsAllDrives", "true")
	queryParams.Set("includeItemsFromAllDrives", "true")

	respBytes, _, err := driveRequest(ctx, token, "GET", "/files", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Files []map[string]any `json:"files"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar arquivos excluídos: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName := getString(params.Data, "variableName", "driveFileDeleted")
	if varName == "" {
		varName = "driveFileDeleted"
	}

	var firstFile map[string]any
	if len(parsedResp.Files) > 0 {
		firstFile = parsedResp.Files[0]
	} else {
		firstFile = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"file":        firstFile,
			"files":       parsedResp.Files,
			"total_found": len(parsedResp.Files),
			"checked_at":  currentTimeISO,
		},
	}, nil
}
