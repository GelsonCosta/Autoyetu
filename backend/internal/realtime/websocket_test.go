package realtime

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebSocketCheckOrigin(t *testing.T) {
	hub := NewHub([]string{"http://localhost:3000"}, nil, false)

	cases := []struct {
		name          string
		origin        string
		host          string
		forwardedHost string
		want          bool
	}{
		{"sem origin (nao browser)", "", "127.0.0.1:8080", "", true},
		{"origem dev permitida", "http://localhost:3000", "localhost:8080", "", true},
		{"mesma origem por IP em producao", "http://192.168.1.50:8080", "192.168.1.50:8080", "", true},
		{"mesma origem por 127.0.0.1", "http://127.0.0.1:8080", "127.0.0.1:8080", "", true},
		{"mesma origem atras de proxy", "https://app.exemplo.co.ao", "backend:8080", "app.exemplo.co.ao", true},
		{"origem cruzada nao autorizada", "https://evil.example.com", "127.0.0.1:8080", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/ws", nil)
			req.Host = tc.host
			if tc.forwardedHost != "" {
				req.Header.Set("X-Forwarded-Host", tc.forwardedHost)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if got := hub.upgrader.CheckOrigin(req); got != tc.want {
				t.Errorf("CheckOrigin() = %v, esperado %v", got, tc.want)
			}
		})
	}
}
