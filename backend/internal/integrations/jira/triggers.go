package jira

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. TRIGGER: ON ISSUE CREATED ===

func GetOnIssueCreatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "JIRA_TRIGGER_ON_ISSUE_CREATED",
		DisplayName:    "Jira - Nova Issue Criada",
		Description:    "Dispara quando uma nova issue/tarefa é aberta no projeto do Jira.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "jira_trigger",
		GroupID:        "jira_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			DomainProperty,
			ProjectProperty,
			{
				DisplayName: "Frequência de Verificação (Minutos)",
				Name:        "pollIntervalMinutes",
				Type:        "number",
				Default:     5,
				Required:    false,
				Description: "Intervalo para verificação de novas issues.",
			},
			VariableNameProperty("jiraNewIssue"),
		},
	}
}

func ExecuteOnIssueCreated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveJiraAuth(params)
	if err != nil {
		return nil, err
	}

	projectKeyRaw, _ := params.Data["projectKey"].(string)
	projectKey, _ := template.Render(projectKeyRaw, params.Context)
	projectKey = strings.TrimSpace(projectKey)
	if projectKey == "" {
		return nil, fmt.Errorf("projectKey é obrigatório")
	}

	jql := fmt.Sprintf("project = '%s' ORDER BY created DESC", projectKey)
	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		jql = fmt.Sprintf("project = '%s' AND created >= '%s' ORDER BY created DESC", projectKey, lastChecked)
	}

	queryParams := url.Values{}
	queryParams.Set("jql", jql)
	queryParams.Set("maxResults", "10")

	respBytes, statusCode, err := jiraRequest(ctx, auth, "GET", "/search", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Issues []map[string]any `json:"issues"`
		Total  int              `json:"total"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar issues do Jira: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format("2006-01-02 15:04")
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "jiraNewIssue"
	}

	var firstIssue map[string]any
	if len(parsedResp.Issues) > 0 {
		firstIssue = parsedResp.Issues[0]
	} else {
		firstIssue = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"issue":       firstIssue,
			"issues":      parsedResp.Issues,
			"total_found": len(parsedResp.Issues),
			"checked_at":  currentTimeISO,
		},
	}, nil
}

// === 2. TRIGGER: ON ISSUE UPDATED ===

func GetOnIssueUpdatedDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "JIRA_TRIGGER_ON_ISSUE_UPDATED",
		DisplayName:    "Jira - Issue Atualizada",
		Description:    "Dispara quando dados ou status de uma issue são modificados no Jira.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "jira_trigger",
		GroupID:        "jira_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			DomainProperty,
			ProjectProperty,
			VariableNameProperty("jiraUpdatedIssue"),
		},
	}
}

func ExecuteOnIssueUpdated(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveJiraAuth(params)
	if err != nil {
		return nil, err
	}

	projectKeyRaw, _ := params.Data["projectKey"].(string)
	projectKey, _ := template.Render(projectKeyRaw, params.Context)
	projectKey = strings.TrimSpace(projectKey)
	if projectKey == "" {
		return nil, fmt.Errorf("projectKey é obrigatório")
	}

	jql := fmt.Sprintf("project = '%s' ORDER BY updated DESC", projectKey)
	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		jql = fmt.Sprintf("project = '%s' AND updated >= '%s' ORDER BY updated DESC", projectKey, lastChecked)
	}

	queryParams := url.Values{}
	queryParams.Set("jql", jql)
	queryParams.Set("maxResults", "10")

	respBytes, statusCode, err := jiraRequest(ctx, auth, "GET", "/search", queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Issues []map[string]any `json:"issues"`
		Total  int              `json:"total"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar issues atualizadas do Jira: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format("2006-01-02 15:04")
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "jiraUpdatedIssue"
	}

	var firstIssue map[string]any
	if len(parsedResp.Issues) > 0 {
		firstIssue = parsedResp.Issues[0]
	} else {
		firstIssue = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"issue":       firstIssue,
			"issues":      parsedResp.Issues,
			"total_found": len(parsedResp.Issues),
			"checked_at":  currentTimeISO,
		},
	}, nil
}
