package orchestrator

import (
	"context"
	"testing"
)

func TestParsePinnedData(t *testing.T) {
	t.Run("map[string]any", func(t *testing.T) {
		input := map[string]any{"id": 123, "name": "test"}
		res, ok := ParsePinnedData(input)
		if !ok || res["id"] != 123 || res["name"] != "test" {
			t.Fatalf("expected map parsing, got %v", res)
		}
	})

	t.Run("slice of maps []any", func(t *testing.T) {
		input := []any{
			map[string]any{"id": 1, "item": "apple"},
			map[string]any{"id": 2, "item": "banana"},
		}
		res, ok := ParsePinnedData(input)
		if !ok {
			t.Fatalf("expected slice parsing to succeed")
		}
		if res["id"] != 1 || res["item"] != "apple" {
			t.Fatalf("expected first element properties unpacked, got %v", res)
		}
		if res["items"] == nil || res["data"] == nil {
			t.Fatalf("expected items and data to be set, got %v", res)
		}
	})

	t.Run("json string", func(t *testing.T) {
		input := `{"status": "ok", "count": 42}`
		res, ok := ParsePinnedData(input)
		if !ok || res["status"] != "ok" {
			t.Fatalf("expected JSON string parsing, got %v", res)
		}
	})

	t.Run("nil or empty", func(t *testing.T) {
		_, okNil := ParsePinnedData(nil)
		if okNil {
			t.Fatalf("expected nil to return false")
		}

		_, okEmpty := ParsePinnedData(map[string]any{})
		if okEmpty {
			t.Fatalf("expected empty map to return false")
		}
	})
}

func TestEngineWithPinnedData(t *testing.T) {
	engine := NewEngine(nil, 100, 100)

	executedRealNode := false
	engine.Register("CUSTOM_CALC", func(ctx context.Context, params ExecutorParams) (WorkflowContext, error) {
		executedRealNode = true
		return WorkflowContext{"computed": 999}, nil
	})

	nodes := []NodeData{
		{
			ID:   "node_calc",
			Type: "CUSTOM_CALC",
			Data: map[string]any{
				"pinnedData": map[string]any{
					"computed": 42,
					"mocked":   true,
				},
			},
		},
	}
	conns := []ConnectionData{}

	opts := ExecutionOptions{
		Mode:            "single",
		TargetNodeID:    "node_calc",
		PersistenceMode: "in_memory",
		IsTest:          true,
	}

	out, err := engine.ExecuteWithOptions(
		context.Background(),
		"wf_test",
		"exec_1",
		nodes,
		conns,
		1,
		"ws_1",
		nil,
		nil,
		opts,
	)

	if err != nil {
		t.Fatalf("execution failed: %v", err)
	}

	if executedRealNode {
		t.Fatalf("expected real node executor to be SKIPPED due to pinned data, but it ran")
	}

	if out["computed"] != 42 || out["mocked"] != true {
		t.Fatalf("expected output to contain pinned data, got %v", out)
	}
}
