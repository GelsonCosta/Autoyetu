package whatsapp

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for On Messages Trigger
// -----------------------------------------------------------------------------

func GetOnMessagesDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_MESSAGES",
		DisplayName:    "WhatsApp: On Messages",
		Description:    "Dispara no recebimento de novas mensagens enviadas por contatos no WhatsApp (texto, mídias, botões, localização).",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "message", "incoming", "receive", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			PhoneNumberIdProperty,
			VariableNameProperty("onMessages"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for On Messages Trigger
// -----------------------------------------------------------------------------

func ExecuteOnMessages(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	varName := getString(params.Data, "variableName", "onMessages")

	// Payload forwarded from incoming Webhook
	payload := params.Context
	if payload == nil {
		payload = make(map[string]any)
	}

	return orchestrator.WorkflowContext{
		varName: payload,
	}, nil
}
