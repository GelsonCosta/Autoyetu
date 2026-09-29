package validator

import (
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

// A loop is a cycle by construction: the body comes back to the node that drives it. Reporting that
// as an error made the copilot "repair" a correct loop by deleting the connection that makes it one.
func TestLoopBackEdgeIsNotACycle(t *testing.T) {
	graph := &domain.GeneratedWorkflowGraph{
		Nodes: []domain.GeneratedNode{
			{ID: "trigger", Type: "MANUAL_TRIGGER"},
			{ID: "items", Type: "LOOP_OVER_ITEMS"},
			{ID: "body", Type: "CODE"},
		},
		Edges: []domain.GeneratedEdge{
			{Source: "trigger", Target: "items", SourceHandle: "main", TargetHandle: "main"},
			{Source: "items", Target: "body", SourceHandle: "loop", TargetHandle: "main"},
			// The return path. Without it the loop runs once and stops.
			{Source: "body", Target: "items", SourceHandle: "main", TargetHandle: "main"},
		},
	}

	for _, issue := range validateCycles(graph) {
		if strings.Contains(strings.ToLower(issue.Code), "cycle") || strings.Contains(strings.ToLower(issue.Message), "ciclo") {
			t.Fatalf("a aresta de retorno do loop foi reportada como ciclo: %s", issue.Message)
		}
	}
}

// The exemption is for the edge that arrives at a loop node, and nothing else. A genuine cycle
// between two ordinary nodes still has to be caught.
func TestRealCyclesAreStillCaught(t *testing.T) {
	graph := &domain.GeneratedWorkflowGraph{
		Nodes: []domain.GeneratedNode{
			{ID: "a", Type: "CODE"},
			{ID: "b", Type: "FILTER"},
		},
		Edges: []domain.GeneratedEdge{
			{Source: "a", Target: "b", SourceHandle: "main", TargetHandle: "main"},
			{Source: "b", Target: "a", SourceHandle: "main", TargetHandle: "main"},
		},
	}

	if len(validateCycles(graph)) == 0 {
		t.Fatal("um ciclo entre dois nós normais deixou de ser apanhado")
	}
}
