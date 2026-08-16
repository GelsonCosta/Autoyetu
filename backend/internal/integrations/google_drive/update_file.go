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
// Descriptor for Update File
// -----------------------------------------------------------------------------

func GetUpdateFileDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_UPDATE_FILE",
		DisplayName:    "Google Drive: Update File",
		Description:    "Atualiza o nome, descrição ou status de favorito de um ficheiro.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_files",
		Tags:           []string{"google", "drive", "file", "update", "rename"},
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
				DisplayName: "New File Name",
				Name:        "name",
				Type:        "string",
				Placeholder: "e.g. Relatório Atualizado.pdf",
			},
			{
				DisplayName: "Description",
				Name:        "description",
				Type:        "string",
				Placeholder: "Descrição do ficheiro...",
			},
			{
				DisplayName: "Starred (Favorito)",
				Name:        "starred",
				Type:        "boolean",
				Default:     false,
			},
			VariableNameProperty("updateFile"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Update File
// -----------------------------------------------------------------------------

func ExecuteUpdateFile(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileID, _ := template.Render(getString(params.Data, "fileId", ""), params.Context)
	name, _ := template.Render(getString(params.Data, "name", ""), params.Context)
	description, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	starred := getBool(params.Data, "starred", false)
	varName := getString(params.Data, "variableName", "updateFile")

	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}

	body := map[string]any{
		"starred": starred,
	}
	if name != "" {
		body["name"] = name
	}
	if description != "" {
		body["description"] = description
	}

	respBytes, _, err := driveRequest(ctx, token, "PATCH", fmt.Sprintf("/files/%s", fileID), nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
