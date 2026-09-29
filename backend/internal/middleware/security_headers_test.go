package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// runHeaders passa um pedido pelo middleware e devolve a resposta gravada.
func runHeaders(t *testing.T, isProduction bool, host, forwardedHost string) *httptest.ResponseRecorder {
	t.Helper()

	router := gin.New()
	router.Use(SecurityHeaders(isProduction))
	router.Any("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Host = host
	if forwardedHost != "" {
		req.Header.Set("X-Forwarded-Host", forwardedHost)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// O WebSocket tem de estar listado por extenso: `'self'` não cobre wss:// em todos os browsers, e um
// bloqueio aqui aparece como fecho 1006 sem nada no log do servidor — o editor fica a reconectar
// para sempre e o problema parece ser do backend.
func TestCSPListsWebSocketOriginExplicitly(t *testing.T) {
	csp := runHeaders(t, true, "app.exemplo.co.ao", "").Header().Get("Content-Security-Policy")

	for _, expected := range []string{
		"connect-src 'self'",
		"wss://app.exemplo.co.ao",
		"ws://app.exemplo.co.ao",
	} {
		if !strings.Contains(csp, expected) {
			t.Errorf("o CSP devia conter %q, veio: %s", expected, csp)
		}
	}
}

// Atrás de um proxy, o Host é o do backend e o visitante está no X-Forwarded-Host. Ler o primeiro
// faria a política apontar para um nome interno e não servir de nada.
func TestCSPPrefersForwardedHost(t *testing.T) {
	csp := runHeaders(t, true, "backend:8080", "app.exemplo.co.ao").Header().Get("Content-Security-Policy")

	if !strings.Contains(csp, "wss://app.exemplo.co.ao") {
		t.Errorf("devia usar o X-Forwarded-Host, veio: %s", csp)
	}
	if strings.Contains(csp, "wss://backend:8080") {
		t.Errorf("não devia usar o Host interno, veio: %s", csp)
	}
}

// Uma cadeia de proxies traz vários hosts separados por vírgulas; só o primeiro é o do visitante.
func TestCSPTakesFirstHostFromChain(t *testing.T) {
	csp := runHeaders(t, true, "interno:8080", "app.exemplo.co.ao, proxy1, proxy2").Header().Get("Content-Security-Policy")

	if !strings.Contains(csp, "wss://app.exemplo.co.ao") {
		t.Errorf("devia ficar com o primeiro host, veio: %s", csp)
	}
	if strings.Contains(csp, "proxy1") {
		t.Errorf("não devia arrastar o resto da cadeia, veio: %s", csp)
	}
}

// Um host com lixo não entra na política: construir o cabeçalho com texto arbitrário do pedido é
// exactamente o que se está a tentar evitar.
func TestCSPFallsBackWhenHostIsUnusable(t *testing.T) {
	cases := map[string]string{
		"host vazio":     "",
		"host com barra": "app.exemplo.co.ao/../evil",
		"host com aspas": `app.exemplo.co.ao" script-src *`,
	}

	for name, host := range cases {
		t.Run(name, func(t *testing.T) {
			csp := runHeaders(t, true, host, "").Header().Get("Content-Security-Policy")
			if csp == "" {
				t.Fatal("o CSP devia continuar a ser emitido")
			}
			if !strings.Contains(csp, "connect-src 'self'") {
				t.Errorf("devia recair em 'self', veio: %s", csp)
			}
			if strings.Contains(csp, "evil") || strings.Contains(csp, "script-src *") {
				t.Errorf("texto do pedido entrou na política: %s", csp)
			}
		})
	}
}

// Em desenvolvimento não há CSP — o Vite corre noutra porta e o HMR liga-se por WebSocket.
func TestNoCSPOutsideProduction(t *testing.T) {
	rec := runHeaders(t, false, "localhost:3000", "")

	if got := rec.Header().Get("Content-Security-Policy"); got != "" {
		t.Errorf("não devia haver CSP em desenvolvimento, veio: %s", got)
	}
	if got := rec.Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("não devia haver HSTS fora de produção, veio: %s", got)
	}
	// Os restantes são baratos e não dependem do ambiente.
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, esperava nosniff", got)
	}
}
