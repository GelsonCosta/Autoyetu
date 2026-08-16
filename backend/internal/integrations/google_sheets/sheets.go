package google_sheets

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
// Descriptors for Worksheet (Tab) Operations
// -----------------------------------------------------------------------------

func GetClearSheetDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_CLEAR_SHEET",
		DisplayName:    "Google Sheets: Clear Sheet",
		Description:    "Limpa todo o conteúdo de uma aba da planilha.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_sheets",
		GroupID:        "write_actions",
		Tags:           []string{"google", "sheets", "clear", "sheet"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Spreadsheet (Document)",
				Name:        "spreadsheetId",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_spreadsheets",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Worksheet (Sheet)",
				Name:        "sheetName",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheets",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId"},
				},
			},
			{
				DisplayName: "Keep First Row (Headers)",
				Name:        "keepHeader",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, preserva a 1ª linha de cabeçalho e limpa apenas os dados das linhas abaixo.",
			},
			VariableNameProperty("clearSheet"),
		},
	}
}

func GetCreateSheetDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_CREATE_SHEET",
		DisplayName:    "Google Sheets: Create Sheet",
		Description:    "Cria uma nova aba em uma planilha existente.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_sheets",
		GroupID:        "manage_actions",
		Tags:           []string{"google", "sheets", "create", "sheet", "tab"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Spreadsheet (Document)",
				Name:        "spreadsheetId",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_spreadsheets",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Title",
				Name:        "title",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. Relatório Agosto",
			},
			{
				DisplayName: "Headers (Comma separated)",
				Name:        "headers",
				Type:        "string",
				Placeholder: "e.g. ID, Nome, Email, Status",
				Description: "Lista de nomes para os cabeçalhos das colunas (separada por vírgulas).",
			},
			VariableNameProperty("createSheet"),
		},
	}
}

func GetDeleteSheetDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_DELETE_SHEET",
		DisplayName:    "Google Sheets: Delete Sheet",
		Description:    "Exclui permanentemente uma aba específica da planilha.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_sheets",
		GroupID:        "manage_actions",
		Tags:           []string{"google", "sheets", "delete", "sheet"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{

			CredentialProperty,
			{
				DisplayName: "Spreadsheet (Document)",
				Name:        "spreadsheetId",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_spreadsheets",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Worksheet (Sheet)",
				Name:        "sheetName",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheets",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId"},
				},
			},
			VariableNameProperty("deleteSheet"),
		},
	}
}

// -----------------------------------------------------------------------------
// Sheet Action Executors
// -----------------------------------------------------------------------------

func ExecuteClearSheet(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	sheetName, _ := template.Render(getString(params.Data, "sheetName", ""), params.Context)
	keepHeader := getBool(params.Data, "keepHeader", true)
	varName := getString(params.Data, "variableName", "clearSheet")

	clearRange := fmt.Sprintf("'%s'", sheetName)
	if keepHeader {
		clearRange = fmt.Sprintf("'%s'!A2:Z100000", sheetName)
	}

	path := fmt.Sprintf("/%s/values/%s:clear", spreadsheetID, url.PathEscape(clearRange))
	resBytes, _, err := sheetsRequest(ctx, token, "POST", path, nil, map[string]any{})
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(resBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteCreateSheet(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	title, _ := template.Render(getString(params.Data, "title", ""), params.Context)
	headersStr, _ := template.Render(getString(params.Data, "headers", ""), params.Context)
	varName := getString(params.Data, "variableName", "createSheet")

	body := map[string]any{
		"requests": []map[string]any{
			{
				"addSheet": map[string]any{
					"properties": map[string]any{
						"title": title,
					},
				},
			},
		},
	}

	resBytes, _, err := sheetsRequest(ctx, token, "POST", fmt.Sprintf("/%s:batchUpdate", spreadsheetID), nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(resBytes, &res)

	if headersStr != "" {
		parts := strings.Split(headersStr, ",")
		headersArray := make([]any, len(parts))
		for i, p := range parts {
			headersArray[i] = strings.TrimSpace(p)
		}

		headerBody := map[string]any{
			"majorDimension": "ROWS",
			"values":         [][]any{headersArray},
		}
		queryParams := url.Values{}
		queryParams.Set("valueInputOption", "USER_ENTERED")

		putPath := fmt.Sprintf("/%s/values/'%s'!1:1?valueInputOption=USER_ENTERED", spreadsheetID, title)
		_, _, _ = sheetsRequest(ctx, token, "PUT", putPath, queryParams, headerBody)
	}

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteDeleteSheet(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	sheetName, _ := template.Render(getString(params.Data, "sheetName", ""), params.Context)
	varName := getString(params.Data, "variableName", "deleteSheet")

	queryParams := url.Values{}
	queryParams.Set("fields", "sheets.properties(sheetId,title)")
	metaBytes, _, err := sheetsRequest(ctx, token, "GET", "/"+spreadsheetID, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var sheetResp struct {
		Sheets []struct {
			Properties struct {
				SheetID int    `json:"sheetId"`
				Title   string `json:"title"`
			} `json:"properties"`
		} `json:"sheets"`
	}
	_ = json.Unmarshal(metaBytes, &sheetResp)

	sheetIDNum := -1
	for _, s := range sheetResp.Sheets {
		if strings.EqualFold(s.Properties.Title, sheetName) {
			sheetIDNum = s.Properties.SheetID
			break
		}
	}

	if sheetIDNum == -1 {
		return nil, fmt.Errorf("aba %q não encontrada", sheetName)
	}

	body := map[string]any{
		"requests": []map[string]any{
			{
				"deleteSheet": map[string]any{
					"sheetId": sheetIDNum,
				},
			},
		},
	}

	resBytes, _, err := sheetsRequest(ctx, token, "POST", fmt.Sprintf("/%s:batchUpdate", spreadsheetID), nil, body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(resBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
