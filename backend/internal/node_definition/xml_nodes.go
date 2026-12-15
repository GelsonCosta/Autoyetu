package node_definition

// ─── XML NODES ────────────────────────────────────────────────────────────────
//
// Conversão entre XML e objetos JSON. XML continua a aparecer muito em integrações
// reais: SOAP (banca e administração pública), EDI, feeds RSS/Atom e os ficheiros
// SAF-T da AGT. Sem estes nós, qualquer um desses casos obriga a um nó Code.
//
// A convenção de mapeamento é fixa e está documentada nas descrições dos campos,
// porque é o contrato em que o workflow se apoia:
//
//	<fatura id="FT 2026/1"><cliente>João</cliente></fatura>
//	  → { "fatura": { "@id": "FT 2026/1", "cliente": "João" } }
//
// Atributos levam o prefixo "@", o texto que acompanha atributos ou filhos vai para
// "#text", e elementos irmãos com o mesmo nome tornam-se um array.

const (
	xmlRootCategoryID = "data_transformation"
	xmlIntegrationID  = "xml_ops"
	xmlGroupID        = "xml_actions"
)

// ─── XML_PARSE ────────────────────────────────────────────────────────────────

var XMLParseDescriptor = NodeDescriptor{
	Type:           "XML_PARSE",
	DisplayName:    "Parse XML",
	Description:    "Converte um documento XML num objeto JSON. Atributos levam o prefixo '@', o texto misturado com atributos vai para '#text', e elementos irmãos com o mesmo nome tornam-se um array. Prefixos de namespace são resolvidos e as declarações xmlns descartadas, para que os nomes fiquem limpos (uma resposta SOAP expõe 'Envelope', não 'soap:Envelope').",
	Icon:           "code-xml",
	Category:       "transform",
	RootCategoryID: xmlRootCategoryID,
	IntegrationID:  xmlIntegrationID,
	GroupID:        xmlGroupID,
	Tags:           []string{"xml", "parse", "soap", "edi", "rss", "converter", "json", "saft"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "XML",
			Name:        "value",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 5},
			Required:    true,
			Placeholder: "e.g. {{ $json.httpResponse.data }}",
			Description: "Documento XML a interpretar. Aceita expressões e templates. Se já vier como objeto, não uses este nó.",
		},
		{
			DisplayName: "Include Attributes",
			Name:        "includeAttributes",
			Type:        "boolean",
			Default:     true,
			Description: "Quando desligado, os atributos são descartados e ficam apenas os elementos e o texto. Útil para respostas SOAP, onde os atributos costumam ser ruído de namespace.",
		},
		variableNameProperty("xml", "data"),
	},
}

// ─── XML_BUILD ────────────────────────────────────────────────────────────────

var XMLBuildDescriptor = NodeDescriptor{
	Type:           "XML_BUILD",
	DisplayName:    "Build XML",
	Description:    "Converte um objeto JSON num documento XML, aplicando a convenção inversa: chaves com prefixo '@' tornam-se atributos, '#text' torna-se o texto do elemento e arrays tornam-se elementos repetidos.",
	Icon:           "file-code",
	Category:       "transform",
	RootCategoryID: xmlRootCategoryID,
	IntegrationID:  xmlIntegrationID,
	GroupID:        xmlGroupID,
	Tags:           []string{"xml", "build", "gerar", "soap", "edi", "converter", "serializar", "saft"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Input Path",
			Name:        "inputPath",
			Type:        "string",
			Required:    true,
			Placeholder: "e.g. fatura.data",
			Description: "Caminho do objeto a converter, dentro do contexto do workflow (sem chavetas). Se o objeto tiver uma única chave de topo, essa chave é usada como elemento raiz.",
		},
		{
			DisplayName: "Root Element",
			Name:        "rootElement",
			Type:        "string",
			Placeholder: "e.g. Invoice",
			Description: "Nome do elemento raiz. Se ficar vazio, é inferido a partir da única chave de topo do objeto; se houver várias, usa-se 'root'.",
		},
		{
			DisplayName: "Include XML Declaration",
			Name:        "declaration",
			Type:        "boolean",
			Default:     true,
			Description: "Escreve o cabeçalho <?xml version=\"1.0\" encoding=\"UTF-8\"?>. Desliga-o para embutir o XML dentro de outro documento ou de um envelope SOAP.",
		},
		{
			DisplayName: "Pretty Print",
			Name:        "pretty",
			Type:        "boolean",
			Default:     true,
			Description: "Indenta o resultado para leitura humana. Desliga-o quando o XML for assinado ou comparado por hash, onde os espaços em branco contam.",
		},
		variableNameProperty("xml", "xml"),
	},
}
