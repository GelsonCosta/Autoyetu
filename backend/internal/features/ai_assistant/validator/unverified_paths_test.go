package validator

import (
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

// graphWith builds a two-node graph: an integration action followed by the node under test.
func graphWith(probe domain.GeneratedNode) *domain.GeneratedWorkflowGraph {
	return &domain.GeneratedWorkflowGraph{
		Explanation: "teste",
		Nodes: []domain.GeneratedNode{
			{
				ID:   "trigger",
				Type: "MANUAL_TRIGGER",
				Name: "Trigger",
				Data: map[string]any{"variableName": "manualTrigger1"},
			},
			{
				ID:   "pay",
				Type: "APPYPAY_CREATE_CHARGE",
				Name: "Criar cobrança",
				Data: map[string]any{"variableName": "cobranca", "amount": 1000},
			},
			probe,
		},
		Edges: []domain.GeneratedEdge{
			{ID: "e1", Source: "trigger", Target: "pay", SourceHandle: "main", TargetHandle: "main"},
			{ID: "e2", Source: "pay", Target: probe.ID, SourceHandle: "main", TargetHandle: "main"},
		},
	}
}

func issuesFor(t *testing.T, probe domain.GeneratedNode) []domain.ValidationError {
	t.Helper()
	graph := graphWith(probe)

	issues := validateTemplatePaths(graph)
	issues = append(issues, validateExpressions(graph, "ws-1")...)
	return issues
}

func unverified(issues []domain.ValidationError) []domain.ValidationError {
	found := make([]domain.ValidationError, 0)
	for _, issue := range issues {
		if issue.Code == domain.CodeUnverifiedPath {
			found = append(found, issue)
		}
	}
	return found
}

// TestGuessedFieldOnAnIntegrationIsFlagged is the guard for the failure that costs the most: the
// provider's shape is undocumented, so "<nó>.data.amount" cannot be confirmed by anybody — and a
// wrong path renders as an empty value at runtime without any error.
func TestGuessedFieldOnAnIntegrationIsFlagged(t *testing.T) {
	issues := unverified(issuesFor(t, domain.GeneratedNode{
		ID:   "slack",
		Type: "SLACK_SEND_MESSAGE",
		Name: "Avisar",
		Data: map[string]any{
			"variableName": "aviso",
			"text":         "Recebemos {{ cobranca.data.amount }} AOA",
		},
	}))

	if len(issues) == 0 {
		t.Fatal("um caminho inventado numa integração tem de ser assinalado")
	}
	if !strings.Contains(issues[0].Message, "cobranca.data.amount") {
		t.Errorf("o aviso tem de nomear o caminho: %s", issues[0].Message)
	}
	if !strings.Contains(issues[0].Message, "APPYPAY_CREATE_CHARGE") {
		t.Errorf("o aviso tem de nomear o nó que publica o valor: %s", issues[0].Message)
	}
	// It is a warning, not a blocker: the path may be right, we simply cannot tell.
	if issues[0].Severity != domain.SeverityWarning {
		t.Errorf("esperava um aviso, obtive %s", issues[0].Severity)
	}
	if issues[0].IsBlocking() {
		t.Error("o aviso não pode bloquear a aplicação do plano")
	}
}

func TestGuessedFieldInAConditionIsFlagged(t *testing.T) {
	issues := unverified(issuesFor(t, domain.GeneratedNode{
		ID:   "check",
		Type: "IF",
		Name: "Verificar valor",
		Data: map[string]any{
			"variableName": "checkValor",
			"condition":    "cobranca.data.amount > 5000",
		},
	}))

	if len(issues) == 0 {
		t.Fatal("uma condição sobre um caminho inventado tem de ser assinalada")
	}
	if issues[0].Field != "condition" {
		t.Errorf("o campo assinalado devia ser a condição, obtive %q", issues[0].Field)
	}
}

// TestDocumentedShapesAreNotFlagged keeps the warning honest: where the prompt does state the shape,
// the model is entitled to use it and must not be second-guessed.
func TestDocumentedShapesAreNotFlagged(t *testing.T) {
	issues := unverified(issuesFor(t, domain.GeneratedNode{
		ID:   "log",
		Type: "SLACK_SEND_MESSAGE",
		Name: "Registar",
		Data: map[string]any{
			"variableName": "registo",
			"text":         "Estado: {{ cobranca }}",
		},
	}))
	if len(issues) != 0 {
		t.Errorf("ler o nó inteiro é a alternativa segura e não pode ser assinalada: %+v", issues)
	}

	// A Code node's own shape IS documented, so a deep path into it is fair game.
	graph := graphWith(domain.GeneratedNode{
		ID:   "code",
		Type: "CODE",
		Name: "Extrair",
		Data: map[string]any{"variableName": "extraido", "code": "return { amount: 1 };"},
	})
	graph.Nodes = append(graph.Nodes, domain.GeneratedNode{
		ID:   "slack2",
		Type: "SLACK_SEND_MESSAGE",
		Name: "Avisar",
		Data: map[string]any{"variableName": "aviso2", "text": "{{ extraido.extraido[0].amount }}"},
	})
	graph.Edges = append(graph.Edges, domain.GeneratedEdge{
		ID: "e3", Source: "code", Target: "slack2", SourceHandle: "main", TargetHandle: "main",
	})

	if found := unverified(validateTemplatePaths(graph)); len(found) != 0 {
		t.Errorf("um caminho dentro de um nó Code está documentado: %+v", found)
	}
}

func TestCodeBodiesAreNotScannedAsTemplates(t *testing.T) {
	graph := domain.GeneratedWorkflowGraph{
		Nodes: []domain.GeneratedNode{{
			ID:   "code",
			Type: "CODE",
			Name: "Código",
			Data: map[string]any{
				"variableName": "codigo",
				"code":         "const t = `{{ cobranca.data.amount }}`; return { t };",
			},
		}},
	}

	if issues := unverified(validateTemplatePaths(&graph)); len(issues) != 0 {
		t.Errorf("o corpo de um nó Code não é um template: %+v", issues)
	}
}

func TestCollectMemberPaths(t *testing.T) {
	cases := []struct {
		expression string
		want       map[string]string
	}{
		{"cobranca.data.amount > 5", map[string]string{"cobranca": "data.amount"}},
		{"cobranca.amount", map[string]string{"cobranca": "amount"}},
		{"cobranca > 5", map[string]string{}},
		{"itens[0].total > 10", map[string]string{"itens": "[…].total"}},
		{"a.b + c.d.e", map[string]string{"a": "b", "c": "d.e"}},
		{"apiConsulta.httpResponse.status == 200", map[string]string{"apiConsulta": "httpResponse.status"}},
	}

	for _, testCase := range cases {
		paths := collectMemberPaths(testCase.expression)
		if len(paths) != len(testCase.want) {
			t.Errorf("%q: esperava %v, obtive %v", testCase.expression, testCase.want, paths)
			continue
		}
		for root, want := range testCase.want {
			if paths[root] != want {
				t.Errorf("%q: em %q esperava %q, obtive %q", testCase.expression, root, want, paths[root])
			}
		}
	}
}
