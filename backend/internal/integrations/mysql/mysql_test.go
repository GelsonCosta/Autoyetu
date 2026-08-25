package mysql

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func TestMySQLRegistration(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	RegisterWithIcon(registry, "test-mysql-icon")

	desc, ok := registry.GetDescriptor(NodeTypeMySQL)
	if !ok {
		t.Fatalf("esperava que o nó MYSQL estivesse registrado")
	}

	if desc.Type != NodeTypeMySQL {
		t.Errorf("tipo esperado %s, obteve %s", NodeTypeMySQL, desc.Type)
	}

	if desc.Icon != "test-mysql-icon" {
		t.Errorf("ícone esperado test-mysql-icon, obteve %s", desc.Icon)
	}

	hasQueryProp := false
	for _, prop := range desc.Properties {
		if prop.Name == "query" {
			hasQueryProp = true
			if prop.Type != "sql" {
				t.Errorf("esperava tipo 'sql' para prop query, obteve %s", prop.Type)
			}
			if prop.TypeOptions["dialect"] != "mysql" {
				t.Errorf("esperava dialect mysql, obteve %v", prop.TypeOptions["dialect"])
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
		{"users", "`users`"},
		{"users; DROP TABLE", "`users DROP TABLE`"},
		{"`users`", "`users`"},
	}

	for _, tt := range tests {
		got := sanitizeIdentifier(tt.input)
		if got != tt.expected {
			t.Errorf("sanitizeIdentifier(%q) = %q; esperado %q", tt.input, got, tt.expected)
		}
	}
}
