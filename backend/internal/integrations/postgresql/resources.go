package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

func registerResources(r *node_definition.NodeRegistry) {
	node_definition.RegisterResourceFetcher("postgres_tables", fetchPostgresTables)
}

func fetchPostgresTables(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	if cred == nil {
		return nil, fmt.Errorf("credencial do PostgreSQL não fornecida")
	}

	decryptedValue, err := encryption.Decrypt(cred.Value)
	if err != nil {
		return nil, fmt.Errorf("falha ao desencriptar credencial: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal([]byte(decryptedValue), &cfg); err != nil {
		cfg.ConnectionString = strings.TrimSpace(decryptedValue)
	}

	sqlDB, err := sql.Open("pgx", cfg.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar ao PostgreSQL: %w", err)
	}
	defer sqlDB.Close()

	connCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		SELECT table_schema, table_name 
		FROM information_schema.tables 
		WHERE table_schema NOT IN ('pg_catalog', 'information_schema') 
		  AND table_type = 'BASE TABLE'
		ORDER BY table_schema, table_name;
	`

	rows, err := sqlDB.QueryContext(connCtx, query)
	if err != nil {
		return nil, fmt.Errorf("falha ao listar tabelas do PostgreSQL: %w", err)
	}
	defer rows.Close()

	var options []node_definition.OptionValue
	for rows.Next() {
		var schema, name string
		if err := rows.Scan(&schema, &name); err != nil {
			continue
		}
		fullName := name
		if schema != "public" {
			fullName = fmt.Sprintf("%s.%s", schema, name)
		}
		options = append(options, node_definition.OptionValue{
			Name:        fullName,
			Value:       fullName,
			Description: fmt.Sprintf("Schema: %s", schema),
		})
	}

	return options, nil
}
