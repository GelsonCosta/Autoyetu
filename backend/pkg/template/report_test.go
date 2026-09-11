package template

import (
	"strings"
	"testing"
)

func TestReporterCollectsExpressionsWithoutValue(t *testing.T) {
	context := map[string]any{
		"normalizarReferencia": map[string]any{
			"normalizarReferencia": []any{
				map[string]any{"entity": "00348"},
			},
		},
	}

	reporter := NewReporter()
	rendered := reporter.Render(
		"Entidade: {{ normalizarReferencia.normalizarReferencia[0].entity }}\n"+
			"Valor: {{ normalizarReferencia.normalizarReferencia[0].amount }} AOA",
		context,
	)

	if rendered != "Entidade: 00348\nValor:  AOA" {
		t.Errorf("rendering must stay unchanged, got %q", rendered)
	}

	missing := reporter.Missing()
	if len(missing) != 1 {
		t.Fatalf("expected exactly one unresolved expression, got %v", missing)
	}
	if !strings.HasPrefix(missing[0], "normalizarReferencia.normalizarReferencia[0].amount") {
		t.Errorf("unexpected expression reported: %q", missing[0])
	}
}

func TestReporterIgnoresControlFlow(t *testing.T) {
	context := map[string]any{"name": "Ana"}

	reporter := NewReporter()
	rendered := reporter.Render("{{ if .name }}Olá {{ .name }}{{ end }}", context)

	if rendered != "Olá Ana" {
		t.Errorf("unexpected rendering: %q", rendered)
	}
	if missing := reporter.Missing(); len(missing) != 0 {
		t.Errorf("control-flow tags must not be reported as missing values, got %v", missing)
	}
}

func TestReporterIsSilentOnACompleteContext(t *testing.T) {
	context := map[string]any{"a": map[string]any{"b": "valor"}}

	reporter := NewReporter()
	reporter.Render("{{ a.b }}", context)
	reporter.Render("texto sem template", context)

	if missing := reporter.Missing(); len(missing) != 0 {
		t.Errorf("expected no findings, got %v", missing)
	}
}

func TestReporterDeduplicatesRepeatedExpressions(t *testing.T) {
	context := map[string]any{}

	reporter := NewReporter()
	reporter.Render("{{ faltando }} e outra vez {{ faltando }}", context)

	if missing := reporter.Missing(); len(missing) != 1 {
		t.Errorf("a repeated expression must be reported once, got %v", missing)
	}
}

// TestReporterExplainsAnEmptyList covers the case behind a blank email: the root exists in the
// context but the indexed list is empty, so the expression resolves to nothing without any error.
// The report must say so, otherwise "empty data" and "wrong path" look identical.
func TestReporterExplainsAnEmptyList(t *testing.T) {
	context := map[string]any{
		"normalizarReferencia": map[string]any{
			"normalizarReferencia": []any{}, // the upstream produced nothing this run
		},
	}

	reporter := NewReporter()
	reporter.Render(
		"Entidade: {{ normalizarReferencia.normalizarReferencia[0].entity }}",
		context,
	)

	findings := reporter.Missing()
	if len(findings) != 1 {
		t.Fatalf("expected one finding, got %v", findings)
	}
	if !strings.Contains(findings[0], "existe, mas este caminho não devolveu valor") {
		t.Errorf("an empty list must be explained as such, got %q", findings[0])
	}
}

func TestReporterExplainsAMissingRoot(t *testing.T) {
	reporter := NewReporter()
	reporter.Render("{{ naoExiste.campo }}", map[string]any{"outraCoisa": 1})

	findings := reporter.Missing()
	if len(findings) != 1 {
		t.Fatalf("expected one finding, got %v", findings)
	}
	if !strings.Contains(findings[0], "não existe no contexto") {
		t.Errorf("a missing root must be reported as such, got %q", findings[0])
	}
}

// TestReporterSuggestsTheDoubleNamePath covers the trap that produced the blank email: the Code node
// publishes its output under its own variableName, so the items live at "<var>.<var>[...]" and
// indexing "<var>[0]" finds nothing. The report must name the path that works.
func TestReporterSuggestsTheDoubleNamePath(t *testing.T) {
	context := map[string]any{
		"normalizarReferencia": map[string]any{
			"normalizarReferencia": []any{
				map[string]any{"entity": "00348"},
			},
			"count": 1,
		},
	}

	reporter := NewReporter()
	rendered := reporter.Render("Entidade: {{ normalizarReferencia[0].entity }}", context)

	if rendered != "Entidade:" {
		t.Errorf("the wrong path must still render empty, got %q", rendered)
	}

	findings := reporter.Missing()
	if len(findings) != 1 {
		t.Fatalf("expected one finding, got %v", findings)
	}
	if !strings.Contains(findings[0], "publica os itens em 'normalizarReferencia.normalizarReferencia[...]'") {
		t.Errorf("the finding must suggest the working path, got %q", findings[0])
	}
}

func TestReporterDoesNotSuggestAPathAlreadyUsed(t *testing.T) {
	context := map[string]any{
		"normalizarReferencia": map[string]any{
			"normalizarReferencia": []any{}, // empty: the path is right, the data is not there
		},
	}

	reporter := NewReporter()
	reporter.Render("{{ normalizarReferencia.normalizarReferencia[0].entity }}", context)

	findings := reporter.Missing()
	if len(findings) != 1 {
		t.Fatalf("expected one finding, got %v", findings)
	}
	if strings.Contains(findings[0], "usa esse caminho") {
		t.Errorf("the path is already the suggested one; the finding must not loop, got %q", findings[0])
	}
	if !strings.Contains(findings[0], "lista vazia") {
		t.Errorf("expected the empty-list explanation, got %q", findings[0])
	}
}

func TestReporterNamesTheAvailableContext(t *testing.T) {
	reporter := NewReporter()
	reporter.Render("{{ ausente }}", map[string]any{"existente": 1, "__interna": true, "_outra": 2})

	keys := reporter.contextKeys()
	if len(keys) != 2 || keys[0] != "_outra" || keys[1] != "existente" {
		t.Errorf("expected the internal keys to be hidden, got %v", keys)
	}
}

func TestRenderReporting(t *testing.T) {
	rendered, missing, err := RenderReporting(
		"{{ existente }} / {{ ausente }}",
		map[string]any{"existente": "ok"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Render trims the surrounding whitespace of the result (pre-existing behaviour).
	if rendered != "ok /" {
		t.Errorf("unexpected rendering: %q", rendered)
	}
	if len(missing) != 1 || !strings.HasPrefix(missing[0], "ausente") {
		t.Errorf("unexpected findings: %v", missing)
	}
}
