package google_drive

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
// Descriptor for Advanced Search
// -----------------------------------------------------------------------------

func GetAdvancedSearchDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GOOGLE_DRIVE_ADVANCED_SEARCH",
		DisplayName:    "Google Drive: Advanced Visual Search",
		Description:    "Busca arquivos e pastas combinando filtros visuais (nome, tipo MIME, pasta mãe, dono, estrelados, modificado após).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_drive",
		GroupID:        "drive_search",
		Tags:           []string{"google", "drive", "file", "search", "filter", "advanced"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "File Name Contains",
				Name:        "nameContains",
				Type:        "string",
				Placeholder: "ex: Relatório ou {{ $json.keyword }}",
				Description: "Filtra arquivos cujo nome contenha este texto.",
			},
			{
				DisplayName: "MIME Type Filter",
				Name:        "mimeType",
				Type:        "options",
				Default:     "all",
				Options: []node_definition.OptionValue{
					{Name: "Todos os Tipos", Value: "all"},
					{Name: "Apenas Pastas (folder)", Value: "application/vnd.google-apps.folder"},
					{Name: "Documentos Google Docs", Value: "application/vnd.google-apps.document"},
					{Name: "Planilhas Google Sheets", Value: "application/vnd.google-apps.spreadsheet"},
					{Name: "Apresentações Google Slides", Value: "application/vnd.google-apps.presentation"},
					{Name: "Arquivos PDF (.pdf)", Value: "application/pdf"},
					{Name: "Imagens (JPG, PNG, GIF)", Value: "image/"},
					{Name: "Vídeos (MP4, MOV)", Value: "video/"},
					{Name: "Áudios (MP3, WAV)", Value: "audio/"},
					{Name: "Arquivos Compactados (.zip, .rar)", Value: "application/zip"},
				},
				Description: "Filtro pelo tipo de mídia / documento.",
			},
			{
				DisplayName: "Parent Folder",
				Name:        "parentFolderId",
				Type:        "resourceLocator",
				Required:    false,
				Description: "Buscar apenas dentro de uma pasta específica.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "google_drive_folders",
					DependsOn:    map[string]string{"credentialId": "credentialId"},
				},
			},
			{
				DisplayName: "Starred Only (Favoritos)",
				Name:        "starredOnly",
				Type:        "boolean",
				Default:     false,
				Description: "Se verdadeiro, busca apenas itens com estrela.",
			},
			{
				DisplayName: "Include Trashed (Na Lixeira)",
				Name:        "includeTrashed",
				Type:        "boolean",
				Default:     false,
				Description: "Se verdadeiro, inclui arquivos excluídos nos resultados.",
			},
			{
				DisplayName: "Modified After (Data ISO ou YYYY-MM-DD)",
				Name:        "modifiedAfter",
				Type:        "string",
				Placeholder: "ex: 2026-01-01T00:00:00Z ou 2026-01-01",
				Description: "Filtra arquivos modificados após esta data.",
			},
			{
				DisplayName: "Limit (Max 100)",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Description: "Quantidade máxima de arquivos retornados.",
			},
			VariableNameProperty("advancedSearch"),
		},
	}
}

func ExecuteAdvancedSearch(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, err
	}

	var queryParts []string

	includeTrashed := false
	if it, ok := params.Data["includeTrashed"].(bool); ok {
		includeTrashed = it
	}
	if !includeTrashed {
		queryParts = append(queryParts, "trashed = false")
	}

	nameRaw := getString(params.Data, "nameContains", "")
	nameFilter, _ := template.Render(nameRaw, params.Context)
	nameFilter = strings.TrimSpace(nameFilter)
	if nameFilter != "" {
		safeName := strings.ReplaceAll(nameFilter, "'", "\\'")
		queryParts = append(queryParts, fmt.Sprintf("name contains '%s'", safeName))
	}

	mimeType := getString(params.Data, "mimeType", "all")
	if mimeType != "" && mimeType != "all" {
		if strings.HasSuffix(mimeType, "/") {
			queryParts = append(queryParts, fmt.Sprintf("mimeType contains '%s'", mimeType))
		} else {
			queryParts = append(queryParts, fmt.Sprintf("mimeType = '%s'", mimeType))
		}
	}

	parentRaw := getString(params.Data, "parentFolderId", "")
	parentFolderID, _ := template.Render(parentRaw, params.Context)
	parentFolderID = strings.TrimSpace(parentFolderID)
	if parentFolderID != "" {
		queryParts = append(queryParts, fmt.Sprintf("'%s' in parents", parentFolderID))
	}

	if starred, ok := params.Data["starredOnly"].(bool); ok && starred {
		queryParts = append(queryParts, "starred = true")
	}

	modifiedRaw := getString(params.Data, "modifiedAfter", "")
	modifiedAfter, _ := template.Render(modifiedRaw, params.Context)
	modifiedAfter = strings.TrimSpace(modifiedAfter)
	if modifiedAfter != "" {
		if !strings.Contains(modifiedAfter, "T") {
			modifiedAfter += "T00:00:00Z"
		}
		queryParts = append(queryParts, fmt.Sprintf("modifiedTime > '%s'", modifiedAfter))
	}

	finalQ := strings.Join(queryParts, " and ")

	limit := 50
	if limitRaw, ok := params.Data["limit"].(float64); ok && limitRaw > 0 {
		limit = int(limitRaw)
	} else if limitInt, ok := params.Data["limit"].(int); ok && limitInt > 0 {
		limit = limitInt
	}

	queryParams := url.Values{}
	queryParams.Set("q", finalQ)
	queryParams.Set("pageSize", strconv.Itoa(limit))
	queryParams.Set("fields", "files(id,name,mimeType,size,createdTime,modifiedTime,webViewLink,webContentLink,parents,starred,trashed)")
	queryParams.Set("supportsAllDrives", "true")
	queryParams.Set("includeItemsFromAllDrives", "true")

	respBytes, _, err := driveRequest(ctx, token, "GET", "/files", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName := getString(params.Data, "variableName", "advancedSearch")
	if varName == "" {
		varName = "advancedSearch"
	}

	return orchestrator.WorkflowContext{
		varName: parsedResp,
	}, nil
}
