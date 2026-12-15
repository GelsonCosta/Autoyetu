package banzami

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registra todos os nós da Banzami no registry central.
// Os webhooks da Banzami (cabeçalho 'banza-signature', HMAC) são verificados com o nó nativo CRYPTO_HMAC.
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = banzamiIconDefault
	}

	r.Register(GetCreateTransactionDescriptor(icon), ExecuteCreateTransaction)
	r.Register(GetGetTransactionDescriptor(icon), ExecuteGetTransaction)
	r.Register(GetRefundDescriptor(icon), ExecuteRefund)
	r.Register(GetCreatePaymentLinkDescriptor(icon), ExecuteCreatePaymentLink)
}
