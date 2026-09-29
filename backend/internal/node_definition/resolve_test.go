package node_definition

import "testing"

func newResolveTestRegistry() *NodeRegistry {
	reg := NewNodeRegistry()
	reg.Register(ManualTriggerDescriptor, nil)
	reg.Register(HTTPRequestDescriptor, nil)
	reg.Register(IfNodeDescriptor, nil)
	reg.Register(FilterNodeDescriptor, nil)
	reg.Register(NodeDescriptor{Type: "GOOGLE_SHEETS_APPEND_ROW", DisplayName: "Google Sheets Append Row"}, nil)
	reg.Register(NodeDescriptor{Type: "SLACK_SEND_MESSAGE", DisplayName: "Slack Send Message"}, nil)
	reg.RegisterCustom(
		NodeDescriptor{Type: "CUSTOM_VALIDAR_NIF", DisplayName: "Validar NIF", IsCustom: true, WorkspaceID: "ws-a"},
		nil,
	)
	return reg
}

func TestNormalizeTypeKey(t *testing.T) {
	cases := map[string]string{
		"http_request":            "HTTP_REQUEST",
		"  Google Sheets-append ": "GOOGLE_SHEETS_APPEND",
		"IF.Condition":            "IF_CONDITION",
		"a__b":                    "A_B",
		"":                        "",
	}

	for input, expected := range cases {
		if got := NormalizeTypeKey(input); got != expected {
			t.Errorf("NormalizeTypeKey(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestResolveNodeTypeUsesRegistryFirst(t *testing.T) {
	newResolveTestRegistry()

	cases := map[string]string{
		"HTTP_REQUEST":         "HTTP_REQUEST",
		"http_request":         "HTTP_REQUEST",
		"if":                   "IF",
		"IF_CONDITION":         "IF",
		"HTTP":                 "HTTP_REQUEST",
		"REST_API":             "HTTP_REQUEST",
		"GOOGLE_SHEETS_APPEND": "GOOGLE_SHEETS_APPEND_ROW",
		"google sheets append": "GOOGLE_SHEETS_APPEND_ROW",
		"CUSTOM_VALIDAR_NIF":   "CUSTOM_VALIDAR_NIF",
	}

	for input, expected := range cases {
		got, ok := ResolveNodeType(input, "")
		if !ok {
			t.Errorf("ResolveNodeType(%q) failed to resolve, want %q", input, expected)
			continue
		}
		if got != expected {
			t.Errorf("ResolveNodeType(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestResolveNodeTypeRejectsUnrelatedIdentifiers(t *testing.T) {
	newResolveTestRegistry()

	// A wrong-but-plausible mapping would be worse than an explicit failure, so the resolver
	// must refuse anything that is not a high-confidence match.
	for _, input := range []string{"SEND_SLACK_MSG", "TOTALLY_MADE_UP_NODE", "VALIDATE_EMAIL"} {
		if got, ok := ResolveNodeType(input, ""); ok {
			t.Errorf("ResolveNodeType(%q) = %q, want no resolution", input, got)
		}
	}
}

func TestResolveNodeTypeKeepsWorkspaceIsolation(t *testing.T) {
	newResolveTestRegistry()

	if _, ok := ResolveNodeType("CUSTOM_VALIDAR_NIF", "ws-a"); !ok {
		t.Error("custom node must resolve inside its owning workspace")
	}
	if got, ok := ResolveNodeType("CUSTOM_VALIDAR_NIF", "ws-b"); ok {
		t.Errorf("custom node must not resolve in another workspace, got %q", got)
	}
	if IsTypeAllowed("CUSTOM_VALIDAR_NIF", "ws-b") {
		t.Error("IsTypeAllowed must enforce custom node isolation")
	}
}

func TestSuggestNodeTypesRanksCloseMatches(t *testing.T) {
	newResolveTestRegistry()

	suggestions := SuggestNodeTypes("SEND_SLACK_MSG", "", 3)
	if len(suggestions) == 0 {
		t.Fatal("expected at least one suggestion")
	}
	if suggestions[0] != "SLACK_SEND_MESSAGE" {
		t.Errorf("expected SLACK_SEND_MESSAGE as best suggestion, got %v", suggestions)
	}
}

func TestAllowedNodeTypesIsSortedAndExcludesComingSoon(t *testing.T) {
	reg := newResolveTestRegistry()
	reg.RegisterComingSoon(NodeDescriptor{Type: "AAA_COMING_SOON", DisplayName: "Coming Soon"})

	types := AllowedNodeTypes("")
	if len(types) == 0 {
		t.Fatal("expected registered types")
	}
	for i := 1; i < len(types); i++ {
		if types[i-1] >= types[i] {
			t.Fatalf("types must be sorted and unique, got %v", types)
		}
	}
	for _, nodeType := range types {
		if nodeType == "AAA_COMING_SOON" {
			t.Error("coming soon nodes must not be advertised as allowed")
		}
	}
}

func TestAllowedOutputHandlesIncludesRegistryPorts(t *testing.T) {
	newResolveTestRegistry()

	handles := AllowedOutputHandles("")
	index := make(map[string]bool, len(handles))
	for _, handle := range handles {
		index[handle] = true
	}

	for _, expected := range []string{"main", "true", "false", "done", "error"} {
		if !index[expected] {
			t.Errorf("expected handle %q in %v", expected, handles)
		}
	}

	// O FILTER tem uma porta só desde que os dois conjuntos passaram a viajar no mesmo contexto.
	for _, gone := range []string{"kept", "discarded"} {
		if index[gone] {
			t.Errorf("handle %q já não existe em nenhum nó, não devia ser oferecido: %v", gone, handles)
		}
	}
}
