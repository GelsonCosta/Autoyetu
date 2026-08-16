package google_sheets

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Spreadsheet Document Operations
// -----------------------------------------------------------------------------

func GetCreateSpreadsheetDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_CREATE_SPREADSHEET",
		DisplayName:    "Google Sheets: Create Spreadsheet / Document",
		Description:    "Cria um novo arquivo de planilha no Google Drive.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_sheets",
		GroupID:        "manage_actions",
		Tags:           []string{"google", "sheets", "create", "spreadsheet", "file"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{

			CredentialProperty,
			{
				DisplayName: "Title",
				Name:        "title",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. Minha Nova Planilha 2026",
			},
			VariableNameProperty("createSpreadsheet"),
		},
	}
}

// -----------------------------------------------------------------------------
// Spreadsheet Action Executors
// -----------------------------------------------------------------------------

func ExecuteCreateSpreadsheet(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	title, _ := template.Render(getString(params.Data, "title", "Nova Planilha"), params.Context)
	varName := getString(params.Data, "variableName", "createSpreadsheet")

	body := map[string]any{
		"properties": map[string]any{
			"title": title,
		},
	}

	resBytes, _, err := sheetsRequest(ctx, token, "POST", "", nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(resBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
