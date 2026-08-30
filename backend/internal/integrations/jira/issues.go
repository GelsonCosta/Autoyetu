package jira

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. JIRA CREATE ISSUE ===

func GetCreateIssueDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "JIRA_CREATE_ISSUE",
		DisplayName:    "Jira - Criar Issue / Tarefa",
		Description:    "Cria uma nova tarefa, bug, história ou épico no projeto selecionado do Jira Cloud.",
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
			ProjectProperty,
			{
				DisplayName: "Tipo de Issue (Issue Type)",
				Name:        "issueTypeName",
				Type:        "resourceLocator",
				Required:    true,
				Default:     "Task",
				Placeholder: "Task, Bug, Story ou Epic",
				Description: "Tipo da issue a ser criada no Jira.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "jira_issue_types",
					DependsOn:    map[string]string{"credentialId": "credentialId", "domain": "domain", "projectKey": "projectKey"},
				},
			},
			{
				DisplayName: "Resumo / Título (Summary)",
				Name:        "summary",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: Corrigir erro no login ou {{ $json.title }}",
				Description: "Título principal da tarefa no Jira.",
			},
			{
				DisplayName: "Descrição (Description)",
				Name:        "description",
				Type:        "string",
				Required:    false,
				Placeholder: "Detalhes da tarefa...",
				Description: "Texto ou Markdown descritivo da tarefa (convertido automaticamente para ADF).",
			},
			{
				DisplayName: "Prioridade (Priority)",
				Name:        "priorityName",
				Type:        "resourceLocator",
				Required:    false,
				Placeholder: "Medium, High, Low",
				Description: "Nível de prioridade da tarefa.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "jira_priorities",
					DependsOn:    map[string]string{"credentialId": "credentialId", "domain": "domain"},
				},
			},
			{
				DisplayName: "Etiquetas / Labels (separadas por vírgula)",
				Name:        "labels",
				Type:        "string",
				Required:    false,
				Placeholder: "bug, backend, urgente",
				Description: "Tags de classificação da tarefa.",
			},
			{
				DisplayName: "Campos Extras (JSON)",
				Name:        "customFieldsJson",
				Type:        "json",
				Required:    false,
				Placeholder: `{"customfield_10010": "Valor"}`,
				Description: "Campos customizados adicionais do Jira no formato JSON.",
			},
			VariableNameProperty("jiraCreateIssue"),
		},
	}
}

func ExecuteCreateIssue(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveJiraAuth(params)
	if err != nil {
		return nil, err
	}

	projectKeyRaw, _ := params.Data["projectKey"].(string)
	projectKey, _ := template.Render(projectKeyRaw, params.Context)
	projectKey = strings.TrimSpace(projectKey)

	issueTypeRaw, _ := params.Data["issueTypeName"].(string)
	issueType, _ := template.Render(issueTypeRaw, params.Context)
	issueType = strings.TrimSpace(issueType)
	if issueType == "" {
		issueType = "Task"
	}

	summaryRaw, _ := params.Data["summary"].(string)
	summary, _ := template.Render(summaryRaw, params.Context)
	summary = strings.TrimSpace(summary)

	if projectKey == "" || summary == "" {
		return nil, fmt.Errorf("projectKey e summary são obrigatórios")
	}

	fieldsMap := map[string]any{
		"project": map[string]any{
			"key": projectKey,
		},
		"issuetype": map[string]any{
			"name": issueType,
		},
		"summary": summary,
	}

	descRaw, _ := params.Data["description"].(string)
	desc, _ := template.Render(descRaw, params.Context)
	if strings.TrimSpace(desc) != "" {
		fieldsMap["description"] = textToADF(desc)
	}

	if prioRaw, ok := params.Data["priorityName"].(string); ok && strings.TrimSpace(prioRaw) != "" {
		prio, _ := template.Render(prioRaw, params.Context)
		if prio != "" {
			fieldsMap["priority"] = map[string]any{
				"name": strings.TrimSpace(prio),
			}
		}
	}

	if labelsRaw, ok := params.Data["labels"].(string); ok && strings.TrimSpace(labelsRaw) != "" {
		renderedLabels, _ := template.Render(labelsRaw, params.Context)
		var labelList []string
		for _, l := range strings.Split(renderedLabels, ",") {
			trimmed := strings.TrimSpace(l)
			if trimmed != "" {
				labelList = append(labelList, trimmed)
			}
		}
		if len(labelList) > 0 {
			fieldsMap["labels"] = labelList
		}
	}

	if customRaw, ok := params.Data["customFieldsJson"]; ok && customRaw != nil {
		switch c := customRaw.(type) {
		case string:
			if strings.TrimSpace(c) != "" {
				renderedJSON, _ := template.Render(c, params.Context)
				var parsed map[string]any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					for k, v := range parsed {
						fieldsMap[k] = v
					}
				}
			}
		case map[string]any:
			for k, v := range c {
				fieldsMap[k] = v
			}
		}
	}

	bodyMap := map[string]any{
		"fields": fieldsMap,
	}

	respBytes, statusCode, err := jiraRequest(ctx, auth, "POST", "/issue", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "jiraCreateIssue"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. JIRA UPDATE ISSUE ===

func GetUpdateIssueDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "JIRA_UPDATE_ISSUE",
		DisplayName:    "Jira - Atualizar Issue",
		Description:    "Atualiza campos, resumo ou descrição de uma issue existente no Jira por chave (Key) ou ID.",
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
				DisplayName: "Chave ou ID da Issue (Issue Key)",
				Name:        "issueKey",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: PROJ-101 ou {{ $json.key }}",
				Description: "Identificador da issue a ser atualizada.",
			},
			{
				DisplayName: "Novo Resumo (Summary - Opcional)",
				Name:        "summary",
				Type:        "string",
				Required:    false,
				Placeholder: "Novo título...",
				Description: "Título atualizado da tarefa.",
			},
			{
				DisplayName: "Nova Descrição (Description - Opcional)",
				Name:        "description",
				Type:        "string",
				Required:    false,
				Placeholder: "Nova descrição...",
				Description: "Texto atualizado da tarefa.",
			},
			{
				DisplayName: "Campos Extras para Atualizar (JSON)",
				Name:        "fieldsJson",
				Type:        "json",
				Required:    false,
				Placeholder: `{"priority": {"name": "High"}}`,
				Description: "Objeto de campos para atualizar no Jira.",
			},
			VariableNameProperty("jiraUpdateIssue"),
		},
	}
}

func ExecuteUpdateIssue(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveJiraAuth(params)
	if err != nil {
		return nil, err
	}

	issueKeyRaw, _ := params.Data["issueKey"].(string)
	issueKey, _ := template.Render(issueKeyRaw, params.Context)
	issueKey = strings.TrimSpace(issueKey)
	if issueKey == "" {
		return nil, fmt.Errorf("issueKey é obrigatório")
	}

	fieldsMap := make(map[string]any)

	if summaryRaw, ok := params.Data["summary"].(string); ok && strings.TrimSpace(summaryRaw) != "" {
		summary, _ := template.Render(summaryRaw, params.Context)
		if summary != "" {
			fieldsMap["summary"] = summary
		}
	}

	if descRaw, ok := params.Data["description"].(string); ok && strings.TrimSpace(descRaw) != "" {
		desc, _ := template.Render(descRaw, params.Context)
		if desc != "" {
			fieldsMap["description"] = textToADF(desc)
		}
	}

	if customRaw, ok := params.Data["fieldsJson"]; ok && customRaw != nil {
		switch c := customRaw.(type) {
		case string:
			if strings.TrimSpace(c) != "" {
				renderedJSON, _ := template.Render(c, params.Context)
				var parsed map[string]any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					for k, v := range parsed {
						fieldsMap[k] = v
					}
				}
			}
		case map[string]any:
			for k, v := range c {
				fieldsMap[k] = v
			}
		}
	}

	bodyMap := map[string]any{
		"fields": fieldsMap,
	}

	endpoint := fmt.Sprintf("/issue/%s", issueKey)
	respBytes, statusCode, err := jiraRequest(ctx, auth, "PUT", endpoint, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if len(respBytes) > 0 {
		_ = json.Unmarshal(respBytes, &parsedResp)
	} else {
		parsedResp = map[string]any{"success": true, "key": issueKey}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "jiraUpdateIssue"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 3. JIRA GET ISSUE ===

func GetGetIssueDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "JIRA_GET_ISSUE",
		DisplayName:    "Jira - Obter Issue",
		Description:    "Busca detalhes completos de uma issue no Jira (campos, status, autor, responsável).",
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
				DisplayName: "Chave ou ID da Issue (Issue Key)",
				Name:        "issueKey",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: PROJ-101 ou {{ $json.key }}",
				Description: "Identificador da issue.",
			},
			VariableNameProperty("jiraGetIssue"),
		},
	}
}

func ExecuteGetIssue(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveJiraAuth(params)
	if err != nil {
		return nil, err
	}

	issueKeyRaw, _ := params.Data["issueKey"].(string)
	issueKey, _ := template.Render(issueKeyRaw, params.Context)
	issueKey = strings.TrimSpace(issueKey)
	if issueKey == "" {
		return nil, fmt.Errorf("issueKey é obrigatório")
	}

	endpoint := fmt.Sprintf("/issue/%s", issueKey)
	respBytes, statusCode, err := jiraRequest(ctx, auth, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "jiraGetIssue"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 4. JIRA DELETE ISSUE ===

func GetDeleteIssueDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "JIRA_DELETE_ISSUE",
		DisplayName:    "Jira - Excluir Issue",
		Description:    "Remove uma issue do Jira pelo seu identificador.",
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
				DisplayName: "Chave ou ID da Issue (Issue Key)",
				Name:        "issueKey",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: PROJ-101 ou {{ $json.key }}",
				Description: "Identificador da issue a ser removida.",
			},
			VariableNameProperty("jiraDeleteIssue"),
		},
	}
}

func ExecuteDeleteIssue(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveJiraAuth(params)
	if err != nil {
		return nil, err
	}

	issueKeyRaw, _ := params.Data["issueKey"].(string)
	issueKey, _ := template.Render(issueKeyRaw, params.Context)
	issueKey = strings.TrimSpace(issueKey)
	if issueKey == "" {
		return nil, fmt.Errorf("issueKey é obrigatório")
	}

	endpoint := fmt.Sprintf("/issue/%s", issueKey)
	respBytes, statusCode, err := jiraRequest(ctx, auth, "DELETE", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if len(respBytes) > 0 {
		_ = json.Unmarshal(respBytes, &parsedResp)
	} else {
		parsedResp = map[string]any{"success": true, "deleted_key": issueKey}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "jiraDeleteIssue"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
