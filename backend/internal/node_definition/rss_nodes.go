package node_definition

// ─── RSS / ATOM NODES ─────────────────────────────────────────────────────────
//
// Um feed é a via mais barata de ligar um site a um workflow: não exige
// credenciais nem uma API aprovada por terceiros. Para a imprensa angolana — a
// Angop e a Expansão, por exemplo — o RSS é o único canal de entrada automática
// de notícias que existe.
//
// Os dois nós partilham a mesma leitura e aceitam as duas famílias de feeds:
//
//	RSS 2.0   <rss><channel><item>      link no texto de <link>, guid em <guid>
//	Atom      <feed><entry>             link no atributo href, data em <updated>
//
// Ambos produzem a mesma forma de item — {title, link, description, publishedAt,
// guid} — para que o resto do workflow não tenha de saber de que formato veio o
// feed. Não há parser próprio de Atom: o XML_PARSE já resolve os prefixos de
// namespace e descarta as declarações xmlns, portanto <link href="..."> chega
// legível como atributo.
//
// O campo publishedAt mantém o formato original do feed: o RSS traz
// "Mon, 12 Oct 2026 08:30:00 +0100" e o Atom traz ISO-8601. Reescrever a data
// seria adivinhar o fuso do publicador.

const (
	rssRootCategoryID = "data_transformation"
	rssIntegrationID  = "rss_ops"
	rssGroupID        = "rss_actions"

	// O trigger vive no nível 0 dos triggers de aplicação, ao lado do da Airtable.
	rssTriggerRootCategoryID = "app_trigger"
	rssTriggerIntegrationID  = "rss_trigger"
	rssTriggerGroupID        = "rss_triggers"
)

// ─── RSS_READ ─────────────────────────────────────────────────────────────────

var RSSReadDescriptor = NodeDescriptor{
	Type:           "RSS_READ",
	DisplayName:    "Ler Feed RSS/Atom",
	Description:    "Lê um feed RSS 2.0 ou Atom e normaliza os dois formatos para a mesma forma de item: title, link, description, publishedAt e guid. O formato é detetado a partir do próprio documento, sem configuração.",
	Icon:           "rss",
	Category:       "transform",
	RootCategoryID: rssRootCategoryID,
	IntegrationID:  rssIntegrationID,
	GroupID:        rssGroupID,
	Tags:           []string{"rss", "atom", "feed", "notícias", "imprensa", "xml", "syndication", "converter"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "URL do Feed",
			Name:        "url",
			Type:        "string",
			Placeholder: "e.g. https://www.angop.ao/rss",
			Description: "Endereço do feed a ler. O pedido tem 15 segundos de limite e identifica-se como Autoyetu. Aceita expressões e templates. Fica sem efeito se preencher o campo 'XML do Feed'.",
		},
		{
			DisplayName: "XML do Feed",
			Name:        "value",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 5},
			Placeholder: "e.g. {{ $json.httpResponse.data }}",
			Description: "XML em bruto do feed, quando já o tem no workflow (por exemplo, veio de um nó HTTP). Tem precedência sobre o URL: se este campo estiver preenchido, não é feito nenhum pedido.",
		},
		{
			DisplayName: "Limite de Itens",
			Name:        "limit",
			Type:        "number",
			Default:     0,
			Description: "Número máximo de itens a devolver, a começar pelos primeiros do feed. Zero devolve o feed completo.",
		},
		variableNameProperty("rss", "items"),
	},
}

// ─── RSS_TRIGGER ──────────────────────────────────────────────────────────────

var RSSTriggerDescriptor = NodeDescriptor{
	Type:           "RSS_TRIGGER",
	DisplayName:    "RSS - Novo Item no Feed",
	Description:    "Verifica periodicamente um feed RSS 2.0 ou Atom e entrega os itens que ainda não viu. Com 'Apenas Itens Novos' ligado, cada item segue no workflow uma só vez, independentemente do número de verificações.",
	Icon:           "rss",
	Category:       "app_trigger",
	RootCategoryID: rssTriggerRootCategoryID,
	IntegrationID:  rssTriggerIntegrationID,
	GroupID:        rssTriggerGroupID,
	Tags:           []string{"rss", "atom", "feed", "trigger", "polling", "notícias", "imprensa"},
	Version:        1,
	IsTrigger:      true,
	TriggerType:    "polling",
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "URL do Feed",
			Name:        "url",
			Type:        "string",
			Required:    true,
			Placeholder: "e.g. https://www.angop.ao/rss",
			Description: "Endereço do feed a verificar. Aceita expressões e templates.",
		},
		{
			DisplayName: "Frequência de Verificação (Minutos)",
			Name:        "pollIntervalMinutes",
			Type:        "number",
			Default:     5,
			Description: "Intervalo entre verificações do feed. A imprensa angolana não publica com mais frequência do que isto; verificar de minuto a minuto só gasta pedidos.",
		},
		{
			DisplayName: "Limite de Itens por Verificação",
			Name:        "limit",
			Type:        "number",
			Default:     20,
			Description: "Número máximo de itens considerados em cada verificação, a começar pelos primeiros do feed, que são os mais recentes.",
		},
		{
			DisplayName: "Apenas Itens Novos",
			Name:        "onlyNewItems",
			Type:        "boolean",
			Default:     true,
			Description: "Quando ligado (por omissão), cada item é entregue uma só vez: os já vistos em verificações anteriores são descartados. Um item sem guid nem link não é rastreável e conta sempre como novo. Desligue para receber o feed inteiro a cada verificação.",
		},
		variableNameProperty("rssFeed", "items"),
	},
}
