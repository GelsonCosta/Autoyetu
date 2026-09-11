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
