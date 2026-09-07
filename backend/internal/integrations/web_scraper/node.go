package web_scraper

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	webScraperIconDefault = "globe"
)

// GetWebScraperDescriptor returns the complete NodeDescriptor for WEB_SCRAPER
func GetWebScraperDescriptor(icon string) node_definition.NodeDescriptor {
	if icon == "" {
		icon = webScraperIconDefault
	}

	return node_definition.NodeDescriptor{
		Type:           "WEB_SCRAPER",
		DisplayName:    "Web Scraper",
		Description:    "Extrai e processa dados de qualquer página web (Markdown para IA, Seletores CSS, Tabelas JSON, Metadados e Links).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "web_scraper",
		GroupID:        "scraping_tools",
		Tags:           []string{"scraping", "crawler", "web", "html", "markdown", "parser", "ai_tool", "data"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "URL da Página",
				Name:        "url",
				Type:        "string",
				Required:    true,
				Placeholder: "https://exemplo.com/artigo ou {{$json.url}}",
				Description: "Endereço web completo da página a ser raspada.",
			},
			{
				DisplayName: "Modo de Extração",
				Name:        "mode",
				Type:        "options",
				Default:     "markdown",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Markdown Limpo (Otimizado para AI Agent & LLMs)", Value: "markdown"},
					{Name: "Seletores CSS (Campos Estruturados)", Value: "css_selectors"},
					{Name: "Tabelas HTML (Converter para Array JSON)", Value: "table"},
					{Name: "Metadados & SEO (OpenGraph, Twitter Cards, JSON-LD)", Value: "metadata"},
					{Name: "Extrair Hiperlinks (Descoberta de URLs)", Value: "links"},
					{Name: "Texto Puro (Limpo sem HTML)", Value: "text"},
					{Name: "HTML Bruto (Raw HTML)", Value: "raw_html"},
				},
				Description: "Escolha como o conteúdo da página deve ser extraído e estruturado.",
			},

			// Markdown Options
			{
				DisplayName: "Remover Navegação e Rodapés",
				Name:        "removeNav",
				Type:        "boolean",
				Default:     true,
				Description: "Remove tags <nav>, <header>, <footer>, menus e popups para focar no conteúdo principal do artigo.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"mode": {"markdown"},
					},
				},
			},

			// CSS Selectors Options
			{
				DisplayName: "Extrair Lista de Itens (Múltiplos Registros)",
				Name:        "isList",
				Type:        "boolean",
				Default:     false,
				Description: "Ative se a página contém múltiplos itens repetidos (ex: cartões de produtos, lista de notícias).",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"mode": {"css_selectors"},
					},
				},
			},
			{
				DisplayName: "Seletor do Item Pai (Lista)",
				Name:        "listSelector",
				Type:        "string",
				Placeholder: ".product-card, article.post, tr.item",
				Description: "Seletor CSS do elemento pai repetido para cada registro da lista.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"mode":   {"css_selectors"},
						"isList": {true},
					},
				},
			},
			{
				DisplayName: "Campos a Extrair (JSON ou Mapeamento)",
				Name:        "fields",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Placeholder: `[{"name":"titulo", "selector":"h2", "attribute":"text"}, {"name":"link", "selector":"a", "attribute":"href"}]`,
				Description: "Defina os campos e seletores em formato JSON ou utilize a sintaxe simplificada.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"mode": {"css_selectors"},
					},
				},
			},

			// Table Options
			{
				DisplayName: "Seletor da Tabela",
				Name:        "tableSelector",
				Type:        "string",
				Placeholder: "table.relatorio ou deixar em branco para a 1ª tabela",
				Description: "Seletor CSS para identificar uma tabela específica. Se vazio, extrai a primeira tabela encontrada.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"mode": {"table"},
					},
				},
			},

			// Links Options
			{
				DisplayName: "Apenas Links Internos",
				Name:        "onlyInternal",
				Type:        "boolean",
				Default:     false,
				Description: "Se ativado, filtra apenas links pertencentes ao mesmo domínio da URL original.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"mode": {"links"},
					},
				},
			},

			// ── Advanced Scraping & Anti-Blocking Settings ──
			{
				DisplayName: "Perfil de Navegador (User-Agent)",
				Name:        "userAgentProfile",
				Type:        "options",
				Default:     "chrome_desktop",
				Group:       "setting",
				Options: []node_definition.OptionValue{
					{Name: "Google Chrome Desktop (Windows)", Value: "chrome_desktop"},
					{Name: "Apple Safari Desktop (macOS)", Value: "safari_mac"},
					{Name: "Mozilla Firefox Desktop", Value: "firefox"},
					{Name: "Googlebot Crawler", Value: "googlebot"},
					{Name: "Personalizado (Custom)", Value: "custom"},
				},
				Description: "Emula a assinatura de navegadores reais para evitar bloqueios por Cloudflare ou WAFs.",
			},
			{
				DisplayName: "Custom User-Agent",
				Name:        "customUserAgent",
				Type:        "string",
				Group:       "setting",
				Placeholder: "Mozilla/5.0 ...",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"userAgentProfile": {"custom"},
					},
				},
			},
			{
				DisplayName: "Servidor Proxy (HTTP / HTTPS / SOCKS5)",
				Name:        "proxyUrl",
				Type:        "string",
				Group:       "setting",
				Placeholder: "http://user:password@proxy.ip:port",
				Description: "Proxy rotativo ou dedicado para evasão de restrições geográficas ou rate limits.",
			},
			{
				DisplayName: "Cookies Customizados",
				Name:        "cookies",
				Type:        "string",
				Group:       "setting",
				Placeholder: "session_id=xyz; cf_clearance=abc",
				Description: "Cookies de sessão para páginas que exigem consentimento ou autenticação prévia.",
			},
			{
				DisplayName: "Cabeçalhos HTTP Extras",
				Name:        "headers",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Group:       "setting",
				Placeholder: "Authorization: Bearer token\nX-Custom-Header: value",
				Description: "Cabeçalhos HTTP adicionais enviados na requisição.",
			},
			{
				DisplayName: "Timeout (segundos)",
				Name:        "timeout",
				Type:        "number",
				Default:     30,
				Group:       "setting",
				Description: "Tempo limite máximo para carregamento da página.",
			},
			{
				DisplayName: "Tentativas Automáticas (Retries)",
				Name:        "maxRetries",
				Type:        "number",
				Default:     2,
				Group:       "setting",
				Description: "Número de tentativas automáticas com backoff caso o servidor responda com 429 ou 503.",
			},
			{
				DisplayName: "Nome da Variável de Saída",
				Name:        "variableName",
				Type:        "string",
				Default:     "scrapedData",
				Description: "Nome do campo no contexto do workflow para acessar os dados raspados.",
			},
		},
	}
}
