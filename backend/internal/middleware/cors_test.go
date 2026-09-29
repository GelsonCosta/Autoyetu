package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// runCORS passa um pedido pelo middleware e devolve a resposta gravada.
func runCORS(t *testing.T, allowed []string, method, origin string) *httptest.ResponseRecorder {
	t.Helper()

	router := gin.New()
	router.Use(CORS(allowed))
	router.Any("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(method, "/x", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// O que estava errado: a origem do pedido era ecoada de volta. Qualquer site que a pessoa
// visitasse podia fazer pedidos autenticados e ler a resposta.
func TestCORSRefusesUnlistedOrigin(t *testing.T) {
	rec := runCORS(t, []string{"https://app.exemplo.co.ao"}, http.MethodGet, "https://mau.co.ao")

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("uma origem não listada não pode receber Allow-Origin, veio %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Errorf("uma origem não listada não pode receber Allow-Credentials, veio %q", got)
	}
}

func TestCORSAllowsListedOrigin(t *testing.T) {
	rec := runCORS(t, []string{"https://app.exemplo.co.ao"}, http.MethodGet, "https://app.exemplo.co.ao")

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://app.exemplo.co.ao" {
		t.Errorf("Allow-Origin = %q, esperava a origem listada", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Errorf("Allow-Credentials = %q, esperava true", got)
	}
}

// A resposta depende do Origin, por isso tem de o declarar — senão uma cache intermédia pode
// servir a uma origem o que respondeu a outra.
func TestCORSSetsVaryOriginEvenWhenRefusing(t *testing.T) {
	for _, origin := range []string{"https://app.exemplo.co.ao", "https://mau.co.ao", ""} {
		rec := runCORS(t, []string{"https://app.exemplo.co.ao"}, http.MethodGet, origin)
		if got := rec.Header().Get("Vary"); got != "Origin" {
			t.Errorf("Origin=%q: Vary = %q, esperava Origin", origin, got)
		}
	}
}

// Um pedido sem Origin (curl, servidor-a-servidor) não é um pedido de browser: não leva
// cabeçalhos de CORS, mas também não pode ser bloqueado — a autorização dele é o token.
func TestCORSIgnoresRequestsWithoutOrigin(t *testing.T) {
	rec := runCORS(t, []string{"https://app.exemplo.co.ao"}, http.MethodGet, "")

	if rec.Code != http.StatusOK {
		t.Errorf("um pedido sem Origin devia seguir, veio %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("sem Origin não há Allow-Origin a emitir, veio %q", got)
	}
}

func TestCORSPreflightEndsWithoutRunningTheRoute(t *testing.T) {
	router := gin.New()
	router.Use(CORS([]string{"https://app.exemplo.co.ao"}))

	routeRan := false
	router.POST("/x", func(c *gin.Context) {
		routeRan = true
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodOptions, "/x", nil)
	req.Header.Set("Origin", "https://app.exemplo.co.ao")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("preflight devia responder 204, veio %d", rec.Code)
	}
	if routeRan {
		t.Error("o preflight não pode executar a rota")
	}
}

// Uma lista vazia fecha o CORS por completo — é o resultado de definir a variável sem origens.
func TestCORSEmptyListBlocksEverything(t *testing.T) {
	rec := runCORS(t, nil, http.MethodGet, "https://app.exemplo.co.ao")

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("sem origens configuradas não pode haver Allow-Origin, veio %q", got)
	}
}
