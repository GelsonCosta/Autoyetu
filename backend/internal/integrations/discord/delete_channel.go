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
// Descriptor for Delete Channel Action
// -----------------------------------------------------------------------------

func GetDeleteChannelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_DELETE_CHANNEL",
		DisplayName:    "Discord: Delete a Channel",
		Description:    "Exclui permanentemente um canal de um servidor do Discord.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_channel_actions",
		Tags:           []string{"discord", "channel", "delete", "remove"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelIdProperty,
			VariableNameProperty("deleteChannel"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Delete Channel Action
// -----------------------------------------------------------------------------

func ExecuteDeleteChannel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	channelID, _ := template.Render(getString(params.Data, "channelId", ""), params.Context)
	varName := getString(params.Data, "variableName", "deleteChannel")

	if channelID == "" {
		return nil, fmt.Errorf("channelId é obrigatório")
	}

	respBytes, err := discordRequest(ctx, token, "DELETE", fmt.Sprintf("/channels/%s", channelID), nil)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
