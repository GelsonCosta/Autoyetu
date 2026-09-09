package telegram

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Telegram MCP
// -----------------------------------------------------------------------------

var TelegramMCPDescriptor = node_definition.NodeDescriptor{
	Type:           "AI_TOOL_MCP_TELEGRAM",
	DisplayName:    "Telegram MCP",
	Description:    "Disponibiliza ao AI Agent ferramentas completas do Telegram para enviar mensagens, fotos, fixar mensagens e gerir conversas.",
	Icon:           telegramIconDefault,
	Category:       "action",
	RootCategoryID: "ai",
	IntegrationID:  "ai_tools",
	GroupID:        "mcp_telegram_tools",
	Tags:           []string{"ai", "tool", "mcp", "telegram", "chat", "bot", "messaging"},
	Version:        1,
	Inputs:         []node_definition.PortDef{},
	Outputs: []node_definition.PortDef{
		{Name: "tool", Type: "ai_tool"},
	},
	Credentials: []node_definition.CredentialRef{
		{Name: "telegram", Required: true},
	},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
	},
}

// -----------------------------------------------------------------------------
// Tool Specifications for MCP
// -----------------------------------------------------------------------------

func GetTelegramMCPToolSpecs() []map[string]any {
	return []map[string]any{
		{
			"name":        "telegram_send_message",
			"description": "Envia uma mensagem de texto para um chat, grupo ou canal do Telegram.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"chatId": map[string]any{
						"type":        "string",
						"description": "ID numérico do chat ou @username do canal público (ex: '123456789' ou '@meucanal').",
					},
					"text": map[string]any{
						"type":        "string",
						"description": "Texto da mensagem a ser enviada.",
					},
					"parseMode": map[string]any{
						"type":        "string",
						"description": "Modo de formatação: 'HTML' ou 'MarkdownV2'. Opcional.",
					},
				},
				"required": []string{"chatId", "text"},
			},
		},
		{
			"name":        "telegram_get_chat",
			"description": "Obtém informações atualizadas sobre um chat, utilizador, grupo ou canal do Telegram.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"chatId": map[string]any{
						"type":        "string",
						"description": "ID do chat ou @username.",
					},
				},
				"required": []string{"chatId"},
			},
		},
		{
			"name":        "telegram_send_photo",
			"description": "Envia uma foto/imagem via URL para um chat do Telegram.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"chatId": map[string]any{
						"type":        "string",
						"description": "ID do chat de destino.",
					},
					"photoUrl": map[string]any{
						"type":        "string",
						"description": "URL pública e acessível da imagem a enviar.",
					},
					"caption": map[string]any{
						"type":        "string",
						"description": "Legenda descritiva da foto (opcional).",
					},
				},
				"required": []string{"chatId", "photoUrl"},
			},
		},
		{
			"name":        "telegram_pin_message",
			"description": "Fixa uma mensagem no topo de um chat ou grupo do Telegram.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"chatId": map[string]any{
						"type":        "string",
						"description": "ID do chat onde a mensagem está.",
					},
					"messageId": map[string]any{
						"type":        "integer",
						"description": "ID da mensagem a ser fixada.",
					},
				},
				"required": []string{"chatId", "messageId"},
			},
		},
		{
			"name":        "telegram_delete_message",
			"description": "Apaga uma mensagem enviada em um chat do Telegram.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"chatId": map[string]any{
						"type":        "string",
						"description": "ID do chat.",
					},
					"messageId": map[string]any{
						"type":        "integer",
						"description": "ID da mensagem a ser deletada.",
					},
				},
				"required": []string{"chatId", "messageId"},
			},
		},
		{
			"name":        "telegram_forward_message",
			"description": "Encaminha uma mensagem de um chat para outro no Telegram.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"chatId": map[string]any{
						"type":        "string",
						"description": "ID do chat de destino onde a mensagem será entregue.",
					},
					"fromChatId": map[string]any{
						"type":        "string",
						"description": "ID do chat de origem onde a mensagem foi originalmente enviada.",
					},
					"messageId": map[string]any{
						"type":        "integer",
						"description": "ID da mensagem no chat de origem.",
					},
				},
				"required": []string{"chatId", "fromChatId", "messageId"},
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Sub-node Executor for Canvas Pipeline
// -----------------------------------------------------------------------------

func ExecuteTelegramMCPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":       params.NodeID,
			"type":         "mcp",
			"provider":     "telegram",
			"credentialId": params.Data["credentialId"],
			"nodeData":     params.Data,
			"tools":        GetTelegramMCPToolSpecs(),
		},
	}, nil
}

// -----------------------------------------------------------------------------
// MCP Tool Call Dispatcher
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

	botToken, err := getBotToken(params)
	if err != nil {
		return nil, fmt.Errorf("autenticação Telegram MCP falhou: %w", err)
	}

	switch toolName {
	case "telegram_send_message":
		chatID := fmt.Sprint(args["chatId"])
		text, _ := args["text"].(string)
		if strings.TrimSpace(chatID) == "" || strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("chatId e text são obrigatórios")
		}

		payload := map[string]any{
			"chat_id": toTelegramChatID(chatID),
			"text":    text,
		}
		if pm, ok := args["parseMode"].(string); ok && pm != "" {
			payload["parse_mode"] = pm
		}

		respBytes, err := telegramRequest(ctx, botToken, "sendMessage", payload)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Telegram API error: %v", result["description"])
		}
		return result["result"], nil

	case "telegram_get_chat":
		chatID := fmt.Sprint(args["chatId"])
		if strings.TrimSpace(chatID) == "" {
			return nil, fmt.Errorf("chatId é obrigatório")
		}
		payload := map[string]any{
			"chat_id": toTelegramChatID(chatID),
		}
		respBytes, err := telegramRequest(ctx, botToken, "getChat", payload)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Telegram API error: %v", result["description"])
		}
		return result["result"], nil

	case "telegram_send_photo":
		chatID := fmt.Sprint(args["chatId"])
		photoURL, _ := args["photoUrl"].(string)
		caption, _ := args["caption"].(string)
		if strings.TrimSpace(chatID) == "" || strings.TrimSpace(photoURL) == "" {
			return nil, fmt.Errorf("chatId e photoUrl são obrigatórios")
		}
		payload := map[string]any{
			"chat_id": toTelegramChatID(chatID),
			"photo":   photoURL,
		}
		if caption != "" {
			payload["caption"] = caption
		}
		respBytes, err := telegramRequest(ctx, botToken, "sendPhoto", payload)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Telegram API error: %v", result["description"])
		}
		return result["result"], nil

	case "telegram_pin_message":
		chatID := fmt.Sprint(args["chatId"])
		msgID, ok := args["messageId"].(float64)
		if strings.TrimSpace(chatID) == "" || !ok {
			return nil, fmt.Errorf("chatId e messageId são obrigatórios")
		}
		payload := map[string]any{
			"chat_id":    toTelegramChatID(chatID),
			"message_id": int(msgID),
		}
		respBytes, err := telegramRequest(ctx, botToken, "pinChatMessage", payload)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Telegram API error: %v", result["description"])
		}
		return result["result"], nil

	case "telegram_delete_message":
		chatID := fmt.Sprint(args["chatId"])
		msgID, ok := args["messageId"].(float64)
		if strings.TrimSpace(chatID) == "" || !ok {
			return nil, fmt.Errorf("chatId e messageId são obrigatórios")
		}
		payload := map[string]any{
			"chat_id":    toTelegramChatID(chatID),
			"message_id": int(msgID),
		}
		respBytes, err := telegramRequest(ctx, botToken, "deleteMessage", payload)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Telegram API error: %v", result["description"])
		}
		return result["result"], nil

	case "telegram_forward_message":
		chatID := fmt.Sprint(args["chatId"])
		fromChatID := fmt.Sprint(args["fromChatId"])
		msgID, ok := args["messageId"].(float64)
		if strings.TrimSpace(chatID) == "" || strings.TrimSpace(fromChatID) == "" || !ok {
			return nil, fmt.Errorf("chatId, fromChatId e messageId são obrigatórios")
		}
		payload := map[string]any{
			"chat_id":      toTelegramChatID(chatID),
			"from_chat_id": toTelegramChatID(fromChatID),
			"message_id":   int(msgID),
		}
		respBytes, err := telegramRequest(ctx, botToken, "forwardMessage", payload)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Telegram API error: %v", result["description"])
		}
		return result["result"], nil

	default:
		return nil, fmt.Errorf("ferramenta Telegram MCP '%s' não suportada", toolName)
	}
}

func init() {
	ai_agent.RegisterMCPProvider("telegram", ExecuteMCPToolCall)
}
