package llm

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/model"
)

// TestResolveClientNeverFabricatesAKey is the regression guard for the hardcoded credential that
// used to live in this file: without any configured credential the factory must give up instead of
// silently using a platform key.
func TestResolveClientNeverFabricatesAKey(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("ALLOW_MOCK_LLM", "")
	t.Setenv("ENV", "production")
	t.Setenv("AI_COPILOT_USE_WORKSPACE_CREDENTIALS", "")

	factory := NewClientFactory(nil)
	if client := factory.ResolveClient(context.Background(), "ws-1", ""); client != nil {
		t.Fatalf("expected no client without credentials, got %T", client)
	}
}

// TestCopilotUsesEnvironmentKeysByDefault pins the agreed behaviour: the copilot is funded by the
// platform environment key. Workspace credentials are for workflow execution nodes, and letting
// them feed the copilot made a stale credential break generation with an opaque 401.
func TestCopilotUsesEnvironmentKeysByDefault(t *testing.T) {
	t.Setenv("AI_COPILOT_USE_WORKSPACE_CREDENTIALS", "")
	if useWorkspaceCredentials() {
		t.Error("workspace credentials must not feed the copilot unless explicitly enabled")
	}

	t.Setenv("AI_COPILOT_USE_WORKSPACE_CREDENTIALS", "true")
	if !useWorkspaceCredentials() {
		t.Error("the opt-in flag must enable workspace credentials")
	}

	t.Setenv("AI_COPILOT_USE_WORKSPACE_CREDENTIALS", "false")
	if useWorkspaceCredentials() {
		t.Error("the flag must be able to disable workspace credentials explicitly")
	}
}

func TestEnvKeyName(t *testing.T) {
	cases := map[string]string{
		ProviderDeepSeek: "DEEPSEEK_API_KEY",
		ProviderOpenAI:   "OPENAI_API_KEY",
		ProviderGemini:   "GEMINI_API_KEY",
		"desconhecido":   "",
	}

	for provider, expected := range cases {
		if got := EnvKeyName(provider); got != expected {
			t.Errorf("EnvKeyName(%q) = %q, want %q", provider, got, expected)
		}
	}
}

func TestResolveClientUsesEnvironmentKey(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "sk-from-env")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "")

	factory := NewClientFactory(nil)
	client := factory.ResolveClient(context.Background(), "ws-1", "")

	openai, ok := client.(*OpenAIClient)
	if !ok {
		t.Fatalf("expected an OpenAI-compatible client, got %T", client)
	}
	if openai.apiKey != "sk-from-env" {
		t.Errorf("expected the environment key, got %q", openai.apiKey)
	}
	if openai.model != DefaultModel {
		t.Errorf("expected the canonical default model %q, got %q", DefaultModel, openai.model)
	}
}

func TestResolveClientHonoursTheRequestedProvider(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "sk-deepseek")
	t.Setenv("GEMINI_API_KEY", "gm-gemini")
	t.Setenv("OPENAI_API_KEY", "")

	factory := NewClientFactory(nil)

	client := factory.ResolveClient(context.Background(), "ws-1", "gemini-2.5-flash")
	if _, ok := client.(*GeminiClient); !ok {
		t.Errorf("an explicit Gemini model must resolve to the Gemini client, got %T", client)
	}
}

func TestResolveClientFallsBackToAnyConfiguredProvider(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "gm-gemini")
	t.Setenv("OPENAI_API_KEY", "")

	factory := NewClientFactory(nil)

	// No explicit model: the platform can serve the request with whatever provider it has.
	if client := factory.ResolveClient(context.Background(), "ws-1", ""); client == nil {
		t.Error("expected the configured provider to be used as a fallback")
	}

	// An explicit DeepSeek model must not be silently served by Gemini.
	if client := factory.ResolveClient(context.Background(), "ws-1", "deepseek-flash"); client != nil {
		t.Errorf("an explicit model without its provider configured must not resolve, got %T", client)
	}
}

func TestProviderForModel(t *testing.T) {
	cases := map[string]string{
		"deepseek-flash":   ProviderDeepSeek,
		"deepseek-v4-pro":  ProviderDeepSeek,
		"":                 ProviderDeepSeek,
		"gemini-2.5-flash": ProviderGemini,
		"gpt-4.1":          ProviderOpenAI,
		"o3-mini":          ProviderOpenAI,
	}

	for modelName, expected := range cases {
		if got := ProviderForModel(modelName); got != expected {
			t.Errorf("ProviderForModel(%q) = %q, want %q", modelName, got, expected)
		}
	}
}

func TestProviderForCredential(t *testing.T) {
	cases := []struct {
		credential model.Credential
		expected   string
	}{
		{model.Credential{Type: "deepseek"}, ProviderDeepSeek},
		{model.Credential{Type: "api", Provider: "DeepSeek"}, ProviderDeepSeek},
		{model.Credential{Type: "gemini"}, ProviderGemini},
		{model.Credential{Type: "google_ai"}, ProviderGemini},
		{model.Credential{Type: "openai"}, ProviderOpenAI},
		{model.Credential{Type: "slack"}, ""},
	}

	for _, testCase := range cases {
		if got := providerForCredential(testCase.credential); got != testCase.expected {
			t.Errorf("providerForCredential(%+v) = %q, want %q", testCase.credential, got, testCase.expected)
		}
	}
}

func TestExtractCredentialSecret(t *testing.T) {
	cases := map[string]string{
		"sk-plain":               "sk-plain",
		`{"apiKey":"sk-json"}`:   "sk-json",
		`{"key":"sk-key"}`:       "sk-key",
		`{"secret":"sk-secret"}`: "sk-secret",
		`{"token":"sk-token"}`:   "sk-token",
		// An unrecognised payload must never be sent to the provider as if it were a key.
		`{"unrelated":"value"}`: "",
	}

	for input, expected := range cases {
		if got := extractCredentialSecret(input); got != expected {
			t.Errorf("extractCredentialSecret(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestMaxTokensFromEnv(t *testing.T) {
	t.Setenv("AI_COPILOT_MAX_TOKENS", "")
	if got := maxTokensFromEnv(); got != 0 {
		t.Errorf("expected 0 when unset, got %d", got)
	}

	t.Setenv("AI_COPILOT_MAX_TOKENS", "8192")
	if got := maxTokensFromEnv(); got != 8192 {
		t.Errorf("expected 8192, got %d", got)
	}

	t.Setenv("AI_COPILOT_MAX_TOKENS", "muitos")
	if got := maxTokensFromEnv(); got != 0 {
		t.Errorf("invalid values must fall back to the provider default, got %d", got)
	}
}

func TestOpenAIRequestSendsMaxTokensWhenConfigured(t *testing.T) {
	t.Setenv("AI_COPILOT_MAX_TOKENS", "4096")

	var receivedBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		receivedBody = string(raw)
		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w, `{"choices":[{"delta":{"content":"{}"}}]}`)
	}))
	defer server.Close()

	client := NewOpenAIClient("key", server.URL, "model")
	_, err := client.StreamCompletion(
		context.Background(), "system", []domain.ChatMessage{{Role: domain.RoleUser, Content: "olá"}}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(receivedBody, `"max_tokens":4096`) {
		t.Errorf("expected max_tokens in the request body, got %s", receivedBody)
	}
}
