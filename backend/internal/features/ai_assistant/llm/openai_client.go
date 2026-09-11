package llm

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	json "github.com/goccy/go-json"
)

// OpenAIClient implements domain.ILLMClient for OpenAI, DeepSeek, Ollama, etc.
type OpenAIClient struct {
	apiKey  string
	baseURL string
	model   string

	// toolsUnsupported is set when the endpoint rejects the "tools" parameter. It is remembered per
	// client instance (one per request) so the agentic loop degrades after a single failed attempt.
	toolsUnsupported atomic.Bool
}

// NewOpenAIClient creates a new OpenAI compatible client
func NewOpenAIClient(apiKey, baseURL, model string) *OpenAIClient {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	if model == "" {
		model = "gpt-4.1"
	}
	return &OpenAIClient{
		apiKey:  apiKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
	}
}

// SupportsJSONSchema reports whether the endpoint accepts "response_format: json_schema".
// OpenAI does; DeepSeek and most OpenAI-compatible servers only accept "json_object".
// The LLM_JSON_SCHEMA environment variable overrides auto-detection.
func (oc *OpenAIClient) SupportsJSONSchema() bool {
	if override := strings.TrimSpace(os.Getenv("LLM_JSON_SCHEMA")); override != "" {
		return strings.EqualFold(override, "true")
	}
	return strings.Contains(strings.ToLower(oc.baseURL), "openai.com")
}

// SupportsToolCalling reports whether the endpoint accepts the "tools" parameter.
//
// Tool calling is part of the OpenAI-compatible Chat Completions contract and is documented by
// OpenAI, DeepSeek (https://api-docs.deepseek.com/guides/tool_calls) and most compatible servers,
// so it is enabled by default. Two escape hatches exist:
//   - LLM_TOOL_CALLING=false disables it explicitly;
//   - if a server rejects the parameter with a 4xx mentioning tools, the call is transparently
//     retried without it and tool calling is disabled for the rest of the request.
func (oc *OpenAIClient) SupportsToolCalling() bool {
	if override := strings.TrimSpace(os.Getenv("LLM_TOOL_CALLING")); override != "" {
		return strings.EqualFold(override, "true")
	}
	return !oc.toolsUnsupported.Load()
}

// StreamCompletion streams responses from OpenAI compatible API
func (oc *OpenAIClient) StreamCompletion(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	onChunk func(chunk string) error,
	opts ...domain.CompletionOptions,
) (string, error) {
	text, _, err := oc.stream(ctx, systemPrompt, messages, nil, requestedSchema(opts), onChunk)
	return text, err
}

// StreamCompletionWithTools streams a completion that may request tool invocations.
func (oc *OpenAIClient) StreamCompletionWithTools(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	tools []domain.ToolDefinition,
	onChunk func(chunk string) error,
) (string, []domain.ToolCall, error) {
	// Once the endpoint has rejected tools, stop paying for a failing round-trip every turn.
	if oc.toolsUnsupported.Load() {
		text, _, err := oc.stream(ctx, systemPrompt, messages, nil, nil, onChunk)
		return text, nil, err
	}

	text, calls, err := oc.stream(ctx, systemPrompt, messages, tools, nil, onChunk)
	if err == nil || !isToolsRejection(err) {
		return text, calls, err
	}

	// The server does not know the "tools" parameter: degrade to the plain JSON path instead of
	// failing the whole request.
	oc.toolsUnsupported.Store(true)

	text, _, retryErr := oc.stream(ctx, systemPrompt, messages, nil, nil, onChunk)
	if retryErr != nil {
		return "", nil, retryErr
	}
	return text, nil, nil
}

// stream performs a single streaming completion.
//
// When tools are present the request omits response_format: the model either calls a tool or
// writes the final JSON answer as plain text, and mixing both parameters is rejected by several
// OpenAI-compatible providers.
func (oc *OpenAIClient) stream(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	tools []domain.ToolDefinition,
	schema map[string]any,
	onChunk func(chunk string) error,
) (string, []domain.ToolCall, error) {
	client := &http.Client{Timeout: 120 * time.Second}
	urlStr := fmt.Sprintf("%s/chat/completions", oc.baseURL)

	payloadMessages := make([]map[string]any, 0, len(messages)+1)
	if systemPrompt != "" {
		payloadMessages = append(payloadMessages, map[string]any{
			"role":    "system",
			"content": systemPrompt,
		})
	}
	for _, m := range messages {
		payloadMessages = append(payloadMessages, toOpenAIMessage(m))
	}

	reqBody := map[string]any{
		"model":       oc.model,
		"messages":    payloadMessages,
		"temperature": 0.2,
		"stream":      true,
	}
	if maxTokens := maxTokensFromEnv(); maxTokens > 0 {
		reqBody["max_tokens"] = maxTokens
	}

	if len(tools) > 0 {
		reqBody["tools"] = toOpenAITools(tools)
		reqBody["tool_choice"] = "auto"
	} else if schema != nil && oc.SupportsJSONSchema() {
		reqBody["response_format"] = map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"name":   "autoyetu_workflow_plan",
				"strict": false,
				"schema": schema,
			},
		}
	} else {
		reqBody["response_format"] = map[string]any{"type": "json_object"}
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
	if oc.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", oc.apiKey))
	}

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
	accumulator := newToolCallAccumulator()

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

		var chunkObj openAIStreamChunk
		if err := json.Unmarshal([]byte(dataStr), &chunkObj); err != nil {
			continue
		}

		for _, choice := range chunkObj.Choices {
			if choice.Delta.Content != "" {
				accumulated.WriteString(choice.Delta.Content)
				if onChunk != nil {
					_ = onChunk(choice.Delta.Content)
				}
			}
			for _, fragment := range choice.Delta.ToolCalls {
				accumulator.add(fragment)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return accumulated.String(), accumulator.calls(), err
	}

	return accumulated.String(), accumulator.calls(), nil
}

// apiError is a non-2xx response from an OpenAI-compatible endpoint. The status code and body are
// kept structured so the caller can decide how to degrade (e.g. unsupported parameters).
type apiError struct {
	StatusCode int
	Body       string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("LLM API error (status %d): %s", e.StatusCode, e.Body)
}

// isToolsRejection reports whether an error means "this server does not accept the tools parameter"
// rather than a genuine bad request. The body must mention tools to avoid masking real 400s.
func isToolsRejection(err error) bool {
	var apiErr *apiError
	if !errors.As(err, &apiErr) {
		return false
	}
	if apiErr.StatusCode < 400 || apiErr.StatusCode >= 500 {
		return false
	}

	body := strings.ToLower(apiErr.Body)
	return strings.Contains(body, "tool")
}

// isAuthRejection reports whether the provider refused the credential. Used to try the next
// configured credential instead of failing the whole request.
func isAuthRejection(err error) bool {
	var apiErr *apiError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.StatusCode == http.StatusUnauthorized || apiErr.StatusCode == http.StatusForbidden
}

// IsAuthError reports whether an error is an authentication failure, so callers can explain it in
// terms the user can act on instead of echoing the raw provider payload.
func IsAuthError(err error) bool {
	return isAuthRejection(err)
}

// openAIStreamChunk mirrors the subset of the streaming payload the copilot consumes.
type openAIStreamChunk struct {
	Choices []struct {
		Delta struct {
			Content   string                   `json:"content"`
			ToolCalls []openAIToolCallFragment `json:"tool_calls"`
		} `json:"delta"`
	} `json:"choices"`
}

// openAIToolCallFragment is a single streamed fragment of a tool invocation.
type openAIToolCallFragment struct {
	Index    int    `json:"index"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// toolCallAccumulator reassembles tool calls whose arguments arrive in fragments, indexed by the
// provider. This is the fiddly part of tool calling and is covered by unit tests.
type toolCallAccumulator struct {
	order   []int
	byIndex map[int]*domain.ToolCall
	raw     map[int]*strings.Builder
}

func newToolCallAccumulator() *toolCallAccumulator {
	return &toolCallAccumulator{
		byIndex: make(map[int]*domain.ToolCall),
		raw:     make(map[int]*strings.Builder),
	}
}

func (a *toolCallAccumulator) add(fragment openAIToolCallFragment) {
	call, exists := a.byIndex[fragment.Index]
	if !exists {
		call = &domain.ToolCall{}
		a.byIndex[fragment.Index] = call
		a.raw[fragment.Index] = &strings.Builder{}
		a.order = append(a.order, fragment.Index)
	}

	// The identifier and the function name are usually sent once, in the first fragment.
	if fragment.ID != "" {
		call.ID = fragment.ID
	}
	if fragment.Function.Name != "" {
		call.Name = fragment.Function.Name
	}
	if fragment.Function.Arguments != "" {
		a.raw[fragment.Index].WriteString(fragment.Function.Arguments)
	}
}

func (a *toolCallAccumulator) calls() []domain.ToolCall {
	if len(a.order) == 0 {
		return nil
	}

	calls := make([]domain.ToolCall, 0, len(a.order))
	for _, index := range a.order {
		call := a.byIndex[index]
		call.RawArguments = a.raw[index].String()
		call.Arguments = parseToolArguments(call.RawArguments)
		calls = append(calls, *call)
	}
	return calls
}

// parseToolArguments decodes the accumulated JSON arguments, tolerating models that emit nothing.
func parseToolArguments(raw string) map[string]any {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return map[string]any{}
	}

	var args map[string]any
	if err := json.Unmarshal([]byte(trimmed), &args); err != nil || args == nil {
		return map[string]any{}
	}
	return args
}

// toOpenAITools converts the tool contract into the provider payload.
func toOpenAITools(tools []domain.ToolDefinition) []map[string]any {
	converted := make([]map[string]any, 0, len(tools))
	for _, tool := range tools {
		converted = append(converted, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        tool.Name,
				"description": tool.Description,
				"parameters":  tool.Parameters,
			},
		})
	}
	return converted
}

// toOpenAIMessage maps a conversation turn, including tool calls and tool results.
func toOpenAIMessage(message domain.ChatMessage) map[string]any {
	payload := map[string]any{
		"role":    string(message.Role),
		"content": message.Content,
	}

	if len(message.ToolCalls) > 0 {
		calls := make([]map[string]any, 0, len(message.ToolCalls))
		for _, call := range message.ToolCalls {
			arguments := call.RawArguments
			if arguments == "" {
				encoded, _ := json.Marshal(call.Arguments)
				arguments = string(encoded)
			}
			calls = append(calls, map[string]any{
				"id":   call.ID,
				"type": "function",
				"function": map[string]any{
					"name":      call.Name,
					"arguments": arguments,
				},
			})
		}
		payload["tool_calls"] = calls
	}

	if message.Role == domain.RoleTool && message.ToolCallID != "" {
		payload["tool_call_id"] = message.ToolCallID
	}

	return payload
}
