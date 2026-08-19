package email

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Email (SMTP/IMAP) triggers and actions in the node registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = emailIconDefault
	}

	// ── Triggers (1) ───────────────────────────────────────────────────────────
	r.Register(GetOnEmailReceivedDescriptor(icon), ExecuteOnEmailReceived)

	// ── SMTP Actions (2) ───────────────────────────────────────────────────────
	r.Register(GetSendEmailDescriptor(icon), ExecuteSendEmail)
	r.Register(GetSendAndWaitDescriptor(icon), ExecuteSendAndWait)

	// ── IMAP Actions (4) ───────────────────────────────────────────────────────
	r.Register(GetGetEmailDescriptor(icon), ExecuteGetEmail)
	r.Register(GetGetManyEmailsDescriptor(icon), ExecuteGetManyEmails)
	r.Register(GetMoveEmailDescriptor(icon), ExecuteMoveEmail)
	r.Register(GetDeleteEmailDescriptor(icon), ExecuteDeleteEmail)
}
