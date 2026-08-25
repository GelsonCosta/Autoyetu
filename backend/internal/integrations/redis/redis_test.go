package redis

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func TestRedisRegistration(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	RegisterWithIcon(registry, "test-redis-icon")

	desc, ok := registry.GetDescriptor(NodeTypeRedis)
	if !ok {
		t.Fatalf("esperava que o nó REDIS estivesse registrado")
	}

	if desc.Type != NodeTypeRedis {
		t.Errorf("tipo esperado %s, obteve %s", NodeTypeRedis, desc.Type)
	}

	if desc.Icon != "test-redis-icon" {
		t.Errorf("ícone esperado test-redis-icon, obteve %s", desc.Icon)
	}

	hasKeyProp := false
	for _, prop := range desc.Properties {
		if prop.Name == "key" {
			hasKeyProp = true
		}
	}

	if !hasKeyProp {
		t.Errorf("esperava encontrar propriedade 'key'")
	}
}
