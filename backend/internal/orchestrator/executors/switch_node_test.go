package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestSwitchExecutor(t *testing.T) {
	ctx := context.Background()
	workflowCtx := orchestrator.WorkflowContext{
		"myVar": "10",
	}

	t.Run("JSON String Cases Match", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"switchValue": "{{.myVar}}",
				"cases":        `[{"value": "10"}, {"value": "20"}]`,
			},
		}

		res, err := SwitchExecutor(ctx, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		activePorts, ok := res["__activePorts"].([]string)
		if !ok || len(activePorts) == 0 {
			t.Fatalf("expected activePorts slice, got %v", res["__activePorts"])
		}

		if activePorts[0] != "case_0" {
			t.Errorf("expected activePort case_0, got %s", activePorts[0])
		}
	})

	t.Run("Slice Cases Match", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"switchValue": "20",
				"cases": []any{
					map[string]any{"value": "10"},
					map[string]any{"value": "20"},
				},
			},
		}

		res, err := SwitchExecutor(ctx, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		activePorts := res["__activePorts"].([]string)
		if activePorts[0] != "case_1" {
			t.Errorf("expected activePort case_1, got %s", activePorts[0])
		}
	})

	t.Run("Default Fallback", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"switchValue": "99",
				"cases":        `[{"value": "10"}, {"value": "20"}]`,
			},
		}

		res, err := SwitchExecutor(ctx, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		activePorts := res["__activePorts"].([]string)
		if activePorts[0] != "default" {
			t.Errorf("expected activePort default, got %s", activePorts[0])
		}
	})
}
