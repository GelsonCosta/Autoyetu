package google_drive

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Google Drive MCP
// -----------------------------------------------------------------------------

var DriveMCPDescriptor = node_definition.NodeDescriptor{
	Type:           "AI_TOOL_MCP_GOOGLE_DRIVE",
	DisplayName:    "Google Drive MCP",
	Description:    "Disponibiliza ao AI Agent um conjunto completo de ferramentas MCP para pesquisar, ler metadados/conteúdo, criar pastas e gerir arquivos no Google Drive.",
	Icon:           driveIconDefault,
	Category:       "action",
	RootCategoryID: "ai",
	IntegrationID:  "ai_tools",
	GroupID:        "mcp_google_tools",
	Tags:           []string{"ai", "tool", "mcp", "drive", "google", "files", "cloud"},
	Version:        1,
	Inputs:         []node_definition.PortDef{},
	Outputs: []node_definition.PortDef{
		{Name: "tool", Type: "ai_tool"},
	},
	Credentials: []node_definition.CredentialRef{
		{Name: "googleOAuth", Required: true},
	},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
	},
}

// -----------------------------------------------------------------------------
// Tool Specifications for MCP
// -----------------------------------------------------------------------------

func GetDriveMCPToolSpecs() []map[string]any {
	return []map[string]any{
		{
			"name":        "drive_search_files",
			"description": "Pesquisa arquivos e pastas no Google Drive por nome, tipo de arquivo ou consulta avançada (ex: 'name contains \"relatorio\" and trashed = false').",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Termo de busca ou filtro de consulta do Google Drive (ex: 'name contains \"fatura\"', 'mimeType = \"application/vnd.google-apps.folder\"').",
					},
					"pageSize": map[string]any{
						"type":        "integer",
						"description": "Número máximo de arquivos a retornar (padrão: 10, máx: 50).",
					},
				},
			},
		},
		{
			"name":        "drive_get_file_metadata",
			"description": "Obtém metadados detalhados de um arquivo ou pasta no Google Drive (nome, tamanho, tipo MIME, data de modificação, link de visualização).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"fileId": map[string]any{
						"type":        "string",
						"description": "O ID do arquivo no Google Drive.",
					},
				},
				"required": []string{"fileId"},
			},
		},
		{
			"name":        "drive_read_file_content",
			"description": "Lê o conteúdo em texto de um arquivo do Google Drive ou exporta um Google Doc/Planilha para formato texto legível pela IA.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"fileId": map[string]any{
						"type":        "string",
						"description": "O ID do arquivo no Google Drive.",
					},
				},
				"required": []string{"fileId"},
			},
		},
		{
			"name":        "drive_create_folder",
			"description": "Cria uma nova pasta no Google Drive na raiz ou dentro de uma pasta existente.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "Nome da nova pasta a ser criada.",
					},
					"parentId": map[string]any{
						"type":        "string",
						"description": "ID da pasta pai onde a nova pasta será criada (opcional, padrão: raiz).",
					},
				},
				"required": []string{"name"},
			},
		},
		{
			"name":        "drive_upload_text_file",
			"description": "Cria ou envia um arquivo de texto, markdown ou JSON para o Google Drive.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "Nome do arquivo com extensão (ex: 'resumo.txt', 'dados.json').",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Conteúdo em texto a ser gravado no arquivo.",
					},
					"parentId": map[string]any{
						"type":        "string",
						"description": "ID da pasta de destino (opcional).",
					},
				},
				"required": []string{"name", "content"},
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Sub-node Executor for Canvas Pipeline
// -----------------------------------------------------------------------------

func ExecuteDriveMCPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":       params.NodeID,
			"type":         "mcp",
			"provider":     "google_drive",
			"credentialId": params.Data["credentialId"],
			"nodeData":     params.Data,
			"tools":        GetDriveMCPToolSpecs(),
		},
	}, nil
}

// -----------------------------------------------------------------------------
// MCP Tool Call Dispatcher (Executes calls made by the LLM)
// -----------------------------------------------------------------------------

func ExecuteMCPToolCall(
	ctx context.Context,
	toolName string,
	args map[string]any,
	nodeData map[string]any,
	params orchestrator.ExecutorParams,
) (any, error) {
	if params.Data == nil {
		params.Data = make(map[string]any)
	}
	for k, v := range nodeData {
		if _, exists := params.Data[k]; !exists {
			params.Data[k] = v
		}
	}

	token, err := getOAuthAccessToken(params)
	if err != nil {
		return nil, fmt.Errorf("autenticação Google Drive MCP falhou: %w", err)
	}

	switch toolName {
	case "drive_search_files":
		qStr, _ := args["query"].(string)
		pageSize := 10
		if ps, ok := args["pageSize"].(float64); ok && ps > 0 {
			pageSize = int(ps)
		} else if ps, ok := args["pageSize"].(int); ok && ps > 0 {
			pageSize = ps
		}
		if pageSize > 50 {
			pageSize = 50
		}

		query := url.Values{}
		if qStr != "" {
			if strings.Contains(qStr, "contains") || strings.Contains(qStr, "=") {
				query.Set("q", qStr)
			} else {
				query.Set("q", fmt.Sprintf("name contains '%s' and trashed = false", strings.ReplaceAll(qStr, "'", "\\'")))
			}
		} else {
			query.Set("q", "trashed = false")
		}
		query.Set("pageSize", fmt.Sprintf("%d", pageSize))
		query.Set("fields", "files(id,name,mimeType,size,modifiedTime,webViewLink)")

		respBytes, _, err := driveRequest(ctx, token, "GET", "/files", query, nil)
		if err != nil {
			return nil, err
		}

		var searchResult struct {
			Files []map[string]any `json:"files"`
		}
		_ = json.Unmarshal(respBytes, &searchResult)

		return map[string]any{
			"total": len(searchResult.Files),
			"files": searchResult.Files,
		}, nil

	case "drive_get_file_metadata":
		fileID, _ := args["fileId"].(string)
		if strings.TrimSpace(fileID) == "" {
			return nil, fmt.Errorf("fileId é obrigatório")
		}

		query := url.Values{}
		query.Set("fields", "id,name,mimeType,size,createdTime,modifiedTime,webViewLink,parents")

		respBytes, _, err := driveRequest(ctx, token, "GET", "/files/"+fileID, query, nil)
		if err != nil {
			return nil, err
		}

		var meta map[string]any
		_ = json.Unmarshal(respBytes, &meta)
		return meta, nil

	case "drive_read_file_content":
		fileID, _ := args["fileId"].(string)
		if strings.TrimSpace(fileID) == "" {
			return nil, fmt.Errorf("fileId é obrigatório")
		}

		// First get file metadata to determine MIME type
		metaBytes, _, err := driveRequest(ctx, token, "GET", "/files/"+fileID+"?fields=id,name,mimeType", nil, nil)
		if err != nil {
			return nil, err
		}
		var fileInfo struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			MimeType string `json:"mimeType"`
		}
		_ = json.Unmarshal(metaBytes, &fileInfo)

		var contentURL string
		if strings.HasPrefix(fileInfo.MimeType, "application/vnd.google-apps.") {
			// Google Docs / Sheets / Slides -> Export to plain text
			if fileInfo.MimeType == "application/vnd.google-apps.spreadsheet" {
				contentURL = fmt.Sprintf("%s/files/%s/export?mimeType=text/csv", driveAPIBaseURL, fileID)
			} else {
				contentURL = fmt.Sprintf("%s/files/%s/export?mimeType=text/plain", driveAPIBaseURL, fileID)
			}
		} else {
			// Binary or plain media file
			contentURL = fmt.Sprintf("%s/files/%s?alt=media", driveAPIBaseURL, fileID)
		}

		req, err := http.NewRequestWithContext(ctx, "GET", contentURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := driveHTTPClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("falha ao baixar conteúdo do arquivo: %w", err)
		}
		defer resp.Body.Close()

		const maxBytes = 256 * 1024 // 256 KB text limit for LLM prompt safety
		bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
		if err != nil {
			return nil, fmt.Errorf("falha ao ler stream do arquivo: %w", err)
		}

		return map[string]any{
			"id":       fileInfo.ID,
			"name":     fileInfo.Name,
			"mimeType": fileInfo.MimeType,
			"content":  string(bodyBytes),
		}, nil

	case "drive_create_folder":
		name, _ := args["name"].(string)
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("name é obrigatório para criar pasta")
		}

		payload := map[string]any{
			"name":     name,
			"mimeType": "application/vnd.google-apps.folder",
		}

		if parentID, ok := args["parentId"].(string); ok && strings.TrimSpace(parentID) != "" {
			payload["parents"] = []string{strings.TrimSpace(parentID)}
		}

		respBytes, _, err := driveRequest(ctx, token, "POST", "/files", nil, payload)
		if err != nil {
			return nil, err
		}

		var folderResp map[string]any
		_ = json.Unmarshal(respBytes, &folderResp)

		return map[string]any{
			"status": "folder_created",
			"id":     folderResp["id"],
			"name":   name,
		}, nil

	case "drive_upload_text_file":
		name, _ := args["name"].(string)
		content, _ := args["content"].(string)
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("name é obrigatório")
		}

		metadata := map[string]any{"name": name}
		if parentID, ok := args["parentId"].(string); ok && strings.TrimSpace(parentID) != "" {
			metadata["parents"] = []string{strings.TrimSpace(parentID)}
		}

		metaJSON, _ := json.Marshal(metadata)

		// Multipart upload
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)

		// Part 1: Metadata
		metaHeader := make(textproto.MIMEHeader)
		metaHeader.Set("Content-Type", "application/json; charset=UTF-8")
		metaPart, err := mw.CreatePart(metaHeader)
		if err != nil {
			return nil, err
		}
		_, _ = metaPart.Write(metaJSON)

		// Part 2: Media text content
		mediaHeader := make(textproto.MIMEHeader)
		mediaHeader.Set("Content-Type", "text/plain; charset=UTF-8")
		mediaPart, err := mw.CreatePart(mediaHeader)
		if err != nil {
			return nil, err
		}
		_, _ = mediaPart.Write([]byte(content))

		_ = mw.Close()

		uploadURL := driveUploadURL + "?uploadType=multipart&fields=id,name,mimeType,webViewLink"
		req, err := http.NewRequestWithContext(ctx, "POST", uploadURL, &buf)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", fmt.Sprintf("multipart/related; boundary=%s", mw.Boundary()))

		resp, err := driveHTTPClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("falha ao enviar arquivo para Google Drive: %w", err)
		}
		defer resp.Body.Close()

		respBytes, _ := io.ReadAll(resp.Body)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("upload falhou com código %d: %s", resp.StatusCode, string(respBytes))
		}

		var fileResp map[string]any
		_ = json.Unmarshal(respBytes, &fileResp)

		return map[string]any{
			"status":      "file_uploaded",
			"id":          fileResp["id"],
			"name":        name,
			"webViewLink": fileResp["webViewLink"],
		}, nil

	default:
		return nil, fmt.Errorf("ferramenta Google Drive MCP desconhecida: '%s'", toolName)
	}
}

func init() {
	ai_agent.RegisterMCPProvider("google_drive", ExecuteMCPToolCall)
}
