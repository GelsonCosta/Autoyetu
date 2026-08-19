package discord

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Delete Message Action
// -----------------------------------------------------------------------------

func GetDeleteMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_DELETE_MESSAGE",
		DisplayName:    "Discord: Delete a Message",
		Description:    "Exclui permanentemente uma mensagem de um canal do Discord.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_message_actions",
		Tags:           []string{"discord", "message", "delete", "remove"},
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
			VariableNameProperty("deleteMessage"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Delete Message Action
// -----------------------------------------------------------------------------

func ExecuteDeleteMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	channelID, _ := template.Render(getString(params.Data, "channelId", ""), params.Context)
	messageID, _ := template.Render(getString(params.Data, "messageId", ""), params.Context)
	varName := getString(params.Data, "variableName", "deleteMessage")

	if channelID == "" || messageID == "" {
		return nil, fmt.Errorf("channelId e messageId são obrigatórios")
	}

	_, err = discordRequest(ctx, token, "DELETE", fmt.Sprintf("/channels/%s/messages/%s", channelID, messageID), nil)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"channel_id": channelID,
			"message_id": messageID,
			"deleted":    true,
		},
	}, nil
}
