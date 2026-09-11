package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/integrations"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	json "github.com/goccy/go-json"
)

func setupRegistry() {
	reg := node_definition.NewNodeRegistry()
	integrations.RegisterAll(reg)
}

func decode(t *testing.T, payload string) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		t.Fatalf("payload is not valid JSON: %v (%s)", err, payload)
	}
	return decoded
}

func TestDefinitionsDescribeEveryTool(t *testing.T) {
	definitions := NewExecutor("ws-1", nil).Definitions()
	if len(definitions) != 4 {
		t.Fatalf("expected 4 tools, got %d", len(definitions))
	}

	names := map[string]bool{}
	for _, definition := range definitions {
		if definition.Name == "" || definition.Description == "" {
			t.Errorf("tool %q must declare a name and description", definition.Name)
		}
		if definition.Parameters == nil {
			t.Errorf("tool %q must declare parameters", definition.Name)
		}
		names[definition.Name] = true
	}

	for _, expected := range []string{NameListCapabilities, NameGetNodeSchema, NameValidatePlan, NameGetFieldOptions} {
		if !names[expected] {
			t.Errorf("missing tool definition for %s", expected)
		}
	}
}

func TestListCapabilitiesFindsIntentionalMatches(t *testing.T) {
	setupRegistry()

	payload, isError := NewExecutor("ws-1", nil).Execute(context.Background(), domain.ToolCall{
		Name:      NameListCapabilities,
		Arguments: map[string]any{"query": "enviar mensagem no slack"},
	})
	if isError {
		t.Fatalf("unexpected tool error: %s", payload)
	}

	decoded := decode(t, payload)
	capabilities, _ := decoded["capabilities"].([]any)
	if len(capabilities) == 0 {
		t.Fatalf("expected matches, got %s", payload)
	}

	found := false
	for _, raw := range capabilities {
		entry, _ := raw.(map[string]any)
		if entry["id"] == "NOTIFY_SLACK" {
			found = true
			if entry["nodeType"] != "SLACK_SEND_MESSAGE" {
				t.Errorf("expected the resolved node type, got %v", entry["nodeType"])
			}
		}
	}
	if !found {
		t.Errorf("expected NOTIFY_SLACK among the matches: %s", payload)
	}
}

func TestGetNodeSchemaReturnsPropertiesAndPorts(t *testing.T) {
	setupRegistry()

	payload, isError := NewExecutor("ws-1", nil).Execute(context.Background(), domain.ToolCall{
		Name:      NameGetNodeSchema,
		Arguments: map[string]any{"type": "NOTIFY_SLACK"},
	})
	if isError {
		t.Fatalf("unexpected tool error: %s", payload)
	}

	decoded := decode(t, payload)
	if decoded["type"] != "SLACK_SEND_MESSAGE" {
		t.Errorf("capability must resolve to a node type, got %v", decoded["type"])
	}

	properties, _ := decoded["properties"].([]any)
	if len(properties) == 0 {
		t.Fatal("expected properties")
	}

	sawUserProvided := false
	for _, raw := range properties {
		prop, _ := raw.(map[string]any)
		if prop["name"] == "channelId" {
			if prop["userProvided"] != true {
				t.Error("dynamic selectors must be flagged as userProvided")
			}
			sawUserProvided = true
		}
	}
	if !sawUserProvided {
		t.Error("expected the channel selector to be reported")
	}
}

func TestGetNodeSchemaReportsUnknownTypesWithSuggestions(t *testing.T) {
	setupRegistry()

	payload, isError := NewExecutor("ws-1", nil).Execute(context.Background(), domain.ToolCall{
		Name:      NameGetNodeSchema,
		Arguments: map[string]any{"type": "SEND_SLACK_MSG"},
	})
	if !isError {
		t.Fatal("expected an error payload for an unknown type")
	}

	decoded := decode(t, payload)
	message, _ := decoded["error"].(string)
	if !strings.Contains(message, "SLACK_SEND_MESSAGE") {
		t.Errorf("error must suggest valid alternatives, got %q", message)
	}
}

func TestValidatePlanAcceptsAValidDraft(t *testing.T) {
	setupRegistry()

	arguments := map[string]any{}
	if err := json.Unmarshal([]byte(`{
		"steps": [
			{"id": "s1", "capability": "TRIGGER_MANUAL", "variableName": "manualTrigger1"},
			{"id": "s2", "capability": "HTTP_REQUEST", "variableName": "apiConsulta", "params": {"url": "https://api.exemplo.com", "method": "GET"}},
			{"id": "s3", "capability": "LOGIC_IF", "variableName": "checkRetorno", "params": {"mode": "expression", "condition": "apiConsulta.httpResponse.status == 200"}}
		],
		"connections": [
			{"from": "s1", "to": "s2", "branch": "main"},
			{"from": "s2", "to": "s3", "branch": "main"}
		]
	}`), &arguments); err != nil {
		t.Fatalf("fixture is invalid: %v", err)
	}

	payload, isError := NewExecutor("ws-1", nil).Execute(context.Background(), domain.ToolCall{
		Name: NameValidatePlan, Arguments: arguments,
	})
	if isError {
		t.Fatalf("unexpected tool error: %s", payload)
	}

	decoded := decode(t, payload)
	if decoded["ok"] != true {
		t.Errorf("expected a valid plan, got %s", payload)
	}
}

func TestValidatePlanReportsTheSameFindingsAsTheCompiler(t *testing.T) {
	setupRegistry()

	arguments := map[string]any{}
	// "steps." is not a real prefix in the flat runtime context: the tool must catch it before the
	// model ever writes its final answer.
	if err := json.Unmarshal([]byte(`{
		"steps": [
			{"id": "s1", "capability": "TRIGGER_MANUAL", "variableName": "manualTrigger1"},
			{"id": "s2", "capability": "HTTP_REQUEST", "variableName": "apiConsulta", "params": {"url": "https://api.exemplo.com", "method": "GET"}},
			{"id": "s3", "capability": "LOGIC_IF", "variableName": "checkRetorno", "params": {"mode": "expression", "condition": "steps.apiConsulta.status == 200"}}
		],
		"connections": [
			{"from": "s1", "to": "s2", "branch": "main"},
			{"from": "s2", "to": "s3", "branch": "main"}
		]
	}`), &arguments); err != nil {
		t.Fatalf("fixture is invalid: %v", err)
	}

	payload, isError := NewExecutor("ws-1", nil).Execute(context.Background(), domain.ToolCall{
		Name: NameValidatePlan, Arguments: arguments,
	})
	if isError {
		t.Fatalf("unexpected tool error: %s", payload)
	}

	decoded := decode(t, payload)
	if decoded["ok"] != false {
		t.Errorf("expected the plan to be rejected, got %s", payload)
	}

	issues, _ := decoded["issues"].([]any)
	foundUnknownVariable := false
	for _, raw := range issues {
		issue, _ := raw.(map[string]any)
		if issue["code"] == domain.CodeUnknownVariable {
			foundUnknownVariable = true
		}
	}
	if !foundUnknownVariable {
		t.Errorf("expected UNKNOWN_VARIABLE among the issues, got %s", payload)
	}
}

func TestUnknownToolReturnsAnErrorPayload(t *testing.T) {
	setupRegistry()

	payload, isError := NewExecutor("ws-1", nil).Execute(context.Background(), domain.ToolCall{Name: "run_workflow"})
	if !isError {
		t.Fatal("unknown tools must fail")
	}
	if !strings.Contains(payload, NameValidatePlan) {
		t.Errorf("error should list the available tools, got %s", payload)
	}
}
