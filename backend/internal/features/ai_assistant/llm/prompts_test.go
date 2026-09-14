package llm

import (
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/integrations"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func setupPromptRegistry() {
	reg := node_definition.NewNodeRegistry()
	integrations.RegisterAll(reg)
}

func TestSystemPromptAnnouncesToolsOnlyWhenEnabled(t *testing.T) {
	setupPromptRegistry()

	withoutTools := BuildSystemPrompt(&domain.EnrichedContext{WorkspaceID: "ws-1"}, PromptOptions{})
	if strings.Contains(withoutTools, "validate_plan") {
		t.Error("tool instructions must not appear when the provider cannot call tools")
	}

	withTools := BuildSystemPrompt(&domain.EnrichedContext{WorkspaceID: "ws-1"}, PromptOptions{ToolsEnabled: true})
	for _, expected := range []string{"get_node_schema", "list_capabilities", "validate_plan"} {
		if !strings.Contains(withTools, expected) {
			t.Errorf("expected the tool section to mention %s", expected)
		}
	}
}

func TestLeanCatalogDelegatesToTools(t *testing.T) {
	setupPromptRegistry()

	full := BuildSystemPrompt(&domain.EnrichedContext{WorkspaceID: "ws-1"}, PromptOptions{ToolsEnabled: true})
	lean := BuildSystemPrompt(&domain.EnrichedContext{WorkspaceID: "ws-1"},
		PromptOptions{ToolsEnabled: true, LeanCatalog: true})

	if len(lean) >= len(full) {
		t.Errorf("lean prompt must be smaller: full=%d lean=%d", len(full), len(lean))
	}
	if !strings.Contains(lean, "get_node_schema") {
		t.Error("the lean prompt must point the model at the schema tool")
	}
	// A concrete node type proves the exhaustive list was replaced by the delegation note.
	if strings.Contains(lean, "SLACK_SEND_MESSAGE, ") {
		t.Error("the lean prompt should not inline the exhaustive node type list")
	}
}

func TestRepairPromptCarriesActionableFindings(t *testing.T) {
	prompt := BuildRepairPrompt(`{"steps":[]}`, []domain.ValidationError{{
		Code:     domain.CodeUnknownVariable,
		Severity: domain.SeverityError,
		Field:    "condition",
		Message:  "a condição usa 'steps', que não existe no contexto de execução.",
		Hint:     "Referencia diretamente o variableName de um nó anterior.",
		Allowed:  []string{"apiConsulta", "checkRetorno"},
	}})

	for _, expected := range []string{
		domain.CodeUnknownVariable,
		"steps",
		"Referencia diretamente",
		"apiConsulta",
		`{"steps":[]}`,
	} {
		if !strings.Contains(prompt, expected) {
			t.Errorf("repair prompt must contain %q", expected)
		}
	}
}

// TestDocumentedShapesMatchThePrompt is the guard against the drift that created this gap in the
// first place: the prompt is what teaches the model which node shapes it may trust, while the
// validator uses the same list to decide what it can verify. If the two disagree, the model is
// either told it can trust something nobody checks, or warned about something it was invited to do.
func TestDocumentedShapesMatchThePrompt(t *testing.T) {
	prompt := BuildSystemPrompt(&domain.EnrichedContext{WorkspaceID: "ws-1"}, PromptOptions{
		ToolsEnabled: true,
	})

	for _, nodeType := range node_definition.DocumentedOutputShapeTypes() {
		if !strings.Contains(prompt, nodeType) {
			t.Errorf(
				"o tipo %s está declarado como tendo forma documentada mas não aparece no prompt: "+
					"ou o prompt deixou de o documentar, ou a lista do node_definition ficou para trás",
				nodeType)
		}
	}
}

// TestUndocumentedShapesAreAnnounced keeps the other half of the same promise: the model must be
// told, in so many words, that integration nodes have no documented shape — otherwise it has
// nothing to reason with except the guess it made before.
func TestUndocumentedShapesAreAnnounced(t *testing.T) {
	prompt := BuildSystemPrompt(&domain.EnrichedContext{WorkspaceID: "ws-1"}, PromptOptions{
		ToolsEnabled: true,
	})

	for _, expected := range []string{
		"NO documented shape",
		"never write",
		"CODE step",
	} {
		if !strings.Contains(prompt, expected) {
			t.Errorf("o prompt tem de avisar sobre formas não documentadas; falta %q", expected)
		}
	}
}
