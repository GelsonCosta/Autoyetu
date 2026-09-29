package node_definition

// outputShapeDocumented lists the node types whose published output shape the copilot is told about
// explicitly, in the system prompt's "PUBLISHED VALUE SHAPES" section.
//
// Everything else — every integration action node — publishes whatever its provider returned, and
// the convention is not shared: AppyPay and Slack hand over the provider's raw response, Notion and
// Airtable wrap theirs as {"status", "data"}, Shopify builds its own flat fields. Nothing declares
// which, so a path deeper than the root on one of those nodes cannot be verified by anybody, and it
// is reported as such instead of being silently accepted.
//
// Keep in sync with the prompt: TestDocumentedShapesMatchThePrompt fails if a type listed here is
// not named in the prompt text.
var outputShapeDocumented = map[string]bool{
	"CODE":            true,
	"CUSTOM_CODE":     true,
	"HTTP_REQUEST":    true,
	"AI_AGENT":        true,
	"WEBHOOK_TRIGGER": true,
	"MANUAL_TRIGGER":  true,
	// FILTER publica o contexto com o array filtrado no próprio arrayPath e os itens reprovados
	// numa chave irmã "_discarded". Sem esta entrada, o validador marcava como não verificável
	// justamente o caminho que o prompt documenta — e o modelo era avisado por acertar.
	"FILTER": true,
}

// DocumentsOutputShape reports whether the shape a node type publishes is documented to the copilot.
func DocumentsOutputShape(nodeType string) bool {
	return outputShapeDocumented[nodeType]
}

// DocumentedOutputShapeTypes returns the documented types, for the prompt/diagnostics.
func DocumentedOutputShapeTypes() []string {
	types := make([]string, 0, len(outputShapeDocumented))
	for nodeType := range outputShapeDocumented {
		types = append(types, nodeType)
	}
	return types
}
