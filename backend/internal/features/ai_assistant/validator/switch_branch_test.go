package validator

import (
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

func switchNode(cases ...map[string]any) *domain.GeneratedNode {
	items := make([]any, 0, len(cases))
	for _, c := range cases {
		items = append(items, c)
	}
	return &domain.GeneratedNode{
		ID:   "sw",
		Type: "SWITCH",
		Data: map[string]any{"switchValue": "x", "cases": items},
	}
}

func cased(name string, value any) map[string]any {
	return map[string]any{"name": name, "value": value}
}

// The case names are the branches. A model that cannot see them writes something else, and the node
// then routes everything down one path with nothing to show for it.
func TestHealSwitchBranchResolvesTheCase(t *testing.T) {
	node := switchNode(cased("alta", "A"), cased("media", "B"), cased("baixa", "C"))

	cases := []struct {
		handle string
		want   string
		why    string
	}{
		{"alta", "alta", "um nome de caso fica como está"},
		{"ALTA", "alta", "a comparação de nomes não distingue maiúsculas"},
		{"case_0", "alta", "o handle posicional resolve para o caso desse índice"},
		{"case_2", "baixa", "e para o índice certo, não para o primeiro"},
		{"media ", "media", "espaços à volta não contam"},
		{"", "default", "sem ramo indicado vai para o default"},
		{"default", "default", "o default é o default"},
		{"lixo", "default", "um ramo que não corresponde a caso nenhum cai no default"},
		{"case_9", "default", "um índice fora dos casos não inventa uma porta"},
	}

	for _, tc := range cases {
		t.Run(tc.handle, func(t *testing.T) {
			if got := healSwitchBranch(node, tc.handle); got != tc.want {
				t.Fatalf("healSwitchBranch(%q) = %q, queria %q — %s", tc.handle, got, tc.want, tc.why)
			}
		})
	}
}

// This is the reported symptom: two edges leaving the same port. The healer cannot know which case
// each one meant, but it must not silently leave them both on "default" either — that is the case
// surfaceValidationBranches exists to report.
func TestSwitchWithTwoEdgesOnOneBranchIsReported(t *testing.T) {
	graph := &domain.GeneratedWorkflowGraph{
		Nodes: []domain.GeneratedNode{
			{ID: "sw", Type: "SWITCH", Data: map[string]any{
				"cases": []any{cased("alta", "A"), cased("media", "B")},
			}},
			{ID: "a", Type: "CODE"},
			{ID: "b", Type: "CODE"},
		},
		Edges: []domain.GeneratedEdge{
			{Source: "sw", Target: "a", SourceHandle: "default", TargetHandle: "main"},
			{Source: "sw", Target: "b", SourceHandle: "default", TargetHandle: "main"},
		},
	}

	issues := validateBranches(graph, map[string]string{"sw": "SWITCH", "a": "CODE", "b": "CODE"})

	found := false
	for _, issue := range issues {
		if strings.Contains(strings.ToLower(issue.Message), "caso") {
			found = true
		}
	}
	if !found {
		t.Fatalf("um SWITCH com os casos por ligar não foi reportado; achados: %v", issues)
	}
}

// A node that is not a SWITCH is left alone.
func TestHealSwitchBranchIgnoresOtherNodes(t *testing.T) {
	other := &domain.GeneratedNode{ID: "x", Type: "CODE", Data: map[string]any{}}
	if got := healSwitchBranch(other, "true"); got != "true" {
		t.Fatalf("healSwitchBranch mexeu num nó que não é SWITCH: %q", got)
	}
}

func TestHealSwitchBranchWithCasesOnlyValue(t *testing.T) {
	node := &domain.GeneratedNode{
		ID:   "sw",
		Type: "SWITCH",
		Data: map[string]any{
			"cases": []any{
				map[string]any{"value": "alta"},
				map[string]any{"value": "normal"},
			},
		},
	}

	healSwitchNode(node)

	if got := healSwitchBranch(node, "alta"); got != "alta" {
		t.Fatalf("esperava 'alta', obteve %q", got)
	}
	if got := healSwitchBranch(node, "normal"); got != "normal" {
		t.Fatalf("esperava 'normal', obteve %q", got)
	}
}

func TestHealSwitchBranchWithRules(t *testing.T) {
	node := &domain.GeneratedNode{
		ID:   "sw",
		Type: "SWITCH",
		Data: map[string]any{
			"cases": []any{map[string]any{"value": "option1"}}, // default placeholder
			"rules": []any{
				map[string]any{"output": "alta", "condition": "categoria == 'alta'"},
				map[string]any{"output": "normal", "condition": "categoria == 'normal'"},
			},
		},
	}

	healSwitchNode(node)

	if got := healSwitchBranch(node, "alta"); got != "alta" {
		t.Fatalf("esperava migrar rule 'alta' e manter porta, obteve %q", got)
	}
	if got := healSwitchBranch(node, "normal"); got != "normal" {
		t.Fatalf("esperava migrar rule 'normal' e manter porta, obteve %q", got)
	}
}

