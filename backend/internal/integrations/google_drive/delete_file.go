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
// Descriptor for Delete File
// -----------------------------------------------------------------------------

func GetDeleteFileDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_DELETE_FILE",
		DisplayName:    "Google Drive: Delete File",
		Description:    "Remove um ficheiro do Google Drive (lixeira ou eliminação permanente).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_files",
		Tags:           []string{"google", "drive", "file", "delete", "trash"},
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
				Description: "Selecione o ficheiro a apagar.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_files",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Move to Trash (Lixeira)",
				Name:        "trash",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, move para a lixeira. Se desativado, elimina permanentemente.",
			},
			VariableNameProperty("deleteFile"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Delete File
// -----------------------------------------------------------------------------

func ExecuteDeleteFile(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileID, _ := template.Render(getString(params.Data, "fileId", ""), params.Context)
	trash := getBool(params.Data, "trash", true)
	varName := getString(params.Data, "variableName", "deleteFile")

	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}

	if trash {
		body := map[string]any{"trashed": true}
		respBytes, _, err := driveRequest(ctx, token, "PATCH", fmt.Sprintf("/files/%s", fileID), nil, body)
		if err != nil {
			return nil, err
		}
		var res map[string]any
		_ = json.Unmarshal(respBytes, &res)
		return orchestrator.WorkflowContext{varName: res}, nil
	}

	// Permanent delete
	_, _, err = driveRequest(ctx, token, "DELETE", fmt.Sprintf("/files/%s", fileID), nil, nil)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{"id": fileID, "deleted": true},
	}, nil
}
