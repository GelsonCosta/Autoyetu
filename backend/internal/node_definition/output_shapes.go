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

	// As primitivas de crypto publicam um objeto de forma fixa, definida pelo próprio nó. São o
	// oposto de um nó de integração: não há resposta de fornecedor para embrulhar de maneiras
	// diferentes. Documentá-las é o que permite ao copilot escrever "{{ hmac.valid }}" numa
	// condição — que é o uso normal destes nós — em vez de mandar extrair o campo com um nó Code.
	"CRYPTO_HASH":       true,
	"CRYPTO_HMAC":       true,
	"CRYPTO_JWT_SIGN":   true,
	"CRYPTO_JWT_VERIFY": true,

	// XML_BUILD publica um envelope fixo. XML_PARSE também, mas o conteúdo de "data" vem do
	// documento lido e não do nó: quem o documenta tem de dizer isso ao modelo, ou passa a
	// existir uma forma declarada que ninguém pode verificar — exatamente a troca que esta
	// lista existe para impedir.
	"XML_PARSE": true,
	"XML_BUILD": true,

	// Família de ficheiros e dados. Todas publicam um envelope fixo definido pelo próprio nó.
	"CSV_PARSE":      true,
	"CSV_BUILD":      true,
	"XLSX_READ":      true,
	"XLSX_BUILD":     true,
	"PDF_GENERATE":   true,
	"RSS_READ":       true,
	"RSS_TRIGGER":    true,
	"SFTP_LIST":      true,
	"SFTP_DOWNLOAD":  true,
	"SFTP_UPLOAD":    true,
	"FTP_LIST":       true,
	"FTP_DOWNLOAD":   true,
	"FTP_UPLOAD":     true,
	"NO_OP":          true,
	"STOP_AND_ERROR": true,
	"SPLIT_OUT":      true,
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
