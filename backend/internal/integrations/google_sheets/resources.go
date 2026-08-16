package google_sheets

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// RegisterResources registers all dynamic resource fetchers for Google Sheets in the central registry
func RegisterResources() {
	node_definition.RegisterResourceFetcher("google_spreadsheets", fetchSpreadsheets)
	node_definition.RegisterResourceFetcher("google_sheets", fetchWorksheets)
	node_definition.RegisterResourceFetcher("google_sheet_columns", fetchSheetColumns)
}

// fetchSpreadsheets fetches Google Spreadsheets files from Google Drive
func fetchSpreadsheets(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := oauthmanager.GetValidToken(db, cred)

	if err != nil {
		return nil, fmt.Errorf("falha ao obter token de acesso: %w", err)
	}

	queryParams := url.Values{}
	queryParams.Set("q", "mimeType='application/vnd.google-apps.spreadsheet' and trashed=false")
	queryParams.Set("fields", "files(id, name)")
	queryParams.Set("pageSize", "100")
	queryParams.Set("orderBy", "name")

	respBytes, _, err := driveRequest(ctx, token, "GET", "/files", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var driveResp struct {
		Files []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"files"`
	}
	if err := json.Unmarshal(respBytes, &driveResp); err != nil {
		return nil, fmt.Errorf("erro ao parsear lista de planilhas: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(driveResp.Files))
	for _, f := range driveResp.Files {
		options = append(options, node_definition.OptionValue{
			Name:  f.Name,
			Value: f.ID,
		})
	}

	return options, nil
}

// fetchWorksheets fetches the list of tabs/sheets in a given Google Spreadsheet
func fetchWorksheets(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := oauthmanager.GetValidToken(db, cred)

	if err != nil {
		return nil, fmt.Errorf("falha ao obter token de acesso: %w", err)
	}

	spreadsheetID, _ := params["spreadsheetId"].(string)
	if spreadsheetID == "" {
		return []node_definition.OptionValue{}, nil
	}

	queryParams := url.Values{}
	queryParams.Set("fields", "sheets.properties(sheetId,title)")

	respBytes, _, err := sheetsRequest(ctx, token, "GET", "/"+spreadsheetID, queryParams, nil)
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
	if err := json.Unmarshal(respBytes, &sheetResp); err != nil {
		return nil, fmt.Errorf("erro ao parsear abas da planilha: %w", err)
	}

	options := make([]node_definition.OptionValue, 0, len(sheetResp.Sheets))
	for _, s := range sheetResp.Sheets {
		options = append(options, node_definition.OptionValue{
			Name:  s.Properties.Title,
			Value: s.Properties.Title,
		})
	}

	return options, nil
}

// fetchSheetColumns fetches the header row (column titles) of a given worksheet
func fetchSheetColumns(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	token, err := oauthmanager.GetValidToken(db, cred)

	if err != nil {
		return nil, fmt.Errorf("falha ao obter token de acesso: %w", err)
	}

	spreadsheetID, _ := params["spreadsheetId"].(string)
	sheetName, _ := params["sheetName"].(string)
	if spreadsheetID == "" || sheetName == "" {
		return []node_definition.OptionValue{}, nil
	}

	queryParams := url.Values{}
	queryParams.Set("majorDimension", "ROWS")

	rangePath := fmt.Sprintf("/%s/values/'%s'!1:1", spreadsheetID, sheetName)
	respBytes, _, err := sheetsRequest(ctx, token, "GET", rangePath, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var rangeResp struct {
		Values [][]string `json:"values"`
	}
	if err := json.Unmarshal(respBytes, &rangeResp); err != nil {
		return nil, fmt.Errorf("erro ao parsear colunas da planilha: %w", err)
	}

	options := make([]node_definition.OptionValue, 0)
	if len(rangeResp.Values) > 0 {
		for _, colName := range rangeResp.Values[0] {
			if colName != "" {
				options = append(options, node_definition.OptionValue{
					Name:  colName,
					Value: colName,
				})
			}
		}
	}

	return options, nil
}
