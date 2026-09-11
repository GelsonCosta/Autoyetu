package llm

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

// writeSSE streams a canned event-stream response.
func writeSSE(body io.Writer, events ...string) {
	for _, event := range events {
		_, _ = io.WriteString(body, "data: "+event+"\n\n")
	}
	_, _ = io.WriteString(body, "data: [DONE]\n\n")
}

func TestOpenAIClientReassemblesFragmentedToolCalls(t *testing.T) {
	var receivedBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		receivedBody = string(raw)

		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w,
			`{"choices":[{"delta":{"content":"A verificar o schema. "}}]}`,
			// Arguments arrive split across several chunks, as providers do.
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"get_node_schema","arguments":"{\"type\":\"NOTIFY_"}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"SLACK\"}"}}]}}]}`,
		)
	}))
	defer server.Close()

	client := NewOpenAIClient("test-key", server.URL, "test-model")
	text, calls, err := client.StreamCompletionWithTools(
		context.Background(),
		"system",
		[]domain.ChatMessage{{Role: domain.RoleUser, Content: "olá"}},
		[]domain.ToolDefinition{{
			Name:        "get_node_schema",
			Description: "schema",
			Parameters:  map[string]any{"type": "object"},
		}},
		nil,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if text != "A verificar o schema. " {
		t.Errorf("unexpected assistant text: %q", text)
	}
	if len(calls) != 1 {
		t.Fatalf("expected exactly 1 tool call, got %d", len(calls))
	}
	if calls[0].Name != "get_node_schema" {
		t.Errorf("unexpected tool name: %s", calls[0].Name)
	}
	if calls[0].ID != "call_1" {
		t.Errorf("unexpected tool call id: %s", calls[0].ID)
	}
	// The fragmented JSON must be assembled before decoding.
	if calls[0].Arguments["type"] != "NOTIFY_SLACK" {
		t.Errorf("arguments were not reassembled: %v (raw=%q)", calls[0].Arguments, calls[0].RawArguments)
	}

	if !strings.Contains(receivedBody, `"tools"`) || !strings.Contains(receivedBody, `"get_node_schema"`) {
		t.Errorf("request must advertise the tools, got: %s", receivedBody)
	}
	if strings.Contains(receivedBody, "response_format") {
		t.Error("tool requests must not mix response_format with tools")
	}
}

func TestOpenAIClientMapsToolResultsBackToTheModel(t *testing.T) {
	var receivedBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		receivedBody = string(raw)
		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w, `{"choices":[{"delta":{"content":"{}"}}]}`)
	}))
	defer server.Close()

	client := NewOpenAIClient("test-key", server.URL, "test-model")
	_, _, err := client.StreamCompletionWithTools(
		context.Background(),
		"system",
		[]domain.ChatMessage{
			{Role: domain.RoleAssistant, ToolCalls: []domain.ToolCall{{
				ID: "call_9", Name: "validate_plan", Arguments: map[string]any{"steps": []any{}},
			}}},
			{Role: domain.RoleTool, ToolCallID: "call_9", ToolName: "validate_plan", Content: `{"ok":true}`},
		},
		[]domain.ToolDefinition{{Name: "validate_plan", Parameters: map[string]any{"type": "object"}}},
		nil,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(receivedBody, `"tool_calls"`) {
		t.Errorf("assistant tool calls must be echoed back, got: %s", receivedBody)
	}
	if !strings.Contains(receivedBody, `"tool_call_id":"call_9"`) {
		t.Errorf("tool results must carry their call id, got: %s", receivedBody)
	}
	if !strings.Contains(receivedBody, `"role":"tool"`) {
		t.Errorf("tool role missing from the request, got: %s", receivedBody)
	}
}

func TestOpenAIClientWithoutToolsKeepsJSONMode(t *testing.T) {
	var receivedBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		receivedBody = string(raw)
		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w, `{"choices":[{"delta":{"content":"{}"}}]}`)
	}))
	defer server.Close()

	client := NewOpenAIClient("test-key", server.URL, "test-model")
	if _, err := client.StreamCompletion(context.Background(), "system",
		[]domain.ChatMessage{{Role: domain.RoleUser, Content: "olá"}}, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(receivedBody, `"response_format":{"type":"json_object"}`) {
		t.Errorf("non-tool requests must keep JSON mode, got: %s", receivedBody)
	}
}

// TestOpenAIClientDegradesWhenToolsAreRejected covers OpenAI-compatible servers that do not
// implement the "tools" parameter: the request must not fail, it must fall back to plain JSON
// generation and stop retrying tools.
func TestOpenAIClientDegradesWhenToolsAreRejected(t *testing.T) {
	var (
		attemptsWithTools    int
		attemptsWithoutTools int
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)

		if strings.Contains(body, `"tools"`) {
			attemptsWithTools++
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":{"message":"Unrecognized request argument supplied: tools"}}`)
			return
		}

		attemptsWithoutTools++
		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w, `{"choices":[{"delta":{"content":"{\"thinking\":\"ok\"}"}}]}`)
	}))
	defer server.Close()

	client := NewOpenAIClient("test-key", server.URL, "test-model")
	if !client.SupportsToolCalling() {
		t.Fatal("tool calling is enabled by default for OpenAI-compatible endpoints")
	}

	text, calls, err := client.StreamCompletionWithTools(
		context.Background(),
		"system",
		[]domain.ChatMessage{{Role: domain.RoleUser, Content: "olá"}},
		[]domain.ToolDefinition{{Name: "validate_plan", Parameters: map[string]any{"type": "object"}}},
		nil,
	)
	if err != nil {
		t.Fatalf("a rejection of the tools parameter must not fail the request: %v", err)
	}
	if text == "" {
		t.Error("expected the degraded completion to be returned")
	}
	if len(calls) != 0 {
		t.Errorf("degraded calls cannot return tool invocations, got %d", len(calls))
	}
	if attemptsWithTools != 1 || attemptsWithoutTools != 1 {
		t.Fatalf("expected 1 rejected + 1 degraded attempt, got %d + %d", attemptsWithTools, attemptsWithoutTools)
	}

	// The capability is remembered: subsequent turns skip the failing request entirely.
	if client.SupportsToolCalling() {
		t.Error("tool calling must stay disabled after the endpoint rejected it")
	}
	if _, _, err := client.StreamCompletionWithTools(
		context.Background(),
		"system",
		[]domain.ChatMessage{{Role: domain.RoleUser, Content: "olá"}},
		[]domain.ToolDefinition{{Name: "validate_plan", Parameters: map[string]any{"type": "object"}}},
		nil,
	); err != nil {
		t.Fatalf("unexpected error on the degraded retry: %v", err)
	}
	if attemptsWithTools != 1 {
		t.Errorf("no further request may include tools, got %d", attemptsWithTools)
	}
}

// TestIsToolsRejectionIgnoresUnrelatedErrors makes sure a genuine bad request is not silently
// retried as if the provider lacked tool support.
func TestIsToolsRejectionIgnoresUnrelatedErrors(t *testing.T) {
	if isToolsRejection(&apiError{StatusCode: 400, Body: `{"error":{"message":"messages is required"}}`}) {
		t.Error("a generic 400 must not be treated as a tool-support problem")
	}
	if isToolsRejection(&apiError{StatusCode: 500, Body: `{"error":{"message":"tools exploded"}}`}) {
		t.Error("server errors must not be treated as a tool-support problem")
	}
	if !isToolsRejection(&apiError{StatusCode: 400, Body: `{"error":{"message":"unknown parameter: tools"}}`}) {
		t.Error("a 4xx mentioning tools must be treated as unsupported tool calling")
	}
}

func TestGeminiClientParsesFunctionCalls(t *testing.T) {
	var receivedBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		receivedBody = string(raw)
		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w,
			`{"candidates":[{"content":{"parts":[{"text":"A consultar. "}]}}]}`,
			`{"candidates":[{"content":{"parts":[{"functionCall":{"name":"list_capabilities","args":{"query":"slack"}}}]}}]}`,
		)
	}))
	defer server.Close()

	client := NewGeminiClient("test-key", "gemini-test")
	client.baseURL = server.URL

	text, calls, err := client.StreamCompletionWithTools(
		context.Background(),
		"system",
		[]domain.ChatMessage{{Role: domain.RoleUser, Content: "olá"}},
		[]domain.ToolDefinition{{Name: "list_capabilities", Parameters: map[string]any{"type": "object"}}},
		nil,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if text != "A consultar. " {
		t.Errorf("unexpected text: %q", text)
	}
	if len(calls) != 1 || calls[0].Name != "list_capabilities" {
		t.Fatalf("unexpected tool calls: %+v", calls)
	}
	if calls[0].Arguments["query"] != "slack" {
		t.Errorf("arguments not decoded: %v", calls[0].Arguments)
	}
	if !strings.Contains(receivedBody, "functionDeclarations") {
		t.Errorf("request must declare the functions, got: %s", receivedBody)
	}
	if strings.Contains(receivedBody, "responseMimeType") {
		t.Error("tool requests must not force a JSON response mime type")
	}
}

func TestGeminiToolResponseUsesFunctionName(t *testing.T) {
	content := toGeminiContent(domain.ChatMessage{
		Role:       domain.RoleTool,
		ToolCallID: "gemini_call_1",
		ToolName:   "validate_plan",
		Content:    `{"ok":true}`,
	})

	parts, ok := content["parts"].([]any)
	if !ok || len(parts) != 1 {
		t.Fatalf("unexpected parts: %v", content["parts"])
	}
	part, _ := parts[0].(map[string]any)
	response, _ := part["functionResponse"].(map[string]any)
	if response["name"] != "validate_plan" {
		t.Errorf("function responses must be identified by function name, got %v", response["name"])
	}
	decoded, _ := response["response"].(map[string]any)
	if decoded["ok"] != true {
		t.Errorf("tool payload must be embedded as an object, got %v", response["response"])
	}
}

func TestParseToolArgumentsToleratesEmptyPayloads(t *testing.T) {
	if args := parseToolArguments(""); len(args) != 0 {
		t.Errorf("empty arguments must decode to an empty map, got %v", args)
	}
	if args := parseToolArguments("not json"); len(args) != 0 {
		t.Errorf("invalid arguments must decode to an empty map, got %v", args)
	}
	if args := parseToolArguments(`{"a":1}`); args["a"] != float64(1) {
		t.Errorf("valid arguments must decode, got %v", args)
	}
}
