package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// cspBase é a política de produção, menos o `connect-src`, que depende do pedido.
//
// Não é a mais restritiva possível, é a mais restritiva que a aplicação suporta hoje — e vale a
// pena ser explícito sobre o que fica de fora e porquê:
//
//   - script-src não tem 'unsafe-inline'. É o que impede um script injectado de correr, e é o
//     ponto todo desta política.
//   - 'wasm-unsafe-eval' é necessário porque o sandbox do nó CODE corre WebAssembly no browser.
//     Permite compilar WASM, não permite eval() arbitrário.
//   - blob: é para os workers do editor (Monaco).
//   - style-src tem 'unsafe-inline' porque o React escreve estilos em atributo e o Monaco faz o
//     mesmo. Sem isto a interface parte, e o ganho de o retirar é pequeno em comparação.
const cspBase = "default-src 'self'; " +
	"base-uri 'self'; " +
	"object-src 'none'; " +
	"frame-ancestors 'none'; " +
	"form-action 'self'; " +
	"script-src 'self' blob: 'wasm-unsafe-eval' https://cdn.jsdelivr.net; " +
	"worker-src 'self' blob: https://cdn.jsdelivr.net; " +
	"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com https://cdn.jsdelivr.net; " +
	"font-src 'self' https://fonts.gstatic.com https://cdn.jsdelivr.net data:; " +
	"img-src 'self' data: blob: https:"

// webSocketSources devolve as origens WebSocket equivalentes à do pedido.
//
// A especificação diz que `connect-src 'self'` já devia cobrir `wss://` no mesmo host — mas o MDN
// avisa que não resolve em todos os browsers, houve um bug no WebKit em que o Safari recusava, e há
// relatos de WebSockets bloqueados em silêncio: fecho 1006, nada no log do servidor, e um ciclo
// infinito de reconexão. O editor depende do WebSocket para mostrar a execução a correr, por isso
// não vale a pena ficar à espera de descobrir em que browser é que falha: lista-se por extenso.
//
// Devolve as duas variantes, `ws://` e `wss://`. Distinguir qual se aplica obrigaria a adivinhar o
// esquema atrás de um proxy que termina o TLS, e a variante a mais não abre nada: numa página HTTPS
// o browser recusa `ws://` de qualquer maneira, por conteúdo misto.
func webSocketSources(r *http.Request) string {
	host := r.Header.Get("X-Forwarded-Host")
	if host == "" {
		host = r.Host
	}

	// O cabeçalho pode trazer uma cadeia de proxies; só o primeiro host interessa.
	if i := strings.IndexByte(host, ','); i >= 0 {
		host = strings.TrimSpace(host[:i])
	}
	host = strings.TrimSpace(host)

	// Um host que traga espaços, barras ou aspas não é um host — e construir uma política com ele
	// punha texto arbitrário dentro do cabeçalho.
	if host == "" || strings.ContainsAny(host, " \t/\\\"'<>") {
		return "'self'"
	}

	return "'self' wss://" + host + " ws://" + host
}

// SecurityHeaders acrescenta os cabeçalhos com que o browser limita o que a página pode fazer.
//
// Nenhum deles trava um ataque sozinho: tiram é os caminhos fáceis. O CSP é o que mais vale, porque
// é a única camada que fica entre um XSS e a sessão de quem está ligado — e a auditoria mostrou que
// não havia nenhuma. Os outros três são baratos e fecham classes de problema inteiras: um ficheiro
// que o browser decida tratar como script, a aplicação embutida noutro site, e a query string (por
// onde já andou um token) a viajar no Referer para onde a página aponte.
func SecurityHeaders(isProduction bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()

		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		if isProduction {
			h.Set("Content-Security-Policy", cspBase+"; connect-src "+webSocketSources(c.Request))

			// Só em produção, que é onde o serviço está atrás de TLS. Em HTTP o browser ignora o
			// cabeçalho; e uma vez aceite, ele recusa-se a voltar a ligar sem TLS durante o
			// max-age — por isso 90 dias e sem includeSubDomains, que é o passo prudente antes de
			// o estender a um ano e aos subdomínios.
			h.Set("Strict-Transport-Security", "max-age=7776000")
		}

		// Em desenvolvimento não há CSP: o SPA corre no Vite, noutra porta, com HMR por WebSocket e
		// módulos avaliados dinamicamente. Uma política restritiva ali só serviria para atrapalhar
		// quem está a trabalhar, e não protege nada que exista fora daquela máquina.

		c.Next()
	}
}
