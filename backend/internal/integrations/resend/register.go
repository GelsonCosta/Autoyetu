package resend

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Resend actions and dynamic resource fetchers in the NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = resendIconDefault
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Email Actions (3)
	r.Register(GetSendEmailDescriptor(icon), ExecuteSendEmail)
	r.Register(GetSendBatchEmailDescriptor(icon), ExecuteSendBatchEmail)
	r.Register(GetGetEmailDescriptor(icon), ExecuteGetEmail)

	// Domain Actions (1)
	r.Register(GetListDomainsDescriptor(icon), ExecuteListDomains)
}
