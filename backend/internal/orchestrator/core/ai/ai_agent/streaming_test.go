package ai_agent

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestOpenAILoopSSEStreaming(t *testing.T) {
	requestCount := 0

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)

		flusher, _ := w.(http.Flusher)

		if requestCount == 1 {
			// Step 1: Model emits thought and calls a tool via SSE stream
			fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"reasoning_content\":\"Analisando requisito...\"}}]}\n\n")
			flusher.Flush()

			fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_calc\",\"type\":\"function\",\"function\":{\"name\":\"calc_tool\",\"arguments\":\"{\\\"op\\\":\\\"add\\\"}\"}}]}}]}\n\n")
			flusher.Flush()

			fmt.Fprintf(w, "data: [DONE]\n\n")
			flusher.Flush()
		} else {
			// Step 2: Model emits final answer tokens
			fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"A soma \"}}]}\n\n")
			flusher.Flush()

			fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"é 42.\"}}]}\n\n")
			flusher.Flush()

			fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":15,\"total_tokens\":25}}\n\n")
			flusher.Flush()

			fmt.Fprintf(w, "data: [DONE]\n\n")
			flusher.Flush()
		}
	}))
	defer mockServer.Close()

	memoryEmitter := orchestrator.NewMemoryStreamEmitter()

	tools := []ToolDefinition{
		{
			Name:        "calc_tool",
			Description: "Calculadora simples",
			Type:        "code",
			Code:        `return { result: 42 };`,
		},
	}

	modelCfg := map[string]any{
		"provider": "openai",
		"baseUrl":  mockServer.URL,
		"model":    "gpt-4.1",
		"apiKey":   "sk-test-key",
	}

	params := orchestrator.ExecutorParams{
		NodeID:        "ai_agent_test",
		StreamEmitter: memoryEmitter,
		Data: map[string]any{
			"name":      "Assistente",
			"streaming": true,
		},
		Context: make(map[string]any),
	}

	finalText, completed, steps, usage, err := runOpenAILoop(
		context.Background(),
		modelCfg,
		"System instructions",
		"Calcule a resposta",
		nil,
		tools,
		5,
		50000,
		params,
	)

	if err != nil {
		t.Fatalf("runOpenAILoop falhou: %v", err)
	}

	if !completed {
		t.Errorf("esperado completed=true")
	}

	if finalText != "A soma é 42." {
		t.Errorf("esperado 'A soma é 42.', obtido %q", finalText)
	}

	if len(steps) != 1 || steps[0].Tool != "calc_tool" {
		t.Errorf("esperado 1 passo de ferramenta 'calc_tool', obtido: %+v", steps)
	}

	if usage["totalTokens"] != 25 {
		t.Errorf("esperado totalTokens=25, obtido: %v", usage["totalTokens"])
	}

	// Verificar os chunks transmitidos pelo StreamEmitter
	var gotThought, gotToolCall, gotToolResult, gotToken, gotDone bool
	var tokensCombined string

	for _, chunk := range memoryEmitter.Chunks {
		switch chunk.Type {
		case orchestrator.ChunkTypeThought:
			if chunk.Content == "Analisando requisito..." {
				gotThought = true
			}
		case orchestrator.ChunkTypeToolCall:
			if chunk.Content == "calc_tool" {
				gotToolCall = true
			}
		case orchestrator.ChunkTypeToolResult:
			if chunk.Content == "calc_tool" {
				gotToolResult = true
			}
		case orchestrator.ChunkTypeToken:
			gotToken = true
			tokensCombined += chunk.Content
		case orchestrator.ChunkTypeDone:
			gotDone = true
		}
	}

	if !gotThought {
		t.Errorf("ChunkTypeThought não foi emitido")
	}
	if !gotToolCall {
		t.Errorf("ChunkTypeToolCall não foi emitido")
	}
	if !gotToolResult {
		t.Errorf("ChunkTypeToolResult não foi emitido")
	}
	if !gotToken || tokensCombined != "A soma é 42." {
		t.Errorf("ChunkTypeToken incompleto, obtido %q", tokensCombined)
	}
	if !gotDone {
		t.Errorf("ChunkTypeDone não foi emitido")
	}
}

func TestOpenAILoopTokenBudgetExceeded(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)

		flusher, _ := w.(http.Flusher)
		// Simula resposta com 500 tokens (maior que o teto de 100)
		fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"Processando...\"}}]}\n\n")
		flusher.Flush()
		fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":250,\"completion_tokens\":250,\"total_tokens\":500}}\n\n")
		flusher.Flush()
		fmt.Fprintf(w, "data: [DONE]\n\n")
		flusher.Flush()
	}))
	defer mockServer.Close()

	memoryEmitter := orchestrator.NewMemoryStreamEmitter()

	modelCfg := map[string]any{
		"provider": "openai",
		"baseUrl":  mockServer.URL,
		"model":    "gpt-4o",
		"apiKey":   "sk-test-key",
	}

	params := orchestrator.ExecutorParams{
		NodeID:        "ai_agent_budget_test",
		StreamEmitter: memoryEmitter,
		Data: map[string]any{
			"name":            "Assistente",
			"streaming":       true,
			"maxBudgetTokens": 100,
		},
		Context: make(map[string]any),
	}

	finalText, completed, _, usage, err := runOpenAILoop(
		context.Background(),
		modelCfg,
		"System",
		"Prompt",
		nil,
		nil,
		5,
		100, // maxBudgetTokens estrito
		params,
	)

	if err != nil {
		t.Fatalf("runOpenAILoop falhou inesperadamente: %v", err)
	}

	if !completed {
		t.Errorf("esperava completed=true mesmo ao exceder orçamento")
	}

	if usage["budgetExceeded"] != true {
		t.Errorf("esperava usage[budgetExceeded]=true, obtido %v", usage["budgetExceeded"])
	}

	if usage["totalTokens"].(int) != 500 {
		t.Errorf("esperava totalTokens=500, obtido %v", usage["totalTokens"])
	}

	if finalText == "" {
		t.Errorf("esperava mensagem de teto de tokens, obtido vazio")
	}
}
