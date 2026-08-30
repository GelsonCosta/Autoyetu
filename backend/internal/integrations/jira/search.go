package jira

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

// === JIRA SEARCH ISSUES JQL ===

func GetSearchIssuesJQLDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "JIRA_SEARCH_ISSUES_JQL",
		DisplayName:    "Jira - Buscar Issues (JQL)",
		Description:    "Executa consultas de busca flexíveis usando a sintaxe Jira Query Language (JQL).",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "jira",
		GroupID:        "jira_issues",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			DomainProperty,
			{
				DisplayName: "Expressão JQL",
				Name:        "jql",
				Type:        "string",
				Required:    true,
				Placeholder: "project = PROJ AND status = 'In Progress' ORDER BY created DESC",
				Description: "Consulta JQL para filtrar issues no Jira.",
			},
			{
				DisplayName: "Campos a Retornar (separados por vírgula)",
				Name:        "fields",
				Type:        "string",
				Default:     "summary,status,priority,assignee,created,updated,issuetype",
				Required:    false,
				Description: "Campos que devem ser incluídos nos resultados.",
			},
			{
				DisplayName: "Limite Máximo (maxResults)",
				Name:        "maxResults",
				Type:        "number",
				Default:     50,
				Required:    false,
				Description: "Quantidade máxima de issues retornadas.",
			},
			VariableNameProperty("jiraSearchJQL"),
		},
	}
}

func ExecuteSearchIssuesJQL(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveJiraAuth(params)
	if err != nil {
		return nil, err
	}

	jqlRaw, _ := params.Data["jql"].(string)
	jql, _ := template.Render(jqlRaw, params.Context)
	jql = strings.TrimSpace(jql)
	if jql == "" {
		return nil, fmt.Errorf("jql é obrigatório")
	}

	fieldsRaw, _ := params.Data["fields"].(string)
	fields, _ := template.Render(fieldsRaw, params.Context)
	if strings.TrimSpace(fields) == "" {
		fields = "summary,status,priority,assignee,created,updated,issuetype"
	}

	queryParams := url.Values{}
	queryParams.Set("jql", jql)
	queryParams.Set("fields", fields)

	if maxRes, ok := params.Data["maxResults"].(float64); ok && maxRes > 0 {
		queryParams.Set("maxResults", strconv.Itoa(int(maxRes)))
	} else if maxResInt, ok := params.Data["maxResults"].(int); ok && maxResInt > 0 {
		queryParams.Set("maxResults", strconv.Itoa(maxResInt))
	} else {
		queryParams.Set("maxResults", "50")
	}

	respBytes, statusCode, err := jiraRequest(ctx, auth, "GET", "/search", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Total      int              `json:"total"`
		MaxResults int              `json:"maxResults"`
		Issues     []map[string]any `json:"issues"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar busca JQL do Jira: %w", err)
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "jiraSearchJQL"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"issues":      parsedResp.Issues,
			"total_found": len(parsedResp.Issues),
			"total":       parsedResp.Total,
		},
	}, nil
}
