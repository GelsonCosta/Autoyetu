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

// === 1. JIRA ADD COMMENT ===

func GetAddCommentDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "JIRA_ADD_COMMENT",
		DisplayName:    "Jira - Adicionar Comentário",
		Description:    "Adiciona um novo comentário com formatação em uma issue do Jira.",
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
			{
				DisplayName: "Texto do Comentário",
				Name:        "body",
				Type:        "string",
				Required:    true,
				Placeholder: "Comentário ou atualização técnica...",
				Description: "Conteúdo do comentário a ser adicionado.",
			},
			VariableNameProperty("jiraAddComment"),
		},
	}
}

func ExecuteAddComment(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveJiraAuth(params)
	if err != nil {
		return nil, err
	}

	issueKeyRaw, _ := params.Data["issueKey"].(string)
	issueKey, _ := template.Render(issueKeyRaw, params.Context)
	issueKey = strings.TrimSpace(issueKey)

	bodyRaw, _ := params.Data["body"].(string)
	commentBody, _ := template.Render(bodyRaw, params.Context)
	commentBody = strings.TrimSpace(commentBody)

	if issueKey == "" || commentBody == "" {
		return nil, fmt.Errorf("issueKey e body são obrigatórios")
	}

	bodyMap := map[string]any{
		"body": textToADF(commentBody),
	}

	endpoint := fmt.Sprintf("/issue/%s/comment", issueKey)
	respBytes, statusCode, err := jiraRequest(ctx, auth, "POST", endpoint, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "jiraAddComment"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. JIRA GET COMMENTS ===

func GetGetCommentsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "JIRA_GET_COMMENTS",
		DisplayName:    "Jira - Listar Comentários",
		Description:    "Retorna o histórico de comentários postados em uma issue do Jira.",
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
			VariableNameProperty("jiraGetComments"),
		},
	}
}

func ExecuteGetComments(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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

	endpoint := fmt.Sprintf("/issue/%s/comment", issueKey)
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
		varName = "jiraGetComments"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
