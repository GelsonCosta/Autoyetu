package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Config holds PostgreSQL connection parameters.
type Config struct {
	Host             string `json:"host"`
	Port             int    `json:"port"`
	Database         string `json:"database"`
	User             string `json:"user"`
	Password         string `json:"password"`
	SSLMode          string `json:"sslmode"`
	ConnectionString string `json:"connectionString"`
}

// GetDSN returns a valid connection string.
func (c Config) GetDSN() string {
	if c.ConnectionString != "" {
		return c.ConnectionString
	}
	port := c.Port
	if port <= 0 {
		port = 5432
	}
	sslmode := c.SSLMode
	if sslmode == "" {
		sslmode = "disable"
	}
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, port, c.User, c.Password, c.Database, sslmode)
}

func getPostgresConfig(params orchestrator.ExecutorParams) (Config, error) {
	var cfg Config

	// 1. Check if direct config is in params.Data (e.g. testing)
	if host, _ := params.Data["host"].(string); host != "" {
		cfg.Host = host
		cfg.Port = maputil.GetInt(params.Data, "port", 5432)
		cfg.Database = maputil.GetString(params.Data, "database", "postgres")
		cfg.User = maputil.GetString(params.Data, "user", "postgres")
		cfg.Password = maputil.GetString(params.Data, "password", "")
		cfg.SSLMode = maputil.GetString(params.Data, "sslmode", "disable")
		cfg.ConnectionString = maputil.GetString(params.Data, "connectionString", "")
		return cfg, nil
	}

	credID := maputil.GetString(params.Data, "credentialId", "")
	if credID == "" {
		return cfg, fmt.Errorf("nenhuma credencial do PostgreSQL selecionada (credentialId obrigatório)")
	}

	if params.DB == nil {
		return cfg, fmt.Errorf("banco de dados do sistema indisponível para carregar credencial")
	}

	var cred model.Credential
	if err := params.DB.Unscoped().Where("id = ?", credID).First(&cred).Error; err != nil {
		return cfg, fmt.Errorf("credencial do PostgreSQL não encontrada: %w", err)
	}

	decryptedValue, err := encryption.Decrypt(cred.Value)
	if err != nil {
		return cfg, fmt.Errorf("falha ao desencriptar credencial: %w", err)
	}

	if err := json.Unmarshal([]byte(decryptedValue), &cfg); err != nil {
		// Try connection string fallback
		cfg.ConnectionString = strings.TrimSpace(decryptedValue)
	}

	if cfg.Port <= 0 {
		cfg.Port = 5432
	}
	if cfg.SSLMode == "" {
		cfg.SSLMode = "disable"
	}

	return cfg, nil
}

// ExecutePostgres is the main executor for PostgreSQL operations.
func ExecutePostgres(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := getPostgresConfig(params)
	if err != nil {
		return nil, err
	}

	operation := maputil.GetString(params.Data, "operation", "executeQuery")

	db, err := sql.Open("pgx", cfg.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("falha ao abrir conexão PostgreSQL: %w", err)
	}
	defer db.Close()

	// Quick connection timeout
	connCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := db.PingContext(connCtx); err != nil {
		return nil, fmt.Errorf("falha ao conectar ao PostgreSQL (%s:%d/%s): %w", cfg.Host, cfg.Port, cfg.Database, err)
	}

	switch operation {
	case "executeQuery":
		return executeQuery(connCtx, db, params)
	case "select":
		return executeSelect(connCtx, db, params)
	case "insert":
		return executeInsert(connCtx, db, params)
	case "update":
		return executeUpdate(connCtx, db, params)
	case "delete":
		return executeDelete(connCtx, db, params)
	default:
		return nil, fmt.Errorf("operação desconhecida: %s", operation)
	}
}

func executeQuery(ctx context.Context, db *sql.DB, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	rawQuery := maputil.GetString(params.Data, "query", "")
	if strings.TrimSpace(rawQuery) == "" {
		return nil, fmt.Errorf("campo query é obrigatório")
	}

	// Resolve template variables in query if any
	interpolatedQuery, err := template.Interpolate(rawQuery, params.Context)
	if err != nil {
		interpolatedQuery = rawQuery
	}

	trimmed := strings.TrimSpace(interpolatedQuery)
	upper := strings.ToUpper(trimmed)

	// If query returns rows (SELECT, WITH, RETURNING)
	if strings.HasPrefix(upper, "SELECT") || strings.HasPrefix(upper, "WITH") || strings.Contains(upper, "RETURNING") || strings.HasPrefix(upper, "SHOW") || strings.HasPrefix(upper, "EXPLAIN") {
		rows, err := db.QueryContext(ctx, interpolatedQuery)
		if err != nil {
			return nil, fmt.Errorf("erro na query SQL: %w", err)
		}
		defer rows.Close()

		results, err := rowsToMaps(rows)
		if err != nil {
			return nil, err
		}

		return orchestrator.WorkflowContext{
			"data":        results,
			"total":       len(results),
			"query":       interpolatedQuery,
			"executed_at": time.Now().Format(time.RFC3339),
		}, nil
	}

	// For INSERT, UPDATE, DELETE, CREATE, DROP without RETURNING
	result, err := db.ExecContext(ctx, interpolatedQuery)
	if err != nil {
		return nil, fmt.Errorf("erro ao executar comando SQL: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"rowsAffected": rowsAffected,
			"success":      true,
		},
		"query":       interpolatedQuery,
		"executed_at": time.Now().Format(time.RFC3339),
	}, nil
}

func executeSelect(ctx context.Context, db *sql.DB, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	table := maputil.GetString(params.Data, "table", "")
	if table == "" {
		return nil, fmt.Errorf("tabela é obrigatória para operação select")
	}
	columns := maputil.GetString(params.Data, "columns", "*")
	if columns == "" {
		columns = "*"
	}
	where := maputil.GetString(params.Data, "where", "")
	orderBy := maputil.GetString(params.Data, "orderBy", "")
	limit := maputil.GetInt(params.Data, "limit", 100)
	offset := maputil.GetInt(params.Data, "offset", 0)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("SELECT %s FROM %s", columns, sanitizeIdentifier(table)))
	if where != "" {
		interpolatedWhere, _ := template.Interpolate(where, params.Context)
		sb.WriteString(fmt.Sprintf(" WHERE %s", interpolatedWhere))
	}
	if orderBy != "" {
		sb.WriteString(fmt.Sprintf(" ORDER BY %s", orderBy))
	}
	if limit > 0 {
		sb.WriteString(fmt.Sprintf(" LIMIT %d", limit))
	}
	if offset > 0 {
		sb.WriteString(fmt.Sprintf(" OFFSET %d", offset))
	}

	query := sb.String()
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar tabela %s: %w", table, err)
	}
	defer rows.Close()

	results, err := rowsToMaps(rows)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		"data":   results,
		"total":  len(results),
		"table":  table,
		"query":  query,
	}, nil
}

func executeInsert(ctx context.Context, db *sql.DB, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	table := maputil.GetString(params.Data, "table", "")
	if table == "" {
		return nil, fmt.Errorf("tabela é obrigatória para operação insert")
	}

	dataMap, err := extractDataMap(params.Data["data"], params.Context)
	if err != nil {
		return nil, fmt.Errorf("dados inválidos para insert: %w", err)
	}
	if len(dataMap) == 0 {
		return nil, fmt.Errorf("nenhum campo fornecido para insert")
	}

	cols := make([]string, 0, len(dataMap))
	placeholders := make([]string, 0, len(dataMap))
	values := make([]any, 0, len(dataMap))

	idx := 1
	for col, val := range dataMap {
		cols = append(cols, sanitizeIdentifier(col))
		placeholders = append(placeholders, fmt.Sprintf("$%d", idx))
		values = append(values, val)
		idx++
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) RETURNING *",
		sanitizeIdentifier(table),
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)

	rows, err := db.QueryContext(ctx, query, values...)
	if err != nil {
		return nil, fmt.Errorf("erro ao inserir registro no PostgreSQL: %w", err)
	}
	defer rows.Close()

	results, err := rowsToMaps(rows)
	if err != nil {
		return nil, err
	}

	var insertedRow map[string]any
	if len(results) > 0 {
		insertedRow = results[0]
	}

	return orchestrator.WorkflowContext{
		"data":    insertedRow,
		"success": true,
		"table":   table,
	}, nil
}

func executeUpdate(ctx context.Context, db *sql.DB, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	table := maputil.GetString(params.Data, "table", "")
	if table == "" {
		return nil, fmt.Errorf("tabela é obrigatória para operação update")
	}
	where := maputil.GetString(params.Data, "where", "")
	if strings.TrimSpace(where) == "" {
		return nil, fmt.Errorf("cláusula WHERE é obrigatória para update por motivos de segurança")
	}

	dataMap, err := extractDataMap(params.Data["data"], params.Context)
	if err != nil {
		return nil, fmt.Errorf("dados inválidos para update: %w", err)
	}
	if len(dataMap) == 0 {
		return nil, fmt.Errorf("nenhum campo fornecido para update")
	}

	setClauses := make([]string, 0, len(dataMap))
	values := make([]any, 0, len(dataMap))

	idx := 1
	for col, val := range dataMap {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", sanitizeIdentifier(col), idx))
		values = append(values, val)
		idx++
	}

	interpolatedWhere, _ := template.Interpolate(where, params.Context)
	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s RETURNING *",
		sanitizeIdentifier(table),
		strings.Join(setClauses, ", "),
		interpolatedWhere,
	)

	rows, err := db.QueryContext(ctx, query, values...)
	if err != nil {
		return nil, fmt.Errorf("erro ao atualizar registro no PostgreSQL: %w", err)
	}
	defer rows.Close()

	results, err := rowsToMaps(rows)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		"data":         results,
		"rowsAffected": len(results),
		"success":      true,
		"table":        table,
	}, nil
}

func executeDelete(ctx context.Context, db *sql.DB, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	table := maputil.GetString(params.Data, "table", "")
	if table == "" {
		return nil, fmt.Errorf("tabela é obrigatória para operação delete")
	}
	where := maputil.GetString(params.Data, "where", "")
	if strings.TrimSpace(where) == "" {
		return nil, fmt.Errorf("cláusula WHERE é obrigatória para delete por motivos de segurança")
	}

	interpolatedWhere, _ := template.Interpolate(where, params.Context)
	query := fmt.Sprintf("DELETE FROM %s WHERE %s RETURNING *",
		sanitizeIdentifier(table),
		interpolatedWhere,
	)

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao deletar registro no PostgreSQL: %w", err)
	}
	defer rows.Close()

	results, err := rowsToMaps(rows)
	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		"data":         results,
		"rowsAffected": len(results),
		"success":      true,
		"table":        table,
	}, nil
}

func rowsToMaps(rows *sql.Rows) ([]map[string]any, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var results []map[string]any

	for rows.Next() {
		columns := make([]any, len(cols))
		columnPointers := make([]any, len(cols))
		for i := range columns {
			columnPointers[i] = &columns[i]
		}

		if err := rows.Scan(columnPointers...); err != nil {
			return nil, err
		}

		m := make(map[string]any, len(cols))
		for i, colName := range cols {
			val := columnPointers[i].(*any)
			if *val == nil {
				m[colName] = nil
				continue
			}

			// Format bytes to string/json if text
			switch v := (*val).(type) {
			case []byte:
				var jsonParsed any
				if err := json.Unmarshal(v, &jsonParsed); err == nil {
					m[colName] = jsonParsed
				} else {
					m[colName] = string(v)
				}
			case time.Time:
				m[colName] = v.Format(time.RFC3339)
			default:
				m[colName] = v
			}
		}
		results = append(results, m)
	}

	if results == nil {
		results = []map[string]any{}
	}

	return results, nil
}

func extractDataMap(raw any, ctx orchestrator.WorkflowContext) (map[string]any, error) {
	switch v := raw.(type) {
	case map[string]any:
		return v, nil
	case string:
		interpolated, err := template.Interpolate(v, ctx)
		if err != nil {
			interpolated = v
		}
		var parsed map[string]any
		if err := json.Unmarshal([]byte(interpolated), &parsed); err != nil {
			return nil, err
		}
		return parsed, nil
	default:
		return nil, fmt.Errorf("formato de dados inválido: esperava JSON ou mapa")
	}
}

func sanitizeIdentifier(name string) string {
	cleaned := strings.ReplaceAll(name, "\"", "")
	cleaned = strings.ReplaceAll(cleaned, ";", "")
	cleaned = strings.ReplaceAll(cleaned, "--", "")
	return `"` + cleaned + `"`
}
