package whatsapp

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// -----------------------------------------------------------------------------
// Descriptors for Template Webhook Triggers
// -----------------------------------------------------------------------------

func GetOnMessageTemplateQualityUpdateDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_MESSAGE_TEMPLATE_QUALITY_UPDATE",
		DisplayName:    "WhatsApp: On Message Template Quality Update",
		Description:    "Dispara quando a pontuação de qualidade de um modelo de mensagem é atualizada pela Meta.",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "template", "quality", "rating", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("onTemplateQualityUpdate"),
		},
	}
}

func GetOnMessageTemplateStatusUpdateDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_MESSAGE_TEMPLATE_STATUS_UPDATE",
		DisplayName:    "WhatsApp: On Message Template Status Update",
		Description:    "Dispara quando o status de aprovação de um template é alterado (APPROVED, REJECTED, PAUSED, PENDING).",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "template", "status", "approved", "rejected", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("onTemplateStatusUpdate"),
		},
	}
}

func GetOnTemplateCategoryUpdateDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_ON_TEMPLATE_CATEGORY_UPDATE",
		DisplayName:    "WhatsApp: On Template Category Update",
		Description:    "Dispara quando a categoria atribuída a um template de mensagem é alterada (UTILITY, MARKETING, AUTHENTICATION).",
		Icon:           icon,
		Category:       "trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_triggers",
		Tags:           []string{"whatsapp", "template", "category", "update", "trigger"},
		Version:        1,
		IsTrigger:      true,
		TriggerType:    "webhook",
		Inputs:         []node_definition.PortDef{},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("onTemplateCategoryUpdate"),
		},
	}
}

var (
	ExecuteOnMessageTemplateQualityUpdate = executeWebhookPayloadForward("onTemplateQualityUpdate")
	ExecuteOnMessageTemplateStatusUpdate  = executeWebhookPayloadForward("onTemplateStatusUpdate")
	ExecuteOnTemplateCategoryUpdate       = executeWebhookPayloadForward("onTemplateCategoryUpdate")
)
