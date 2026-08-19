package kamba_sms

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all KambaSMS nodes with the central registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = kambaIconDefault
	}

	r.Register(GetSendSMSDescriptor(icon), ExecuteSendSMS)
	r.Register(GetSendOTPDescriptor(icon), ExecuteSendOTP)
	r.Register(GetSendBulkSMSDescriptor(icon), ExecuteSendBulkSMS)
	r.Register(GetBalanceDescriptor(icon), ExecuteGetBalance)
	r.Register(GetMessageStatusDescriptor(icon), ExecuteMessageStatus)
}
