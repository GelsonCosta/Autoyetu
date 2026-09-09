package discord

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Discord MCP
// -----------------------------------------------------------------------------

var DiscordMCPDescriptor = node_definition.NodeDescriptor{
	Type:           "AI_TOOL_MCP_DISCORD",
	DisplayName:    "Discord MCP",
	Description:    "Disponibiliza ao AI Agent ferramentas completas do Discord para enviar mensagens, ler canais, reagir e consultar membros.",
	Icon:           discordIconDefault,
	Category:       "action",
	RootCategoryID: "ai",
	IntegrationID:  "ai_tools",
	GroupID:        "mcp_discord_tools",
	Tags:           []string{"ai", "tool", "mcp", "discord", "chat", "community"},
	Version:        1,
	Inputs:         []node_definition.PortDef{},
	Outputs: []node_definition.PortDef{
		{Name: "tool", Type: "ai_tool"},
	},
	Credentials: []node_definition.CredentialRef{
		{Name: "discord", Required: true},
	},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
	},
}

// -----------------------------------------------------------------------------
// Tool Specifications for MCP
// -----------------------------------------------------------------------------

func GetDiscordMCPToolSpecs() []map[string]any {
	return []map[string]any{
		{
			"name":        "discord_send_message",
			"description": "Envia uma mensagem de texto para um canal específico do Discord.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"channelId": map[string]any{
						"type":        "string",
						"description": "ID numérico do canal do Discord (ex: '123456789012345678').",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Conteúdo textual da mensagem (suporta formatação Markdown do Discord).",
					},
				},
				"required": []string{"channelId", "content"},
			},
		},
		{
			"name":        "discord_get_channel_messages",
			"description": "Obtém as mensagens mais recentes de um canal do Discord.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"channelId": map[string]any{
						"type":        "string",
						"description": "ID do canal do Discord.",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Número de mensagens a recuperar (padrão 10, máx 50).",
					},
				},
				"required": []string{"channelId"},
			},
		},
		{
			"name":        "discord_get_channel",
			"description": "Obtém detalhes e metadados de um canal do Discord a partir do seu ID.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"channelId": map[string]any{
						"type":        "string",
						"description": "ID do canal do Discord.",
					},
				},
				"required": []string{"channelId"},
			},
		},
		{
			"name":        "discord_create_reaction",
			"description": "Adiciona uma reação de emoji a uma mensagem específica no Discord.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"channelId": map[string]any{
						"type":        "string",
						"description": "ID do canal onde a mensagem se encontra.",
					},
					"messageId": map[string]any{
						"type":        "string",
						"description": "ID da mensagem a ser reagida.",
					},
					"emoji": map[string]any{
						"type":        "string",
						"description": "Emoji Unicode (ex: '👍', '🔥') ou nome do emoji personalizado (ex: 'name:id').",
					},
				},
				"required": []string{"channelId", "messageId", "emoji"},
			},
		},
		{
			"name":        "discord_delete_message",
			"description": "Remove uma mensagem específica de um canal do Discord.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"channelId": map[string]any{
						"type":        "string",
						"description": "ID do canal.",
					},
					"messageId": map[string]any{
						"type":        "string",
						"description": "ID da mensagem a deletar.",
					},
				},
				"required": []string{"channelId", "messageId"},
			},
		},
		{
			"name":        "discord_get_server_members",
			"description": "Lista os membros de um servidor (Guild) do Discord.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"guildId": map[string]any{
						"type":        "string",
						"description": "ID do servidor (Guild) do Discord.",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Quantidade máxima de membros a retornar (padrão 20, máx 100).",
					},
				},
				"required": []string{"guildId"},
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Sub-node Executor for Canvas Pipeline
// -----------------------------------------------------------------------------

func ExecuteDiscordMCPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":       params.NodeID,
			"type":         "mcp",
			"provider":     "discord",
			"credentialId": params.Data["credentialId"],
			"nodeData":     params.Data,
			"tools":        GetDiscordMCPToolSpecs(),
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
		return nil, fmt.Errorf("autenticação Discord MCP falhou: %w", err)
	}

	switch toolName {
	case "discord_send_message":
		channelID, _ := args["channelId"].(string)
		content, _ := args["content"].(string)
		if channelID == "" || content == "" {
			return nil, fmt.Errorf("channelId e content são obrigatórios")
		}

		payload := map[string]any{
			"content": content,
		}
		path := fmt.Sprintf("/channels/%s/messages", channelID)
		respBytes, err := discordRequest(ctx, botToken, "POST", path, payload)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		return result, nil

	case "discord_get_channel_messages":
		channelID, _ := args["channelId"].(string)
		if channelID == "" {
			return nil, fmt.Errorf("channelId é obrigatório")
		}
		limit := 10
		if l, ok := args["limit"].(float64); ok && l > 0 {
			limit = int(l)
		}
		path := fmt.Sprintf("/channels/%s/messages?limit=%d", channelID, limit)
		respBytes, err := discordRequest(ctx, botToken, "GET", path, nil)
		if err != nil {
			return nil, err
		}
		var messages []any
		if err := json.Unmarshal(respBytes, &messages); err != nil {
			return nil, err
		}
		return map[string]any{
			"channelId": channelID,
			"messages":  messages,
		}, nil

	case "discord_get_channel":
		channelID, _ := args["channelId"].(string)
		if channelID == "" {
			return nil, fmt.Errorf("channelId é obrigatório")
		}
		path := fmt.Sprintf("/channels/%s", channelID)
		respBytes, err := discordRequest(ctx, botToken, "GET", path, nil)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		return result, nil

	case "discord_create_reaction":
		channelID, _ := args["channelId"].(string)
		messageID, _ := args["messageId"].(string)
		emoji, _ := args["emoji"].(string)
		if channelID == "" || messageID == "" || emoji == "" {
			return nil, fmt.Errorf("channelId, messageId e emoji são obrigatórios")
		}
		encodedEmoji := url.PathEscape(emoji)
		path := fmt.Sprintf("/channels/%s/messages/%s/reactions/%s/@me", channelID, messageID, encodedEmoji)
		_, err := discordRequest(ctx, botToken, "PUT", path, nil)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"success":   true,
			"channelId": channelID,
			"messageId": messageID,
			"emoji":     emoji,
		}, nil

	case "discord_delete_message":
		channelID, _ := args["channelId"].(string)
		messageID, _ := args["messageId"].(string)
		if channelID == "" || messageID == "" {
			return nil, fmt.Errorf("channelId e messageId são obrigatórios")
		}
		path := fmt.Sprintf("/channels/%s/messages/%s", channelID, messageID)
		_, err := discordRequest(ctx, botToken, "DELETE", path, nil)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"success":   true,
			"channelId": channelID,
			"messageId": messageID,
		}, nil

	case "discord_get_server_members":
		guildID, _ := args["guildId"].(string)
		if guildID == "" {
			return nil, fmt.Errorf("guildId é obrigatório")
		}
		limit := 20
		if l, ok := args["limit"].(float64); ok && l > 0 {
			limit = int(l)
		}
		path := fmt.Sprintf("/guilds/%s/members?limit=%d", guildID, limit)
		respBytes, err := discordRequest(ctx, botToken, "GET", path, nil)
		if err != nil {
			return nil, err
		}
		var members []any
		if err := json.Unmarshal(respBytes, &members); err != nil {
			return nil, err
		}
		return map[string]any{
			"guildId": guildID,
			"members": members,
		}, nil

	default:
		return nil, fmt.Errorf("ferramenta Discord MCP '%s' não suportada", toolName)
	}
}

func init() {
	ai_agent.RegisterMCPProvider("discord", ExecuteMCPToolCall)
}
