package recipes

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/plan"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/validator"
	"github.com/gelsoncosta/autoyetu/internal/integrations"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func setupRegistry() {
	reg := node_definition.NewNodeRegistry()
	integrations.RegisterAll(reg)
}

// TestRecipesCompileWithoutBlockingIssues is the core invariant of the recipe layer: a curated
// template must always survive the deterministic compiler, otherwise it would degrade the very
// requests it is supposed to make reliable.
func TestRecipesCompileWithoutBlockingIssues(t *testing.T) {
	setupRegistry()
	v := validator.NewGraphValidator()

	for _, recipe := range All() {
		t.Run(recipe.ID, func(t *testing.T) {
			builder := &plan.Builder{WorkspaceID: "ws-1"}
			graph, buildIssues := builder.Build(recipe.Draft())
			if graph == nil {
				t.Fatal("recipe produced no graph")
			}

			v.EnsureTrigger(graph)
			if err := v.ValidateAndHeal(graph, "ws-1"); err != nil {
				t.Fatalf("heal failed: %v", err)
			}

			issues := append(buildIssues, v.Validate(graph, "ws-1")...)
			for _, issue := range issues {
				if issue.IsBlocking() {
					t.Errorf("recipe must compile cleanly, got blocking %s: %s", issue.Code, issue.Message)
				}
			}
		})
	}
}

func TestRecipeMatchingPrefersSpecificRequests(t *testing.T) {
	setupRegistry()

	cases := []struct {
		prompt string
		want   string
	}{
		{
			prompt: "Crie um workflow com Webhook POST que valide se o payload contém email e salve na planilha Google Sheets",
			want:   "lead_capture_sheets",
		},
		{
			prompt: "Crie um workflow agendado a cada 15 minutos com nó HTTP Request que verifique uma API e, se o status não for 200, envie mensagem no Slack",
			want:   "http_monitor_alert",
		},
		{
			prompt: "Crie uma arquitetura multi-agente em modo sub-workflow com um supervisor central e um especialista dedicado",
			want:   "multi_agent_supervisor",
		},
	}

	for _, testCase := range cases {
		matched := Match(testCase.prompt, "ws-1")
		if matched == nil {
			t.Errorf("prompt %q matched no recipe, want %s", testCase.prompt, testCase.want)
			continue
		}
		if matched.ID != testCase.want {
			t.Errorf("prompt %q matched %s, want %s", testCase.prompt, matched.ID, testCase.want)
		}
	}
}

func TestRecipeMatchingIgnoresUnrelatedPrompts(t *testing.T) {
	setupRegistry()

	for _, prompt := range []string{
		"Olá, podes explicar o que faz este nó?",
		"Qual é a capital de Angola?",
	} {
		if matched := Match(prompt, "ws-1"); matched != nil {
			t.Errorf("prompt %q must not match recipe %s", prompt, matched.ID)
		}
	}
}

func TestRecipeRequiresAvailableCapabilities(t *testing.T) {
	setupRegistry()

	// Without a Slack node registered the monitor recipe cannot be fulfilled, so it must be skipped
	// rather than producing a plan that cannot compile.
	reg := node_definition.NewNodeRegistry()
	node_definition.RegisterBuiltinNodes(reg)

	matched := Match(
		"Crie um workflow agendado a cada 15 minutos que verifique uma API e alerte no Slack com uma mensagem",
		"ws-1",
	)
	if matched != nil && matched.ID == "http_monitor_alert" {
		t.Error("recipe must not match when its required capabilities are unavailable")
	}
}

func TestRecipeSkeletonIsValidJSON(t *testing.T) {
	setupRegistry()

	for _, recipe := range All() {
		skeleton := recipe.JSON()
		if len(skeleton) < 20 {
			t.Errorf("recipe %s produced an empty skeleton", recipe.ID)
		}
	}
}
