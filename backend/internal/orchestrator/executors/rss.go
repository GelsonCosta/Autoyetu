package executors

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
)

// Leitura de feeds RSS 2.0 e Atom sobre o parseXMLDocument já existente:
//
//	RSS 2.0  <rss><channel><item>   link no texto de <link>, data em <pubDate>
//	Atom     <feed><entry>          link no atributo href, data em <updated>
//
// Os dois formatos saem daqui na mesma forma de item — {title, link, description,
// publishedAt, guid} — para que o workflow a jusante não tenha de saber de onde
// veio o feed. O Atom não precisa de parser próprio porque o parseXMLDocument
// resolve os prefixos de namespace e descarta as declarações xmlns: um
// <link href="..."/> chega com o href legível como atributo.
//
// publishedAt mantém o formato original do feed (RFC-822 no RSS, ISO-8601 no
// Atom). Converter a data seria adivinhar o fuso do publicador e perder a
// informação de origem.

const (
	// rssHTTPTimeout é o mesmo teto das restantes integrações: um feed que não
	// responde em 15 segundos não deve segurar um workflow.
	rssHTTPTimeout = 15 * time.Second
	rssUserAgent   = "Autoyetu-Integration/1.0"

	// rssMaxFeedBytes trava um feed patológico antes de o carregar todo para
	// memória. Cinco megabytes dão para dezenas de milhares de itens.
	rssMaxFeedBytes = 5 << 20
)

// rssHTTPClient é o cliente dos dois nós. É uma variável para que os testes
// possam substituir o transporte e servir feeds fixos, sem sair para a rede.
var rssHTTPClient = &http.Client{Timeout: rssHTTPTimeout}

// rssTriggerStatePrefix identifica o estado do trigger no contexto, com uma chave
// por nó — o mesmo padrão do LOOP_OVER_ITEMS — para que dois triggers do mesmo
// workflow não partilhem a lista de itens já vistos.
const rssTriggerStatePrefix = "__rssTriggerState_"

// rssTriggerMaxSeen limita a lista de itens vistos. Um feed verificado durante
// meses juntaria ids sem fim a um contexto que é guardado a cada execução.
const rssTriggerMaxSeen = 500

// ─── FORMA NORMALIZADA ────────────────────────────────────────────────────────

// rssFeed é o resultado da leitura de um feed, já independente do formato.
type rssFeed struct {
	title string
	link  string
	items []map[string]any
}

// ─── RSS_READ ─────────────────────────────────────────────────────────────────

func RSSReadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	document, err := rssDocument(ctx, params)
	if err != nil {
		return nil, err
	}

	feed, err := rssParseFeed(document)
	if err != nil {
		return nil, err
	}

	varName := maputil.GetString(params.Data, "variableName", "rss")
	if varName == "" {
		varName = "rss"
	}

	items := rssLimitItems(feed.items, maputil.GetInt(params.Data, "limit", 0))

	return setPathInContext(map[string]any{}, varName, rssOutput(feed, items)), nil
}

// rssDocument devolve o XML do feed: o que estiver no campo 'value', quando
// existe, senão o que o URL devolver. As duas vias permitem reaproveitar um feed
// que já chegou ao workflow por outro nó, sem o pedir outra vez.
func rssDocument(ctx context.Context, params orchestrator.ExecutorParams) ([]byte, error) {
	if raw := strings.TrimSpace(renderNodeString(params.Data, "value", params.Context)); raw != "" {
		return []byte(raw), nil
	}

	url := strings.TrimSpace(renderNodeString(params.Data, "url", params.Context))
	if url == "" {
		return nil, fmt.Errorf("indique o URL do feed ou o XML em bruto")
	}

	return rssFetch(ctx, url)
}

// rssFetch descarrega o feed.
func rssFetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("URL do feed inválido: %w", err)
	}
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml;q=0.9, */*;q=0.5")
	req.Header.Set("User-Agent", rssUserAgent)

	resp, err := rssHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao pedir o feed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("o feed respondeu HTTP %d (%s)", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, rssMaxFeedBytes+1))
	if err != nil {
		return nil, fmt.Errorf("falha ao ler o feed: %w", err)
	}
	if len(body) > rssMaxFeedBytes {
		return nil, fmt.Errorf("o feed excede %d MB; aponte para uma versão mais curta ou paginada", rssMaxFeedBytes>>20)
	}

	return body, nil
}

// ─── LEITURA ──────────────────────────────────────────────────────────────────

// rssParseFeed lê o documento com o parser XML do projeto e normaliza os itens.
func rssParseFeed(document []byte) (*rssFeed, error) {
	parsed, rootName, err := parseXMLDocument(document, true)
	if err != nil {
		return nil, err
	}

	root, ok := parsed[rootName].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("o documento XML não parece ser um feed: <%s> não tem elementos", rootName)
	}

	feed := &rssFeed{}

	// Atom: a raiz é <feed> e cada entrada é <entry>.
	if strings.EqualFold(rootName, "feed") {
		feed.title = rssElementText(root["title"])
		feed.link = rssAtomLink(root["link"])
		for _, entry := range rssElements(root["entry"]) {
			feed.items = append(feed.items, rssAtomItem(entry))
		}
		return feed, nil
	}

	// RSS 2.0: <rss><channel><item>. No RSS 1.0 (RDF) o <channel> e os <item> são
	// irmãos, por isso os itens procuram-se primeiro dentro do canal e depois na
	// raiz. Ler um mapa nil é seguro em Go, e é o que permite tratar aqui o caso
	// do feed sem <channel>.
	channel, hasChannel := root["channel"].(map[string]any)
	if hasChannel {
		feed.title = rssElementText(channel["title"])
		feed.link = rssElementText(channel["link"])
	}

	items := rssElements(channel["item"])
	if len(items) == 0 {
		items = rssElements(root["item"])
	}

	if !hasChannel && len(items) == 0 {
		return nil, fmt.Errorf("o documento XML não parece ser um feed RSS ou Atom: o elemento raiz é <%s>", rootName)
	}

	for _, item := range items {
		feed.items = append(feed.items, rssItem(item))
	}

	return feed, nil
}

// rssItem normaliza um <item> do RSS 2.0.
func rssItem(element map[string]any) map[string]any {
	return map[string]any{
		"title":       rssElementText(element["title"]),
		"link":        rssElementText(element["link"]),
		"description": rssElementText(element["description"]),
		"publishedAt": rssElementText(element["pubDate"]),
		"guid":        rssElementText(element["guid"]),
	}
}

// rssAtomItem normaliza um <entry> do Atom para a mesma forma do item de RSS.
func rssAtomItem(element map[string]any) map[string]any {
	publishedAt := rssElementText(element["updated"])
	if publishedAt == "" {
		publishedAt = rssElementText(element["published"])
	}

	description := rssElementText(element["summary"])
	if description == "" {
		description = rssElementText(element["content"])
	}

	return map[string]any{
		"title":       rssElementText(element["title"]),
		"link":        rssAtomLink(element["link"]),
		"description": description,
		"publishedAt": publishedAt,
		"guid":        rssElementText(element["id"]),
	}
}

// rssElementText reduz um campo do parser XML a texto. Um elemento só com texto
// chega como string simples, mas um elemento com atributos — <guid
// isPermaLink="false">, <title type="html"> — chega como mapa com "#text".
func rssElementText(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	case map[string]any:
		return strings.TrimSpace(scalarToString(typed[xmlTextKey]))
	default:
		return strings.TrimSpace(scalarToString(value))
	}
}

// rssElements normaliza um filho do parser XML numa lista de elementos: um
// elemento isolado, vários irmãos com o mesmo nome (que o parser já entrega como
// array), ou texto solto — que num <item> sem filhos é o próprio conteúdo, e
// descartá-lo perderia a entrada em silêncio.
func rssElements(value any) []map[string]any {
	switch typed := value.(type) {
	case map[string]any:
		return []map[string]any{typed}
	case []any:
		elements := make([]map[string]any, 0, len(typed))
		for _, element := range typed {
			elements = append(elements, rssElements(element)...)
		}
		return elements
	case string:
		if text := strings.TrimSpace(typed); text != "" {
			return []map[string]any{{"description": text}}
		}
		return nil
	default:
		return nil
	}
}

// rssAtomLink escolhe o URL do <link> do Atom. Um feed traz normalmente vários
// (self, alternate, edit) e o que interessa é o alternate — o que não traz rel ou
// o traz como "alternate"; os outros ficam como último recurso.
func rssAtomLink(value any) string {
	// Alguns feeds escrevem o URL no texto do elemento em vez do atributo href.
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text)
	}

	fallback := ""
	for _, link := range rssElements(value) {
		href := rssElementText(link["@href"])
		if href == "" {
			continue
		}
		rel := rssElementText(link["@rel"])
		if rel == "" || strings.EqualFold(rel, "alternate") {
			return href
		}
		if fallback == "" {
			fallback = href
		}
	}

	return fallback
}

// ─── SAÍDA ────────────────────────────────────────────────────────────────────

// rssLimitItems aplica o limite configurado. Zero ou negativo significa o feed
// completo.
func rssLimitItems(items []map[string]any, limit int) []map[string]any {
	if limit <= 0 || limit >= len(items) {
		return items
	}
	return items[:limit]
}

// rssOutput é a forma de saída partilhada pelos dois nós. A lista é sempre
// materializada — um feed vazio devolve [], não null — para que um nó a jusante
// possa iterar sem uma verificação de nulo.
func rssOutput(feed *rssFeed, items []map[string]any) map[string]any {
	list := make([]any, 0, len(items))
	for _, item := range items {
		list = append(list, item)
	}

	return map[string]any{
		"items":     list,
		"count":     len(list),
		"feedTitle": feed.title,
		"feedLink":  feed.link,
	}
}

// ─── RSS_TRIGGER ──────────────────────────────────────────────────────────────

func RSSTriggerExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	url := strings.TrimSpace(renderNodeString(params.Data, "url", params.Context))
	if url == "" {
		return nil, fmt.Errorf("o URL do feed é obrigatório")
	}

	document, err := rssFetch(ctx, url)
	if err != nil {
		return nil, err
	}

	feed, err := rssParseFeed(document)
	if err != nil {
		return nil, err
	}

	varName := maputil.GetString(params.Data, "variableName", "rssFeed")
	if varName == "" {
		varName = "rssFeed"
	}

	// O limite recorta primeiro, para que a janela sejam sempre os itens mais
	// recentes do feed; a deduplicação decide depois o que é novidade.
	items := rssLimitItems(feed.items, maputil.GetInt(params.Data, "limit", 20))

	onlyNew := true
	if _, present := params.Data["onlyNewItems"]; present {
		onlyNew = maputil.GetBool(params.Data, "onlyNewItems", true)
	}

	// Os itens já entregues vivem no contexto, sob uma chave derivada do NodeID.
	// A lista mantém a ordem de descoberta para que a poda deite fora os mais
	// antigos e não uma fatia arbitrária.
	stateKey := rssTriggerStatePrefix + params.NodeID
	seenOrder := rssSeenIDs(params.Context[stateKey])
	seen := make(map[string]bool, len(seenOrder))
	for _, id := range seenOrder {
		seen[id] = true
	}

	selected := items
	if onlyNew {
		selected = make([]map[string]any, 0, len(items))
	}

	for _, item := range items {
		id := rssItemID(item)
		known := id != "" && seen[id]

		if onlyNew {
			if known {
				continue
			}
			selected = append(selected, item)
		}

		// Um item sem guid nem link não é rastreável — passa sempre e não entra
		// no estado, onde só faria ruído.
		if id != "" && !known {
			seen[id] = true
			seenOrder = append(seenOrder, id)
		}
	}

	if len(seenOrder) > rssTriggerMaxSeen {
		seenOrder = seenOrder[len(seenOrder)-rssTriggerMaxSeen:]
	}

	return orchestrator.WorkflowContext{
		varName:  rssOutput(feed, selected),
		stateKey: map[string]any{"seen": seenOrder},
	}, nil
}

// rssItemID é a identidade do item entre verificações: o guid quando o feed o
// fornece, senão o link. Devolve vazio quando não há nenhum dos dois.
func rssItemID(item map[string]any) string {
	if guid := maputil.GetString(item, "guid", ""); guid != "" {
		return guid
	}
	return maputil.GetString(item, "link", "")
}

// rssSeenIDs lê a lista de ids guardada no contexto. Aceita []string tal como
// ficou em memória e []any, que é a forma que regressa depois de o contexto
// passar pelo JSON de uma execução gravada.
func rssSeenIDs(state any) []string {
	stateMap, ok := state.(map[string]any)
	if !ok {
		return nil
	}

	switch typed := stateMap["seen"].(type) {
	case []string:
		return typed
	case []any:
		ids := make([]string, 0, len(typed))
		for _, id := range typed {
			if text, ok := id.(string); ok {
				ids = append(ids, text)
			}
		}
		return ids
	default:
		return nil
	}
}
