package google_sheets

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors
// -----------------------------------------------------------------------------

func GetOnRowAddedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_ON_ROW_ADDED",
		DisplayName:    "Google Sheets: On Row Added",
		Description:    "Dispara quando uma nova linha é adicionada em uma aba de planilha no Google Sheets.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_sheets",
		GroupID:        "triggers",
		Tags:           []string{"google", "sheets", "spreadsheet", "trigger", "row", "added"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Spreadsheet (Document)",
				Name:        "spreadsheetId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione a planilha no Google Drive.",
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
				Description: "Selecione a aba da planilha a monitorar.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheets",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId"},
				},
			},
			{
				DisplayName: "Poll Interval (Seconds)",
				Name:        "pollInterval",
				Type:        "number",
				Default:     30,
				Description: "Frequência de checagem de novas linhas em segundos.",
			},
			VariableNameProperty("rowAddedTrigger"),
		},
	}
}

func GetOnRowUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_ON_ROW_UPDATED",
		DisplayName:    "Google Sheets: On Row Updated",
		Description:    "Dispara quando uma linha existente é alterada em uma aba de planilha no Google Sheets.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_sheets",
		GroupID:        "triggers",
		Tags:           []string{"google", "sheets", "spreadsheet", "trigger", "row", "updated"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Spreadsheet (Document)",
				Name:        "spreadsheetId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione a planilha no Google Drive.",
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
				Description: "Selecione a aba da planilha.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheets",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId"},
				},
			},
			{
				DisplayName: "Column to Watch",
				Name:        "watchColumn",
				Type:        "resourceLocator",
				Required:    false,
				Description: "Selecione uma coluna específica a monitorar (opcional). Se deixado em branco, monitora alterações em todas as colunas.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheet_columns",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId", "sheetName": "sheetName"},
				},
			},
			VariableNameProperty("rowUpdatedTrigger"),
		},
	}
}

func GetOnRowAddedOrUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_ON_ROW_ADDED_OR_UPDATED",
		DisplayName:    "Google Sheets: On Row Added or Updated",
		Description:    "Dispara quando uma nova linha é inserida ou uma linha existente é modificada.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "google_sheets",
		GroupID:        "triggers",
		Tags:           []string{"google", "sheets", "spreadsheet", "trigger", "row", "added", "updated"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "polling",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Spreadsheet (Document)",
				Name:        "spreadsheetId",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Selecione a planilha no Google Drive.",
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
				Description: "Selecione a aba da planilha.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheets",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId"},
				},
			},
			{
				DisplayName: "Watch Column",
				Name:        "watchColumn",
				Type:        "resourceLocator",
				Required:    false,
				Description: "Selecione uma coluna específica para identificar mudanças (opcional).",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheet_columns",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId", "sheetName": "sheetName"},
				},
			},
			VariableNameProperty("rowAddedOrUpdatedTrigger"),
		},
	}
}

// -----------------------------------------------------------------------------
// Helper parsing functions
// -----------------------------------------------------------------------------

func parseRowsToObjects(rows [][]any) []map[string]any {
	if len(rows) < 2 {
		return []map[string]any{}
	}

	headers := make([]string, len(rows[0]))
	for i, h := range rows[0] {
		headers[i] = fmt.Sprintf("%v", h)
	}

	result := make([]map[string]any, 0, len(rows)-1)
	for rowIdx := 1; rowIdx < len(rows); rowIdx++ {
		row := rows[rowIdx]
		obj := make(map[string]any)
		obj["_rowNumber"] = rowIdx + 1

		for colIdx, header := range headers {
			if colIdx < len(row) {
				obj[header] = row[colIdx]
			} else {
				obj[header] = ""
			}
		}
		result = append(result, obj)
	}

	return result
}

func computeRowHash(obj map[string]any) string {
	b, _ := json.Marshal(obj)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// -----------------------------------------------------------------------------
// Trigger Executors
// -----------------------------------------------------------------------------

func ExecuteOnRowAdded(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	sheetName, _ := template.Render(getString(params.Data, "sheetName", ""), params.Context)
	varName := getString(params.Data, "variableName", "rowAddedTrigger")

	if spreadsheetID == "" || sheetName == "" {
		return nil, fmt.Errorf("spreadsheetId e sheetName são obrigatórios")
	}

	queryParams := url.Values{}
	queryParams.Set("majorDimension", "ROWS")

	respBytes, _, err := sheetsRequest(ctx, token, "GET", fmt.Sprintf("/%s/values/'%s'", spreadsheetID, sheetName), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var rangeResp struct {
		Values [][]any `json:"values"`
	}
	_ = json.Unmarshal(respBytes, &rangeResp)

	allObjs := parseRowsToObjects(rangeResp.Values)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": allObjs,
			"count": len(allObjs),
		},
	}, nil
}

func ExecuteOnRowUpdated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	sheetName, _ := template.Render(getString(params.Data, "sheetName", ""), params.Context)
	varName := getString(params.Data, "variableName", "rowUpdatedTrigger")

	if spreadsheetID == "" || sheetName == "" {
		return nil, fmt.Errorf("spreadsheetId e sheetName são obrigatórios")
	}

	queryParams := url.Values{}
	queryParams.Set("majorDimension", "ROWS")

	respBytes, _, err := sheetsRequest(ctx, token, "GET", fmt.Sprintf("/%s/values/'%s'", spreadsheetID, sheetName), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var rangeResp struct {
		Values [][]any `json:"values"`
	}
	_ = json.Unmarshal(respBytes, &rangeResp)

	allObjs := parseRowsToObjects(rangeResp.Values)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": allObjs,
			"count": len(allObjs),
		},
	}, nil
}

func ExecuteOnRowAddedOrUpdated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	sheetName, _ := template.Render(getString(params.Data, "sheetName", ""), params.Context)
	varName := getString(params.Data, "variableName", "rowAddedOrUpdatedTrigger")

	if spreadsheetID == "" || sheetName == "" {
		return nil, fmt.Errorf("spreadsheetId e sheetName são obrigatórios")
	}

	queryParams := url.Values{}
	queryParams.Set("majorDimension", "ROWS")

	respBytes, _, err := sheetsRequest(ctx, token, "GET", fmt.Sprintf("/%s/values/'%s'", spreadsheetID, sheetName), queryParams, nil)
	if err != nil {
		return nil, err
	}

	var rangeResp struct {
		Values [][]any `json:"values"`
	}
	_ = json.Unmarshal(respBytes, &rangeResp)

	allObjs := parseRowsToObjects(rangeResp.Values)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": allObjs,
			"count": len(allObjs),
		},
	}, nil
}
