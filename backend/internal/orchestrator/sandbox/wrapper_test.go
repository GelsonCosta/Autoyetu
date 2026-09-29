package sandbox

import (
	"context"
	"testing"
	"time"
)

func TestQuickJSWrapperExposesItems(t *testing.T) {
	engine := NewQuickJSEngine(DefaultPoolConfig(1))
	defer engine.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := ExecOptions{
		Code: "return [{ json: { total: (items || []).length, first: items[0].val } }];",
		Input: []map[string]any{
			{"val": 42},
			{"val": 100},
		},
		Timeout:     3 * time.Second,
		MemoryLimit: 64 * 1024 * 1024,
	}

	res, err := engine.Execute(ctx, opts)
	if err != nil {
		t.Fatalf("expected execution to succeed with items in scope, got error: %v", err)
	}

	if len(res.Output) != 1 {
		t.Fatalf("expected 1 output item, got %d", len(res.Output))
	}

	total, ok := res.Output[0]["total"].(float64)
	if !ok || int(total) != 2 {
		t.Errorf("expected total == 2, got %v", res.Output[0]["total"])
	}
	first, ok := res.Output[0]["first"].(float64)
	if !ok || int(first) != 42 {
		t.Errorf("expected first == 42, got %v", res.Output[0]["first"])
	}
}
