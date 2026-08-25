package mysql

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
	_ "github.com/go-sql-driver/mysql"
	json "github.com/goccy/go-json"
)

// Config holds MySQL connection parameters.
type Config struct {
	Host             string `json:"host"`
	Port             int    `json:"port"`
	Database         string `json:"database"`
	User             string `json:"user"`
	Password         string `json:"password"`
	SSL              string `json:"ssl"`
	ConnectionString string `json:"connectionString"`
}

// GetDSN returns a valid MySQL DSN.
func (c Config) GetDSN() string {
	if c.ConnectionString != "" {
		return c.ConnectionString
	}
	port := c.Port
	if port <= 0 {
		port = 3306
	}
	ssl := c.SSL
	if ssl == "" {
		ssl = "false"
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&tls=%s",
		c.User, c.Password, c.Host, port, c.Database, ssl)
}

func getMySQLConfig(params orchestrator.ExecutorParams) (Config, error) {
	var cfg Config

	if host, _ := params.Data["host"].(string); host != "" {
		cfg.Host = host
		cfg.Port = maputil.GetInt(params.Data, "port", 3306)
		cfg.Database = maputil.GetString(params.Data, "database", "mysql")
		cfg.User = maputil.GetString(params.Data, "user", "root")
		cfg.Password = maputil.GetString(params.Data, "password", "")
		cfg.SSL = maputil.GetString(params.Data, "ssl", "false")
		cfg.ConnectionString = maputil.GetString(params.Data, "connectionString", "")
		return cfg, nil
	}

	credID := maputil.GetString(params.Data, "credentialId", "")
	if credID == "" {
		return cfg, fmt.Errorf("nenhuma credencial do MySQL selecionada (credentialId obrigatório)")
	}

	if params.DB == nil {
		return cfg, fmt.Errorf("banco de dados do sistema indisponível para carregar credencial")
	}

	var cred model.Credential
	if err := params.DB.Unscoped().Where("id = ?", credID).First(&cred).Error; err != nil {
		return cfg, fmt.Errorf("credencial do MySQL não encontrada: %w", err)
	}

	decryptedValue, err := encryption.Decrypt(cred.Value)
	if err != nil {
		return cfg, fmt.Errorf("falha ao desencriptar credencial: %w", err)
	}

	if err := json.Unmarshal([]byte(decryptedValue), &cfg); err != nil {
		cfg.ConnectionString = strings.TrimSpace(decryptedValue)
	}

	if cfg.Port <= 0 {
		cfg.Port = 3306
	}

	return cfg, nil
}

// ExecuteMySQL is the main executor for MySQL operations.
func ExecuteMySQL(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := getMySQLConfig(params)
	if err != nil {
		return nil, err
	}

	operation := maputil.GetString(params.Data, "operation", "executeQuery")

	db, err := sql.Open("mysql", cfg.GetDSN())
	if err != nil {
		return nil, fmt.Errorf("falha ao abrir conexão MySQL: %w", err)
	}
	defer db.Close()

	connCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := db.PingContext(connCtx); err != nil {
		return nil, fmt.Errorf("falha ao conectar ao MySQL (%s:%d/%s): %w", cfg.Host, cfg.Port, cfg.Database, err)
	}

	switch operation {
	case "executeQuery":
		return executeMySQLQuery(connCtx, db, params)
	case "select":
		return executeMySQLSelect(connCtx, db, params)
	case "insert":
		return executeMySQLInsert(connCtx, db, params)
	case "update":
		return executeMySQLUpdate(connCtx, db, params)
	case "delete":
		return executeMySQLDelete(connCtx, db, params)
	default:
		return nil, fmt.Errorf("operação desconhecida: %s", operation)
	}
}

func executeMySQLQuery(ctx context.Context, db *sql.DB, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	rawQuery := maputil.GetString(params.Data, "query", "")
	if strings.TrimSpace(rawQuery) == "" {
		return nil, fmt.Errorf("campo query é obrigatório")
	}

	interpolatedQuery, err := template.Interpolate(rawQuery, params.Context)
	if err != nil {
		interpolatedQuery = rawQuery
	}

	trimmed := strings.TrimSpace(interpolatedQuery)
	upper := strings.ToUpper(trimmed)

	if strings.HasPrefix(upper, "SELECT") || strings.HasPrefix(upper, "SHOW") || strings.HasPrefix(upper, "DESCRIBE") || strings.HasPrefix(upper, "EXPLAIN") {
		rows, err := db.QueryContext(ctx, interpolatedQuery)
		if err != nil {
			return nil, fmt.Errorf("erro na query SQL MySQL: %w", err)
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

	result, err := db.ExecContext(ctx, interpolatedQuery)
	if err != nil {
		return nil, fmt.Errorf("erro ao executar comando SQL MySQL: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	lastInsertID, _ := result.LastInsertId()

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"rowsAffected": rowsAffected,
			"lastInsertId": lastInsertID,
			"success":      true,
		},
		"query":       interpolatedQuery,
		"executed_at": time.Now().Format(time.RFC3339),
	}, nil
}

func executeMySQLSelect(ctx context.Context, db *sql.DB, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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
		return nil, fmt.Errorf("erro ao consultar tabela MySQL %s: %w", table, err)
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

func executeMySQLInsert(ctx context.Context, db *sql.DB, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	for col, val := range dataMap {
		cols = append(cols, sanitizeIdentifier(col))
		placeholders = append(placeholders, "?")
		values = append(values, val)
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		sanitizeIdentifier(table),
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)

	result, err := db.ExecContext(ctx, query, values...)
	if err != nil {
		return nil, fmt.Errorf("erro ao inserir registro no MySQL: %w", err)
	}

	lastInsertID, _ := result.LastInsertId()
	rowsAffected, _ := result.RowsAffected()

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"id":           lastInsertID,
			"lastInsertId": lastInsertID,
			"rowsAffected": rowsAffected,
			"fields":       dataMap,
		},
		"success": true,
		"table":   table,
	}, nil
}

func executeMySQLUpdate(ctx context.Context, db *sql.DB, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	for col, val := range dataMap {
		setClauses = append(setClauses, fmt.Sprintf("%s = ?", sanitizeIdentifier(col)))
		values = append(values, val)
	}

	interpolatedWhere, _ := template.Interpolate(where, params.Context)
	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s",
		sanitizeIdentifier(table),
		strings.Join(setClauses, ", "),
		interpolatedWhere,
	)

	result, err := db.ExecContext(ctx, query, values...)
	if err != nil {
		return nil, fmt.Errorf("erro ao atualizar registro no MySQL: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"rowsAffected": rowsAffected,
			"success":      true,
		},
		"success": true,
		"table":   table,
	}, nil
}

func executeMySQLDelete(ctx context.Context, db *sql.DB, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	table := maputil.GetString(params.Data, "table", "")
	if table == "" {
		return nil, fmt.Errorf("tabela é obrigatória para operação delete")
	}
	where := maputil.GetString(params.Data, "where", "")
	if strings.TrimSpace(where) == "" {
		return nil, fmt.Errorf("cláusula WHERE é obrigatória para delete por motivos de segurança")
	}

	interpolatedWhere, _ := template.Interpolate(where, params.Context)
	query := fmt.Sprintf("DELETE FROM %s WHERE %s",
		sanitizeIdentifier(table),
		interpolatedWhere,
	)

	result, err := db.ExecContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao deletar registro no MySQL: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()

	return orchestrator.WorkflowContext{
		"data": map[string]any{
			"rowsAffected": rowsAffected,
			"success":      true,
		},
		"success": true,
		"table":   table,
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
	cleaned := strings.ReplaceAll(name, "`", "")
	cleaned = strings.ReplaceAll(cleaned, ";", "")
	cleaned = strings.ReplaceAll(cleaned, "--", "")
	return "`" + cleaned + "`"
}
