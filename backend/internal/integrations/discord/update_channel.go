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
// Descriptor for Update Channel Action
// -----------------------------------------------------------------------------

func GetUpdateChannelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_UPDATE_CHANNEL",
		DisplayName:    "Discord: Update a Channel",
		Description:    "Atualiza o nome, tópico, posição ou categoria de um canal.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_channel_actions",
		Tags:           []string{"discord", "channel", "update", "modify"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelIdProperty,
			{
				DisplayName: "New Channel Name",
				Name:        "name",
				Type:        "string",
				Placeholder: "e.g. suporte-geral",
			},
			{
				DisplayName: "New Topic",
				Name:        "topic",
				Type:        "string",
				Placeholder: "Novo tópico ou descrição...",
			},
			{
				DisplayName: "Parent Category ID (Opcional)",
				Name:        "parentId",
				Type:        "string",
				Placeholder: "ID da nova categoria",
			},
			VariableNameProperty("updateChannel"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Update Channel Action
// -----------------------------------------------------------------------------

func ExecuteUpdateChannel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	channelID, _ := template.Render(getString(params.Data, "channelId", ""), params.Context)
	name, _ := template.Render(getString(params.Data, "name", ""), params.Context)
	topic, _ := template.Render(getString(params.Data, "topic", ""), params.Context)
	parentID, _ := template.Render(getString(params.Data, "parentId", ""), params.Context)
	varName := getString(params.Data, "variableName", "updateChannel")

	if channelID == "" {
		return nil, fmt.Errorf("channelId é obrigatório")
	}

	body := make(map[string]any)
	if name != "" {
		body["name"] = name
	}
	if topic != "" {
		body["topic"] = topic
	}
	if parentID != "" {
		body["parent_id"] = parentID
	}

	respBytes, err := discordRequest(ctx, token, "PATCH", fmt.Sprintf("/channels/%s", channelID), body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
