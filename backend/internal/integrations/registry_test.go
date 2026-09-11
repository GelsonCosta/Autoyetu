package integrations

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// TestProductionRegistryIncludesEveryBuiltinNode guards a gap that reached production: the platform
// bootstrap registers nodes through integrations.RegisterAll -> core.Register, while the canonical
// list lives in node_definition.RegisterBuiltinNodes. The two lists drifted, so CHAT_TRIGGER and
// CALLED_BY_AGENT_TRIGGER were never registered at runtime: the editor did not know the node type
// (so "Called by Agent" did not render as a trigger) and the engine had no executor for it.
func TestProductionRegistryIncludesEveryBuiltinNode(t *testing.T) {
	production := node_definition.NewNodeRegistry()
	RegisterAll(production)

	reference := node_definition.NewNodeRegistry()
	node_definition.RegisterBuiltinNodes(reference)

	missing := make([]string, 0)
	for _, descriptor := range reference.AllDescriptors() {
		if _, exists := production.GetDescriptor(descriptor.Type); !exists {
			missing = append(missing, descriptor.Type)
		}
	}

	if len(missing) > 0 {
		t.Fatalf("estes nós existem em RegisterBuiltinNodes mas não são registados em produção: %v", missing)
	}
}

// TestProductionRegistryExecutesEveryBuiltinNode checks that the engine receives an executor for
// every builtin node, which is what the bootstrap iterates over.
func TestProductionRegistryExecutesEveryBuiltinNode(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	RegisterAll(registry)

	executors := registry.AllExecutors()
	if len(executors) == 0 {
		t.Fatal("expected the production registry to expose executors")
	}

	for _, nodeType := range []string{
		"CALLED_BY_AGENT_TRIGGER",
		"CHAT_TRIGGER",
		"MANUAL_TRIGGER",
		"WEBHOOK_TRIGGER",
		"HTTP_REQUEST",
	} {
		if _, ok := executors[nodeType]; !ok {
			t.Errorf("nenhum executor registado em produção para %s", nodeType)
		}
	}
}
