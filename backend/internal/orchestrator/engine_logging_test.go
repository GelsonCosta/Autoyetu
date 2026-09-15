package orchestrator

import (
	"testing"
	"time"
)

// The name a run records for a node is what the executions page and the run report show. Reading
// only "name" left every node named since the editor moved to "label" logged anonymously, which is
// why this is pinned down instead of left to the next refactor.
func TestNewLogEntryResolvesNodeName(t *testing.T) {
	cases := []struct {
		name string
		data map[string]any
		want string
	}{
		{
			name: "label wins over name",
			data: map[string]any{"label": "Consultar clientes", "name": "httpRequest"},
			want: "Consultar clientes",
		},
		{
			name: "label alone",
			data: map[string]any{"label": "Enviar fatura"},
			want: "Enviar fatura",
		},
		{
			name: "falls back to name for nodes saved before the label convention",
			data: map[string]any{"name": "AppyPay Client"},
			want: "AppyPay Client",
		},
		{
			name: "an empty label does not shadow the name",
			data: map[string]any{"label": "", "name": "Manual Trigger"},
			want: "Manual Trigger",
		},
		{
			name: "a non-string label does not panic or win",
			data: map[string]any{"label": 42, "name": "SORT"},
			want: "SORT",
		},
		{
			name: "neither present stays empty rather than inventing a name",
			data: map[string]any{"url": "https://example.com"},
			want: "",
		},
	}

	engine := &Engine{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			logEntry := engine.newLogEntry(
				"exec-1",
				NodeData{ID: "node-1", Type: "HTTP_REQUEST", Data: tc.data},
				1,
				0,
				NodeStatusRunning,
				"info",
				"a executar",
				time.Time{},
			)
			if logEntry == nil {
				t.Fatal("expected a log entry, got nil")
			}
			if logEntry.NodeName != tc.want {
				t.Fatalf("NodeName = %q, want %q", logEntry.NodeName, tc.want)
			}
		})
	}
}

// A run with no execution id has nowhere to persist to, and the engine relies on this to skip it.
func TestNewLogEntrySkipsWithoutExecution(t *testing.T) {
	engine := &Engine{}
	if entry := engine.newLogEntry("", NodeData{ID: "n", Type: "CODE"}, 1, 0, NodeStatusRunning, "info", "", time.Time{}); entry != nil {
		t.Fatalf("expected nil for an empty execution id, got %+v", entry)
	}
}
