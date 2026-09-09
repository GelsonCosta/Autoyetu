package ai_agent_test

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
)

func TestMCPSchemaBuilding(t *testing.T) {
	toolDef := ai_agent.ToolDefinition{
		Name:        "gmail_send_message",
		Description: "Envia um e-mail",
		Type:        "mcp",
		MCPProvider: "google_gmail",
		MCPToolName: "gmail_send_message",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"to": map[string]any{
					"type":        "string",
					"description": "Destinatário",
				},
				"subject": map[string]any{
					"type":        "string",
					"description": "Assunto",
				},
				"body": map[string]any{
					"type":        "string",
					"description": "Corpo",
				},
			},
			"required": []string{"to", "subject", "body"},
		},
	}

	// 1. Test OpenAI Schema
	openAISchema := ai_agent.BuildOpenAIToolSchema(toolDef)
	fnMap, ok := openAISchema["function"].(map[string]any)
	if !ok {
		t.Fatalf("expected function object in OpenAI schema")
	}
	if fnMap["name"] != "gmail_send_message" {
		t.Errorf("expected function name gmail_send_message, got %v", fnMap["name"])
	}
	paramsMap, ok := fnMap["parameters"].(map[string]any)
	if !ok {
		t.Fatalf("expected parameters object in OpenAI schema")
	}
	propsMap, ok := paramsMap["properties"].(map[string]any)
	if !ok || len(propsMap) != 3 {
		t.Errorf("expected 3 properties, got %v", len(propsMap))
	}

	// 2. Test Gemini Schema (types converted to uppercase like STRING)
	geminiSchema := ai_agent.BuildGeminiToolSchema(toolDef)
	if geminiSchema["name"] != "gmail_send_message" {
		t.Errorf("expected Gemini schema name gmail_send_message, got %v", geminiSchema["name"])
	}
	gParamsMap, ok := geminiSchema["parameters"].(map[string]any)
	if !ok {
		t.Fatalf("expected parameters in Gemini schema")
	}
	gPropsMap, ok := gParamsMap["properties"].(map[string]any)
	if !ok {
		t.Fatalf("expected properties in Gemini schema")
	}
	toProp, ok := gPropsMap["to"].(map[string]any)
	if !ok || toProp["type"] != "STRING" {
		t.Errorf("expected STRING type in Gemini schema, got %v", toProp["type"])
	}
}

func TestMCPProviderExecution(t *testing.T) {
	testCalled := false
	ai_agent.RegisterMCPProvider("test_provider", func(ctx context.Context, toolName string, args map[string]any, nodeData map[string]any, params orchestrator.ExecutorParams) (any, error) {
		testCalled = true
		if toolName != "test_tool" {
			t.Errorf("expected toolName 'test_tool', got '%s'", toolName)
		}
		return map[string]any{"success": true, "received_query": args["query"]}, nil
	})

	tools := []ai_agent.ToolDefinition{
		{
			Name:        "test_tool",
			Type:        "mcp",
			MCPProvider: "test_provider",
			MCPToolName: "test_tool",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{"type": "string"},
				},
			},
		},
	}

	// Verify the provider is registered
	handler, ok := ai_agent.GetMCPProvider("test_provider")
	if !ok || handler == nil {
		t.Fatalf("expected test_provider to be registered")
	}

	res, err := handler(context.Background(), "test_tool", map[string]any{"query": "hello"}, nil, orchestrator.ExecutorParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !testCalled {
		t.Fatalf("expected test handler to be called")
	}
	resMap, ok := res.(map[string]any)
	if !ok || resMap["received_query"] != "hello" {
		t.Errorf("expected received_query 'hello', got %v", res)
	}
	_ = tools
}
