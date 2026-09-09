package slack

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Slack MCP
// -----------------------------------------------------------------------------

var SlackMCPDescriptor = node_definition.NodeDescriptor{
	Type:           "AI_TOOL_MCP_SLACK",
	DisplayName:    "Slack MCP",
	Description:    "Disponibiliza ao AI Agent ferramentas completas do Slack para enviar mensagens, ler canais, reagir e gerir conversas.",
	Icon:           slackIconDefault,
	Category:       "action",
	RootCategoryID: "ai",
	IntegrationID:  "ai_tools",
	GroupID:        "mcp_slack_tools",
	Tags:           []string{"ai", "tool", "mcp", "slack", "chat", "messaging"},
	Version:        1,
	Inputs:         []node_definition.PortDef{},
	Outputs: []node_definition.PortDef{
		{Name: "tool", Type: "ai_tool"},
	},
	Credentials: []node_definition.CredentialRef{
		{Name: "slack", Required: true},
	},
	Properties: []node_definition.NodeProperty{
		CredentialProperty,
	},
}

// -----------------------------------------------------------------------------
// Tool Specifications for MCP
// -----------------------------------------------------------------------------

func GetSlackMCPToolSpecs() []map[string]any {
	return []map[string]any{
		{
			"name":        "slack_post_message",
			"description": "Envia uma mensagem de texto para um canal ou conversa no Slack.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"channel": map[string]any{
						"type":        "string",
						"description": "ID do canal (ex: 'C1234567890') ou nome do canal.",
					},
					"text": map[string]any{
						"type":        "string",
						"description": "Texto da mensagem a ser enviada.",
					},
					"threadTs": map[string]any{
						"type":        "string",
						"description": "Timestamp da mensagem pai se quiser responder em thread (opcional).",
					},
				},
				"required": []string{"channel", "text"},
			},
		},
		{
			"name":        "slack_list_channels",
			"description": "Lista os canais públicos e privados do workspace Slack.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"types": map[string]any{
						"type":        "string",
						"description": "Tipos de canal separados por vírgula (ex: 'public_channel,private_channel'). Padrão: 'public_channel,private_channel'.",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Número máximo de canais a listar (padrão 50, máx 100).",
					},
				},
			},
		},
		{
			"name":        "slack_get_channel_history",
			"description": "Lê o histórico recente de mensagens de um canal no Slack.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"channel": map[string]any{
						"type":        "string",
						"description": "ID do canal cujas mensagens serão lidas.",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Quantidade de mensagens a retornar (padrão 10, máx 50).",
					},
				},
				"required": []string{"channel"},
			},
		},
		{
			"name":        "slack_add_reaction",
			"description": "Adiciona uma reação de emoji a uma mensagem no Slack.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"channel": map[string]any{
						"type":        "string",
						"description": "ID do canal onde a mensagem se encontra.",
					},
					"timestamp": map[string]any{
						"type":        "string",
						"description": "Timestamp da mensagem onde a reação será colocada.",
					},
					"name": map[string]any{
						"type":        "string",
						"description": "Nome do emoji sem os dois pontos (ex: 'thumbsup', 'white_check_mark', 'eyes').",
					},
				},
				"required": []string{"channel", "timestamp", "name"},
			},
		},
		{
			"name":        "slack_get_user_info",
			"description": "Obtém informações de perfil e detalhes de um usuário do Slack a partir do seu ID.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"user": map[string]any{
						"type":        "string",
						"description": "ID do usuário do Slack (ex: 'U1234567890').",
					},
				},
				"required": []string{"user"},
			},
		},
		{
			"name":        "slack_update_message",
			"description": "Edita o texto de uma mensagem já enviada no Slack.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"channel": map[string]any{
						"type":        "string",
						"description": "ID do canal onde a mensagem está.",
					},
					"timestamp": map[string]any{
						"type":        "string",
						"description": "Timestamp da mensagem a ser atualizada.",
					},
					"text": map[string]any{
						"type":        "string",
						"description": "Novo texto da mensagem.",
					},
				},
				"required": []string{"channel", "timestamp", "text"},
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Sub-node Executor for Canvas Pipeline
// -----------------------------------------------------------------------------

func ExecuteSlackMCPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"nodeId":       params.NodeID,
			"type":         "mcp",
			"provider":     "slack",
			"credentialId": params.Data["credentialId"],
			"nodeData":     params.Data,
			"tools":        GetSlackMCPToolSpecs(),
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

	token, err := getSlackToken(params)
	if err != nil {
		return nil, fmt.Errorf("autenticação Slack MCP falhou: %w", err)
	}

	switch toolName {
	case "slack_post_message":
		channel, _ := args["channel"].(string)
		text, _ := args["text"].(string)
		threadTs, _ := args["threadTs"].(string)

		if channel == "" || text == "" {
			return nil, fmt.Errorf("channel e text são obrigatórios")
		}

		payload := map[string]any{
			"channel": channel,
			"text":    text,
		}
		if threadTs != "" {
			payload["thread_ts"] = threadTs
		}

		respBytes, err := slackRequest(ctx, token, "/chat.postMessage", false, nil, payload)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Slack API error: %v", result["error"])
		}
		return result, nil

	case "slack_list_channels":
		typesVal, _ := args["types"].(string)
		if typesVal == "" {
			typesVal = "public_channel,private_channel"
		}
		limit := 50
		if l, ok := args["limit"].(float64); ok && l > 0 {
			limit = int(l)
		}

		query := url.Values{}
		query.Set("types", typesVal)
		query.Set("limit", fmt.Sprintf("%d", limit))
		query.Set("exclude_archived", "true")

		respBytes, err := slackRequest(ctx, token, "/conversations.list", true, query, nil)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Slack API error: %v", result["error"])
		}
		return result, nil

	case "slack_get_channel_history":
		channel, _ := args["channel"].(string)
		if channel == "" {
			return nil, fmt.Errorf("channel é obrigatório")
		}
		limit := 10
		if l, ok := args["limit"].(float64); ok && l > 0 {
			limit = int(l)
		}

		query := url.Values{}
		query.Set("channel", channel)
		query.Set("limit", fmt.Sprintf("%d", limit))

		respBytes, err := slackRequest(ctx, token, "/conversations.history", true, query, nil)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Slack API error: %v", result["error"])
		}
		return result, nil

	case "slack_add_reaction":
		channel, _ := args["channel"].(string)
		timestamp, _ := args["timestamp"].(string)
		name, _ := args["name"].(string)

		if channel == "" || timestamp == "" || name == "" {
			return nil, fmt.Errorf("channel, timestamp e name são obrigatórios")
		}
		cleanEmoji := strings.Trim(name, ":")

		payload := map[string]any{
			"channel":   channel,
			"timestamp": timestamp,
			"name":      cleanEmoji,
		}

		respBytes, err := slackRequest(ctx, token, "/reactions.add", false, nil, payload)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Slack API error: %v", result["error"])
		}
		return result, nil

	case "slack_get_user_info":
		user, _ := args["user"].(string)
		if user == "" {
			return nil, fmt.Errorf("user é obrigatório")
		}
		query := url.Values{}
		query.Set("user", user)

		respBytes, err := slackRequest(ctx, token, "/users.info", true, query, nil)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Slack API error: %v", result["error"])
		}
		return result, nil

	case "slack_update_message":
		channel, _ := args["channel"].(string)
		timestamp, _ := args["timestamp"].(string)
		text, _ := args["text"].(string)

		if channel == "" || timestamp == "" || text == "" {
			return nil, fmt.Errorf("channel, timestamp e text são obrigatórios")
		}

		payload := map[string]any{
			"channel": channel,
			"ts":      timestamp,
			"text":    text,
		}

		respBytes, err := slackRequest(ctx, token, "/chat.update", false, nil, payload)
		if err != nil {
			return nil, err
		}
		var result map[string]any
		if err := json.Unmarshal(respBytes, &result); err != nil {
			return nil, err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return nil, fmt.Errorf("Slack API error: %v", result["error"])
		}
		return result, nil

	default:
		return nil, fmt.Errorf("ferramenta Slack MCP '%s' não suportada", toolName)
	}
}

func init() {
	ai_agent.RegisterMCPProvider("slack", ExecuteMCPToolCall)
}
