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
// Descriptor for Share File
// -----------------------------------------------------------------------------

func GetShareFileDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_SHARE_FILE",
		DisplayName:    "Google Drive: Share File",
		Description:    "Partilha um ficheiro com um utilizador, grupo, domínio ou qualquer pessoa com o link.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_files",
		Tags:           []string{"google", "drive", "file", "share", "permissions"},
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
				Placeholder: "destinatario@example.com",
				Description: "Obrigatório para types 'user' e 'group'.",
			},
			VariableNameProperty("shareFile"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Share File
// -----------------------------------------------------------------------------

func ExecuteShareFile(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileID, _ := template.Render(getString(params.Data, "fileId", ""), params.Context)
	role := getString(params.Data, "role", "reader")
	permType := getString(params.Data, "type", "user")
	emailAddress, _ := template.Render(getString(params.Data, "emailAddress", ""), params.Context)
	varName := getString(params.Data, "variableName", "shareFile")

	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}

	body := map[string]any{
		"role": role,
		"type": permType,
	}
	if emailAddress != "" {
		body["emailAddress"] = emailAddress
	}

	respBytes, _, err := driveRequest(ctx, token, "POST", fmt.Sprintf("/files/%s/permissions", fileID), nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
