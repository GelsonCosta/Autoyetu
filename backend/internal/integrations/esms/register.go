package esms

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registra todos os nós da eSMS Africa no registry central.
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = esmsIconDefault
	}

	r.Register(GetSendSMSDescriptor(icon), ExecuteSendSMS)
	r.Register(GetSendBulkDescriptor(icon), ExecuteSendBulk)
	r.Register(GetCheckBalanceDescriptor(icon), ExecuteCheckBalance)
}
