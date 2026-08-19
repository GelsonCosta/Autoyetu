package discord

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptors for Getting Messages
// -----------------------------------------------------------------------------

func GetGetMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_GET_MESSAGE",
		DisplayName:    "Discord: Get a Message",
		Description:    "Obtém o conteúdo e metadados de uma mensagem específica em um canal.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_message_actions",
		Tags:           []string{"discord", "message", "get", "details"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelIdProperty,
			{
				DisplayName: "Message ID",
				Name:        "messageId",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 102938475610293847 ou {{ $json.message_id }}",
			},
			VariableNameProperty("getMessage"),
		},
	}
}

func GetGetManyMessagesDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_GET_MANY_MESSAGES",
		DisplayName:    "Discord: Get Many Messages",
		Description:    "Recupera uma lista de mensagens recentes enviadas em um canal do Discord.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_message_actions",
		Tags:           []string{"discord", "messages", "list", "history"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelIdProperty,
			{
				DisplayName: "Limit",
				Name:        "limit",
				Type:        "number",
				Default:     50,
				Description: "Número máximo de mensagens a recuperar (máx: 100).",
			},
			VariableNameProperty("getManyMessages"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Getting Messages
// -----------------------------------------------------------------------------

func ExecuteGetMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	channelID, _ := template.Render(getString(params.Data, "channelId", ""), params.Context)
	messageID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	varName := getString(params.Data, "variableName", "getMessage")

	if channelID == "" || messageID == "" {
		return nil, fmt.Errorf("channelId e messageId são obrigatórios")
	}

	respBytes, err := discordRequest(ctx, token, "GET", fmt.Sprintf("/channels/%s/messages/%s", channelID, messageID), nil)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteGetManyMessages(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	channelID, _ := template.Render(getString(params.Data, "channelId", ""), params.Context)
	limit := int(getFloat(params.Data, "limit", 50))
	varName := getString(params.Data, "variableName", "getManyMessages")

	if channelID == "" {
		return nil, fmt.Errorf("channelId é obrigatório")
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	respBytes, err := discordRequest(ctx, token, "GET", fmt.Sprintf("/channels/%s/messages?limit=%d", channelID, limit), nil)
	if err != nil {
		return nil, err
	}

	var messages []map[string]any
	_ = json.Unmarshal(respBytes, &messages)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": messages,
			"count": len(messages),
		},
	}, nil
}
