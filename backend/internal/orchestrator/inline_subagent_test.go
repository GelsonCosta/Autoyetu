package orchestrator

import "testing"

// TestInlineSpecialistCarriesItsOwnSatellites guards the inline multi-agent contract: a specialist
// wired into another agent's tool socket must reach the calling agent as an "agent" tool carrying
// its own model, memory and tools — the engine is the last place that still sees the graph, so this
// is where the specialist's configuration is picked up.
func TestInlineSpecialistCarriesItsOwnSatellites(t *testing.T) {
	engine := &Engine{}

	specialist := NodeData{ID: "specialist", Type: "AI_AGENT", Data: map[string]any{"name": "Especialista"}}
	memory := NodeData{ID: "memory", Type: "AI_MEMORY_WINDOW_BUFFER", Data: map[string]any{}}

	state := newSatelliteTestState(
		map[string]NodeData{
			"specialist": specialist,
			"memory":     memory,
		},
		map[string][]ConnectionData{
			"specialist": {
				{FromNodeID: "memory", ToNodeID: "specialist", FromPort: "memory", ToPort: "memory"},
			},
		},
		map[string]map[string]any{
			"memory": {"ai_memory_definition": map[string]any{"type": "window", "sessionId": "sessao-especialista"}},
		},
	)

	def := engine.storeToolDefinition(state, specialist, 1)

	if def["type"] != "agent" {
		t.Errorf("um especialista tem de ser exposto como ferramenta do tipo 'agent', obtido %v", def["type"])
	}
	if def["nodeId"] != "specialist" {
		t.Errorf("nodeId inesperado: %v", def["nodeId"])
	}
	if def["modelConfig"] != nil {
		t.Errorf("sem modelo ligado, nenhum modelConfig deve ser inventado: %v", def["modelConfig"])
	}

	memoryDef, ok := def["memoryDefinition"].(map[string]any)
	if !ok || memoryDef["sessionId"] != "sessao-especialista" {
		t.Errorf("a memória do especialista tem de viajar na definição da ferramenta, obtido %v", def["memoryDefinition"])
	}
}

// TestNestedSpecialistBecomesToolDefinition guards the depth of an inline team: a specialist used by
// another specialist is expressed as a tool definition too. Running it as a step of its own would
// make it answer before the supervisor ever asks, which is exactly what a team must not do.
func TestNestedSpecialistBecomesToolDefinition(t *testing.T) {
	engine := &Engine{}

	specialist := NodeData{ID: "specialist", Type: "AI_AGENT", Data: map[string]any{"name": "Especialista"}}
	nested := NodeData{ID: "nested", Type: "AI_AGENT", Data: map[string]any{"name": "Especialista interno"}}

	state := newSatelliteTestState(
		map[string]NodeData{
			"specialist": specialist,
			"nested":     nested,
			"model":      {ID: "model", Type: "DEEPSEEK_CHAT_MODEL", Data: map[string]any{}},
		},
		map[string][]ConnectionData{
			"specialist": {
				{FromNodeID: "model", ToNodeID: "specialist", FromPort: "model", ToPort: "model"},
				{FromNodeID: "nested", ToNodeID: "specialist", FromPort: "tool", ToPort: "tools"},
			},
		},
		map[string]map[string]any{
			"model": {"ai_model": map[string]any{"provider": "deepseek", "model": "deepseek-v4-flash"}},
		},
	)

	def := engine.storeToolDefinition(state, specialist, 1)

	modelCfg, ok := def["modelConfig"].(map[string]any)
	if !ok || modelCfg["model"] != "deepseek-v4-flash" {
		t.Errorf("o especialista tem de levar o seu próprio modelo, obtido %v", def["modelConfig"])
	}

	subTools, ok := def["subTools"].([]map[string]any)
	if !ok || len(subTools) != 1 {
		t.Fatalf("esperava exatamente um sub-especialista aninhado, obtido %v", def["subTools"])
	}

	nestedDef, ok := subTools[0]["ai_tool_definition"].(map[string]any)
	if !ok {
		t.Fatalf("o especialista aninhado tem de ser uma definição de ferramenta, obtido %v", subTools[0])
	}
	if nestedDef["nodeId"] != "nested" || nestedDef["type"] != "agent" {
		t.Errorf("definição aninhada inesperada: %v", nestedDef)
	}

	// The nested specialist must never have been run as a step: no step output exists for it beyond
	// the tool definition it published.
	output := state.nodeOutputs["nested"]
	if len(output) != 1 {
		t.Errorf("o especialista aninhado não pode ser executado, obteve %d chaves de saída", len(output))
	}
}

// newSatelliteTestState builds the slice of execution state the satellite resolution needs, with
// the sub-node outputs the engine would already have published.
func newSatelliteTestState(
	nodes map[string]NodeData,
	incoming map[string][]ConnectionData,
	outputs map[string]map[string]any,
) *executionCtx {
	return &executionCtx{
		nodeMap:       nodes,
		incomingConns: incoming,
		nodeOutputs:   outputs,
		nodeRuns:      map[string]int{},
		mergeArrivals: map[string]int{},
	}
}
