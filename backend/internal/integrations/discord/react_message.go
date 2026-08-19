package discord

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for React Message Action
// -----------------------------------------------------------------------------

func GetReactMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_REACT_MESSAGE",
		DisplayName:    "Discord: React with an Emoji to a Message",
		Description:    "Adiciona uma reação com emoji (Unicode ou Custom ID) a uma mensagem do Discord.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_message_actions",
		Tags:           []string{"discord", "message", "react", "emoji"},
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
			{
				DisplayName: "Emoji",
				Name:        "emoji",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. 👍 ou :custom_name:123456789",
				Description: "Emoji Unicode padrão (ex: 👍, 🔥, ✅) ou customizado no formato name:id.",
			},
			VariableNameProperty("reactMessage"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for React Message Action
// -----------------------------------------------------------------------------

func ExecuteReactMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	channelID, _ := template.Render(getString(params.Data, "channelId", ""), params.Context)
	messageID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	emoji, _ := template.Render(getString(params.Data, "emoji", "👍"), params.Context)
	varName := getString(params.Data, "variableName", "reactMessage")

	if channelID == "" || messageID == "" || emoji == "" {
		return nil, fmt.Errorf("channelId, messageId e emoji são obrigatórios")
	}

	escapedEmoji := url.PathEscape(emoji)

	_, err = discordRequest(ctx, token, "PUT", fmt.Sprintf("/channels/%s/messages/%s/reactions/%s/@me", channelID, messageID, escapedEmoji), nil)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"channel_id": channelID,
			"message_id": messageID,
			"emoji":      emoji,
			"reacted":    true,
		},
	}, nil
}
