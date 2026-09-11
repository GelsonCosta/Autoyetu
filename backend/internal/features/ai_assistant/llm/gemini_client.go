package llm

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	json "github.com/goccy/go-json"
)

// GeminiClient implements domain.ILLMClient for Google Gemini
type GeminiClient struct {
	apiKey  string
	model   string
	baseURL string
}

// defaultGeminiBaseURL is the Generative Language API root; overridable in tests.
const defaultGeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"

// NewGeminiClient creates a new Gemini client
func NewGeminiClient(apiKey, model string) *GeminiClient {
	if model == "" {
		model = "gemini-2.5-flash"
	}
	return &GeminiClient{
		apiKey:  apiKey,
		model:   model,
		baseURL: defaultGeminiBaseURL,
	}
}

// SupportsJSONSchema reports that Gemini can enforce a responseSchema while decoding.
func (gc *GeminiClient) SupportsJSONSchema() bool { return true }

// SupportsToolCalling reports whether function declarations are enabled for this deployment.
//
// Gemini supports function calling natively. Unlike the OpenAI-compatible path, this provider uses
// a different request/response shape (functionDeclarations / functionCall / functionResponse) that
// has not yet been validated against the live API from this codebase, so it stays opt-in behind
// LLM_TOOL_CALLING=true instead of being enabled by default.
func (gc *GeminiClient) SupportsToolCalling() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("LLM_TOOL_CALLING")), "true")
}

// StreamCompletion streams responses from Gemini API
func (gc *GeminiClient) StreamCompletion(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	onChunk func(chunk string) error,
	opts ...domain.CompletionOptions,
) (string, error) {
	text, _, err := gc.stream(ctx, systemPrompt, messages, nil, requestedSchema(opts), onChunk)
	return text, err
}

// StreamCompletionWithTools streams a completion that may request tool invocations.
func (gc *GeminiClient) StreamCompletionWithTools(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	tools []domain.ToolDefinition,
	onChunk func(chunk string) error,
) (string, []domain.ToolCall, error) {
	return gc.stream(ctx, systemPrompt, messages, tools, nil, onChunk)
}

func (gc *GeminiClient) stream(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	tools []domain.ToolDefinition,
	schema map[string]any,
	onChunk func(chunk string) error,
) (string, []domain.ToolCall, error) {
	client := &http.Client{Timeout: 120 * time.Second}
	urlStr := fmt.Sprintf(
		"%s/models/%s:streamGenerateContent?key=%s&alt=sse",
		gc.baseURL,
		gc.model,
		gc.apiKey,
	)

	contents := make([]map[string]any, 0, len(messages))
	for _, message := range messages {
		contents = append(contents, toGeminiContent(message))
	}

	generationConfig := map[string]any{
		"temperature": 0.2,
	}
	if maxTokens := maxTokensFromEnv(); maxTokens > 0 {
		generationConfig["maxOutputTokens"] = maxTokens
	}
	if len(tools) == 0 {
		generationConfig["responseMimeType"] = "application/json"
		if schema != nil {
			generationConfig["responseSchema"] = toGeminiSchema(schema)
		}
	}

	reqBody := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []any{
				map[string]any{"text": systemPrompt},
			},
		},
		"contents":         contents,
		"generationConfig": generationConfig,
	}
	if len(tools) > 0 {
		reqBody["tools"] = []map[string]any{
			{"functionDeclarations": toGeminiFunctionDeclarations(tools)},
		}
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", urlStr, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return "", nil, &apiError{StatusCode: resp.StatusCode, Body: fmt.Sprint(errResp)}
	}

	var accumulated strings.Builder
	calls := make([]domain.ToolCall, 0)

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		dataStr := strings.TrimPrefix(line, "data: ")
		if strings.TrimSpace(dataStr) == "" || dataStr == "[DONE]" {
			continue
		}

		var chunkObj geminiStreamChunk
		if err := json.Unmarshal([]byte(dataStr), &chunkObj); err != nil {
			continue
		}

		for _, candidate := range chunkObj.Candidates {
			for _, part := range candidate.Content.Parts {
				if part.Text != "" {
					accumulated.WriteString(part.Text)
					if onChunk != nil {
						_ = onChunk(part.Text)
					}
				}
				if part.FunctionCall != nil && part.FunctionCall.Name != "" {
					calls = append(calls, domain.ToolCall{
						ID:           fmt.Sprintf("gemini_call_%d", len(calls)+1),
						Name:         part.FunctionCall.Name,
						Arguments:    part.FunctionCall.Args,
						RawArguments: "",
					})
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return accumulated.String(), calls, err
	}

	return accumulated.String(), calls, nil
}

// geminiStreamChunk mirrors the subset of the streaming payload the copilot consumes.
type geminiStreamChunk struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text         string `json:"text"`
				FunctionCall *struct {
					Name string         `json:"name"`
					Args map[string]any `json:"args"`
				} `json:"functionCall"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

// toGeminiContent maps a conversation turn to a Gemini content object.
//
// Gemini represents function results as parts inside a "user" turn, and function invocations as
// parts inside a "model" turn.
func toGeminiContent(message domain.ChatMessage) map[string]any {
	if message.Role == domain.RoleTool {
		name := message.ToolName
		if name == "" {
			name = message.ToolCallID
		}
		return map[string]any{
			"role": "user",
			"parts": []any{
				map[string]any{
					"functionResponse": map[string]any{
						"name":     name,
						"response": geminiToolResponse(message.Content),
					},
				},
			},
		}
	}

	role := string(message.Role)
	switch role {
	case "assistant":
		role = "model"
	case "system":
		role = "user"
	}

	parts := make([]any, 0, len(message.ToolCalls)+1)
	if message.Content != "" {
		parts = append(parts, map[string]any{"text": message.Content})
	}
	for _, call := range message.ToolCalls {
		parts = append(parts, map[string]any{
			"functionCall": map[string]any{
				"name": call.Name,
				"args": call.Arguments,
			},
		})
	}
	if len(parts) == 0 {
		parts = append(parts, map[string]any{"text": ""})
	}

	return map[string]any{
		"role":  role,
		"parts": parts,
	}
}

// geminiToolResponse converts the JSON payload produced by a tool into the object Gemini expects.
func geminiToolResponse(content string) map[string]any {
	trimmed := strings.TrimSpace(content)
	if trimmed != "" {
		var decoded map[string]any
		if err := json.Unmarshal([]byte(trimmed), &decoded); err == nil && decoded != nil {
			return decoded
		}
		return map[string]any{"result": trimmed}
	}
	return map[string]any{}
}

// toGeminiFunctionDeclarations converts the tool contract into Gemini function declarations.
func toGeminiFunctionDeclarations(tools []domain.ToolDefinition) []map[string]any {
	declarations := make([]map[string]any, 0, len(tools))
	for _, tool := range tools {
		declarations = append(declarations, map[string]any{
			"name":        tool.Name,
			"description": tool.Description,
			"parameters":  toGeminiSchema(tool.Parameters),
		})
	}
	return declarations
}
