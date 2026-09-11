package validator

import (
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// setupValidatorRegistry registers the minimal node set used by the validation tests.
func setupValidatorRegistry() {
	reg := node_definition.NewNodeRegistry()
	reg.Register(node_definition.ManualTriggerDescriptor, nil)
	reg.Register(node_definition.HTTPRequestDescriptor, nil)
	reg.Register(node_definition.IfNodeDescriptor, nil)
	reg.Register(node_definition.FilterNodeDescriptor, nil)
	reg.Register(node_definition.NodeDescriptor{
		Type:        "FAKE_SHEETS_APPEND",
		DisplayName: "Fake Sheets Append",
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Spreadsheet",
				Name:        "spreadsheetId",
				Type:        "resourceLocator",
				Required:    true,
				LoadOptions: &node_definition.LoadOptions{ResourceType: "fake_spreadsheets"},
			},
		},
	}, nil)
}

// graphWithSelectorValue builds trigger -> http -> Sheets node carrying a dynamic selector value.
func graphWithSelectorValue(value any) *domain.GeneratedWorkflowGraph {
	return &domain.GeneratedWorkflowGraph{
		Explanation:      "test",
		ArchitectureType: domain.ArchDeterministic,
		Nodes: []domain.GeneratedNode{
			{
				ID:   "trigger",
				Type: "MANUAL_TRIGGER",
				Name: "Disparo Manual",
				Data: map[string]any{"variableName": "manualTrigger1"},
			},
			{
				ID:   "http",
				Type: "HTTP_REQUEST",
				Name: "Consultar API",
				Data: map[string]any{"variableName": "apiConsulta", "url": "https://api.example.com", "method": "GET"},
			},
			{
				ID:   "sheets",
				Type: "FAKE_SHEETS_APPEND",
				Name: "Gravar",
				Data: map[string]any{"variableName": "gravar", "spreadsheetId": value},
			},
		},
		Edges: []domain.GeneratedEdge{
			{ID: "e1", Source: "trigger", Target: "http", SourceHandle: "main", TargetHandle: "main"},
			{ID: "e2", Source: "http", Target: "sheets", SourceHandle: "main", TargetHandle: "main"},
		},
	}
}

// graphWithCondition builds trigger -> http -> IF with the given condition expression.
func graphWithCondition(condition string) *domain.GeneratedWorkflowGraph {
	return &domain.GeneratedWorkflowGraph{
		Explanation:      "test",
		ArchitectureType: domain.ArchDeterministic,
		Nodes: []domain.GeneratedNode{
			{
				ID:   "trigger",
				Type: "MANUAL_TRIGGER",
				Name: "Disparo Manual",
				Data: map[string]any{"variableName": "manualTrigger1"},
			},
			{
				ID:   "http",
				Type: "HTTP_REQUEST",
				Name: "Consultar API",
				Data: map[string]any{"variableName": "apiConsulta", "url": "https://api.example.com", "method": "GET"},
			},
			{
				ID:   "check",
				Type: "IF",
				Name: "Verificar",
				Data: map[string]any{"variableName": "checkRetorno", "mode": "expression", "condition": condition},
			},
		},
		Edges: []domain.GeneratedEdge{
			{ID: "e1", Source: "trigger", Target: "http", SourceHandle: "main", TargetHandle: "main"},
			{ID: "e2", Source: "http", Target: "check", SourceHandle: "main", TargetHandle: "main"},
		},
	}
}

func findIssue(issues []domain.ValidationError, code string) *domain.ValidationError {
	for i := range issues {
		if issues[i].Code == code {
			return &issues[i]
		}
	}
	return nil
}

func TestValidateAcceptsFlatContextReference(t *testing.T) {
	setupValidatorRegistry()

	graph := graphWithCondition("apiConsulta.status == 200")
	issues := NewGraphValidator().Validate(graph, "ws-1")

	if issue := findIssue(issues, domain.CodeUnknownVariable); issue != nil {
		t.Fatalf("unexpected unknown variable: %s", issue.Message)
	}
	if issue := findIssue(issues, domain.CodeExprSyntax); issue != nil {
		t.Fatalf("unexpected syntax error: %s", issue.Message)
	}
}

func TestValidateRejectsStepsPrefix(t *testing.T) {
	setupValidatorRegistry()

	// The runtime context is flat, so "steps." is not a valid identifier. This is the exact
	// regression that used to fail only at execution time.
	graph := graphWithCondition("steps.apiConsulta.status == 200")
	issues := NewGraphValidator().Validate(graph, "ws-1")

	issue := findIssue(issues, domain.CodeUnknownVariable)
	if issue == nil {
		t.Fatal("expected UNKNOWN_VARIABLE for the 'steps' prefix")
	}
	if !issue.IsBlocking() {
		t.Error("unknown variable must block generation")
	}
	if len(issue.Allowed) == 0 {
		t.Error("expected the issue to list the available variables")
	}
}

func TestValidateRejectsUnknownVariable(t *testing.T) {
	setupValidatorRegistry()

	graph := graphWithCondition("nodeQueNaoExiste.status == 200")
	issues := NewGraphValidator().Validate(graph, "ws-1")

	if findIssue(issues, domain.CodeUnknownVariable) == nil {
		t.Fatal("expected UNKNOWN_VARIABLE")
	}
}

// TestValidateRejectsDollarPrefixedNames covers the exact failure users hit in production:
// "$codigoRegistos.total > 5" compiles into "unknown name $codigoRegistos" only at runtime, because
// the engine exposes the context as plain keys (and $context), never as $<variableName>.
func TestValidateRejectsDollarPrefixedNames(t *testing.T) {
	setupValidatorRegistry()

	graph := graphWithCondition("$codigoRegistos.total > 5")
	issues := NewGraphValidator().Validate(graph, "ws-1")

	issue := findIssue(issues, domain.CodeUnknownVariable)
	if issue == nil {
		t.Fatal("expected UNKNOWN_VARIABLE for a $-prefixed name")
	}
	if !issue.IsBlocking() {
		t.Error("a $-prefixed name must block generation: it only fails at runtime")
	}
	if !strings.Contains(issue.Message, "$codigoRegistos") {
		t.Errorf("the message must name the offending pointer, got %q", issue.Message)
	}
}

func TestValidateAcceptsRuntimePointer(t *testing.T) {
	setupValidatorRegistry()

	// $context is the one pointer the engine provides to expressions.
	graph := graphWithCondition("$context.status == 200")
	issues := NewGraphValidator().Validate(graph, "ws-1")

	if findIssue(issues, domain.CodeUnknownVariable) != nil {
		t.Error("$context is a valid runtime pointer and must not be reported")
	}
}

func TestValidateReportsSyntaxErrors(t *testing.T) {
	setupValidatorRegistry()

	graph := graphWithCondition("apiConsulta.status ===")
	issues := NewGraphValidator().Validate(graph, "ws-1")

	issue := findIssue(issues, domain.CodeExprSyntax)
	if issue == nil {
		t.Fatal("expected EXPR_SYNTAX_INVALID")
	}
	if !issue.IsBlocking() {
		t.Error("syntax errors must block generation")
	}
}

func TestValidateToleratesTemplateBraces(t *testing.T) {
	setupValidatorRegistry()

	// The engine strips {{ }} before compiling, so this must not be reported as a problem.
	graph := graphWithCondition("{{ apiConsulta.status }} == 200")
	issues := NewGraphValidator().Validate(graph, "ws-1")

	if findIssue(issues, domain.CodeUnknownVariable) != nil {
		t.Error("template braces must be stripped before identifier analysis")
	}
}

func TestValidateFilterAllowsItemLocal(t *testing.T) {
	setupValidatorRegistry()

	graph := graphWithCondition("item.ativo == true")
	graph.Nodes[2].Type = "FILTER"

	issues := NewGraphValidator().Validate(graph, "ws-1")
	if findIssue(issues, domain.CodeUnknownVariable) != nil {
		t.Error("FILTER expressions may reference the 'item' local")
	}
}

func TestValidateDetectsCycles(t *testing.T) {
	setupValidatorRegistry()

	graph := graphWithCondition("apiConsulta.status == 200")
	graph.Edges = append(graph.Edges, domain.GeneratedEdge{
		ID: "e3", Source: "check", Target: "http", SourceHandle: "true", TargetHandle: "main",
	})

	issues := NewGraphValidator().Validate(graph, "ws-1")
	issue := findIssue(issues, domain.CodeCycleDetected)
	if issue == nil {
		t.Fatal("expected CYCLE_DETECTED")
	}
	if !issue.IsBlocking() {
		t.Error("cycles must block generation")
	}
}

func TestValidateReportsUnknownNodeTypes(t *testing.T) {
	setupValidatorRegistry()

	graph := graphWithCondition("apiConsulta.status == 200")
	graph.Nodes = append(graph.Nodes, domain.GeneratedNode{
		ID:   "bogus",
		Type: "SEND_EMAIL_TO_CUSTOMER",
		Name: "Enviar Email",
		Data: map[string]any{"variableName": "enviarEmail1"},
	})
	graph.Edges = append(graph.Edges, domain.GeneratedEdge{
		ID: "e4", Source: "check", Target: "bogus", SourceHandle: "false", TargetHandle: "main",
	})

	issues := NewGraphValidator().Validate(graph, "ws-1")
	issue := findIssue(issues, domain.CodeNodeTypeUnknown)
	if issue == nil {
		t.Fatal("expected NODE_TYPE_UNKNOWN")
	}
	if issue.NodeType != "SEND_EMAIL_TO_CUSTOMER" {
		t.Errorf("issue must carry the offending type, got %q", issue.NodeType)
	}
}

func TestValidateReportsMissingRequiredProperty(t *testing.T) {
	setupValidatorRegistry()

	graph := graphWithCondition("apiConsulta.status == 200")
	// HTTP_REQUEST requires an url; removing it must be reported.
	delete(graph.Nodes[1].Data, "url")

	issues := NewGraphValidator().Validate(graph, "ws-1")
	issue := findIssue(issues, domain.CodeMissingRequired)
	if issue == nil {
		t.Fatal("expected MISSING_REQUIRED_PROPERTY")
	}
	if issue.Field != "url" {
		t.Errorf("expected the url field to be reported, got %q", issue.Field)
	}
}

func TestValidateWarnsOnUnlinkedIFBranch(t *testing.T) {
	setupValidatorRegistry()

	graph := graphWithCondition("apiConsulta.status == 200")
	issues := NewGraphValidator().Validate(graph, "ws-1")

	issue := findIssue(issues, domain.CodeBranchMissing)
	if issue == nil {
		t.Fatal("expected BRANCH_MISSING when no IF branch is connected")
	}
	if issue.IsBlocking() {
		t.Error("an unlinked branch is a warning, and must not force a regeneration")
	}
}

// TestValidateRejectsInventedSelectorValues is the regression guard for the most common cause of
// manual corrections: the copilot filling a dynamic selector (spreadsheet, channel, label) with a
// value it made up, which then looks configured but is wrong.
func TestValidateRejectsInventedSelectorValues(t *testing.T) {
	setupValidatorRegistry()

	for _, value := range []any{
		"sample_spreadsheet_id",
		"your-spreadsheet-id",
		"1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms", // id copied from Google's docs
		"apiConsulta.data",                             // wiring an upstream node into a picker
	} {
		graph := graphWithSelectorValue(value)
		issues := NewGraphValidator().Validate(graph, "ws-1")

		issue := findIssue(issues, domain.CodeMissingRequired)
		if issue == nil {
			t.Errorf("value %q must be rejected as invented", value)
			continue
		}
		if !issue.IsBlocking() {
			t.Errorf("value %q must block generation: it would silently run with the wrong resource", value)
		}
		if !strings.Contains(issue.Hint, "get_field_options") {
			t.Errorf("the hint must point at the options tool, got %q", issue.Hint)
		}
	}
}

func TestValidateAllowsPendingAndTemplatedSelectors(t *testing.T) {
	setupValidatorRegistry()

	// An empty selector is the expected outcome: the user picks it in the panel.
	graph := graphWithSelectorValue("")
	issues := NewGraphValidator().Validate(graph, "ws-1")
	if issue := findIssue(issues, domain.CodeMissingRequired); issue == nil {
		t.Error("an empty selector must be reported as a pending action")
	} else if issue.IsBlocking() {
		t.Error("an empty selector must not block generation")
	}

	// A template is a legitimate advanced binding (the value comes from the payload).
	graph = graphWithSelectorValue("{{ webhook.body.channelId }}")
	issues = NewGraphValidator().Validate(graph, "ws-1")
	for _, issue := range issues {
		if issue.Field == "spreadsheetId" && issue.IsBlocking() {
			t.Errorf("a templated selector must not be treated as invented, got %s", issue.Message)
		}
	}
}
