package whatsapp

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptors for Account & Phone Webhook Triggers
// -----------------------------------------------------------------------------

func GetOnAccountReviewUpdateDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_ACCOUNT_REVIEW_UPDATE",
		DisplayName:    "WhatsApp: On Account Review Update",
		Description:    "Dispara quando há atualizações no status de análise ou conformidade da conta WhatsApp Business.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "account", "review", "status", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("onAccountReviewUpdate"),
		},
	}
}

func GetOnAccountUpdateDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_ACCOUNT_UPDATE",
		DisplayName:    "WhatsApp: On Account Update",
		Description:    "Dispara quando ocorrem alterações gerais nas configurações, limites ou status da conta WhatsApp Business.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "account", "update", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("onAccountUpdate"),
		},
	}
}

func GetOnBusinessCapabilityUpdateDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_BUSINESS_CAPABILITY_UPDATE",
		DisplayName:    "WhatsApp: On Business Capability Update",
		Description:    "Dispara com alterações nos recursos e limites de mensagens da conta comercial.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "business", "capability", "tier", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("onBusinessCapabilityUpdate"),
		},
	}
}

func GetOnPhoneNumberNameUpdateDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_PHONE_NUMBER_NAME_UPDATE",
		DisplayName:    "WhatsApp: On Phone Number Name Update",
		Description:    "Dispara quando há atualização no nome de exibição verificado associado ao número de telefone.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "phone", "name", "display", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			PhoneNumberIdProperty,
			VariableNameProperty("onPhoneNumberNameUpdate"),
		},
	}
}

func GetOnPhoneNumberQualityUpdateDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_PHONE_NUMBER_QUALITY_UPDATE",
		DisplayName:    "WhatsApp: On Phone Number Quality Update",
		Description:    "Dispara com mudanças no nível de qualidade (Quality Rating: GREEN, YELLOW, RED) ou limite de mensagens do número.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "phone", "quality", "rating", "tier", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			PhoneNumberIdProperty,
			VariableNameProperty("onPhoneNumberQualityUpdate"),
		},
	}
}

func GetOnSecurityDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_SECURITY",
		DisplayName:    "WhatsApp: On Security",
		Description:    "Dispara com notificações e alertas de segurança relacionados à conta ou chaves de criptografia.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "security", "alert", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("onSecurity"),
		},
	}
}

// -----------------------------------------------------------------------------
// Generic Webhook Payload Forwarding Executor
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
	ExecuteOnAccountReviewUpdate      = executeWebhookPayloadForward("onAccountReviewUpdate")
	ExecuteOnAccountUpdate            = executeWebhookPayloadForward("onAccountUpdate")
	ExecuteOnBusinessCapabilityUpdate = executeWebhookPayloadForward("onBusinessCapabilityUpdate")
	ExecuteOnPhoneNumberNameUpdate    = executeWebhookPayloadForward("onPhoneNumberNameUpdate")
	ExecuteOnPhoneNumberQualityUpdate = executeWebhookPayloadForward("onPhoneNumberQualityUpdate")
	ExecuteOnSecurity                 = executeWebhookPayloadForward("onSecurity")
)
