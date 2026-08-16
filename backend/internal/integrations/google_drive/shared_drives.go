package google_drive

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// -----------------------------------------------------------------------------
// Descriptors for Shared Drive Operations
// -----------------------------------------------------------------------------

func GetCreateSharedDriveDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_CREATE_SHARED_DRIVE",
		DisplayName:    "Google Drive: Create Shared Drive",
		Description:    "Cria um novo Drive Partilhado (Shared Drive) no Google Workspace.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_shared_drives",
		Tags:           []string{"google", "drive", "shared", "drive", "create"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Shared Drive Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. Marketing Team Drive",
			},
			VariableNameProperty("createSharedDrive"),
		},
	}
}

func GetDeleteSharedDriveDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_DELETE_SHARED_DRIVE",
		DisplayName:    "Google Drive: Delete Shared Drive",
		Description:    "Exclui permanentemente um Drive Partilhado existente.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_shared_drives",
		Tags:           []string{"google", "drive", "shared", "drive", "delete"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Shared Drive",
				Name:        "sharedDriveId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione o Drive Partilhado a apagar.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_shared_drives",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("deleteSharedDrive"),
		},
	}
}

func GetGetSharedDriveDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_GET_SHARED_DRIVE",
		DisplayName:    "Google Drive: Get Shared Drive",
		Description:    "Obtém detalhes e metadados de um Drive Partilhado.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_shared_drives",
		Tags:           []string{"google", "drive", "shared", "drive", "get"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Shared Drive",
				Name:        "sharedDriveId",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_shared_drives",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("getSharedDrive"),
		},
	}
}

func GetGetManySharedDrivesDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_GET_MANY_SHARED_DRIVES",
		DisplayName:    "Google Drive: Get Many Shared Drives",
		Description:    "Lista múltiplos Drives Partilhados com limite opcional.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_shared_drives",
		Tags:           []string{"google", "drive", "shared", "drives", "list"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Limit",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Description: "Número máximo de Drives a retornar.",
			},
			VariableNameProperty("getManySharedDrives"),
		},
	}
}

func GetUpdateSharedDriveDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_UPDATE_SHARED_DRIVE",
		DisplayName:    "Google Drive: Update Shared Drive",
		Description:    "Atualiza as propriedades ou o nome de um Drive Partilhado.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_shared_drives",
		Tags:           []string{"google", "drive", "shared", "drive", "update", "rename"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Shared Drive",
				Name:        "sharedDriveId",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_shared_drives",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "New Shared Drive Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. Novo Nome do Drive",
			},
			VariableNameProperty("updateSharedDrive"),
		},
	}
}

// -----------------------------------------------------------------------------
// Shared Drive Action Executors
// -----------------------------------------------------------------------------

func ExecuteCreateSharedDrive(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	name, _ := template.Render(getString(params.Data, "name", "Novo Drive Partilhado"), params.Context)
	varName := getString(params.Data, "variableName", "createSharedDrive")

	queryParams := url.Values{}
	queryParams.Set("requestId", uuid.New().String())

	body := map[string]any{
		"name": name,
	}

	respBytes, _, err := driveRequest(ctx, token, "POST", "/drives", queryParams, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteDeleteSharedDrive(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	sharedDriveID, _ := template.Render(getString(params.Data, "sharedDriveId", ""), params.Context)
	varName := getString(params.Data, "variableName", "deleteSharedDrive")

	if sharedDriveID == "" {
		return nil, fmt.Errorf("sharedDriveId é obrigatório")
	}

	_, _, err = driveRequest(ctx, token, "DELETE", fmt.Sprintf("/drives/%s", sharedDriveID), nil, nil)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{"id": sharedDriveID, "deleted": true},
	}, nil
}

func ExecuteGetSharedDrive(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	sharedDriveID, _ := template.Render(getString(params.Data, "sharedDriveId", ""), params.Context)
	varName := getString(params.Data, "variableName", "getSharedDrive")

	if sharedDriveID == "" {
		return nil, fmt.Errorf("sharedDriveId é obrigatório")
	}

	respBytes, _, err := driveRequest(ctx, token, "GET", fmt.Sprintf("/drives/%s", sharedDriveID), nil, nil)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteGetManySharedDrives(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	limit := int(getFloat(params.Data, "limit", 50))
	varName := getString(params.Data, "variableName", "getManySharedDrives")

	queryParams := url.Values{}
	if limit > 0 {
		queryParams.Set("pageSize", fmt.Sprintf("%d", limit))
	}

	respBytes, _, err := driveRequest(ctx, token, "GET", "/drives", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var drivesResp struct {
		Drives []map[string]any `json:"drives"`
	}
	_ = json.Unmarshal(respBytes, &drivesResp)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": drivesResp.Drives,
			"count": len(drivesResp.Drives),
		},
	}, nil
}

func ExecuteUpdateSharedDrive(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	sharedDriveID, _ := template.Render(getString(params.Data, "sharedDriveId", ""), params.Context)
	name, _ := template.Render(getString(params.Data, "name", ""), params.Context)
	varName := getString(params.Data, "variableName", "updateSharedDrive")

	if sharedDriveID == "" {
		return nil, fmt.Errorf("sharedDriveId é obrigatório")
	}

	body := map[string]any{
		"name": name,
	}

	respBytes, _, err := driveRequest(ctx, token, "PATCH", fmt.Sprintf("/drives/%s", sharedDriveID), nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
