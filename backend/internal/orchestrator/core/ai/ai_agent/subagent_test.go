package ai_agent

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

func TestSubAgentRecursionLimit(t *testing.T) {
	// Setup context with agent depth = 5 (limit is 5)
	params := orchestrator.ExecutorParams{
		WorkflowID: "parent-wf",
		NodeID:     "agent-parent",
		Context: orchestrator.WorkflowContext{
			"__agentDepth": 5,
		},
	}

	toolDef := ToolDefinition{
		Name: "deep_agent",
		Type: "agent",
		NodeData: map[string]any{
			"description": "Deep sub-agent",
		},
	}

	result, err := executeToolByName(context.Background(), "deep_agent", `{"query": "olá"}`, []ToolDefinition{toolDef}, params)
	if err == nil {
		t.Fatalf("esperava erro de limite de profundidade de agentes recursivos, obtido sucesso: %v", result)
	}
	if !strings.Contains(err.Error(), "limite de recursão") {
		t.Errorf("mensagem de erro inesperada: %v", err)
	}
}

func TestSubAgentCycleDetection(t *testing.T) {
	// Active agents already contains "agent-a"
	activeAgents := map[string]bool{"agent-a": true}
	params := orchestrator.ExecutorParams{
		WorkflowID: "wf-1",
		NodeID:     "node-1",
		Context: orchestrator.WorkflowContext{
			"__activeAgents": activeAgents,
		},
	}

	toolDef := ToolDefinition{
		Name: "agent-a",
		Type: "agent",
		NodeData: map[string]any{
			"name":        "agent-a",
			"description": "Agent A",
		},
	}

	result, err := executeToolByName(context.Background(), "agent-a", `{"query": "fazer loop"}`, []ToolDefinition{toolDef}, params)
	if err == nil {
		t.Fatalf("esperava erro de detecção de ciclo entre agentes, obtido sucesso: %v", result)
	}
	if !strings.Contains(err.Error(), "ciclo infinito detectado") {
		t.Errorf("mensagem de erro inesperada: %v", err)
	}
}

// TestInlineSubAgentRunsWithItsOwnConfiguration is the regression guard for inline multi-agent: a
// delegated specialist runs on the same canvas, so it must reach the model with its own persona,
// its own model and the supervisor's instruction — never through a child workflow.
func TestInlineSubAgentRunsWithItsOwnConfiguration(t *testing.T) {
	var received map[string]any

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &received)

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":"A capital de Angola é Luanda."},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":8,"total_tokens":18}}`)
	}))
	defer mockServer.Close()

	params := orchestrator.ExecutorParams{
		WorkflowID: "parent-wf-001",
		NodeID:     "supervisor-node",
		Data:       map[string]any{"name": "Supervisor"},
		Context:    orchestrator.WorkflowContext{},
	}

	// Built through the same conversion the engine's tool definition goes through, so the test
	// covers the hop that silently dropped the specialist's model.
	tools := ResolveConnectedTools(orchestrator.ExecutorParams{
		InputItems: []map[string]any{
			{
				"ai_tool_definition": map[string]any{
					"nodeId":      "specialist-node",
					"type":        "agent",
					"name":        "geography_specialist",
					"description": "Especialista em geografia",
					"nodeData": map[string]any{
						"systemMessage": "És o especialista de geografia.",
						"maxIterations": 2,
					},
					// The engine resolves the specialist's satellites while it still has the graph
					// and hands them over inside the tool definition.
					"modelConfig": map[string]any{
						"provider": "openai",
						"baseUrl":  mockServer.URL,
						"model":    "specialist-model",
						"apiKey":   "sk-test-key",
					},
				},
			},
		},
	})

	if len(tools) != 1 {
		t.Fatalf("esperava uma ferramenta resolvida, obtido %d", len(tools))
	}
	if tools[0].ModelConfig == nil {
		t.Fatal("o modelo do especialista tem de sobreviver à conversão para ToolDefinition")
	}

	res, err := executeToolByName(
		context.Background(),
		"geography_specialist",
		`{"query": "qual é a capital de Angola?"}`,
		tools,
		params,
	)
	if err != nil {
		t.Fatalf("falha ao executar o sub-agente inline: %v", err)
	}

	resStr, ok := res.(string)
	if !ok || !strings.Contains(resStr, "Luanda") {
		t.Errorf("output inesperado: %v (tipo %T)", res, res)
	}

	if received == nil {
		t.Fatal("o sub-agente não chegou a contactar o modelo")
	}
	if received["model"] != "specialist-model" {
		t.Errorf("o sub-agente deve usar o seu próprio modelo, obtido %v", received["model"])
	}

	messages, _ := received["messages"].([]any)
	var systemPrompt, userPrompt string
	for _, raw := range messages {
		message, _ := raw.(map[string]any)
		switch message["role"] {
		case "system":
			systemPrompt, _ = message["content"].(string)
		case "user":
			userPrompt, _ = message["content"].(string)
		}
	}
	if !strings.Contains(systemPrompt, "especialista de geografia") {
		t.Errorf("o sub-agente deve correr com a sua própria persona, obtida: %q", systemPrompt)
	}
	if !strings.Contains(userPrompt, "capital de Angola") {
		t.Errorf("a instrução delegada tem de chegar ao sub-agente, obtida: %q", userPrompt)
	}
}
