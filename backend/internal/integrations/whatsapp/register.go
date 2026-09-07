package whatsapp

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all WhatsApp Cloud API triggers and actions in the node registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = whatsappIconDefault
	}

	// ── Triggers (10) ──────────────────────────────────────────────────────────
	// Message Triggers (1)
	r.Register(GetOnMessagesDescriptor(icon), ExecuteOnMessages)

	// Account & Phone Triggers (6)
	r.Register(GetOnAccountReviewUpdateDescriptor(icon), ExecuteOnAccountReviewUpdate)
	r.Register(GetOnAccountUpdateDescriptor(icon), ExecuteOnAccountUpdate)
	r.Register(GetOnBusinessCapabilityUpdateDescriptor(icon), ExecuteOnBusinessCapabilityUpdate)
	r.Register(GetOnPhoneNumberNameUpdateDescriptor(icon), ExecuteOnPhoneNumberNameUpdate)
	r.Register(GetOnPhoneNumberQualityUpdateDescriptor(icon), ExecuteOnPhoneNumberQualityUpdate)
	r.Register(GetOnSecurityDescriptor(icon), ExecuteOnSecurity)

	// Template Triggers (3)
	r.Register(GetOnMessageTemplateQualityUpdateDescriptor(icon), ExecuteOnMessageTemplateQualityUpdate)
	r.Register(GetOnMessageTemplateStatusUpdateDescriptor(icon), ExecuteOnMessageTemplateStatusUpdate)
	r.Register(GetOnTemplateCategoryUpdateDescriptor(icon), ExecuteOnTemplateCategoryUpdate)

	// ── Actions (6) ────────────────────────────────────────────────────────────
	// Message Actions (3)
	r.Register(GetSendMessageDescriptor(icon), ExecuteSendMessage)
	r.Register(GetSendMessageAndWaitDescriptor(icon), ExecuteSendMessageAndWait)
	r.Register(GetSendTemplateDescriptor(icon), ExecuteSendTemplate)

	// Media Actions (4)
	r.Register(GetSendMediaDescriptor(icon), ExecuteSendMedia)
	r.Register(GetUploadMediaDescriptor(icon), ExecuteUploadMedia)
	r.Register(GetDownloadMediaDescriptor(icon), ExecuteDownloadMedia)
	r.Register(GetDeleteMediaDescriptor(icon), ExecuteDeleteMedia)
}
