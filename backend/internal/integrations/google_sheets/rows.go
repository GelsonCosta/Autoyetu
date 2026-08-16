package google_sheets

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Sheet Row Operations
// -----------------------------------------------------------------------------

func GetAppendRowDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_APPEND_ROW",
		DisplayName:    "Google Sheets: Append Row",
		Description:    "Adiciona uma nova linha no final de uma aba de planilha.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_sheets",
		GroupID:        "write_actions",
		Tags:           []string{"google", "sheets", "append", "row", "insert"},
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
				Description: "Selecione a aba da planilha de destino.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheets",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId"},
				},
			},
			{
				DisplayName: "Values (JSON / Key-Value)",
				Name:        "values",
				Type:        "json",
				Required:    true,
				Placeholder: `{"Nome": "João", "Email": "joao@example.com", "Valor": 150.00}`,
				Description: "Objeto contendo os nomes das colunas e os respectivos valores a inserir.",
			},
			VariableNameProperty("appendRow"),
		},
	}
}

func GetUpdateRowDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_UPDATE_ROW",
		DisplayName:    "Google Sheets: Update Row",
		Description:    "Atualiza uma linha existente buscando por uma coluna chave (ex: ID ou Email).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_sheets",
		GroupID:        "write_actions",
		Tags:           []string{"google", "sheets", "update", "row"},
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
				DisplayName: "Column to Match On",
				Name:        "columnToMatch",
				Type:        "resourceLocator",
				Required:    true,
				Description: "Coluna usada como chave primária de busca (ex: ID).",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheet_columns",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId", "sheetName": "sheetName"},
				},
			},
			{
				DisplayName: "Value to Match On",
				Name:        "valueToMatch",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 1042 ou {{ $json.id }}",
				Description: "O valor exato a procurar na coluna para identificar a linha.",
			},
			{
				DisplayName: "Values to Update",
				Name:        "values",
				Type:        "json",
				Required:    true,
				Placeholder: `{"Status": "Aprovado", "Valor": 2500}`,
				Description: "Campos e valores atualizados.",
			},
			VariableNameProperty("updateRow"),
		},
	}
}

func GetUpsertRowDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_UPSERT_ROW",
		DisplayName:    "Google Sheets: Upsert Row",
		Description:    "Atualiza a linha se ela já existir na planilha, ou cria uma nova linha se não for encontrada.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_sheets",
		GroupID:        "write_actions",
		Tags:           []string{"google", "sheets", "upsert", "row"},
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
				DisplayName: "Column to Match On",
				Name:        "columnToMatch",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheet_columns",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId", "sheetName": "sheetName"},
				},
			},
			{
				DisplayName: "Value to Match On",
				Name:        "valueToMatch",
				Type:        "string",
				Required:    true,
			},
			{
				DisplayName: "Values",
				Name:        "values",
				Type:        "json",
				Required:    true,
			},
			VariableNameProperty("upsertRow"),
		},
	}
}

func GetGetRowsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_GET_ROWS",
		DisplayName:    "Google Sheets: Get Row(s) / Read",
		Description:    "Lê as linhas de uma aba de planilha e retorna em formato de array de objetos JSON.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_sheets",
		GroupID:        "read_actions",
		Tags:           []string{"google", "sheets", "read", "rows", "get"},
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
				DisplayName: "Limit",
				Name:        "limit",
				Type:        "number",
				Default:     100,
				Description: "Número máximo de linhas a retornar (0 para sem limite).",
			},
			VariableNameProperty("getRows"),
		},
	}
}

func GetDeleteRowDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_DELETE_ROW",
		DisplayName:    "Google Sheets: Delete Row",
		Description:    "Remove uma linha específica de uma aba pelo número do índice.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_sheets",
		GroupID:        "write_actions",
		Tags:           []string{"google", "sheets", "delete", "row"},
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
				DisplayName: "Row Number / Index",
				Name:        "rowNumber",
				Type:        "number",
				Required:    true,
				Description: "Número exato da linha a eliminar (ex: 2 para a primeira linha de dados).",
			},
			VariableNameProperty("deleteRow"),
		},
	}
}

func GetFindRowsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_SHEETS_FIND_ROWS",
		DisplayName:    "Google Sheets: Find / Search Rows",
		Description:    "Procura por linhas em uma aba que correspondam a um valor em uma coluna específica.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_sheets",
		GroupID:        "read_actions",
		Tags:           []string{"google", "sheets", "find", "search", "rows"},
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
				DisplayName: "Search Column",
				Name:        "searchColumn",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_sheet_columns",
					DependsOn:    map[string]string{"credentialId": "credentialId", "spreadsheetId": "spreadsheetId", "sheetName": "sheetName"},
				},
			},
			{
				DisplayName: "Search Value",
				Name:        "searchValue",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. joao@example.com",
			},
			VariableNameProperty("findRows"),
		},
	}
}

// -----------------------------------------------------------------------------
// Row Action Executors
// -----------------------------------------------------------------------------

func parseInputValues(valInput any) map[string]any {
	res := make(map[string]any)
	if valInput == nil {
		return res
	}
	switch v := valInput.(type) {
	case map[string]any:
		return v
	case string:
		_ = json.Unmarshal([]byte(v), &res)
	}
	return res
}

func getHeaderListAndRow(ctx context.Context, token, spreadsheetID, sheetName string) ([]string, error) {
	queryParams := url.Values{}
	queryParams.Set("majorDimension", "ROWS")
	respBytes, _, err := sheetsRequest(ctx, token, "GET", fmt.Sprintf("/%s/values/'%s'!1:1", spreadsheetID, sheetName), queryParams, nil)
	if err != nil {
		return nil, err
	}
	var rangeResp struct {
		Values [][]string `json:"values"`
	}
	_ = json.Unmarshal(respBytes, &rangeResp)
	if len(rangeResp.Values) > 0 {
		return rangeResp.Values[0], nil
	}
	return []string{}, nil
}

func ExecuteAppendRow(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	sheetName, _ := template.Render(getString(params.Data, "sheetName", ""), params.Context)
	varName := getString(params.Data, "variableName", "appendRow")

	if spreadsheetID == "" || sheetName == "" {
		return nil, fmt.Errorf("spreadsheetId e sheetName são obrigatórios")
	}

	headers, err := getHeaderListAndRow(ctx, token, spreadsheetID, sheetName)
	if err != nil {
		return nil, err
	}

	valuesMap := parseInputValues(params.Data["values"])
	rowArray := make([]any, len(headers))
	for i, h := range headers {
		if val, exists := valuesMap[h]; exists {
			rowArray[i] = val
		} else {
			rowArray[i] = ""
		}
	}

	body := map[string]any{
		"majorDimension": "ROWS",
		"values":         [][]any{rowArray},
	}

	queryParams := url.Values{}
	queryParams.Set("valueInputOption", "USER_ENTERED")

	path := fmt.Sprintf("/%s/values/'%s':append", spreadsheetID, sheetName)
	respBytes, _, err := sheetsRequest(ctx, token, "POST", path, queryParams, body)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	return orchestrator.WorkflowContext{
		varName: result,
	}, nil
}

func ExecuteUpdateRow(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	sheetName, _ := template.Render(getString(params.Data, "sheetName", ""), params.Context)
	columnToMatch, _ := template.Render(getString(params.Data, "columnToMatch", ""), params.Context)
	valueToMatch, _ := template.Render(getString(params.Data, "valueToMatch", ""), params.Context)
	varName := getString(params.Data, "variableName", "updateRow")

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

	if len(rangeResp.Values) == 0 {
		return nil, fmt.Errorf("a planilha está vazia")
	}

	headers := make([]string, len(rangeResp.Values[0]))
	matchColIdx := -1
	for i, h := range rangeResp.Values[0] {
		hStr := fmt.Sprintf("%v", h)
		headers[i] = hStr
		if strings.EqualFold(hStr, columnToMatch) {
			matchColIdx = i
		}
	}

	if matchColIdx == -1 {
		return nil, fmt.Errorf("coluna de busca %q não encontrada nos cabeçalhos", columnToMatch)
	}

	foundRowIndex := -1
	var existingRow []any
	for rowIdx := 1; rowIdx < len(rangeResp.Values); rowIdx++ {
		row := rangeResp.Values[rowIdx]
		if matchColIdx < len(row) && fmt.Sprintf("%v", row[matchColIdx]) == valueToMatch {
			foundRowIndex = rowIdx + 1 // 1-indexed
			existingRow = row
			break
		}
	}

	if foundRowIndex == -1 {
		return nil, fmt.Errorf("nenhuma linha encontrada onde %s = %s", columnToMatch, valueToMatch)
	}

	updateMap := parseInputValues(params.Data["values"])
	newRowArray := make([]any, len(headers))

	for i, h := range headers {
		if newVal, exists := updateMap[h]; exists {
			newRowArray[i] = newVal
		} else if i < len(existingRow) {
			newRowArray[i] = existingRow[i]
		} else {
			newRowArray[i] = ""
		}
	}

	body := map[string]any{
		"majorDimension": "ROWS",
		"values":         [][]any{newRowArray},
	}

	updateQueryParams := url.Values{}
	updateQueryParams.Set("valueInputOption", "USER_ENTERED")

	updatePath := fmt.Sprintf("/%s/values/'%s'!A%d?valueInputOption=USER_ENTERED", spreadsheetID, sheetName, foundRowIndex)
	upBytes, _, err := sheetsRequest(ctx, token, "PUT", updatePath, updateQueryParams, body)
	if err != nil {
		return nil, err
	}

	var upRes map[string]any
	_ = json.Unmarshal(upBytes, &upRes)
	upRes["updatedRowIndex"] = foundRowIndex

	return orchestrator.WorkflowContext{
		varName: upRes,
	}, nil
}

func ExecuteUpsertRow(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// Upsert tenta Update; se não achar a linha, faz Append
	res, err := ExecuteUpdateRow(ctx, params)
	if err == nil {
		return res, nil
	}

	if strings.Contains(err.Error(), "não encontrada onde") {
		return ExecuteAppendRow(ctx, params)
	}

	return nil, err
}

func ExecuteGetRows(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	sheetName, _ := template.Render(getString(params.Data, "sheetName", ""), params.Context)
	limit := int(getFloat(params.Data, "limit", 100))
	varName := getString(params.Data, "variableName", "getRows")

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

	objs := parseRowsToObjects(rangeResp.Values)
	if limit > 0 && len(objs) > limit {
		objs = objs[:limit]
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": objs,
			"count": len(objs),
		},
	}, nil
}

func ExecuteDeleteRow(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	sheetName, _ := template.Render(getString(params.Data, "sheetName", ""), params.Context)
	rowNumStr, _ := template.Render(fmt.Sprintf("%v", params.Data["rowNumber"]), params.Context)
	rowNum, _ := strconv.Atoi(rowNumStr)
	varName := getString(params.Data, "variableName", "deleteRow")

	if rowNum <= 0 {
		return nil, fmt.Errorf("rowNumber inválido: deve ser > 0")
	}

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
		return nil, fmt.Errorf("aba %q não encontrada na planilha", sheetName)
	}

	body := map[string]any{
		"requests": []map[string]any{
			{
				"deleteDimension": map[string]any{
					"range": map[string]any{
						"sheetId":    sheetIDNum,
						"dimension":  "ROWS",
						"startIndex": rowNum - 1,
						"endIndex":   rowNum,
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

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteFindRows(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	spreadsheetID, _ := template.Render(getString(params.Data, "spreadsheetId", ""), params.Context)
	sheetName, _ := template.Render(getString(params.Data, "sheetName", ""), params.Context)
	searchColumn, _ := template.Render(getString(params.Data, "searchColumn", ""), params.Context)
	searchValue, _ := template.Render(getString(params.Data, "searchValue", ""), params.Context)
	varName := getString(params.Data, "variableName", "findRows")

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
	matches := make([]any, 0)

	for _, item := range allObjs {
		if val, exists := item[searchColumn]; exists {
			if strings.EqualFold(fmt.Sprintf("%v", val), searchValue) {
				matches = append(matches, item)
			}
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": matches,
			"count": len(matches),
		},
	}, nil
}
