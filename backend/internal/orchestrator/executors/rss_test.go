package executors

import (
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// ─── FEEDS DE TESTE ───────────────────────────────────────────────────────────
//
// Os dois feeds descrevem exatamente o mesmo conteúdo, um em RSS 2.0 e outro em
// Atom: é isso que permite afirmar que a normalização dá a mesma forma de item.
// Mexer num obriga a mexer no outro.

const rssSampleRSS2 = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Angop - Economia</title>
    <link>https://www.angop.ao/economia</link>
    <description>Notícias de economia de Angola</description>
    <item>
      <title>Kwanza fecha estável face ao dólar</title>
      <link>https://www.angop.ao/noticia/1</link>
      <description>O kwanza fechou a sessão estável.</description>
      <pubDate>Mon, 12 Oct 2026 08:30:00 +0100</pubDate>
      <guid isPermaLink="false">angop-1</guid>
    </item>
    <item>
      <title>Banca cresce 12% no crédito à economia</title>
      <link>https://www.angop.ao/noticia/2</link>
      <description>O crédito à economia subiu no trimestre.</description>
      <pubDate>Mon, 12 Oct 2026 07:10:00 +0100</pubDate>
      <guid isPermaLink="false">angop-2</guid>
    </item>
    <item>
      <title>Preço do café sobe no Amboim</title>
      <link>https://www.angop.ao/noticia/3</link>
      <description>Os produtores esperam melhor campanha.</description>
      <pubDate>Sun, 11 Oct 2026 19:45:00 +0100</pubDate>
      <guid isPermaLink="false">angop-3</guid>
    </item>
  </channel>
</rss>`

const rssSampleAtom = `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Angop - Economia</title>
  <link href="https://www.angop.ao/atom.xml" rel="self"/>
  <link href="https://www.angop.ao/economia" rel="alternate"/>
  <updated>2026-10-12T08:30:00+01:00</updated>
  <entry>
    <title type="text">Kwanza fecha estável face ao dólar</title>
    <link href="https://www.angop.ao/noticia/1" rel="alternate"/>
    <id>angop-1</id>
    <updated>2026-10-12T08:30:00+01:00</updated>
    <summary>O kwanza fechou a sessão estável.</summary>
  </entry>
  <entry>
    <title type="text">Banca cresce 12% no crédito à economia</title>
    <link href="https://www.angop.ao/noticia/2" rel="alternate"/>
    <id>angop-2</id>
    <updated>2026-10-12T07:10:00+01:00</updated>
    <summary>O crédito à economia subiu no trimestre.</summary>
  </entry>
  <entry>
    <title type="text">Preço do café sobe no Amboim</title>
    <link href="https://www.angop.ao/noticia/3" rel="alternate"/>
    <id>angop-3</id>
    <updated>2026-10-11T19:45:00+01:00</updated>
    <summary>Os produtores esperam melhor campanha.</summary>
  </entry>
</feed>`

// Um feed com um só item: o parser entrega os irmãos repetidos como array, mas um
// item isolado chega como objeto — que não pode escapar como se fosse a lista.
const rssSingleItemRSS2 = `<rss version="2.0"><channel>
  <title>Expansão - Última hora</title>
  <link>https://expansao.co.ao/</link>
  <item>
    <title>Único</title>
    <link>https://expansao.co.ao/1</link>
    <description>Sem guid: a identidade passa a ser o link.</description>
  </item>
</channel></rss>`

// Item novo à cabeça do feed da Angop, usado para provar que só a novidade passa.
const rssNewItemRSS2 = `<item>
      <title>Novo: Angola no Fórum de Investimento</title>
      <link>https://www.angop.ao/noticia/4</link>
      <description>Notícia publicada depois da última verificação.</description>
      <pubDate>Mon, 12 Oct 2026 09:00:00 +0100</pubDate>
      <guid isPermaLink="false">angop-4</guid>
    </item>`

// rssItemShape é o contrato da normalização, por ordem alfabética. Os dois
// formatos têm de o cumprir à risca: é isto que permite tratar um feed Atom com o
// mesmo workflow que trata um RSS.
var rssItemShape = []string{"description", "guid", "link", "publishedAt", "title"}

// ─── APOIO ────────────────────────────────────────────────────────────────────

// rssStubTransport serve um feed fixo no lugar da rede.
type rssStubTransport struct {
	status   int
	body     string
	requests []*http.Request
}

func (s *rssStubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	s.requests = append(s.requests, req)

	status := s.status
	if status == 0 {
		status = http.StatusOK
	}

	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header:     http.Header{"Content-Type": []string{"application/rss+xml; charset=utf-8"}},
		Body:       io.NopCloser(strings.NewReader(s.body)),
		Request:    req,
	}, nil
}

func (s *rssStubTransport) lastRequest(t *testing.T) *http.Request {
	t.Helper()
	if len(s.requests) == 0 {
		t.Fatal("nenhum pedido HTTP chegou ao transporte")
	}
	return s.requests[len(s.requests)-1]
}

// rssServeFeed troca o transporte do cliente HTTP dos nós RSS por um que devolve
// o feed indicado. Nenhum teste toca na rede; o transporte original é reposto no
// fim.
func rssServeFeed(t *testing.T, body string) *rssStubTransport {
	t.Helper()

	transport := &rssStubTransport{body: body}
	original := rssHTTPClient.Transport
	rssHTTPClient.Transport = transport
	t.Cleanup(func() { rssHTTPClient.Transport = original })

	return transport
}

// rssPollOnce corre o trigger uma vez e devolve o contexto fundido com o da
// verificação anterior, como faz o motor a cada nó. É assim que o estado dos
// itens vistos sobrevive de uma execução para a seguinte.
func rssPollOnce(t *testing.T, ctx orchestrator.WorkflowContext, nodeID string, data map[string]any) orchestrator.WorkflowContext {
	t.Helper()

	out, err := RSSTriggerExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID:  nodeID,
		Context: ctx,
		Data:    data,
	})
	if err != nil {
		t.Fatalf("o trigger devolveu erro: %v", err)
	}

	merged := orchestrator.WorkflowContext{}
	maps.Copy(merged, ctx)
	maps.Copy(merged, out)
	return merged
}

// rssItemsExtrai a lista de itens da saída de um nó.
func rssItems(t *testing.T, out map[string]any) []map[string]any {
	t.Helper()

	raw, ok := out["items"].([]any)
	if !ok {
		t.Fatalf("'items' devia ser uma lista, veio %T", out["items"])
	}

	items := make([]map[string]any, 0, len(raw))
	for _, entry := range raw {
		item, ok := entry.(map[string]any)
		if !ok {
			t.Fatalf("cada item devia ser um objeto, veio %T", entry)
		}
		items = append(items, item)
	}
	return items
}

// ─── RSS_READ ─────────────────────────────────────────────────────────────────

// O teste que mais importa: o mesmo conteúdo em RSS 2.0 e em Atom tem de sair na
// mesma forma, campo a campo.
func TestRSSReadNormalizesRSS2AndAtomToTheSameItemShape(t *testing.T) {
	fromRSS := runNode(t, RSSReadExecutor, "rss", map[string]any{"value": rssSampleRSS2}, nil)
	fromAtom := runNode(t, RSSReadExecutor, "rss", map[string]any{"value": rssSampleAtom}, nil)

	if fromRSS["count"] != 3 || fromAtom["count"] != 3 {
		t.Fatalf("esperava 3 itens nos dois formatos, vieram %v e %v", fromRSS["count"], fromAtom["count"])
	}

	if fromRSS["feedTitle"] != "Angop - Economia" {
		t.Errorf("título do feed errado: %v", fromRSS["feedTitle"])
	}
	// No fixture Atom o <link rel="self"> vem primeiro de propósito: o feedLink
	// tem de ser o alternate, e não o primeiro href que aparece.
	if fromAtom["feedTitle"] != fromRSS["feedTitle"] || fromAtom["feedLink"] != "https://www.angop.ao/economia" {
		t.Errorf("metadados do feed Atom errados: título=%v link=%v", fromAtom["feedTitle"], fromAtom["feedLink"])
	}

	rssList := rssItems(t, fromRSS)
	atomList := rssItems(t, fromAtom)

	if len(rssList) != len(atomList) {
		t.Fatalf("número de itens diferente: %d em RSS, %d em Atom", len(rssList), len(atomList))
	}

	for i := range rssList {
		rssItem, atomItem := rssList[i], atomList[i]

		for _, item := range []map[string]any{rssItem, atomItem} {
			if got := strings.Join(sortedMapKeys(item), ","); got != strings.Join(rssItemShape, ",") {
				t.Errorf("item %d com campos %q, esperava %q", i, got, strings.Join(rssItemShape, ","))
			}
		}

		for _, field := range []string{"title", "link", "description", "guid"} {
			if rssItem[field] != atomItem[field] {
				t.Errorf("item %d: campo %q diverge entre formatos: RSS=%v Atom=%v",
					i, field, rssItem[field], atomItem[field])
			}
		}

		// A data fica no formato do feed que a publicou (RFC-822 no RSS, ISO-8601
		// no Atom): normalizá-la seria adivinhar o fuso do publicador.
		if rssItem["publishedAt"] == "" || atomItem["publishedAt"] == "" {
			t.Errorf("item %d sem data: RSS=%v Atom=%v", i, rssItem["publishedAt"], atomItem["publishedAt"])
		}
	}

	// O guid do RSS traz o atributo isPermaLink e chega como mapa com "#text": o
	// valor tem de ser o texto, não o objeto.
	if rssList[0]["guid"] != "angop-1" {
		t.Errorf("guid com atributo mal lido: %v", rssList[0]["guid"])
	}
}

func TestRSSReadLimitCutsItems(t *testing.T) {
	two := runNode(t, RSSReadExecutor, "rss", map[string]any{
		"value": rssSampleRSS2,
		"limit": float64(2),
	}, nil)

	if two["count"] != 2 {
		t.Errorf("limit=2 devia devolver 2 itens, devolveu %v", two["count"])
	}
	items := rssItems(t, two)
	if items[0]["title"] != "Kwanza fecha estável face ao dólar" {
		t.Errorf("o limite devia cortar pelo fim e manter a ordem do feed: %v", items[0]["title"])
	}

	// Zero significa o feed completo, e um limite maior do que o feed não inventa itens.
	for _, limit := range []float64{0, 99} {
		out := runNode(t, RSSReadExecutor, "rss", map[string]any{
			"value": rssSampleRSS2,
			"limit": limit,
		}, nil)
		if out["count"] != 3 {
			t.Errorf("limit=%v devia devolver os 3 itens do feed, devolveu %v", limit, out["count"])
		}
	}
}

func TestRSSReadSingleItemIsStillAList(t *testing.T) {
	out := runNode(t, RSSReadExecutor, "rss", map[string]any{"value": rssSingleItemRSS2}, nil)

	if out["count"] != 1 {
		t.Fatalf("esperava 1 item, vieram %v", out["count"])
	}
	items := rssItems(t, out)
	if items[0]["title"] != "Único" {
		t.Errorf("item mal lido: %v", items[0])
	}
	if out["feedTitle"] != "Expansão - Última hora" {
		t.Errorf("título do feed errado: %v", out["feedTitle"])
	}
}

// Um feed sem itens devolve uma lista vazia, não null: um nó a jusante tem de
// poder iterar sem verificar se o campo existe.
func TestRSSReadEmptyFeedIsAnEmptyList(t *testing.T) {
	out := runNode(t, RSSReadExecutor, "rss", map[string]any{
		"value": `<rss version="2.0"><channel><title>Sem novidades</title><link>https://exemplo.ao/</link></channel></rss>`,
	}, nil)

	if out["count"] != 0 {
		t.Errorf("um feed vazio devia dar count 0, deu %v", out["count"])
	}
	if items, ok := out["items"].([]any); !ok || len(items) != 0 {
		t.Errorf("'items' devia ser uma lista vazia, veio %T com %v", out["items"], out["items"])
	}
}

func TestRSSReadFetchesURL(t *testing.T) {
	transport := rssServeFeed(t, rssSampleRSS2)

	out := runNode(t, RSSReadExecutor, "rss", map[string]any{"url": "https://www.angop.ao/rss"}, nil)

	if out["count"] != 3 {
		t.Fatalf("esperava os 3 itens do feed servido, vieram %v", out["count"])
	}

	req := transport.lastRequest(t)
	if got := req.Header.Get("User-Agent"); got != "Autoyetu-Integration/1.0" {
		t.Errorf("User-Agent errado: %q", got)
	}
	if accept := req.Header.Get("Accept"); !strings.Contains(accept, "application/rss+xml") {
		t.Errorf("o pedido devia anunciar que aceita feeds: %q", accept)
	}
}

// O URL vem, como todos os campos, do contexto do workflow.
func TestRSSReadRendersURLTemplate(t *testing.T) {
	rssServeFeed(t, rssSampleAtom)
	ctx := orchestrator.WorkflowContext{"json": map[string]any{"feedUrl": "https://www.angop.ao/atom"}}

	out := runNode(t, RSSReadExecutor, "rss", map[string]any{"url": "{{ $json.feedUrl }}"}, ctx)

	if out["count"] != 3 {
		t.Errorf("o URL não foi resolvido a partir do contexto: %v", out)
	}
}

// O XML já no workflow tem precedência sobre o URL: não se pede outra vez o que
// já cá está.
func TestRSSReadPrefersInlineXMLOverURL(t *testing.T) {
	transport := rssServeFeed(t, `<rss><channel><title>Não devia ser pedido</title></channel></rss>`)

	out := runNode(t, RSSReadExecutor, "rss", map[string]any{
		"value": rssSampleRSS2,
		"url":   "https://www.angop.ao/rss",
	}, nil)

	if out["count"] != 3 {
		t.Errorf("o XML em bruto devia ter precedência: %v", out["count"])
	}
	if len(transport.requests) != 0 {
		t.Errorf("não devia ter havido pedido HTTP, houve %d", len(transport.requests))
	}
}

func TestRSSReadRejectsMissingInputAndNonFeed(t *testing.T) {
	// Sem URL e sem XML não há nada para ler.
	runNodeErr(t, RSSReadExecutor, map[string]any{})

	// XML bem formado mas que não é um feed.
	runNodeErr(t, RSSReadExecutor, map[string]any{"value": `<config><nome>produção</nome></config>`})

	// Nem sequer é XML: o erro do parser tem de subir, não devolver zero itens.
	runNodeErr(t, RSSReadExecutor, map[string]any{"value": `isto não é um feed`})
}

func TestRSSReadFailsOnHTTPError(t *testing.T) {
	transport := rssServeFeed(t, "erro interno")
	transport.status = http.StatusInternalServerError

	runNodeErr(t, RSSReadExecutor, map[string]any{"url": "https://www.angop.ao/rss"})
}

// ─── RSS_TRIGGER ──────────────────────────────────────────────────────────────

// A razão de existir do trigger: correr duas vezes sobre o mesmo feed não pode
// voltar a entregar o que já foi entregue.
func TestRSSTriggerEmitsEachItemOnlyOnce(t *testing.T) {
	transport := rssServeFeed(t, rssSampleRSS2)
	data := map[string]any{"url": "https://www.angop.ao/rss"}

	first := rssPollOnce(t, nil, "trigger-1", data)
	firstOut := first["rssFeed"].(map[string]any)
	if firstOut["count"] != 3 {
		t.Fatalf("a primeira verificação devia entregar os 3 itens, entregou %v", firstOut["count"])
	}

	second := rssPollOnce(t, first, "trigger-1", data)
	secondOut := second["rssFeed"].(map[string]any)
	if secondOut["count"] != 0 {
		t.Errorf("a segunda verificação repetiu %v itens", secondOut["count"])
	}

	// Chega um item novo à cabeça do feed: só ele deve seguir.
	transport.body = strings.Replace(rssSampleRSS2, "<item>", rssNewItemRSS2+"\n    <item>", 1)

	third := rssPollOnce(t, second, "trigger-1", data)
	thirdOut := third["rssFeed"].(map[string]any)
	if thirdOut["count"] != 1 {
		t.Fatalf("esperava só o item novo, vieram %v", thirdOut["count"])
	}
	if item := rssItems(t, thirdOut)[0]; item["guid"] != "angop-4" {
		t.Errorf("o item entregue devia ser o novo: %v", item)
	}
}

// Sem guid, a identidade do item é o link — é o caso do feed da Expansão.
func TestRSSTriggerFallsBackToLinkAsIdentity(t *testing.T) {
	rssServeFeed(t, rssSingleItemRSS2)
	data := map[string]any{"url": "https://expansao.co.ao/rss"}

	first := rssPollOnce(t, nil, "trigger-1", data)
	if first["rssFeed"].(map[string]any)["count"] != 1 {
		t.Fatalf("a primeira verificação devia entregar o item: %v", first["rssFeed"])
	}

	second := rssPollOnce(t, first, "trigger-1", data)
	if second["rssFeed"].(map[string]any)["count"] != 0 {
		t.Error("o item sem guid foi repetido: o link devia servir de identidade")
	}
}

// O interruptor existe para quem quer o feed inteiro a cada verificação.
func TestRSSTriggerWithoutOnlyNewItemsKeepsSendingEverything(t *testing.T) {
	rssServeFeed(t, rssSampleRSS2)
	data := map[string]any{"url": "https://www.angop.ao/rss", "onlyNewItems": false}

	first := rssPollOnce(t, nil, "trigger-1", data)
	second := rssPollOnce(t, first, "trigger-1", data)

	for _, out := range []orchestrator.WorkflowContext{first, second} {
		if count := out["rssFeed"].(map[string]any)["count"]; count != 3 {
			t.Errorf("com onlyNewItems desligado esperava os 3 itens em cada verificação, vieram %v", count)
		}
	}
}

// O estado é por nó: dois triggers no mesmo workflow não podem consumir os itens
// um do outro.
func TestRSSTriggerKeepsStatePerNode(t *testing.T) {
	rssServeFeed(t, rssSampleRSS2)
	data := map[string]any{"url": "https://www.angop.ao/rss"}

	first := rssPollOnce(t, nil, "trigger-1", data)
	other := rssPollOnce(t, first, "trigger-2", data)
	if count := other["rssFeed"].(map[string]any)["count"]; count != 3 {
		t.Errorf("o segundo trigger devia ver o feed por si: %v itens", count)
	}

	// O primeiro trigger continua a saber o que já entregou.
	again := rssPollOnce(t, other, "trigger-1", data)
	if count := again["rssFeed"].(map[string]any)["count"]; count != 0 {
		t.Errorf("o estado do primeiro trigger foi perdido: %v itens repetidos", count)
	}
}

func TestRSSTriggerHonoursLimit(t *testing.T) {
	rssServeFeed(t, rssSampleRSS2)
	data := map[string]any{"url": "https://www.angop.ao/rss", "limit": float64(2)}

	first := rssPollOnce(t, nil, "trigger-1", data)
	if count := first["rssFeed"].(map[string]any)["count"]; count != 2 {
		t.Errorf("esperava 2 itens com limit=2, vieram %v", count)
	}

	second := rssPollOnce(t, first, "trigger-1", data)
	if count := second["rssFeed"].(map[string]any)["count"]; count != 0 {
		t.Errorf("os itens já vistos deviam ser descartados: %v", count)
	}
}

// A saída do trigger é a mesma do RSS_READ, para que o trigger possa ser trocado
// pelo nó de leitura sem mexer no resto do workflow.
func TestRSSTriggerOutputMatchesRSSRead(t *testing.T) {
	rssServeFeed(t, rssSampleAtom)

	read := runNode(t, RSSReadExecutor, "rss", map[string]any{"value": rssSampleAtom}, nil)
	polled := rssPollOnce(t, nil, "trigger-1", map[string]any{"url": "https://www.angop.ao/atom"})["rssFeed"].(map[string]any)

	if strings.Join(sortedMapKeys(read), ",") != strings.Join(sortedMapKeys(polled), ",") {
		t.Fatalf("campos diferentes: leitura=%v trigger=%v", sortedMapKeys(read), sortedMapKeys(polled))
	}
	if polled["feedTitle"] != read["feedTitle"] || polled["count"] != read["count"] {
		t.Errorf("conteúdo diferente: leitura=%v trigger=%v", read, polled)
	}

	readItems := rssItems(t, read)
	polledItems := rssItems(t, polled)
	for i := range readItems {
		for _, field := range rssItemShape {
			if readItems[i][field] != polledItems[i][field] {
				t.Errorf("item %d, campo %q: leitura=%v trigger=%v", i, field, readItems[i][field], polledItems[i][field])
			}
		}
	}
}

func TestRSSTriggerRejectsMissingURLAndNonFeed(t *testing.T) {
	runNodeErr(t, RSSTriggerExecutor, map[string]any{})

	rssServeFeed(t, `<config><nome>produção</nome></config>`)
	runNodeErr(t, RSSTriggerExecutor, map[string]any{"url": "https://www.angop.ao/rss"})
}
