package appypay

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all AppyPay action and trigger nodes with the central NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = appypayIconDefault
	}

	// 1. Payment Method Actions
	r.Register(GetSendMCXPushDescriptor(icon), ExecuteSendMCXPush)
	r.Register(GetCreateReferenceDescriptor(icon), ExecuteCreateReference)
	r.Register(GetGenerateQRCodeDescriptor(icon), ExecuteGenerateQRCode)
	r.Register(GetSendUnitelMoneyDescriptor(icon), ExecuteSendUnitelMoney)

	// 2. Management & Queries Actions
	r.Register(GetGetChargeDescriptor(icon), ExecuteGetCharge)
	r.Register(GetListChargesDescriptor(icon), ExecuteListCharges)
	r.Register(GetRefundPaymentDescriptor(icon), ExecuteRefundPayment)
	r.Register(GetCancelPaymentDescriptor(icon), ExecuteCancelPayment)

	// 3. Webhook Triggers
	r.Register(GetOnPaymentSucceededDescriptor(icon), ExecuteAppyPayTrigger)
	r.Register(GetOnPaymentFailedDescriptor(icon), ExecuteAppyPayTrigger)
	r.Register(GetOnPaymentExpiredDescriptor(icon), ExecuteAppyPayTrigger)
	r.Register(GetOnPaymentCancelledDescriptor(icon), ExecuteAppyPayTrigger)
	r.Register(GetOnRefundProcessedDescriptor(icon), ExecuteAppyPayTrigger)
}
