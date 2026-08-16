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
// Descriptor for Move File
// -----------------------------------------------------------------------------

func GetMoveFileDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_MOVE_FILE",
		DisplayName:    "Google Drive: Move File",
		Description:    "Move um ficheiro para uma nova pasta no Google Drive.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_files",
		Tags:           []string{"google", "drive", "file", "move"},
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
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_files",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Target Folder",
				Name:        "targetFolderId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Pasta de destino.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			VariableNameProperty("moveFile"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Move File
// -----------------------------------------------------------------------------

func ExecuteMoveFile(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileID, _ := template.Render(getString(params.Data, "fileId", ""), params.Context)
	targetFolder, _ := template.Render(getString(params.Data, "targetFolderId", "root"), params.Context)
	varName := getString(params.Data, "variableName", "moveFile")

	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}

	// 1. Get current parents
	metaParams := url.Values{}
	metaParams.Set("fields", "parents")
	metaBytes, _, err := driveRequest(ctx, token, "GET", fmt.Sprintf("/files/%s", fileID), metaParams, nil)
	if err != nil {
		return nil, err
	}

	var meta struct {
		Parents []string `json:"parents"`
	}
	_ = json.Unmarshal(metaBytes, &meta)

	queryParams := url.Values{}
	queryParams.Set("addParents", targetFolder)
	if len(meta.Parents) > 0 {
		queryParams.Set("removeParents", strings.Join(meta.Parents, ","))
	}

	respBytes, _, err := driveRequest(ctx, token, "PATCH", fmt.Sprintf("/files/%s", fileID), queryParams, map[string]any{})
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
