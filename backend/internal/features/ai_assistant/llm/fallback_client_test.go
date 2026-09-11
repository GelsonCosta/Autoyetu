package llm

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

// unauthorizedServer always answers 401, mimicking a revoked credential.
func unauthorizedServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":{"message":"Authentication Fails, Your api key: ****dK1p is invalid"}}`)
	}))
}

// healthyServer streams a minimal valid answer.
func healthyServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w, `{"choices":[{"delta":{"content":"{\"thinking\":\"ok\"}"}}]}`)
	}))
}

// TestFallbackClientUsesTheNextCredentialOn401 is the regression guard for the reported failure: a
// stale workspace credential must not break generation when the platform key is still valid.
func TestFallbackClientUsesTheNextCredentialOn401(t *testing.T) {
	rejected := unauthorizedServer(t)
	defer rejected.Close()
	healthy := healthyServer(t)
	defer healthy.Close()

	client := newFallbackClient([]credentialSource{
		{client: NewOpenAIClient("stale-key", rejected.URL, "model"), label: `credencial "DeepSeek Prod" do workspace`},
		{client: NewOpenAIClient("good-key", healthy.URL, "model"), label: "chave da plataforma"},
	})

	text, err := client.StreamCompletion(
		context.Background(), "system", []domain.ChatMessage{{Role: domain.RoleUser, Content: "olá"}}, nil)
	if err != nil {
		t.Fatalf("a rejeição da credencial do workspace não deve falhar o pedido: %v", err)
	}
	if text == "" {
		t.Error("expected the answer from the fallback credential")
	}

	notifier, ok := client.(domain.IFallbackNotifier)
	if !ok {
		t.Fatal("the chained client must report the fallback")
	}
	notice := notifier.FallbackNotice()
	if notice == "" {
		t.Fatal("expected a notice naming the rejected credential")
	}
	for _, expected := range []string{"DeepSeek Prod", "chave da plataforma"} {
		if !strings.Contains(notice, expected) {
			t.Errorf("notice must mention %q, got %q", expected, notice)
		}
	}
}

// TestFallbackClientRemembersTheWorkingCredential makes sure the failing call happens only once.
func TestFallbackClientRemembersTheWorkingCredential(t *testing.T) {
	var rejectedCalls int
	rejected := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rejectedCalls++
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":{"message":"invalid api key"}}`)
	}))
	defer rejected.Close()
	healthy := healthyServer(t)
	defer healthy.Close()

	client := newFallbackClient([]credentialSource{
		{client: NewOpenAIClient("stale", rejected.URL, "model"), label: "credencial do workspace"},
		{client: NewOpenAIClient("good", healthy.URL, "model"), label: "chave da plataforma"},
	})

	for i := 0; i < 3; i++ {
		if _, err := client.StreamCompletion(
			context.Background(), "system", []domain.ChatMessage{{Role: domain.RoleUser, Content: "olá"}}, nil); err != nil {
			t.Fatalf("call %d falhou: %v", i+1, err)
		}
	}

	if rejectedCalls != 1 {
		t.Errorf("the rejected credential must be tried once, got %d calls", rejectedCalls)
	}
}

// TestFallbackClientReturnsTheLastErrorWhenEverythingFails keeps genuine failures visible.
func TestFallbackClientReturnsTheLastErrorWhenEverythingFails(t *testing.T) {
	first := unauthorizedServer(t)
	defer first.Close()
	second := unauthorizedServer(t)
	defer second.Close()

	client := newFallbackClient([]credentialSource{
		{client: NewOpenAIClient("stale", first.URL, "model"), label: "credencial do workspace"},
		{client: NewOpenAIClient("also-stale", second.URL, "model"), label: "chave da plataforma"},
	})

	_, err := client.StreamCompletion(
		context.Background(), "system", []domain.ChatMessage{{Role: domain.RoleUser, Content: "olá"}}, nil)
	if err == nil {
		t.Fatal("expected an error when every credential is rejected")
	}
	if !isAuthRejection(err) {
		t.Errorf("expected the authentication error to be preserved, got %v", err)
	}
}

func TestNewFallbackClientCollapsesASingleSource(t *testing.T) {
	single := NewOpenAIClient("key", "https://api.deepseek.com", "model")

	client := newFallbackClient([]credentialSource{{client: single, label: "chave da plataforma"}})
	if client != domain.ILLMClient(single) {
		t.Error("a single source must be returned as-is, without the chain wrapper")
	}
	if newFallbackClient(nil) != nil {
		t.Error("no sources must resolve to nil")
	}
}

func TestIsAuthRejection(t *testing.T) {
	if !isAuthRejection(&apiError{StatusCode: 401, Body: "invalid api key"}) {
		t.Error("401 must be treated as an authentication failure")
	}
	if !isAuthRejection(&apiError{StatusCode: 403, Body: "forbidden"}) {
		t.Error("403 must be treated as an authentication failure")
	}
	if isAuthRejection(&apiError{StatusCode: 429, Body: "rate limit"}) {
		t.Error("rate limiting must not trigger a credential fallback")
	}
	if isAuthRejection(errors.New("network down")) {
		t.Error("generic errors must not trigger a credential fallback")
	}
}

func TestExtractCredentialSecretRejectsUnrecognisedPayloads(t *testing.T) {
	// Regression: a JSON payload without a recognisable secret used to be returned verbatim and
	// then sent to the provider as if it were the API key.
	if secret := extractCredentialSecret(`{"clientId":"abc","clientSecret":"def"}`); secret != "" {
		t.Errorf("an unrecognised payload must not be used as a key, got %q", secret)
	}
	if secret := extractCredentialSecret(`{"access_token":"sk-oauth"}`); secret != "sk-oauth" {
		t.Errorf("oauth-style payloads must be understood, got %q", secret)
	}
}

func TestLooksLikeAPIKey(t *testing.T) {
	cases := map[string]bool{
		"sk-33ba82a00e5140d1927cec3dcd3d3513": true,
		"":                                    false,
		"curta":                               false,
		`{"json":"blob"}`:                     false,
		"chave com espacos":                   false,
	}

	for input, expected := range cases {
		if got := looksLikeAPIKey(input); got != expected {
			t.Errorf("looksLikeAPIKey(%q) = %v, want %v", input, got, expected)
		}
	}
}
