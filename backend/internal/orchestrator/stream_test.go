package orchestrator

import (
	"testing"
	"time"

	json "github.com/goccy/go-json"
)

func TestMemoryStreamEmitter(t *testing.T) {
	emitter := NewMemoryStreamEmitter()

	err := emitter.EmitToken("node-1", "AI Agent", "Olá")
	if err != nil {
		t.Fatalf("EmitToken failed: %v", err)
	}

	err = emitter.EmitThought("node-1", "AI Agent", "Analisando a pergunta do usuário...")
	if err != nil {
		t.Fatalf("EmitThought failed: %v", err)
	}

	err = emitter.EmitToolCall("node-1", "AI Agent", "database_query", map[string]any{"query": "SELECT * FROM users"})
	if err != nil {
		t.Fatalf("EmitToolCall failed: %v", err)
	}

	err = emitter.EmitToolResult("node-1", "AI Agent", "database_query", map[string]any{"count": 5})
	if err != nil {
		t.Fatalf("EmitToolResult failed: %v", err)
	}

	err = emitter.EmitDone("node-1", "AI Agent", map[string]any{"totalTokens": 120})
	if err != nil {
		t.Fatalf("EmitDone failed: %v", err)
	}

	if len(emitter.Chunks) != 5 {
		t.Fatalf("expected 5 chunks, got %d", len(emitter.Chunks))
	}

	if emitter.Chunks[0].Type != ChunkTypeToken || emitter.Chunks[0].Content != "Olá" {
		t.Errorf("unexpected first chunk: %+v", emitter.Chunks[0])
	}
	if emitter.Chunks[1].Type != ChunkTypeThought || emitter.Chunks[1].Content != "Analisando a pergunta do usuário..." {
		t.Errorf("unexpected second chunk: %+v", emitter.Chunks[1])
	}
	if emitter.Chunks[2].Type != ChunkTypeToolCall || emitter.Chunks[2].Content != "database_query" {
		t.Errorf("unexpected third chunk: %+v", emitter.Chunks[2])
	}
	if emitter.Chunks[3].Type != ChunkTypeToolResult || emitter.Chunks[3].Content != "database_query" {
		t.Errorf("unexpected fourth chunk: %+v", emitter.Chunks[3])
	}
	if emitter.Chunks[4].Type != ChunkTypeDone {
		t.Errorf("unexpected fifth chunk: %+v", emitter.Chunks[4])
	}
}

func TestStreamChunkJSONSerialization(t *testing.T) {
	chunk := StreamChunk{
		Type:        ChunkTypeToken,
		NodeID:      "node-llm-1",
		NodeName:    "OpenAI LLM",
		Content:     "Hello, world!",
		Timestamp:   time.Now().UnixMilli(),
		ExecutionID: "exec-test-123",
	}

	b, err := json.Marshal(chunk)
	if err != nil {
		t.Fatalf("failed to marshal chunk: %v", err)
	}

	var parsed StreamChunk
	if err := json.Unmarshal(b, &parsed); err != nil {
		t.Fatalf("failed to unmarshal chunk: %v", err)
	}

	if parsed.Type != ChunkTypeToken || parsed.Content != "Hello, world!" || parsed.NodeID != "node-llm-1" {
		t.Fatalf("unmarshaled chunk mismatch: %+v", parsed)
	}
}
