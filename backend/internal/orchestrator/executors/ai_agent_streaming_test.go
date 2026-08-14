package executors

import (
	"context"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// MockAIAgentExecutor demonstrates how LLM / AI Agent nodes use StreamEmitter
// with support for the "streaming" toggle (streaming: true / false).
func MockAIAgentExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	nodeID := params.NodeID
	nodeName := "AI Agent"
	if n, ok := params.Data["name"].(string); ok && n != "" {
		nodeName = n
	}

	streamingEnabled := true
	if s, ok := params.Data["streaming"].(bool); ok {
		streamingEnabled = s
	}

	prompt := "Qual é a capital de Angola e quantos habitantes tem?"
	thoughts := []string{
		"Identificando o país: Angola.",
		"Buscando informações sobre a capital e população...",
	}
	tokens := []string{"A ", "capital ", "de ", "Angola ", "é ", "Luanda, ", "com ", "cerca ", "de ", "9 ", "milhões ", "de ", "habitantes."}

	var emitter orchestrator.StreamEmitter
	if streamingEnabled && params.StreamEmitter != nil {
		emitter = params.StreamEmitter
	}

	// 1. Emit reasoning thoughts (if streaming is enabled)
	if emitter != nil {
		for _, thought := range thoughts {
			_ = emitter.EmitThought(nodeID, nodeName, thought)
		}
	}

	// 2. Emit Tool Call & Tool Result (e.g. database/knowledge base search)
	if emitter != nil {
		_ = emitter.EmitToolCall(nodeID, nodeName, "knowledge_search", map[string]any{"query": "capital Angola"})
		_ = emitter.EmitToolResult(nodeID, nodeName, "knowledge_search", map[string]any{"found": true, "city": "Luanda"})
	}

	// 3. Stream generated tokens in real time
	var fullResponse strings.Builder
	for _, token := range tokens {
		fullResponse.WriteString(token)
		if emitter != nil {
			_ = emitter.EmitToken(nodeID, nodeName, token)
		}
	}

	// 4. Emit completion
	if emitter != nil {
		_ = emitter.EmitDone(nodeID, nodeName, map[string]any{"finishReason": "stop", "prompt": prompt})
	}

	// 5. Always return full aggregated response in context so downstream nodes work seamlessly
	variableName := "aiAgent"
	if v, ok := params.Data["variableName"].(string); ok && v != "" {
		variableName = v
	}

	return orchestrator.WorkflowContext{
		variableName: map[string]any{
			"text":         fullResponse.String(),
			"finishReason": "stop",
		},
	}, nil
}

func TestAIAgentStreamingEnabled(t *testing.T) {
	memoryEmitter := orchestrator.NewMemoryStreamEmitter()
	ctx := context.Background()

	params := orchestrator.ExecutorParams{
		NodeID:        "node_ai_1",
		StreamEmitter: memoryEmitter,
		Data: map[string]any{
			"name":         "Agente IA",
			"variableName": "respostaIA",
			"streaming":    true,
		},
	}

	resultCtx, err := MockAIAgentExecutor(ctx, params)
	if err != nil {
		t.Fatalf("MockAIAgentExecutor failed: %v", err)
	}

	// 1. Verify workflow context has complete aggregated output
	respMap, ok := resultCtx["respostaIA"].(map[string]any)
	if !ok || respMap["text"] != "A capital de Angola é Luanda, com cerca de 9 milhões de habitantes." {
		t.Fatalf("unexpected context output: %+v", resultCtx)
	}

	// 2. Verify streaming chunks were emitted in order
	// 2 thoughts + 1 tool_call + 1 tool_result + 13 tokens + 1 done = 18 chunks
	if len(memoryEmitter.Chunks) != 18 {
		t.Fatalf("expected 18 stream chunks, got %d", len(memoryEmitter.Chunks))
	}

	if memoryEmitter.Chunks[0].Type != orchestrator.ChunkTypeThought {
		t.Errorf("expected chunk 0 to be thought, got %s", memoryEmitter.Chunks[0].Type)
	}
	if memoryEmitter.Chunks[2].Type != orchestrator.ChunkTypeToolCall {
		t.Errorf("expected chunk 2 to be tool_call, got %s", memoryEmitter.Chunks[2].Type)
	}
	if memoryEmitter.Chunks[4].Type != orchestrator.ChunkTypeToken || memoryEmitter.Chunks[4].Content != "A " {
		t.Errorf("expected chunk 4 to be token 'A ', got %+v", memoryEmitter.Chunks[4])
	}
	if memoryEmitter.Chunks[17].Type != orchestrator.ChunkTypeDone {
		t.Errorf("expected last chunk to be done, got %s", memoryEmitter.Chunks[17].Type)
	}
}

func TestAIAgentStreamingDisabled(t *testing.T) {
	memoryEmitter := orchestrator.NewMemoryStreamEmitter()
	ctx := context.Background()

	params := orchestrator.ExecutorParams{
		NodeID:        "node_ai_2",
		StreamEmitter: memoryEmitter,
		Data: map[string]any{
			"name":         "Agente IA",
			"variableName": "respostaIA",
			"streaming":    false, // Streaming explicitly disabled by user
		},
	}

	resultCtx, err := MockAIAgentExecutor(ctx, params)
	if err != nil {
		t.Fatalf("MockAIAgentExecutor failed: %v", err)
	}

	// 1. Verify workflow context STILL has the complete aggregated output
	respMap, ok := resultCtx["respostaIA"].(map[string]any)
	if !ok || respMap["text"] != "A capital de Angola é Luanda, com cerca de 9 milhões de habitantes." {
		t.Fatalf("unexpected context output: %+v", resultCtx)
	}

	// 2. Verify NO streaming chunks were emitted because streaming was toggled OFF
	if len(memoryEmitter.Chunks) != 0 {
		t.Fatalf("expected 0 stream chunks when streaming is disabled, got %d", len(memoryEmitter.Chunks))
	}
}
