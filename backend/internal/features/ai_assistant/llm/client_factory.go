package llm

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/model"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// Provider identifiers used internally.
const (
	ProviderDeepSeek = "deepseek"
	ProviderOpenAI   = "openai"
	ProviderGemini   = "gemini"
)

// DefaultModel is the canonical model used when the client does not choose one.
const DefaultModel = "deepseek-flash"

// DefaultBaseURLs holds the endpoint for each supported provider.
var DefaultBaseURLs = map[string]string{
	ProviderDeepSeek: "https://api.deepseek.com",
	ProviderOpenAI:   "https://api.openai.com/v1",
}

// DefaultModels holds the fallback model per provider.
var DefaultModels = map[string]string{
	ProviderDeepSeek: DefaultModel,
	ProviderOpenAI:   "gpt-4.1",
	ProviderGemini:   "gemini-2.5-flash",
}

// ClientFactory resolves or creates an ILLMClient
type ClientFactory struct {
	db       *gorm.DB
	override domain.ILLMClient
}

// NewClientFactory creates a new ClientFactory
func NewClientFactory(db *gorm.DB) *ClientFactory {
	return &ClientFactory{db: db}
}

// SetClientOverride forces every resolution to return the given client. Used by tests and by
// deterministic tooling that needs to bypass provider discovery.
func (f *ClientFactory) SetClientOverride(client domain.ILLMClient) {
	f.override = client
}

// ResolveClient finds the LLM client used by the copilot.
//
// The copilot is funded by the platform: by DEFAULT it only uses the environment keys
// (DEEPSEEK_API_KEY, OPENAI_API_KEY, GEMINI_API_KEY). Workspace credentials are meant for workflow
// execution nodes, not for the copilot — using them here made a stale workspace credential break
// generation with an opaque 401.
//
// A deployment that explicitly wants workspace-owned keys can opt in with
// AI_COPILOT_USE_WORKSPACE_CREDENTIALS=true; in that case a rejected credential still falls back to
// the platform key and the user is told which credential was refused.
func (f *ClientFactory) ResolveClient(ctx context.Context, workspaceID string, requestedModel string) domain.ILLMClient {
	if f.override != nil {
		return f.override
	}

	// Local development and tests can pin a workspace to the deterministic mock.
	if workspaceID == "ws-test" || workspaceID == "mock" || requestedModel == "mock" {
		return NewMockLLMClient()
	}

	modelName := strings.TrimSpace(requestedModel)
	explicitModel := modelName != ""
	if !explicitModel {
		modelName = strings.TrimSpace(os.Getenv("DEEPSEEK_MODEL"))
		if modelName == "" {
			modelName = DefaultModel
		}
	}

	sources := make([]credentialSource, 0, 2)

	// Optional: workspace-owned credentials, only when the deployment opts in.
	if useWorkspaceCredentials() {
		sources = append(sources, f.workspaceCredentialSources(ctx, workspaceID, modelName, explicitModel)...)
	}

	// Platform environment keys are the default source.
	if source := f.environmentSource(modelName, explicitModel); source != nil {
		sources = append(sources, *source)
	}
	if client := newFallbackClient(sources); client != nil {
		return client
	}

	// 3. Deterministic mock, only when explicitly allowed.
	if os.Getenv("ENV") == "test" || strings.EqualFold(os.Getenv("ALLOW_MOCK_LLM"), "true") {
		return NewMockLLMClient()
	}

	return nil
}

// clientFromWorkspaceCredentials builds a client from the workspace's own credential records.
func (f *ClientFactory) workspaceCredentialSources(
	ctx context.Context,
	workspaceID string,
	modelName string,
	explicitModel bool,
) []credentialSource {
	if f.db == nil || workspaceID == "" {
		return nil
	}

	var credentials []model.Credential
	if err := f.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("created_at asc").
		Find(&credentials).Error; err != nil {
		return nil
	}

	requested := ProviderForModel(modelName)
	sources := make([]credentialSource, 0, len(credentials))

	// First pass: a credential for the requested provider.
	for _, credential := range credentials {
		provider := providerForCredential(credential)
		if provider == "" || provider != requested {
			continue
		}
		secret := extractCredentialSecret(credential.Value)
		if !looksLikeAPIKey(secret) {
			// A stored payload that is not a usable key (a JSON blob, an OAuth bundle, an empty
			// value) must never be sent to the provider as if it were one.
			continue
		}
		if client := clientForProvider(provider, secret, modelName); client != nil {
			sources = append(sources, credentialSource{
				client: client,
				label:  fmt.Sprintf("credencial \"%s\" do workspace", credential.Name),
			})
		}
	}

	// Second pass: any usable provider, but only when the caller did not pick a specific model.
	if explicitModel {
		return sources
	}
	for _, credential := range credentials {
		provider := providerForCredential(credential)
		if provider == "" {
			continue
		}
		secret := extractCredentialSecret(credential.Value)
		if !looksLikeAPIKey(secret) {
			continue
		}
		if client := clientForProvider(provider, secret, DefaultModels[provider]); client != nil {
			sources = append(sources, credentialSource{
				client: client,
				label:  fmt.Sprintf("credencial \"%s\" do workspace", credential.Name),
			})
		}
	}

	return sources
}

// environmentSource builds a client from platform environment variables.
func (f *ClientFactory) environmentSource(modelName string, explicitModel bool) *credentialSource {
	requested := ProviderForModel(modelName)

	if client := clientForProvider(requested, providerEnvKey(requested), modelName); client != nil {
		return &credentialSource{client: client, label: "chave da plataforma"}
	}
	if explicitModel {
		return nil
	}

	// Fall back to whichever provider is configured on the platform.
	for _, provider := range []string{ProviderDeepSeek, ProviderOpenAI, ProviderGemini} {
		if provider == requested {
			continue
		}
		if client := clientForProvider(provider, providerEnvKey(provider), DefaultModels[provider]); client != nil {
			return &credentialSource{client: client, label: "chave da plataforma"}
		}
	}

	return nil
}

// clientForProvider instantiates the client for a provider, or nil when unusable.
func clientForProvider(provider string, apiKey string, modelName string) domain.ILLMClient {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil
	}
	if modelName == "" {
		modelName = DefaultModels[provider]
	}

	switch provider {
	case ProviderGemini:
		return NewGeminiClient(apiKey, modelName)
	case ProviderOpenAI:
		baseURL := strings.TrimSpace(os.Getenv("OPENAI_BASE_URL"))
		if baseURL == "" {
			baseURL = DefaultBaseURLs[ProviderOpenAI]
		}
		return NewOpenAIClient(apiKey, baseURL, modelName)
	case ProviderDeepSeek:
		baseURL := strings.TrimSpace(os.Getenv("DEEPSEEK_BASE_URL"))
		if baseURL == "" {
			baseURL = DefaultBaseURLs[ProviderDeepSeek]
		}
		return NewOpenAIClient(apiKey, baseURL, modelName)
	default:
		return nil
	}
}

// providerEnvKey returns the platform API key for a provider.
func providerEnvKey(provider string) string {
	return os.Getenv(EnvKeyName(provider))
}

// EnvKeyName returns the environment variable holding the platform key for a provider.
func EnvKeyName(provider string) string {
	switch provider {
	case ProviderGemini:
		return "GEMINI_API_KEY"
	case ProviderOpenAI:
		return "OPENAI_API_KEY"
	case ProviderDeepSeek:
		return "DEEPSEEK_API_KEY"
	default:
		return ""
	}
}

// envFlagDefault reports whether an environment variable is truthy, with a fallback when unset.
func envFlagDefault(name string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return strings.EqualFold(value, "true") || value == "1"
}

// useWorkspaceCredentials reports whether the deployment opted into workspace-owned copilot keys.
//
// Default is false: the copilot runs on the platform environment key. Workspace credentials exist
// for workflow execution nodes, and letting them feed the copilot meant one stale credential broke
// generation with a confusing 401.
func useWorkspaceCredentials() bool {
	return envFlagDefault("AI_COPILOT_USE_WORKSPACE_CREDENTIALS", false)
}

// ProviderForModel infers the provider from a model identifier.
func ProviderForModel(modelName string) string {
	lowered := strings.ToLower(strings.TrimSpace(modelName))
	switch {
	case strings.Contains(lowered, "gemini"):
		return ProviderGemini
	case strings.HasPrefix(lowered, "gpt"),
		strings.HasPrefix(lowered, "o1"),
		strings.HasPrefix(lowered, "o3"),
		strings.HasPrefix(lowered, "o4"):
		return ProviderOpenAI
	default:
		return ProviderDeepSeek
	}
}

// providerForCredential classifies a stored credential by its declared type or provider.
func providerForCredential(credential model.Credential) string {
	haystack := strings.ToLower(credential.Type + " " + credential.Provider)

	switch {
	case strings.Contains(haystack, "deepseek"):
		return ProviderDeepSeek
	case strings.Contains(haystack, "gemini"), strings.Contains(haystack, "google_ai"),
		strings.Contains(haystack, "googleai"), strings.Contains(haystack, "generativelanguage"):
		return ProviderGemini
	case strings.Contains(haystack, "openai"), strings.Contains(haystack, "gpt"):
		return ProviderOpenAI
	default:
		return ""
	}
}

func extractCredentialSecret(val string) string {
	val = strings.TrimSpace(val)
	if strings.HasPrefix(val, "{") {
		var m map[string]any
		if err := json.Unmarshal([]byte(val), &m); err == nil {
			for _, field := range []string{"apiKey", "api_key", "key", "secret", "token", "accessToken", "access_token"} {
				if value, ok := m[field].(string); ok && strings.TrimSpace(value) != "" {
					return strings.TrimSpace(value)
				}
			}
		}
		// A JSON payload without a recognisable secret is not a key. Returning it would send a blob
		// to the provider and produce a confusing 401.
		return ""
	}
	return val
}

// looksLikeAPIKey rejects values that cannot be an API key, so a malformed credential is skipped
// instead of being used (and rejected remotely with an authentication error).
func looksLikeAPIKey(secret string) bool {
	secret = strings.TrimSpace(secret)
	if len(secret) < 8 || len(secret) > 512 {
		return false
	}
	if strings.ContainsAny(secret, "{} \t\n\r\"") {
		return false
	}
	return true
}
