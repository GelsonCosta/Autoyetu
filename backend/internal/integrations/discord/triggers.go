package discord

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptors for Discord Triggers
// -----------------------------------------------------------------------------

func GetOnMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_ON_MESSAGE",
		DisplayName:    "Discord: On Message",
		Description:    "Dispara quando uma nova mensagem é enviada em um canal ou servidor do Discord.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "discord",
		GroupID:        "discord_triggers",
		Tags:           []string{"discord", "message", "receive", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelIdProperty,
			VariableNameProperty("onMessage"),
		},
	}
}

func GetOnMessageReactionDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_ON_MESSAGE_REACTION",
		DisplayName:    "Discord: On Message Reaction",
		Description:    "Dispara quando um usuário adiciona uma reação com emoji a uma mensagem.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "discord",
		GroupID:        "discord_triggers",
		Tags:           []string{"discord", "message", "reaction", "emoji", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChannelIdProperty,
			VariableNameProperty("onMessageReaction"),
		},
	}
}

func GetOnMemberAddedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "DISCORD_ON_MEMBER_ADDED",
		DisplayName:    "Discord: On Member Added",
		Description:    "Dispara quando um novo membro entra no servidor (Guild) do Discord.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "discord",
		GroupID:        "discord_triggers",
		Tags:           []string{"discord", "member", "join", "guild", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			GuildIdProperty,
			VariableNameProperty("onMemberAdded"),
		},
	}
}

// -----------------------------------------------------------------------------
// Generic Webhook Payload Forwarding Executors
// -----------------------------------------------------------------------------

func executeWebhookPayloadForward(defaultVar string) func(context.Context, orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		varName := getString(params.Data, "variableName", defaultVar)
		payload := params.Context
		if payload == nil {
			payload = make(map[string]any)
		}
		return orchestrator.WorkflowContext{
			varName: payload,
		}, nil
	}
}

var (
	ExecuteOnMessage         = executeWebhookPayloadForward("onMessage")
	ExecuteOnMessageReaction = executeWebhookPayloadForward("onMessageReaction")
	ExecuteOnMemberAdded     = executeWebhookPayloadForward("onMemberAdded")
)
