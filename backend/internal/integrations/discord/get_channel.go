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
// Descriptors for Getting Channels
// -----------------------------------------------------------------------------

func GetGetChannelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_GET_CHANNEL",
		DisplayName:    "Discord: Get a Channel",
		Description:    "Obtém metadados e informações detalhadas sobre um canal específico.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_channel_actions",
		Tags:           []string{"discord", "channel", "get", "info"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelIdProperty,
			VariableNameProperty("getChannel"),
		},
	}
}

func GetGetManyChannelsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_GET_MANY_CHANNELS",
		DisplayName:    "Discord: Get Many Channels",
		Description:    "Lista todos os canais pertencentes a um servidor (Guild) do Discord.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_channel_actions",
		Tags:           []string{"discord", "channels", "list", "guild"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			GuildIdProperty,
			VariableNameProperty("getManyChannels"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executors for Getting Channels
// -----------------------------------------------------------------------------

func ExecuteGetChannel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	channelID, _ := template.Render(getString(params.Data, "channelId", ""), params.Context)
	varName := getString(params.Data, "variableName", "getChannel")

	if channelID == "" {
		return nil, fmt.Errorf("channelId é obrigatório")
	}

	respBytes, err := discordRequest(ctx, token, "GET", fmt.Sprintf("/channels/%s", channelID), nil)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}

func ExecuteGetManyChannels(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	guildID, _ := template.Render(getString(params.Data, "guildId", ""), params.Context)
	varName := getString(params.Data, "variableName", "getManyChannels")

	if guildID == "" {
		return nil, fmt.Errorf("guildId é obrigatório")
	}

	respBytes, err := discordRequest(ctx, token, "GET", fmt.Sprintf("/guilds/%s/channels", guildID), nil)
	if err != nil {
		return nil, err
	}

	var channels []map[string]any
	_ = json.Unmarshal(respBytes, &channels)

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items": channels,
			"count": len(channels),
		},
	}, nil
}
