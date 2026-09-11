package template

import "testing"

// TestRenderResolvesIndexedNestedPaths pins the path syntax the editor preview and the runtime must
// agree on. Two shapes are involved for nodes that publish their output under their own name (the
// Code node does): "<var>.<var>[i].<field>".
//
// A mismatch between these two resolvers is what makes a value appear in the preview and disappear
// from the sent payload, so the behaviour is locked down here.
func TestRenderResolvesIndexedNestedPaths(t *testing.T) {
	context := map[string]any{
		"normalizarReferencia": map[string]any{
			"normalizarReferencia": []any{
				map[string]any{"entity": "00348", "referenceNumber": "935535047"},
			},
			"count": 1,
		},
	}

	cases := map[string]string{
		"{{ normalizarReferencia.normalizarReferencia[0].entity }}":          "00348",
		"{{ normalizarReferencia.normalizarReferencia[0].referenceNumber }}": "935535047",
		"{{ normalizarReferencia.count }}":                                   "1",
	}

	for expression, expected := range cases {
		rendered, err := Render(expression, context)
		if err != nil {
			t.Errorf("%s: unexpected error %v", expression, err)
			continue
		}
		if rendered != expected {
			t.Errorf("%s = %q, want %q", expression, rendered, expected)
		}
	}
}

// TestRenderIndexesTypedSlices is the regression guard for the bug that made every dynamic value
// vanish from sent emails: the engine publishes node outputs as []map[string]any, but the template
// helper only indexed []any, so "name.name[0].field" resolved to nothing at runtime while the editor
// preview — written in TypeScript — resolved it fine.
func TestRenderIndexesTypedSlices(t *testing.T) {
	context := map[string]any{
		"normalizarReferencia": map[string]any{
			// Exactly what the Code executor returns: a typed slice, not []any.
			"normalizarReferencia": []map[string]any{
				{"entity": "00348", "referenceNumber": "935535047", "amount": "15000"},
			},
			"count": 1,
		},
		"items": []map[string]any{{"id": 7}},
	}

	cases := map[string]string{
		"{{ normalizarReferencia.normalizarReferencia[0].entity }}":          "00348",
		"{{ normalizarReferencia.normalizarReferencia[0].referenceNumber }}": "935535047",
		"{{ normalizarReferencia.normalizarReferencia[0].amount }}":          "15000",
		"{{ items[0].id }}": "7",
	}

	for expression, expected := range cases {
		rendered, err := Render(expression, context)
		if err != nil {
			t.Errorf("%s: unexpected error %v", expression, err)
			continue
		}
		if rendered != expected {
			t.Errorf("%s = %q, want %q", expression, rendered, expected)
		}
	}
}

// TestRenderSilentlyEmptiesUnknownPaths documents the behaviour behind "the email arrived blank":
// Go templates are executed with missingkey=zero, so an unknown path renders as an empty string
// instead of failing. Callers that must not hide a missing value have to detect it themselves.
func TestRenderSilentlyEmptiesUnknownPaths(t *testing.T) {
	rendered, err := Render(
		"Entidade: {{ normalizarReferencia.normalizarReferencia[0].entity }}",
		map[string]any{},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rendered != "Entidade:" {
		t.Errorf("expected the value to vanish silently, got %q", rendered)
	}
}
