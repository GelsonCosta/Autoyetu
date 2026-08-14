package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
)

func TestRespondToWebhookModes(t *testing.T) {
	ctx := context.Background()
	execID := "exec_resp_test_1"

	// ── 1. TEST firstItem (Default) ──────────────────────────────
	t.Run("firstItem", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			InputItems: []map[string]any{
				{"id": 101, "name": "Item A", "price": 49.9},
				{"id": 102, "name": "Item B", "price": 99.0},
			},
			Data: map[string]any{
				"respondWith": "firstItem",
				"statusCode":  200,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context to allow workflow continuation")
		}
	})

	// ── 2. TEST allItems ─────────────────────────────────────────
	t.Run("allItems", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			InputItems: []map[string]any{
				{"id": 101, "name": "Item A"},
				{"id": 102, "name": "Item B"},
			},
			Data: map[string]any{
				"respondWith": "allItems",
				"statusCode":  201,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context")
		}
	})

	// ── 3. TEST custom (JSON/Text Template) ──────────────────────
	t.Run("custom", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			Context: orchestrator.WorkflowContext{
				"orderId": "ORD-9999",
				"total":   150.75,
			},
			Data: map[string]any{
				"respondWith": "custom",
				"statusCode":  200,
				"body":        `{"status":"confirmed","order":"{{orderId}}","total":{{total}}}`,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor failed: %v", err)
		}
		if outCtx["orderId"] != "ORD-9999" {
			t.Errorf("expected context preservation, got: %v", outCtx)
		}
	})

	// ── 4. TEST binary ($binary) ─────────────────────────────────
	t.Run("binary", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			Context: orchestrator.WorkflowContext{
				"$binary": map[string]any{
					"relatorio": storage.BinaryObject{
						ID:          "bin_123",
						FileName:    "relatorio.pdf",
						MimeType:    "application/pdf",
						StoragePath: "exec_1/bin_123.bin",
						FileSize:    4096,
					},
				},
			},
			Data: map[string]any{
				"respondWith":        "binary",
				"binaryPropertyName": "relatorio",
				"statusCode":         200,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor binary mode failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context")
		}
	})

	// ── 5. TEST redirect ─────────────────────────────────────────
	t.Run("redirect", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			Context: orchestrator.WorkflowContext{
				"slug": "promocao-especial",
			},
			Data: map[string]any{
				"respondWith": "redirect",
				"redirectUrl": "https://loja.com/p/{{slug}}",
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor redirect mode failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context")
		}
	})
}
