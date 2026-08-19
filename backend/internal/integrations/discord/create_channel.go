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
// Descriptor for Create Channel Action
// -----------------------------------------------------------------------------

func GetCreateChannelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_CREATE_CHANNEL",
		DisplayName:    "Discord: Create a Channel",
		Description:    "Cria um novo canal de texto, voz, anúncio ou categoria em um servidor do Discord.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "discord",
		GroupID:        "discord_channel_actions",
		Tags:           []string{"discord", "channel", "create", "guild"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			GuildIdProperty,
			{
				DisplayName: "Channel Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. anuncios ou sala-de-reuniao",
				Description: "Nome do canal a ser criado (em minúsculas para canais de texto).",
			},
			{
				DisplayName: "Channel Type",
				Name:        "type",
				Type:        "options",
				Default:     "0",
				Options: []node_definition.OptionValue{
					{Name: "Text Channel (Canal de Texto)", Value: "0"},
					{Name: "Voice Channel (Canal de Voz)", Value: "2"},
					{Name: "Category (Categoria)", Value: "4"},
					{Name: "Announcement Channel (Canal de Anúncios)", Value: "5"},
					{Name: "Forum Channel (Fórum)", Value: "15"},
				},
				Description: "Tipo de canal no Discord.",
			},
			{
				DisplayName: "Topic (Tópico)",
				Name:        "topic",
				Type:        "string",
				Placeholder: "Descrição ou tópico do canal...",
			},
			{
				DisplayName: "Parent Category ID (Opcional)",
				Name:        "parentId",
				Type:        "string",
				Placeholder: "ID da categoria pai",
			},
			VariableNameProperty("createChannel"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Create Channel Action
// -----------------------------------------------------------------------------

func ExecuteCreateChannel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	guildID, _ := template.Render(getString(params.Data, "guildId", ""), params.Context)
	name, _ := template.Render(getString(params.Data, "name", ""), params.Context)
	typeStr := getString(params.Data, "type", "0")
	topic, _ := template.Render(getString(params.Data, "topic", ""), params.Context)
	parentID, _ := template.Render(getString(params.Data, "parentId", ""), params.Context)
	varName := getString(params.Data, "variableName", "createChannel")

	if guildID == "" || name == "" {
		return nil, fmt.Errorf("guildId e name são obrigatórios")
	}

	channelType := int(getFloat(map[string]any{"type": typeStr}, "type", 0))

	body := map[string]any{
		"name": name,
		"type": channelType,
	}
	if topic != "" {
		body["topic"] = topic
	}
	if parentID != "" {
		body["parent_id"] = parentID
	}

	respBytes, err := discordRequest(ctx, token, "POST", fmt.Sprintf("/guilds/%s/channels", guildID), body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
