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
// Descriptor for Copy File
// -----------------------------------------------------------------------------

func GetCopyFileDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_COPY_FILE",
		DisplayName:    "Google Drive: Copy File",
		Description:    "Cria uma cópia de um ficheiro no Google Drive com pasta de destino opcional.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_files",
		Tags:           []string{"google", "drive", "file", "copy", "duplicate"},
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
				Description: "Selecione o ficheiro original.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_files",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Destination Folder",
				Name:        "destinationFolderId",
				Type:        "resourceLocator",
				Required:    false,
				Description: "Pasta de destino para onde a cópia será enviada.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "New File Name",
				Name:        "name",
				Type:        "string",
				Placeholder: "e.g. Cópia de Relatório.pdf",
				Description: "Nome opcional para o ficheiro copiado.",
			},
			VariableNameProperty("copyFile"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Copy File
// -----------------------------------------------------------------------------

func ExecuteCopyFile(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	fileID, _ := template.Render(getString(params.Data, "fileId", ""), params.Context)
	destFolder, _ := template.Render(getString(params.Data, "destinationFolderId", ""), params.Context)
	name, _ := template.Render(getString(params.Data, "name", ""), params.Context)
	varName := getString(params.Data, "variableName", "copyFile")

	if fileID == "" {
		return nil, fmt.Errorf("fileId é obrigatório")
	}

	body := make(map[string]any)
	if name != "" {
		body["name"] = name
	}
	if destFolder != "" && destFolder != "root" {
		body["parents"] = []string{destFolder}
	}

	respBytes, _, err := driveRequest(ctx, token, "POST", fmt.Sprintf("/files/%s/copy", fileID), nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
