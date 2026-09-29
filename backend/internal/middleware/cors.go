package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS responde com cabeçalhos de partilha apenas às origens de uma lista explícita.
//
// A versão anterior ecoava o cabeçalho `Origin` de quem perguntasse, com
// `Access-Control-Allow-Credentials: true`. Combinado com um cookie de sessão, isso permite a
// qualquer site que a pessoa esteja a visitar fazer pedidos autenticados em nome dela e ler a
// resposta — bastava o browser enviar o cookie. Não havia lista nem verificação de identidade da
// origem: o pedido definia a sua própria autorização.
//
// Sem origem na lista não se emite cabeçalho nenhum, e o browser bloqueia a leitura. Um pedido sem
// `Origin` (curl, servidor-a-servidor) não é um pedido de browser e não precisa destes
// cabeçalhos — a autorização dele é o token, não o CORS.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[origin] = struct{}{}
	}

	return func(c *gin.Context) {
		// `Vary` é sempre emitido, mesmo quando a origem é recusada: a resposta depende do
		// `Origin`, e sem isto uma cache intermédia pode servir a uma origem o que respondeu a
		// outra.
		c.Header("Vary", "Origin")

		if origin := c.Request.Header.Get("Origin"); origin != "" {
			if _, ok := allowed[origin]; ok {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Access-Control-Allow-Credentials", "true")
				c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Workspace-ID")
			}
		}

		// O preflight termina aqui: os cabeçalhos acima já foram escritos (ou deliberadamente
		// não), e não há rota a executar.
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
