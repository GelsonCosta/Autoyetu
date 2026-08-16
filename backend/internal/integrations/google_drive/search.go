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
// Descriptors for Search Operations
// -----------------------------------------------------------------------------

func GetSearchFilesAndFoldersDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_SEARCH",
		DisplayName:    "Google Drive: Search Files and Folders",
		Description:    "Procura por ficheiros e pastas no Google Drive usando termos de busca e filtros de tipo.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_search",
		Tags:           []string{"google", "drive", "search", "find", "files", "folders"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Search Term / Query",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. name contains 'Fatura' ou mimeType = 'application/pdf'",
				Description: "Termo de busca simples ou query estruturada do Google Drive.",
			},
			{
				DisplayName: "Resource Type",
				Name:        "resourceType",
				Type:        "options",
				Default:     "all",
				Options: []node_definition.OptionValue{
					{Name: "Both (Ficheiros e Pastas)", Value: "all"},
					{Name: "Only Files (Apenas Ficheiros)", Value: "files"},
					{Name: "Only Folders (Apenas Pastas)", Value: "folders"},
				},
				Description: "Filtra os resultados por tipo de recurso.",
			},
			{
				DisplayName: "Limit",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Description: "Número máximo de resultados a retornar.",
			},
			VariableNameProperty("searchDrive"),
		},
	}
}

// -----------------------------------------------------------------------------
// Search Action Executors
// -----------------------------------------------------------------------------

func ExecuteSearchFilesAndFolders(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	searchQuery, _ := template.Render(getString(params.Data, "query", ""), params.Context)
	resourceType := getString(params.Data, "resourceType", "all")
	limit := int(getFloat(params.Data, "limit", 50))
	varName := getString(params.Data, "variableName", "searchDrive")

	var qParts []string
	qParts = append(qParts, "trashed = false")

	if resourceType == "files" {
		qParts = append(qParts, "mimeType != 'application/vnd.google-apps.folder'")
	} else if resourceType == "folders" {
		qParts = append(qParts, "mimeType = 'application/vnd.google-apps.folder'")
	}

	if searchQuery != "" {
		if strings.Contains(searchQuery, "=") || strings.Contains(searchQuery, "contains") {
			// Structured query provided by user
			qParts = append(qParts, fmt.Sprintf("(%s)", searchQuery))
		} else {
			// Simple text search in name or fullText
			qParts = append(qParts, fmt.Sprintf("name contains '%s'", strings.ReplaceAll(searchQuery, "'", "\\'")))
		}
	}

	queryParams := url.Values{}
	queryParams.Set("q", strings.Join(qParts, " and "))
	queryParams.Set("fields", "files(id, name, mimeType, size, modifiedTime, createdTime, parents, webViewLink, iconLink)")
	if limit > 0 {
		queryParams.Set("pageSize", fmt.Sprintf("%d", limit))
	}

	respBytes, _, err := driveRequest(ctx, token, "GET", "/files", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var driveResp struct {
		Files []map[string]any `json:"files"`
	}
	_ = json.Unmarshal(respBytes, &driveResp)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": driveResp.Files,
			"count": len(driveResp.Files),
		},
	}, nil
}
