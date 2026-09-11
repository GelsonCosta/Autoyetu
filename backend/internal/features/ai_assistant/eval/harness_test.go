package eval

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/llm"
	"github.com/gelsoncosta/autoyetu/internal/integrations"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func setupRegistry() {
	reg := node_definition.NewNodeRegistry()
	integrations.RegisterAll(reg)
}

// TestCopilotStructuralEval runs the golden dataset against the deterministic mock client.
//
// The mock ignores semantics, so only the structural invariants are asserted here. Its value is as
// a regression net for the compiler pipeline: any change that lets an invalid graph reach the
// canvas fails this test.
func TestCopilotStructuralEval(t *testing.T) {
	setupRegistry()

	report := Run(context.Background(), llm.NewMockLLMClient(), Cases(), false)
	t.Log("\n" + report.Summary())

	if report.StructuralFailures() > 0 {
		t.Fatalf("%d de %d casos violaram invariantes estruturais", report.StructuralFailures(), len(report.Outcomes))
	}
}

// TestCopilotLiveEval runs the same dataset against a real provider.
//
// It is opt-in because it consumes API quota and depends on network access:
//
//	AI_EVAL_LIVE=true DEEPSEEK_API_KEY=... go test ./internal/features/ai_assistant/eval/ -run TestCopilotLiveEval -v
func TestCopilotLiveEval(t *testing.T) {
	if !strings.EqualFold(os.Getenv("AI_EVAL_LIVE"), "true") {
		t.Skip("defina AI_EVAL_LIVE=true para executar a avaliação contra um modelo real")
	}

	setupRegistry()

	client := llm.NewClientFactory(nil).ResolveClient(context.Background(), "ws-eval", os.Getenv("AI_EVAL_MODEL"))
	if client == nil {
		t.Skip("nenhum provedor de IA configurado (DEEPSEEK_API_KEY, GEMINI_API_KEY ou OPENAI_API_KEY)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	report := Run(ctx, client, Cases(), true)
	t.Log("\n" + report.Summary())

	if report.StructuralFailures() > 0 {
		t.Errorf("%d de %d casos produziram um grafo inválido", report.StructuralFailures(), len(report.Outcomes))
	}
	if report.ContentFailures() > 0 {
		t.Errorf("%d de %d casos não cumpriram o pedido do utilizador", report.ContentFailures(), len(report.Outcomes))
	}
}

// TestCheckStructureDetectsRegressions guards the harness itself: a deliberately broken graph must
// be rejected, otherwise a green run would mean nothing.
func TestCheckStructureDetectsRegressions(t *testing.T) {
	setupRegistry()

	broken := &domain.GeneratedWorkflowGraph{
		Nodes: []domain.GeneratedNode{
			{ID: "1", Type: "MANUAL_TRIGGER", Name: "Início", Data: map[string]any{"variableName": "manualTrigger1"}},
			{ID: "2", Type: "NODE_QUE_NAO_EXISTE", Name: "Fantasma", Data: map[string]any{}},
			{ID: "3", Type: "HTTP_REQUEST", Name: "Duplicado", Data: map[string]any{"variableName": "manualTrigger1"}},
		},
		Edges: []domain.GeneratedEdge{
			{ID: "e1", Source: "1", Target: "nao_existe", SourceHandle: "main", TargetHandle: "main"},
		},
	}

	failures := CheckStructure(broken, nil, "ws-eval")
	if len(failures) == 0 {
		t.Fatal("expected the structural checker to reject the broken graph")
	}

	joined := strings.Join(failures, "\n")
	for _, expected := range []string{"tipo não registado", "variableName duplicado", "ligação órfã", "nó sem variableName"} {
		if !strings.Contains(joined, expected) {
			t.Errorf("expected a failure mentioning %q, got:\n%s", expected, joined)
		}
	}
}
