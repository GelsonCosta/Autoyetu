package postgresql

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func TestPostgresRegistration(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	RegisterWithIcon(registry, "test-icon")

	desc, ok := registry.GetDescriptor(NodeTypePostgreSQL)
	if !ok {
		t.Fatalf("esperava que o nó POSTGRESQL estivesse registrado")
	}

	if desc.Type != NodeTypePostgreSQL {
		t.Errorf("tipo esperado %s, obteve %s", NodeTypePostgreSQL, desc.Type)
	}

	if desc.Icon != "test-icon" {
		t.Errorf("ícone esperado test-icon, obteve %s", desc.Icon)
	}

	hasQueryProp := false
	for _, prop := range desc.Properties {
		if prop.Name == "query" {
			hasQueryProp = true
			if prop.Type != "sql" {
				t.Errorf("esperava tipo 'sql' para prop query, obteve %s", prop.Type)
			}
			if prop.TypeOptions["dialect"] != "postgres" {
				t.Errorf("esperava dialect postgres, obteve %v", prop.TypeOptions["dialect"])
			}
		}
	}

	if !hasQueryProp {
		t.Errorf("esperava encontrar propriedade 'query'")
	}
}

func TestSanitizeIdentifier(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"users", `"users"`},
		{"users; DROP TABLE", `"users DROP TABLE"`},
		{`public."users"`, `"public.users"`},
	}

	for _, tt := range tests {
		got := sanitizeIdentifier(tt.input)
		if got != tt.expected {
			t.Errorf("sanitizeIdentifier(%q) = %q; esperado %q", tt.input, got, tt.expected)
		}
	}
}
