package web_scraper

import (
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestExtractMarkdown(t *testing.T) {
	htmlContent := `
<!DOCTYPE html>
<html>
<head><title>Título do Artigo</title></head>
<body>
	<nav><a href="/home">Home</a><a href="/about">About</a></nav>
	<article>
		<h1>Artigo Principal sobre Tecnologia em Angola</h1>
		<p>Este é o <strong>primeiro parágrafo</strong> com um <a href="/noticias/1">link relevante</a> e <em>ênfase</em>.</p>
		<h2>Tabela de Indicadores</h2>
		<table>
			<thead>
				<tr><th>Indicador</th><th>Valor</th></tr>
			</thead>
			<tbody>
				<tr><td>PIB</td><td>$100B</td></tr>
				<tr><td>Inflação</td><td>12%</td></tr>
			</tbody>
		</table>
		<ul>
			<li>Item 1 com detalhe</li>
			<li>Item 2 com detalhe</li>
		</ul>
		<script>alert("malware");</script>
		<style>body { color: red; }</style>
	</article>
	<footer><p>Direitos Reservados 2026</p></footer>
</body>
</html>`

	md, err := ExtractMarkdown(htmlContent, "https://noticias.ao", true)
	if err != nil {
		t.Fatalf("Erro ao extrair markdown: %v", err)
	}

	if !strings.Contains(md, "# Artigo Principal sobre Tecnologia em Angola") {
		t.Errorf("Markdown não contém H1 esperado. Recebido:\n%s", md)
	}
	if !strings.Contains(md, "**primeiro parágrafo**") {
		t.Errorf("Markdown não contém negrito esperado. Recebido:\n%s", md)
	}
	if !strings.Contains(md, "[link relevante](https://noticias.ao/noticias/1)") {
		t.Errorf("Markdown não contém link com URL absoluta resolvida. Recebido:\n%s", md)
	}
	if !strings.Contains(md, "| Indicador | Valor |") {
		t.Errorf("Markdown não contém tabela formatada. Recebido:\n%s", md)
	}
	if strings.Contains(md, "alert(\"malware\")") {
		t.Errorf("Markdown não limpou tag script. Recebido:\n%s", md)
	}
	if strings.Contains(md, "Direitos Reservados") {
		t.Errorf("Markdown não removeu footer com removeNav=true. Recebido:\n%s", md)
	}
}

func TestExtractCSSSelectorsSingleAndList(t *testing.T) {
	htmlContent := `
<div class="container">
	<h1 id="page-title">Catálogo de Produtos</h1>
	<div class="products">
		<div class="product-card">
			<h2 class="title">Teclado Mecânico</h2>
			<span class="price">45.000 Kz</span>
			<a class="buy" href="/item/1">Comprar</a>
		</div>
		<div class="product-card">
			<h2 class="title">Rato Sem Fios</h2>
			<span class="price">20.000 Kz</span>
			<a class="buy" href="/item/2">Comprar</a>
		</div>
	</div>
</div>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		t.Fatalf("Erro ao criar doc: %v", err)
	}

	// 1. Single Mode
	singleFields := []FieldMapping{
		{Name: "pageTitle", Selector: "#page-title", Attribute: "text"},
	}
	singleRes := ExtractCSSSelectors(doc, "https://loja.co.ao", singleFields, false, "")
	singleMap, ok := singleRes.(map[string]any)
	if !ok || singleMap["pageTitle"] != "Catálogo de Produtos" {
		t.Errorf("Falha no modo item único: %+v", singleRes)
	}

	// 2. List Mode
	listFields := []FieldMapping{
		{Name: "name", Selector: ".title", Attribute: "text"},
		{Name: "price", Selector: ".price", Attribute: "text"},
		{Name: "url", Selector: "a.buy", Attribute: "href"},
	}
	listRes := ExtractCSSSelectors(doc, "https://loja.co.ao", listFields, true, ".product-card")
	items, ok := listRes.([]map[string]any)
	if !ok || len(items) != 2 {
		t.Fatalf("Esperado 2 itens na lista, recebido: %+v", listRes)
	}

	if items[0]["name"] != "Teclado Mecânico" || items[0]["price"] != "45.000 Kz" || items[0]["url"] != "https://loja.co.ao/item/1" {
		t.Errorf("Item 1 incorreto: %+v", items[0])
	}
	if items[1]["name"] != "Rato Sem Fios" || items[1]["price"] != "20.000 Kz" || items[1]["url"] != "https://loja.co.ao/item/2" {
		t.Errorf("Item 2 incorreto: %+v", items[1])
	}
}

func TestExtractTables(t *testing.T) {
	htmlContent := `
<table class="rates">
	<thead>
		<tr><th>Moeda</th><th>Compra</th><th>Venda</th></tr>
	</thead>
	<tbody>
		<tr><td>USD</td><td>910.50</td><td>925.00</td></tr>
		<tr><td>EUR</td><td>985.20</td><td>998.00</td></tr>
	</tbody>
</table>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		t.Fatalf("Erro ao criar doc: %v", err)
	}

	tablesRaw := ExtractTables(doc, "table.rates")
	tablesData, ok := tablesRaw.([]map[string]any)
	if !ok || len(tablesData) != 2 {
		t.Fatalf("Esperado 2 linhas da tabela, recebido: %+v", tablesRaw)
	}

	row1 := tablesData[0]
	if row1["Moeda"] != "USD" || row1["Compra"] != "910.50" || row1["Venda"] != "925.00" {
		t.Errorf("Linha 1 da tabela incorreta: %+v", tablesData[0])
	}
}

func TestExtractMetadataAndJSONLD(t *testing.T) {
	htmlContent := `
<!DOCTYPE html>
<html>
<head>
	<title>Portal Autoyetu - Automação em Angola</title>
	<meta name="description" content="A melhor plataforma de automação e workflows de IA.">
	<link rel="canonical" href="/inicio">
	<meta property="og:title" content="Autoyetu Platform">
	<meta property="og:image" content="/assets/banner.png">
	<meta name="twitter:card" content="summary_large_image">
	<script type="application/ld+json">
	{
		"@context": "https://schema.org",
		"@type": "SoftwareApplication",
		"name": "Autoyetu",
		"operatingSystem": "All"
	}
	</script>
</head>
<body><h1>Bem-vindo</h1></body>
</html>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		t.Fatalf("Erro ao criar doc: %v", err)
	}

	meta := ExtractMetadata(doc, "https://autoyetu.ao")
	if meta["title"] != "Portal Autoyetu - Automação em Angola" {
		t.Errorf("Title incorreto: %v", meta["title"])
	}
	if meta["description"] != "A melhor plataforma de automação e workflows de IA." {
		t.Errorf("Description incorreta: %v", meta["description"])
	}
	if meta["canonicalUrl"] != "https://autoyetu.ao/inicio" {
		t.Errorf("Canonical URL incorreta: %v", meta["canonicalUrl"])
	}

	og, ok := meta["openGraph"].(map[string]any)
	if !ok || og["title"] != "Autoyetu Platform" || og["image"] != "https://autoyetu.ao/assets/banner.png" {
		t.Errorf("OpenGraph incorreto: %+v", og)
	}

	jsonLdList, ok := meta["jsonLd"].([]any)
	if !ok || len(jsonLdList) != 1 {
		t.Fatalf("JSON-LD não extraído corretamente: %+v", meta["jsonLd"])
	}
}

func TestExtractLinks(t *testing.T) {
	htmlContent := `
<div>
	<a href="/sobre">Sobre Nós</a>
	<a href="https://autoyetu.ao/servicos">Nossos Serviços</a>
	<a href="https://google.com">Google Externo</a>
	<a href="javascript:void(0)">Ignorar</a>
	<a href="#ancora">Ignorar Âncora</a>
</div>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		t.Fatalf("Erro ao criar doc: %v", err)
	}

	// 1. All Links
	allLinks := ExtractLinks(doc, "https://autoyetu.ao", false)
	if len(allLinks) != 3 {
		t.Fatalf("Esperado 3 links válidos, recebido: %d", len(allLinks))
	}

	// 2. Only Internal Links
	internalLinks := ExtractLinks(doc, "https://autoyetu.ao", true)
	if len(internalLinks) != 2 {
		t.Fatalf("Esperado 2 links internos, recebido: %d", len(internalLinks))
	}
}

func TestFetchPageWithMockServerAndRetry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			// Simula 429 Too Many Requests na 1ª tentativa
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte("Rate limit exceeded"))
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<html><body><h1>Página Carregada com Sucesso</h1></body></html>"))
	}))
	defer server.Close()

	opts := ScraperOptions{
		URL:        server.URL,
		MaxRetries: 2,
		TimeoutSec: 5,
	}

	res, err := FetchPage(context.Background(), opts)
	if err != nil {
		t.Fatalf("Erro no fetch: %v", err)
	}

	if res.StatusCode != 200 {
		t.Errorf("Esperado Status 200, recebido: %d", res.StatusCode)
	}
	if attempts != 2 {
		t.Errorf("Esperado 2 tentativas (1 retry), executadas: %d", attempts)
	}
	if !strings.Contains(res.HTML, "Página Carregada com Sucesso") {
		t.Errorf("HTML inesperado: %s", res.HTML)
	}
}

func TestFetchGzipCompressedPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		gzWriter := gzip.NewWriter(w)
		_, _ = gzWriter.Write([]byte("<html><body><h1>Página com Compressão GZIP</h1><p>Texto legível descompactado com sucesso!</p></body></html>"))
		_ = gzWriter.Close()
	}))
	defer server.Close()

	opts := ScraperOptions{
		URL: server.URL,
	}

	res, err := FetchPage(context.Background(), opts)
	if err != nil {
		t.Fatalf("Erro no fetch com gzip: %v", err)
	}

	if !strings.Contains(res.HTML, "Página com Compressão GZIP") {
		t.Errorf("Falha na descompressão GZIP. HTML recebido: %s", res.HTML)
	}
	if !strings.Contains(res.HTML, "Texto legível descompactado com sucesso!") {
		t.Errorf("Falha na descompressão GZIP. HTML recebido: %s", res.HTML)
	}
}

func TestExecuteWebScraperFull(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`
			<html>
			<head><title>Título Teste</title></head>
			<body>
				<article>
					<h1>Título da Notícia</h1>
					<p>Conteúdo da notícia raspada com sucesso.</p>
				</article>
			</body>
			</html>
		`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"url":          server.URL,
			"mode":         "markdown",
			"variableName": "resultadoScraping",
		},
		Context: make(orchestrator.WorkflowContext),
	}

	wfCtx, err := ExecuteWebScraper(context.Background(), params)
	if err != nil {
		t.Fatalf("Erro no ExecuteWebScraper: %v", err)
	}

	outRaw, exists := wfCtx["resultadoScraping"]
	if !exists {
		t.Fatalf("Variável 'resultadoScraping' não encontrada no contexto de saída")
	}

	outMap, ok := outRaw.(map[string]any)
	if !ok || outMap["success"] != true {
		t.Fatalf("Saída inválida: %+v", outRaw)
	}

	contentStr, ok := outMap["content"].(string)
	if !ok || !strings.Contains(contentStr, "# Título da Notícia") {
		t.Errorf("Conteúdo Markdown incorreto: %v", outMap["content"])
	}
}

func TestLiveScrapeArticle(t *testing.T) {
	// Test a standard HTML website (Wikipedia or public news article)
	opts := ScraperOptions{
		URL:        "https://en.wikipedia.org/wiki/Angola",
		TimeoutSec: 15,
	}

	res, err := FetchPage(context.Background(), opts)
	if err != nil {
		t.Logf("Fetch failed: %v", err)
		return
	}

	md, err := ExtractMarkdown(res.HTML, res.FinalURL, true)
	if err != nil {
		t.Fatalf("ExtractMarkdown failed: %v", err)
	}

	t.Logf("Status: %d, Markdown size: %d chars", res.StatusCode, len(md))
	if !strings.Contains(md, "Angola") {
		t.Errorf("Markdown não contém 'Angola'")
	}
	t.Logf("Primeiras 200 letras do Markdown extraído:\n%s", md[:min(200, len(md))])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
