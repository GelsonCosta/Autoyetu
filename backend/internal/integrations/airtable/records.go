package airtable

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. AIRTABLE CREATE RECORD ===

func GetCreateRecordDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AIRTABLE_CREATE_RECORD",
		DisplayName:    "Airtable - Criar Registro",
		Description:    "Insere uma nova linha/registro em uma tabela do Airtable com campos mapeados.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "airtable",
		GroupID:        "airtable_records",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseProperty,
			TableProperty,
			{
				DisplayName: "Campos do Registro (JSON)",
				Name:        "fieldsJson",
				Type:        "json",
				Required:    true,
				Placeholder: `{"Nome": "João Silva", "Status": "Ativo", "Valor": 1500}`,
				Description: "Objeto chave-valor com os nomes das colunas e seus valores.",
			},
			{
				DisplayName: "Habilitar Conversão Automática (typecast)",
				Name:        "typecast",
				Type:        "boolean",
				Default:     true,
				Description: "Converte strings em tipos de campos do Airtable (ex: select, data, checkbox).",
			},
			VariableNameProperty("airtableCreateRecord"),
		},
	}
}

func ExecuteCreateRecord(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAirtableToken(params)
	if err != nil {
		return nil, err
	}

	baseIDRaw, _ := params.Data["baseId"].(string)
	baseID, _ := template.Render(baseIDRaw, params.Context)
	baseID = strings.TrimSpace(baseID)

	tableRaw, _ := params.Data["tableIdOrName"].(string)
	tableIDOrName, _ := template.Render(tableRaw, params.Context)
	tableIDOrName = strings.TrimSpace(tableIDOrName)

	if baseID == "" || tableIDOrName == "" {
		return nil, fmt.Errorf("baseId e tableIdOrName são obrigatórios")
	}

	fieldsMap := make(map[string]any)
	if fieldsRaw, ok := params.Data["fieldsJson"]; ok && fieldsRaw != nil {
		switch f := fieldsRaw.(type) {
		case string:
			if strings.TrimSpace(f) != "" {
				renderedJSON, _ := template.Render(f, params.Context)
				var parsed map[string]any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					fieldsMap = parsed
				}
			}
		case map[string]any:
			fieldsMap = f
		}
	}

	typecast := true
	if tc, ok := params.Data["typecast"].(bool); ok {
		typecast = tc
	}

	bodyMap := map[string]any{
		"fields":   fieldsMap,
		"typecast": typecast,
	}

	endpoint := fmt.Sprintf("/%s/%s", baseID, url.PathEscape(tableIDOrName))
	respBytes, statusCode, err := airtableRequest(ctx, token, "POST", endpoint, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "airtableCreateRecord"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. AIRTABLE UPDATE RECORD ===

func GetUpdateRecordDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AIRTABLE_UPDATE_RECORD",
		DisplayName:    "Airtable - Atualizar Registro",
		Description:    "Atualiza campos de um registro existente pelo seu Record ID (rec...).",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "airtable",
		GroupID:        "airtable_records",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseProperty,
			TableProperty,
			{
				DisplayName: "Record ID",
				Name:        "recordId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: recXXXXXXXXXXXXXX ou {{ $json.id }}",
				Description: "ID único do registro a ser atualizado.",
			},
			{
				DisplayName: "Campos para Atualizar (JSON)",
				Name:        "fieldsJson",
				Type:        "json",
				Required:    true,
				Placeholder: `{"Status": "Concluído", "Nota": "Entregue"}`,
				Description: "Novos valores para os campos especificados.",
			},
			{
				DisplayName: "Habilitar Conversão Automática (typecast)",
				Name:        "typecast",
				Type:        "boolean",
				Default:     true,
				Description: "Permite criar novas opções de select e converter tipos automaticamente.",
			},
			VariableNameProperty("airtableUpdateRecord"),
		},
	}
}

func ExecuteUpdateRecord(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAirtableToken(params)
	if err != nil {
		return nil, err
	}

	baseIDRaw, _ := params.Data["baseId"].(string)
	baseID, _ := template.Render(baseIDRaw, params.Context)
	baseID = strings.TrimSpace(baseID)

	tableRaw, _ := params.Data["tableIdOrName"].(string)
	tableIDOrName, _ := template.Render(tableRaw, params.Context)
	tableIDOrName = strings.TrimSpace(tableIDOrName)

	recordIDRaw, _ := params.Data["recordId"].(string)
	recordID, _ := template.Render(recordIDRaw, params.Context)
	recordID = strings.TrimSpace(recordID)

	if baseID == "" || tableIDOrName == "" || recordID == "" {
		return nil, fmt.Errorf("baseId, tableIdOrName e recordId são obrigatórios")
	}

	fieldsMap := make(map[string]any)
	if fieldsRaw, ok := params.Data["fieldsJson"]; ok && fieldsRaw != nil {
		switch f := fieldsRaw.(type) {
		case string:
			if strings.TrimSpace(f) != "" {
				renderedJSON, _ := template.Render(f, params.Context)
				var parsed map[string]any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					fieldsMap = parsed
				}
			}
		case map[string]any:
			fieldsMap = f
		}
	}

	typecast := true
	if tc, ok := params.Data["typecast"].(bool); ok {
		typecast = tc
	}

	bodyMap := map[string]any{
		"fields":   fieldsMap,
		"typecast": typecast,
	}

	endpoint := fmt.Sprintf("/%s/%s/%s", baseID, url.PathEscape(tableIDOrName), recordID)
	respBytes, statusCode, err := airtableRequest(ctx, token, "PATCH", endpoint, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "airtableUpdateRecord"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 3. AIRTABLE GET RECORD ===

func GetGetRecordDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AIRTABLE_GET_RECORD",
		DisplayName:    "Airtable - Obter Registro",
		Description:    "Busca todos os campos e metadados de um registro por ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "airtable",
		GroupID:        "airtable_records",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseProperty,
			TableProperty,
			{
				DisplayName: "Record ID",
				Name:        "recordId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: recXXXXXXXXXXXXXX ou {{ $json.id }}",
				Description: "ID único do registro.",
			},
			VariableNameProperty("airtableGetRecord"),
		},
	}
}

func ExecuteGetRecord(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAirtableToken(params)
	if err != nil {
		return nil, err
	}

	baseIDRaw, _ := params.Data["baseId"].(string)
	baseID, _ := template.Render(baseIDRaw, params.Context)
	baseID = strings.TrimSpace(baseID)

	tableRaw, _ := params.Data["tableIdOrName"].(string)
	tableIDOrName, _ := template.Render(tableRaw, params.Context)
	tableIDOrName = strings.TrimSpace(tableIDOrName)

	recordIDRaw, _ := params.Data["recordId"].(string)
	recordID, _ := template.Render(recordIDRaw, params.Context)
	recordID = strings.TrimSpace(recordID)

	if baseID == "" || tableIDOrName == "" || recordID == "" {
		return nil, fmt.Errorf("baseId, tableIdOrName e recordId são obrigatórios")
	}

	endpoint := fmt.Sprintf("/%s/%s/%s", baseID, url.PathEscape(tableIDOrName), recordID)
	respBytes, statusCode, err := airtableRequest(ctx, token, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "airtableGetRecord"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 4. AIRTABLE SEARCH RECORDS ===

func GetSearchRecordsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AIRTABLE_SEARCH_RECORDS",
		DisplayName:    "Airtable - Buscar Registros",
		Description:    "Filtra e pesquisa registros em uma tabela usando fórmulas nativas do Airtable.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "airtable",
		GroupID:        "airtable_records",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseProperty,
			TableProperty,
			{
				DisplayName: "Fórmula de Filtro (filterByFormula)",
				Name:        "filterByFormula",
				Type:        "string",
				Required:    false,
				Placeholder: "ex: {Status} = 'Ativo' ou AND({Valor} > 100, {Pago} = 1)",
				Description: "Fórmula booleana do Airtable para filtrar registros.",
			},
			{
				DisplayName: "Visualização (View Name/ID - Opcional)",
				Name:        "view",
				Type:        "string",
				Required:    false,
				Placeholder: "ex: Grid view ou viwXXXXXXXXXXXXXX",
				Description: "Herda a ordenação e filtros da visualização indicada.",
			},
			{
				DisplayName: "Limite Máximo de Registros (maxRecords)",
				Name:        "maxRecords",
				Type:        "number",
				Default:     50,
				Required:    false,
				Description: "Quantidade máxima de registros retornados.",
			},
			VariableNameProperty("airtableSearchRecords"),
		},
	}
}

func ExecuteSearchRecords(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAirtableToken(params)
	if err != nil {
		return nil, err
	}

	baseIDRaw, _ := params.Data["baseId"].(string)
	baseID, _ := template.Render(baseIDRaw, params.Context)
	baseID = strings.TrimSpace(baseID)

	tableRaw, _ := params.Data["tableIdOrName"].(string)
	tableIDOrName, _ := template.Render(tableRaw, params.Context)
	tableIDOrName = strings.TrimSpace(tableIDOrName)

	if baseID == "" || tableIDOrName == "" {
		return nil, fmt.Errorf("baseId e tableIdOrName são obrigatórios")
	}

	queryParams := url.Values{}

	formulaRaw, _ := params.Data["filterByFormula"].(string)
	formula, _ := template.Render(formulaRaw, params.Context)
	if strings.TrimSpace(formula) != "" {
		queryParams.Set("filterByFormula", strings.TrimSpace(formula))
	}

	viewRaw, _ := params.Data["view"].(string)
	view, _ := template.Render(viewRaw, params.Context)
	if strings.TrimSpace(view) != "" {
		queryParams.Set("view", strings.TrimSpace(view))
	}

	if maxRecs, ok := params.Data["maxRecords"].(float64); ok && maxRecs > 0 {
		queryParams.Set("maxRecords", strconv.Itoa(int(maxRecs)))
	} else if maxRecsInt, ok := params.Data["maxRecords"].(int); ok && maxRecsInt > 0 {
		queryParams.Set("maxRecords", strconv.Itoa(maxRecsInt))
	} else {
		queryParams.Set("maxRecords", "50")
	}

	endpoint := fmt.Sprintf("/%s/%s", baseID, url.PathEscape(tableIDOrName))
	respBytes, statusCode, err := airtableRequest(ctx, token, "GET", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Records []map[string]any `json:"records"`
		Offset  string           `json:"offset,omitempty"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar resposta do Airtable: %w", err)
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "airtableSearchRecords"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"records":     parsedResp.Records,
			"total_found": len(parsedResp.Records),
			"offset":      parsedResp.Offset,
		},
	}, nil
}

// === 5. AIRTABLE DELETE RECORD ===

func GetDeleteRecordDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AIRTABLE_DELETE_RECORD",
		DisplayName:    "Airtable - Excluir Registro",
		Description:    "Exclui uma linha/registro de uma tabela no Airtable pelo ID.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "airtable",
		GroupID:        "airtable_records",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseProperty,
			TableProperty,
			{
				DisplayName: "Record ID",
				Name:        "recordId",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: recXXXXXXXXXXXXXX ou {{ $json.id }}",
				Description: "ID do registro a ser excluído.",
			},
			VariableNameProperty("airtableDeleteRecord"),
		},
	}
}

func ExecuteDeleteRecord(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAirtableToken(params)
	if err != nil {
		return nil, err
	}

	baseIDRaw, _ := params.Data["baseId"].(string)
	baseID, _ := template.Render(baseIDRaw, params.Context)
	baseID = strings.TrimSpace(baseID)

	tableRaw, _ := params.Data["tableIdOrName"].(string)
	tableIDOrName, _ := template.Render(tableRaw, params.Context)
	tableIDOrName = strings.TrimSpace(tableIDOrName)

	recordIDRaw, _ := params.Data["recordId"].(string)
	recordID, _ := template.Render(recordIDRaw, params.Context)
	recordID = strings.TrimSpace(recordID)

	if baseID == "" || tableIDOrName == "" || recordID == "" {
		return nil, fmt.Errorf("baseId, tableIdOrName e recordId são obrigatórios")
	}

	endpoint := fmt.Sprintf("/%s/%s/%s", baseID, url.PathEscape(tableIDOrName), recordID)
	respBytes, statusCode, err := airtableRequest(ctx, token, "DELETE", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "airtableDeleteRecord"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 6. AIRTABLE BATCH CREATE RECORDS ===

func GetBatchCreateRecordsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AIRTABLE_BATCH_CREATE_RECORDS",
		DisplayName:    "Airtable - Criar Registros em Lote",
		Description:    "Cria até 10 registros de uma vez em uma tabela do Airtable.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "airtable",
		GroupID:        "airtable_records",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			BaseProperty,
			TableProperty,
			{
				DisplayName: "Array de Registros (JSON)",
				Name:        "recordsJson",
				Type:        "json",
				Required:    true,
				Placeholder: `[{"fields": {"Nome": "Ana"}}, {"fields": {"Nome": "Carlos"}}]`,
				Description: "Array de objetos contendo os campos de cada linha.",
			},
			{
				DisplayName: "Habilitar Conversão Automática (typecast)",
				Name:        "typecast",
				Type:        "boolean",
				Default:     true,
				Description: "Converte valores automaticamente para os tipos das colunas.",
			},
			VariableNameProperty("airtableBatchCreate"),
		},
	}
}

func ExecuteBatchCreateRecords(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAirtableToken(params)
	if err != nil {
		return nil, err
	}

	baseIDRaw, _ := params.Data["baseId"].(string)
	baseID, _ := template.Render(baseIDRaw, params.Context)
	baseID = strings.TrimSpace(baseID)

	tableRaw, _ := params.Data["tableIdOrName"].(string)
	tableIDOrName, _ := template.Render(tableRaw, params.Context)
	tableIDOrName = strings.TrimSpace(tableIDOrName)

	if baseID == "" || tableIDOrName == "" {
		return nil, fmt.Errorf("baseId e tableIdOrName são obrigatórios")
	}

	var recordsList []any
	if recsRaw, ok := params.Data["recordsJson"]; ok && recsRaw != nil {
		switch r := recsRaw.(type) {
		case string:
			if strings.TrimSpace(r) != "" {
				renderedJSON, _ := template.Render(r, params.Context)
				var parsed []any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					recordsList = parsed
				}
			}
		case []any:
			recordsList = r
		}
	}

	typecast := true
	if tc, ok := params.Data["typecast"].(bool); ok {
		typecast = tc
	}

	bodyMap := map[string]any{
		"records":  recordsList,
		"typecast": typecast,
	}

	endpoint := fmt.Sprintf("/%s/%s", baseID, url.PathEscape(tableIDOrName))
	respBytes, statusCode, err := airtableRequest(ctx, token, "POST", endpoint, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "airtableBatchCreate"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
