package google_gmail

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Google Gmail MCP
// -----------------------------------------------------------------------------

var GmailMCPDescriptor = node_definition.NodeDescriptor{
	Type:           "AI_TOOL_MCP_GMAIL",
	DisplayName:    "Google Gmail MCP",
	Description:    "Disponibiliza ao AI Agent um conjunto completo de ferramentas MCP para pesquisar, ler, redigir, responder e gerir e-mails no Gmail.",
	Icon:           gmailIcon,
	Category:       "action",
	RootCategoryID: "ai",
	IntegrationID:  "ai_tools",
	GroupID:        "mcp_google_tools",
	Tags:           []string{"ai", "tool", "mcp", "gmail", "google", "email"},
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

func GetGmailMCPToolSpecs() []map[string]any {
	return []map[string]any{
		{
			"name":        "gmail_search_messages",
			"description": "Pesquisa mensagens de e-mail na caixa do Gmail usando sintaxe de busca avançada (ex: 'is:unread from:alguem@exemplo.com', 'subject:fatura', 'has:attachment').",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Filtro de busca do Gmail (ex: 'is:unread', 'from:financeiro@empresa.com').",
					},
					"maxResults": map[string]any{
						"type":        "integer",
						"description": "Número máximo de resultados a retornar (padrão: 10, máx: 50).",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			"name":        "gmail_read_message",
			"description": "Obtém os detalhes completos de um e-mail específico pelo seu messageId, incluindo remetente, assunto, data, corpo e anexos.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"messageId": map[string]any{
						"type":        "string",
						"description": "O ID único da mensagem do Gmail a ser lida.",
					},
				},
				"required": []string{"messageId"},
			},
		},
		{
			"name":        "gmail_send_message",
			"description": "Envia um novo e-mail para um ou mais destinatários através do Gmail.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"to": map[string]any{
						"type":        "string",
						"description": "Endereço(s) de e-mail dos destinatários (separados por vírgula se múltiplos).",
					},
					"subject": map[string]any{
						"type":        "string",
						"description": "Assunto do e-mail.",
					},
					"body": map[string]any{
						"type":        "string",
						"description": "Corpo da mensagem (texto simples ou HTML).",
					},
					"cc": map[string]any{
						"type":        "string",
						"description": "Destinatários em cópia (CC) opcionais.",
					},
					"bcc": map[string]any{
						"type":        "string",
						"description": "Destinatários em cópia oculta (BCC) opcionais.",
					},
				},
				"required": []string{"to", "subject", "body"},
			},
		},
		{
			"name":        "gmail_create_draft",
			"description": "Cria um rascunho de e-mail no Gmail sem enviá-lo.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"to": map[string]any{
						"type":        "string",
						"description": "Endereço de e-mail do destinatário.",
					},
					"subject": map[string]any{
						"type":        "string",
						"description": "Assunto do rascunho.",
					},
					"body": map[string]any{
						"type":        "string",
						"description": "Corpo do rascunho.",
					},
				},
				"required": []string{"subject", "body"},
			},
		},
		{
			"name":        "gmail_reply_message",
			"description": "Responde diretamente a uma mensagem ou conversa existente no Gmail mantendo o encadeamento (thread).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"messageId": map[string]any{
						"type":        "string",
						"description": "ID da mensagem que está sendo respondida.",
					},
					"body": map[string]any{
						"type":        "string",
						"description": "Texto da resposta.",
					},
				},
				"required": []string{"messageId", "body"},
			},
		},
		{
			"name":        "gmail_trash_message",
			"description": "Move uma mensagem de e-mail para a lixeira do Gmail.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"messageId": map[string]any{
						"type":        "string",
						"description": "ID da mensagem a ser movida para a lixeira.",
					},
				},
				"required": []string{"messageId"},
			},
		},
		{
			"name":        "gmail_list_labels",
			"description": "Lista todos os marcadores (labels) e pastas da conta do Gmail.",
			"inputSchema": map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Sub-node Executor for Canvas Pipeline
// -----------------------------------------------------------------------------

func ExecuteGmailMCPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":       params.NodeID,
			"type":         "mcp",
			"provider":     "google_gmail",
			"credentialId": params.Data["credentialId"],
			"nodeData":     params.Data,
			"tools":        GetGmailMCPToolSpecs(),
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
		return nil, fmt.Errorf("autenticação Gmail MCP falhou: %w", err)
	}

	switch toolName {
	case "gmail_search_messages":
		qStr, _ := args["query"].(string)
		maxResults := 10
		if mr, ok := args["maxResults"].(float64); ok && mr > 0 {
			maxResults = int(mr)
		} else if mr, ok := args["maxResults"].(int); ok && mr > 0 {
			maxResults = mr
		}
		if maxResults > 50 {
			maxResults = 50
		}

		query := url.Values{}
		if qStr != "" {
			query.Set("q", qStr)
		}
		query.Set("maxResults", fmt.Sprintf("%d", maxResults))

		respBytes, _, err := gmailRequest(ctx, token, "GET", "/messages", query, nil)
		if err != nil {
			return nil, err
		}

		var listResult struct {
			Messages []struct {
				ID       string `json:"id"`
				ThreadID string `json:"threadId"`
			} `json:"messages"`
			ResultSizeEstimate int `json:"resultSizeEstimate"`
		}
		_ = json.Unmarshal(respBytes, &listResult)

		if len(listResult.Messages) == 0 {
			return map[string]any{
				"total":    0,
				"messages": []any{},
				"message":  "Nenhuma mensagem encontrada para a busca especificada.",
			}, nil
		}

		type MessageSummary struct {
			ID       string `json:"id"`
			ThreadID string `json:"threadId"`
			Subject  string `json:"subject"`
			From     string `json:"from"`
			Date     string `json:"date"`
			Snippet  string `json:"snippet"`
		}

		limit := len(listResult.Messages)
		if limit > 10 {
			limit = 10
		}
		summaries := make([]MessageSummary, 0, limit)

		for i := 0; i < limit; i++ {
			msgID := listResult.Messages[i].ID
			mBytes, _, mErr := gmailRequest(ctx, token, "GET", "/messages/"+msgID+"?format=metadata&metadataHeaders=Subject&metadataHeaders=From&metadataHeaders=Date", nil, nil)
			if mErr == nil {
				var detail struct {
					ID       string `json:"id"`
					ThreadID string `json:"threadId"`
					Snippet  string `json:"snippet"`
					Payload  struct {
						Headers []struct {
							Name  string `json:"name"`
							Value string `json:"value"`
						} `json:"headers"`
					} `json:"payload"`
				}
				_ = json.Unmarshal(mBytes, &detail)
				s := MessageSummary{
					ID:       detail.ID,
					ThreadID: detail.ThreadID,
					Snippet:  detail.Snippet,
				}
				for _, h := range detail.Payload.Headers {
					switch strings.ToLower(h.Name) {
					case "subject":
						s.Subject = h.Value
					case "from":
						s.From = h.Value
					case "date":
						s.Date = h.Value
					}
				}
				summaries = append(summaries, s)
			} else {
				summaries = append(summaries, MessageSummary{
					ID:       msgID,
					ThreadID: listResult.Messages[i].ThreadID,
				})
			}
		}

		return map[string]any{
			"total":    listResult.ResultSizeEstimate,
			"count":    len(summaries),
			"messages": summaries,
		}, nil

	case "gmail_read_message":
		msgID, _ := args["messageId"].(string)
		if strings.TrimSpace(msgID) == "" {
			return nil, fmt.Errorf("messageId é obrigatório")
		}

		respBytes, _, err := gmailRequest(ctx, token, "GET", "/messages/"+msgID+"?format=full", nil, nil)
		if err != nil {
			return nil, err
		}

		var rawMsg map[string]any
		_ = json.Unmarshal(respBytes, &rawMsg)

		snippet, _ := rawMsg["snippet"].(string)
		threadID, _ := rawMsg["threadId"].(string)
		headersMap := make(map[string]string)

		if payload, ok := rawMsg["payload"].(map[string]any); ok {
			if headers, ok := payload["headers"].([]any); ok {
				for _, hItem := range headers {
					if hMap, ok := hItem.(map[string]any); ok {
						name, _ := hMap["name"].(string)
						val, _ := hMap["value"].(string)
						if name != "" {
							headersMap[strings.ToLower(name)] = val
						}
					}
				}
			}
		}

		bodyContent := extractMessageBody(rawMsg)

		return map[string]any{
			"id":       msgID,
			"threadId": threadID,
			"subject":  headersMap["subject"],
			"from":     headersMap["from"],
			"to":       headersMap["to"],
			"date":     headersMap["date"],
			"snippet":  snippet,
			"body":     bodyContent,
		}, nil

	case "gmail_send_message":
		to, _ := args["to"].(string)
		subject, _ := args["subject"].(string)
		body, _ := args["body"].(string)
		cc, _ := args["cc"].(string)
		bcc, _ := args["bcc"].(string)

		if to == "" || subject == "" || body == "" {
			return nil, fmt.Errorf("campos 'to', 'subject' e 'body' são obrigatórios")
		}

		mimeMsg, err := buildMimeMessage(ctx, EmailMessageOptions{
			To:        to,
			Subject:   subject,
			Body:      body,
			Cc:        cc,
			Bcc:       bcc,
			IsHTML:    strings.Contains(body, "<") && strings.Contains(body, ">"),
			WfContext: params.Context,
		})
		if err != nil {
			return nil, fmt.Errorf("falha ao montar email MIME: %w", err)
		}

		payload := map[string]any{"raw": mimeMsg}
		respBytes, _, err := gmailRequest(ctx, token, "POST", "/messages/send", nil, payload)
		if err != nil {
			return nil, err
		}

		var sentResp map[string]any
		_ = json.Unmarshal(respBytes, &sentResp)

		return map[string]any{
			"status":   "sent",
			"id":       sentResp["id"],
			"threadId": sentResp["threadId"],
			"to":       to,
			"subject":  subject,
		}, nil

	case "gmail_create_draft":
		to, _ := args["to"].(string)
		subject, _ := args["subject"].(string)
		body, _ := args["body"].(string)

		mimeMsg, err := buildMimeMessage(ctx, EmailMessageOptions{
			To:        to,
			Subject:   subject,
			Body:      body,
			IsHTML:    strings.Contains(body, "<") && strings.Contains(body, ">"),
			WfContext: params.Context,
		})
		if err != nil {
			return nil, fmt.Errorf("falha ao montar rascunho: %w", err)
		}

		payload := map[string]any{
			"message": map[string]any{
				"raw": mimeMsg,
			},
		}

		respBytes, _, err := gmailRequest(ctx, token, "POST", "/drafts", nil, payload)
		if err != nil {
			return nil, err
		}

		var draftResp map[string]any
		_ = json.Unmarshal(respBytes, &draftResp)

		return map[string]any{
			"status":  "draft_created",
			"id":      draftResp["id"],
			"subject": subject,
		}, nil

	case "gmail_reply_message":
		msgID, _ := args["messageId"].(string)
		replyBody, _ := args["body"].(string)

		if msgID == "" || replyBody == "" {
			return nil, fmt.Errorf("messageId e body são obrigatórios para responder")
		}

		origBytes, _, err := gmailRequest(ctx, token, "GET", "/messages/"+msgID+"?format=metadata&metadataHeaders=Subject&metadataHeaders=From&metadataHeaders=Message-ID", nil, nil)
		if err != nil {
			return nil, fmt.Errorf("falha ao carregar mensagem original para resposta: %w", err)
		}

		var origMsg struct {
			ThreadID string `json:"threadId"`
			Payload  struct {
				Headers []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				} `json:"headers"`
			} `json:"payload"`
		}
		_ = json.Unmarshal(origBytes, &origMsg)

		var replyTo, subject string
		for _, h := range origMsg.Payload.Headers {
			switch strings.ToLower(h.Name) {
			case "from":
				replyTo = h.Value
			case "subject":
				subject = h.Value
			}
		}

		if !strings.HasPrefix(strings.ToLower(subject), "re:") {
			subject = "Re: " + subject
		}

		mimeMsg, err := buildMimeMessage(ctx, EmailMessageOptions{
			To:        replyTo,
			Subject:   subject,
			Body:      replyBody,
			ThreadID:  origMsg.ThreadID,
			WfContext: params.Context,
		})
		if err != nil {
			return nil, fmt.Errorf("falha ao formatar resposta: %w", err)
		}

		payload := map[string]any{
			"raw":      mimeMsg,
			"threadId": origMsg.ThreadID,
		}

		respBytes, _, err := gmailRequest(ctx, token, "POST", "/messages/send", nil, payload)
		if err != nil {
			return nil, err
		}

		var replyResp map[string]any
		_ = json.Unmarshal(respBytes, &replyResp)

		return map[string]any{
			"status":   "replied",
			"id":       replyResp["id"],
			"threadId": origMsg.ThreadID,
			"to":       replyTo,
			"subject":  subject,
		}, nil

	case "gmail_trash_message":
		msgID, _ := args["messageId"].(string)
		if msgID == "" {
			return nil, fmt.Errorf("messageId é obrigatório")
		}

		_, _, err := gmailRequest(ctx, token, "POST", "/messages/"+msgID+"/trash", nil, nil)
		if err != nil {
			return nil, err
		}

		return map[string]any{
			"status":    "trashed",
			"messageId": msgID,
		}, nil

	case "gmail_list_labels":
		respBytes, _, err := gmailRequest(ctx, token, "GET", "/labels", nil, nil)
		if err != nil {
			return nil, err
		}

		var labelsResp map[string]any
		_ = json.Unmarshal(respBytes, &labelsResp)
		return labelsResp, nil

	default:
		return nil, fmt.Errorf("ferramenta Gmail MCP desconhecida: '%s'", toolName)
	}
}

func extractMessageBody(rawMsg map[string]any) string {
	payload, ok := rawMsg["payload"].(map[string]any)
	if !ok {
		return ""
	}

	if bodyMap, ok := payload["body"].(map[string]any); ok {
		if dataStr, ok := bodyMap["data"].(string); ok && dataStr != "" {
			if decoded, err := base64.URLEncoding.DecodeString(dataStr); err == nil {
				return string(decoded)
			}
		}
	}

	if parts, ok := payload["parts"].([]any); ok {
		for _, pItem := range parts {
			if pMap, ok := pItem.(map[string]any); ok {
				mimeType, _ := pMap["mimeType"].(string)
				if mimeType == "text/plain" || mimeType == "text/html" {
					if bMap, ok := pMap["body"].(map[string]any); ok {
						if dStr, ok := bMap["data"].(string); ok && dStr != "" {
							if decoded, err := base64.URLEncoding.DecodeString(dStr); err == nil {
								return string(decoded)
							}
						}
					}
				}
			}
		}
	}

	snippet, _ := rawMsg["snippet"].(string)
	return snippet
}

func init() {
	ai_agent.RegisterMCPProvider("google_gmail", ExecuteMCPToolCall)
}
