package mysql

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
	node_definition.RegisterResourceFetcher("mysql_tables", fetchMySQLTables)
}

func fetchMySQLTables(ctx context.Context, db *gorm.DB, cred *model.Credential, params map[string]any) ([]node_definition.OptionValue, error) {
	if cred == nil {
		return nil, fmt.Errorf("credencial do MySQL não fornecida")
	}

	decryptedValue, err := encryption.Decrypt(cred.Value)
	if err != nil {
		return nil, fmt.Errorf("falha ao desencriptar credencial: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal([]byte(decryptedValue), &cfg); err != nil {
		cfg.ConnectionString = strings.TrimSpace(decryptedValue)
	}

	sqlDB, err := sql.Open("mysql", cfg.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar ao MySQL: %w", err)
	}
	defer sqlDB.Close()

	connCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	rows, err := sqlDB.QueryContext(connCtx, "SHOW TABLES")
	if err != nil {
		return nil, fmt.Errorf("falha ao listar tabelas do MySQL: %w", err)
	}
	defer rows.Close()

	var options []node_definition.OptionValue
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			continue
		}
		options = append(options, node_definition.OptionValue{
			Name:  name,
			Value: name,
		})
	}

	return options, nil
}
