package workflow

import (
	"context"
	"testing"
)

func TestEvaluateExpression_Math(t *testing.T) {
	ctx := context.Background()
	rawCtx := map[string]any{
		"total": 100,
	}

	result, valType, err := evaluateExpression(ctx, "{{ $json.total * 1.14 }}", rawCtx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if valType != "number" {
		t.Errorf("expected type number, got %s", valType)
	}

	num, ok := result.(float64)
	if !ok || (num < 113.99 || num > 114.01) {
		t.Errorf("expected ~114, got %v", result)
	}
}

func TestEvaluateExpression_StringTemplate(t *testing.T) {
	ctx := context.Background()
	rawCtx := map[string]any{
		"name": "AutoYetu",
	}

	result, valType, err := evaluateExpression(ctx, "Hello {{ $json.name }}!", rawCtx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if valType != "string" {
		t.Errorf("expected type string, got %s", valType)
	}

	str, ok := result.(string)
	if !ok || str != "Hello AutoYetu!" {
		t.Errorf("expected 'Hello AutoYetu!', got %v", result)
	}
}

func TestEvaluateExpression_Boolean(t *testing.T) {
	ctx := context.Background()
	rawCtx := map[string]any{
		"active": true,
	}

	result, valType, err := evaluateExpression(ctx, "$json.active", rawCtx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if valType != "boolean" {
		t.Errorf("expected type boolean, got %s", valType)
	}

	b, ok := result.(bool)
	if !ok || !b {
		t.Errorf("expected true, got %v", result)
	}
}

func TestEvaluateExpression_SyntaxError(t *testing.T) {
	ctx := context.Background()
	rawCtx := map[string]any{
		"total": 100,
	}

	_, _, err := evaluateExpression(ctx, "{{ 100 + * 2 }}", rawCtx)
	if err == nil {
		t.Fatalf("expected error for invalid syntax, got nil")
	}
}
