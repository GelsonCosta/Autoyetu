package validator

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

func graphOf(nodes ...domain.GeneratedNode) *domain.GeneratedWorkflowGraph {
	return &domain.GeneratedWorkflowGraph{Nodes: nodes}
}

func edge(from, to, handle string) domain.GeneratedEdge {
	return domain.GeneratedEdge{Source: from, Target: to, SourceHandle: handle, TargetHandle: "main"}
}

func returnsTo(edges []domain.GeneratedEdge, from, to string) bool {
	for _, e := range edges {
		if e.Source == from && e.Target == to {
			return true
		}
	}
	return false
}

// The reported symptom: the body is wired but nothing comes back, so the loop runs once and stops.
func TestLoopWithoutReturnGetsClosed(t *testing.T) {
	graph := graphOf(
		domain.GeneratedNode{ID: "loop", Type: "LOOP_OVER_ITEMS"},
		domain.GeneratedNode{ID: "body", Type: "CODE"},
		domain.GeneratedNode{ID: "after", Type: "CODE"},
	)
	edges := []domain.GeneratedEdge{
		edge("loop", "body", "loop"),
		edge("loop", "after", "done"),
	}

	healed := healLoopBackEdges(graph, edges)

	if !returnsTo(healed, "body", "loop") {
		t.Fatalf("a ligação de regresso não foi criada: %v", healed)
	}
	if len(healed) != 3 {
		t.Fatalf("criou %d ligações, esperava exatamente 1 nova (total 3)", len(healed)-2)
	}
}

// A loop the model already closed is left alone. Healing twice must not add a second return.
func TestClosedLoopIsLeftAlone(t *testing.T) {
	graph := graphOf(
		domain.GeneratedNode{ID: "loop", Type: "LOOP"},
		domain.GeneratedNode{ID: "body", Type: "CODE"},
	)
	edges := []domain.GeneratedEdge{
		edge("loop", "body", "loop"),
		edge("body", "loop", "main"),
	}

	healed := healLoopBackEdges(graph, edges)

	if len(healed) != 2 {
		t.Fatalf("acrescentou ligações a um loop já fechado: %v", healed)
	}
}

// A body with a chain returns from the end of the chain, not from its first node — otherwise the
// middle of the body would never run.
func TestChainBodyReturnsFromItsEnd(t *testing.T) {
	graph := graphOf(
		domain.GeneratedNode{ID: "loop", Type: "LOOP"},
		domain.GeneratedNode{ID: "first", Type: "CODE"},
		domain.GeneratedNode{ID: "last", Type: "CODE"},
	)
	edges := []domain.GeneratedEdge{
		edge("loop", "first", "loop"),
		edge("first", "last", "main"),
	}

	healed := healLoopBackEdges(graph, edges)

	if !returnsTo(healed, "last", "loop") {
		t.Fatalf("o regresso devia vir do fim do corpo: %v", healed)
	}
	if returnsTo(healed, "first", "loop") {
		t.Fatalf("o regresso veio do início do corpo, saltando o resto: %v", healed)
	}
}

// A body that branches has more than one way to finish. Every one of them has to return, or that
// path escapes the loop instead of iterating.
func TestBranchingBodyReturnsFromEveryExit(t *testing.T) {
	graph := graphOf(
		domain.GeneratedNode{ID: "loop", Type: "LOOP"},
		domain.GeneratedNode{ID: "gate", Type: "IF"},
		domain.GeneratedNode{ID: "yes", Type: "CODE"},
		domain.GeneratedNode{ID: "no", Type: "CODE"},
	)
	edges := []domain.GeneratedEdge{
		edge("loop", "gate", "loop"),
		edge("gate", "yes", "true"),
		edge("gate", "no", "false"),
	}

	healed := healLoopBackEdges(graph, edges)

	if !returnsTo(healed, "yes", "loop") || !returnsTo(healed, "no", "loop") {
		t.Fatalf("um corpo ramificado tem de voltar por todos os lados: %v", healed)
	}
}

// The `done` branch is what happens after the loop. Following it would drag the rest of the
// workflow into the body and close the loop from the wrong place.
func TestNodesAfterTheLoopAreNotTreatedAsBody(t *testing.T) {
	graph := graphOf(
		domain.GeneratedNode{ID: "loop", Type: "LOOP"},
		domain.GeneratedNode{ID: "body", Type: "CODE"},
		domain.GeneratedNode{ID: "after", Type: "CODE"},
		domain.GeneratedNode{ID: "end", Type: "CODE"},
	)
	edges := []domain.GeneratedEdge{
		edge("loop", "body", "loop"),
		edge("loop", "after", "done"),
		edge("after", "end", "main"),
	}

	healed := healLoopBackEdges(graph, edges)

	if returnsTo(healed, "end", "loop") || returnsTo(healed, "after", "loop") {
		t.Fatalf("fechou o loop a partir do ramo 'done': %v", healed)
	}
	if !returnsTo(healed, "body", "loop") {
		t.Fatalf("o corpo ficou por fechar: %v", healed)
	}
}

// A loop with no body wired has nothing to close, and guessing one would be invention.
func TestLoopWithoutBodyIsLeftAlone(t *testing.T) {
	graph := graphOf(domain.GeneratedNode{ID: "loop", Type: "LOOP"})
	healed := healLoopBackEdges(graph, nil)

	if len(healed) != 0 {
		t.Fatalf("inventou uma ligação sem corpo: %v", healed)
	}
}
