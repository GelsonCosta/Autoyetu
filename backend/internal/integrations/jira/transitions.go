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

// === JIRA TRANSITION ISSUE ===

func GetTransitionIssueDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "JIRA_TRANSITION_ISSUE",
		DisplayName:    "Jira - Mudar Status / Transição",
		Description:    "Avança uma issue no fluxo de trabalho do Jira (ex: To Do -> In Progress -> Done).",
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
				Description: "Identificador da issue a ser movida de status.",
			},
			{
				DisplayName: "Status ou Nome da Transição",
				Name:        "transitionNameOrId",
				Type:        "resourceLocator",
				Required:    true,
				Placeholder: "Done, In Progress ou ID numérico da transição",
				Description: "Nome do status de destino ou ID da transição no Jira.",
				LoadOptions: &node_definition.LoadOptions{
					ResourceType: "jira_statuses",
					DependsOn:    map[string]string{"credentialId": "credentialId", "domain": "domain"},
				},
			},
			{
				DisplayName: "Comentário Opcional na Transição",
				Name:        "comment",
				Type:        "string",
				Required:    false,
				Placeholder: "Tarefa concluída via automação Autoyetu 🚀",
				Description: "Comentário registrado junto com a mudança de status.",
			},
			VariableNameProperty("jiraTransitionIssue"),
		},
	}
}

func ExecuteTransitionIssue(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	auth, err := resolveJiraAuth(params)
	if err != nil {
		return nil, err
	}

	issueKeyRaw, _ := params.Data["issueKey"].(string)
	issueKey, _ := template.Render(issueKeyRaw, params.Context)
	issueKey = strings.TrimSpace(issueKey)

	transRaw, _ := params.Data["transitionNameOrId"].(string)
	transTarget, _ := template.Render(transRaw, params.Context)
	transTarget = strings.TrimSpace(transTarget)

	if issueKey == "" || transTarget == "" {
		return nil, fmt.Errorf("issueKey e transitionNameOrId são obrigatórios")
	}

	// 1. Fetch available transitions for this issue
	endpoint := fmt.Sprintf("/issue/%s/transitions", issueKey)
	respBytes, _, err := jiraRequest(ctx, auth, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao consultar transições da issue %s: %w", issueKey, err)
	}

	var transResp struct {
		Transitions []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			To   struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"to"`
		} `json:"transitions"`
	}
	if err := json.Unmarshal(respBytes, &transResp); err != nil {
		return nil, fmt.Errorf("falha ao processar lista de transições do Jira: %w", err)
	}

	matchedTransitionID := ""
	for _, t := range transResp.Transitions {
		if strings.EqualFold(t.ID, transTarget) ||
			strings.EqualFold(t.Name, transTarget) ||
			strings.EqualFold(t.To.Name, transTarget) ||
			strings.EqualFold(t.To.ID, transTarget) {
			matchedTransitionID = t.ID
			break
		}
	}

	if matchedTransitionID == "" {
		// Fallback: use transTarget as ID directly if numeric
		matchedTransitionID = transTarget
	}

	bodyMap := map[string]any{
		"transition": map[string]any{
			"id": matchedTransitionID,
		},
	}

	commentRaw, _ := params.Data["comment"].(string)
	comment, _ := template.Render(commentRaw, params.Context)
	if strings.TrimSpace(comment) != "" {
		bodyMap["update"] = map[string]any{
			"comment": []map[string]any{
				{
					"add": map[string]any{
						"body": textToADF(comment),
					},
				},
			},
		}
	}

	postRespBytes, statusCode, err := jiraRequest(ctx, auth, "POST", endpoint, nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if len(postRespBytes) > 0 {
		_ = json.Unmarshal(postRespBytes, &parsedResp)
	} else {
		parsedResp = map[string]any{
			"success":       true,
			"key":           issueKey,
			"transition_id": matchedTransitionID,
		}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "jiraTransitionIssue"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
