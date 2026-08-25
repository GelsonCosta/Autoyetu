package postgresql

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	NodeTypePostgreSQL = "POSTGRESQL"
)

// PostgresDescriptor defines the PostgreSQL action node.
var PostgresDescriptor = node_definition.NodeDescriptor{
	Type:           NodeTypePostgreSQL,
	DisplayName:    "PostgreSQL",
	Description:    "Execute queries, insert, update and manage records in PostgreSQL databases",
	Icon:           "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/postgresql/default.svg",
	Category:       "action",
	Version:        1,
	RootCategoryID: "action",
	IntegrationID:  "postgresql",
	GroupID:        "database",
	Tags:           []string{"sql", "database", "postgres", "postgresql", "rdbms", "query"},
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials: []node_definition.CredentialRef{
		{Name: "postgresAuth", Required: true},
	},
	Properties: []node_definition.NodeProperty{
		{
			DisplayName: "Operation",
			Name:        "operation",
			Type:        "options",
			Default:     "executeQuery",
			Required:    true,
			Options: []node_definition.OptionValue{
				{Name: "Execute SQL Query", Value: "executeQuery", Description: "Run custom SQL queries with Monaco SQL editor and parameters"},
				{Name: "Select Records", Value: "select", Description: "Query rows from a table with filters"},
				{Name: "Insert Record", Value: "insert", Description: "Insert a new record into a table"},
				{Name: "Update Records", Value: "update", Description: "Update existing records in a table"},
				{Name: "Delete Records", Value: "delete", Description: "Delete records from a table"},
			},
		},
		// --- Operation: executeQuery ---
		{
			DisplayName: "SQL Query",
			Name:        "query",
			Type:        "sql",
			TypeOptions: map[string]any{
				"editor":  "sql",
				"dialect": "postgres",
				"rows":    10,
			},
			Required:    true,
			Placeholder: "SELECT * FROM users WHERE active = true ORDER BY created_at DESC LIMIT 50;",
			Description: "PostgreSQL query. You can use workflow expressions like {{ $json.id }} or positional parameters.",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"executeQuery"}},
			},
		},
		// --- Operations with Table Selection ---
		{
			DisplayName: "Table",
			Name:        "table",
			Type:        "options",
			Required:    true,
			Description: "Select table from connected database",
			LoadOptions: &node_definition.LoadOptions{
				ResourceType: "postgres_tables",
				DependsOn:    map[string]string{"credentialId": "credentialId"},
			},
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"select", "insert", "update", "delete"}},
			},
		},
		// --- Select options ---
		{
			DisplayName: "Columns to Return",
			Name:        "columns",
			Type:        "string",
			Default:     "*",
			Placeholder: "id, name, email",
			Description: "Comma-separated column names or * for all columns",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"select"}},
			},
		},
		{
			DisplayName: "WHERE Clause",
			Name:        "where",
			Type:        "string",
			Placeholder: "status = 'active' AND age >= 18",
			Description: "SQL WHERE conditions (without the WHERE keyword)",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"select", "update", "delete"}},
			},
		},
		{
			DisplayName: "ORDER BY",
			Name:        "orderBy",
			Type:        "string",
			Placeholder: "created_at DESC",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"select"}},
			},
		},
		{
			DisplayName: "Limit",
			Name:        "limit",
			Type:        "number",
			Default:     100,
			Description: "Maximum number of rows to return",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"select"}},
			},
		},
		{
			DisplayName: "Offset",
			Name:        "offset",
			Type:        "number",
			Default:     0,
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"select"}},
			},
		},
		// --- Insert / Update JSON Data ---
		{
			DisplayName: "Data (JSON)",
			Name:        "data",
			Type:        "json",
			Required:    true,
			Placeholder: "{\n  \"name\": \"{{ $json.name }}\",\n  \"email\": \"{{ $json.email }}\"\n}",
			Description: "JSON object representing the columns and values to insert or update",
			DisplayOptions: &node_definition.DisplayRule{
				Show: map[string][]any{"operation": {"insert", "update"}},
			},
		},
		node_definition.AIDescriptionProperty,
	},
}

// RegisterWithIcon registers the PostgreSQL node in the registry.
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	desc := PostgresDescriptor
	if icon != "" {
		desc.Icon = icon
	}
	r.Register(desc, ExecutePostgres)
	registerResources(r)
}
