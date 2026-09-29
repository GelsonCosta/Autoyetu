package deepseek

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

const (
	defaultBaseURL       = "https://api.deepseek.com"
	defaultChatModel     = "deepseek-v4-pro"
	defaultReasonerModel = "deepseek-reasoner"
	defaultFlashModel    = "deepseek-v4-flash"
	defaultVisionModel   = "deepseek-v4-flash-vision-exp"
	defaultIcon          = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/deepseek/default.svg"
)

var deepSeekHTTPClient = &http.Client{
	Timeout: 240 * time.Second, // Long timeout to accommodate DeepSeek-R1 reasoning chains
}

// -----------------------------------------------------------------------------
// API Request & Response Types
// -----------------------------------------------------------------------------

// ChatMessage represents a single message in the conversation
type ChatMessage struct {
	Role             string `json:"role"`
	Content          any    `json:"content"` // string or []MultimodalContentPart
	ReasoningContent string `json:"reasoning_content,omitempty"`
}

// MultimodalContentPart represents text or image part for vision
type MultimodalContentPart struct {
	Type     string         `json:"type"` // "text" or "image_url"
	Text     string         `json:"text,omitempty"`
	ImageURL *ImageURLParam `json:"image_url,omitempty"`
}

// ImageURLParam holds the image URL or base64 data URI
type ImageURLParam struct {
	URL string `json:"url"`
}

// ResponseFormat specifies the desired output structure (e.g., json_object)
type ResponseFormat struct {
	Type string `json:"type"` // "json_object" or "text"
}

// ChatCompletionRequest is the payload sent to /chat/completions
type ChatCompletionRequest struct {
	Model          string          `json:"model"`
	Messages       []ChatMessage   `json:"messages"`
	Temperature    *float64        `json:"temperature,omitempty"`
	MaxTokens      *int            `json:"max_tokens,omitempty"`
	TopP           *float64        `json:"top_p,omitempty"`
	ResponseFormat *ResponseFormat `json:"response_format,omitempty"`
	Stop           []string        `json:"stop,omitempty"`
	Stream         bool            `json:"stream"`
}

// ChatChoice is a single completion choice
type ChatChoice struct {
	Index        int         `json:"index"`
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

// UsageDetails reports token counts
type UsageDetails struct {
	PromptTokens          int `json:"prompt_tokens"`
	CompletionTokens      int `json:"completion_tokens"`
	TotalTokens           int `json:"total_tokens"`
	PromptCacheHitTokens  int `json:"prompt_cache_hit_tokens,omitempty"`
	PromptCacheMissTokens int `json:"prompt_cache_miss_tokens,omitempty"`
}

// ChatCompletionResponse is the response from /chat/completions
type ChatCompletionResponse struct {
	ID      string       `json:"id"`
	Object  string       `json:"object"`
	Created int64        `json:"created"`
	Model   string       `json:"model"`
	Choices []ChatChoice `json:"choices"`
	Usage   UsageDetails `json:"usage"`
}

// APIErrorDetail holds error metadata from DeepSeek API
type APIErrorDetail struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Param   any    `json:"param"`
	Code    string `json:"code"`
}

// APIErrorResponse represents an error payload
type APIErrorResponse struct {
	Error APIErrorDetail `json:"error"`
}

// -----------------------------------------------------------------------------
// Token & Credential Resolution
// -----------------------------------------------------------------------------

// resolveDeepSeekToken extracts the API Key from params.Data or the selected Credential
func resolveDeepSeekToken(params orchestrator.ExecutorParams) (string, error) {
	// 1. Direct manual apiKey in node parameters
	if apiKeyRaw, ok := params.Data["apiKey"].(string); ok && apiKeyRaw != "" {
		rendered, _ := template.Render(apiKeyRaw, params.Context)
		if rendered != "" {
			return normalizeToken(rendered), nil
		}
	}

	// 2. Fetch from Database using credentialId
	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial DeepSeek selecionada (credentialId obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return normalizeToken(decrypted), nil
				}
			}

			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"apiKey", "key", "api_key", "token", "value"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return normalizeToken(val), nil
							}
						}
					}
					return normalizeToken(decrypted), nil
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada (%s) não possui uma API Key válida para a DeepSeek", credID)
}

func normalizeToken(tok string) string {
	tok = strings.TrimSpace(tok)
	tok = strings.TrimPrefix(tok, "Bearer ")
	return tok
}

// -----------------------------------------------------------------------------
// API Client Execution
// -----------------------------------------------------------------------------

// CallDeepSeekChat dispatches a request to the DeepSeek Chat Completions API
func CallDeepSeekChat(ctx context.Context, apiKey, baseURL string, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da DeepSeek é obrigatória")
	}

	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	endpoint := fmt.Sprintf("%s/chat/completions", baseURL)

	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao serializar requisição DeepSeek: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição HTTP para DeepSeek: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
	httpReq.Header.Set("User-Agent", "Autoyetu-Workflow/1.0")

	resp, err := deepSeekHTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("erro de conexão com a API DeepSeek (%s): %w", endpoint, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta da API DeepSeek: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr APIErrorResponse
		if err := json.Unmarshal(respBytes, &apiErr); err == nil && apiErr.Error.Message != "" {
			return nil, fmt.Errorf("erro da API DeepSeek (HTTP %d, %s): %s", resp.StatusCode, apiErr.Error.Code, apiErr.Error.Message)
		}
		return nil, fmt.Errorf("erro da API DeepSeek (HTTP %d): %s", resp.StatusCode, string(respBytes))
	}

	var chatResp ChatCompletionResponse
	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return nil, fmt.Errorf("falha ao decodificar JSON da API DeepSeek: %w | Resposta bruta: %s", err, string(respBytes))
	}

	return &chatResp, nil
}
