package hubspot

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// === 1. HUBSPOT CREATE TICKET ===

func GetCreateTicketDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_CREATE_TICKET",
		DisplayName:    "HubSpot - Criar Ticket de Suporte",
		Description:    "Abre um chamado ou ticket de atendimento ao cliente no HubSpot CRM.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_tickets",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Assunto do Ticket (Subject)",
				Name:        "subject",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: Dúvida de Faturação ou {{ $json.subject }}",
				Description: "Título do chamado de suporte.",
			},
			{
				DisplayName: "Conteúdo / Descrição do Problema",
				Name:        "content",
				Type:        "string",
				Required:    false,
				Placeholder: "Detalhes do chamado...",
				Description: "Descrição detalhada do ticket.",
			},
			{
				DisplayName: "Prioridade (Priority)",
				Name:        "priority",
				Type:        "select",
				Default:     "MEDIUM",
				Options: []node_definition.OptionValue{
					{Name: "Baixa (LOW)", Value: "LOW"},
					{Name: "Média (MEDIUM)", Value: "MEDIUM"},
					{Name: "Alta (HIGH)", Value: "HIGH"},
					{Name: "Urgente (URGENT)", Value: "URGENT"},
				},
				Description: "Nível de criticidade do ticket.",
			},
			{
				DisplayName: "Status do Ticket (Stage)",
				Name:        "hsTicketStage",
				Type:        "string",
				Default:     "1",
				Placeholder: "1 (New) ou 2 (Waiting on us)",
				Description: "ID do estágio do ticket no pipeline de suporte.",
			},
			{
				DisplayName: "Propriedades Customizadas (JSON)",
				Name:        "customProperties",
				Type:        "json",
				Required:    false,
				Placeholder: `{"source_type": "CHAT"}`,
				Description: "Campos extras do ticket.",
			},
			VariableNameProperty("hubspotCreateTicket"),
		},
	}
}

func ExecuteCreateTicket(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	subjectRaw, _ := params.Data["subject"].(string)
	subject, _ := template.Render(subjectRaw, params.Context)
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return nil, fmt.Errorf("subject do ticket é obrigatório")
	}

	props := map[string]any{
		"subject": subject,
	}

	if contentRaw, ok := params.Data["content"].(string); ok && contentRaw != "" {
		content, _ := template.Render(contentRaw, params.Context)
		if content != "" {
			props["content"] = content
		}
	}

	priority, _ := params.Data["priority"].(string)
	if priority == "" {
		priority = "MEDIUM"
	}
	props["hs_ticket_priority"] = priority

	stage, _ := params.Data["hsTicketStage"].(string)
	if stage == "" {
		stage = "1"
	}
	props["hs_pipeline_stage"] = stage

	if customRaw, ok := params.Data["customProperties"]; ok && customRaw != nil {
		switch c := customRaw.(type) {
		case string:
			if strings.TrimSpace(c) != "" {
				renderedJSON, _ := template.Render(c, params.Context)
				var parsed map[string]any
				if err := json.Unmarshal([]byte(renderedJSON), &parsed); err == nil {
					for k, v := range parsed {
						props[k] = v
					}
				}
			}
		case map[string]any:
			for k, v := range c {
				props[k] = v
			}
		}
	}

	bodyMap := map[string]any{
		"properties": props,
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/tickets", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotCreateTicket"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. HUBSPOT CREATE TASK ===

func GetCreateTaskDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "HUBSPOT_CREATE_TASK",
		DisplayName:    "HubSpot - Criar Tarefa",
		Description:    "Cria uma tarefa / atividade vinculada para follow-up de vendedores no CRM.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "hubspot",
		GroupID:        "hubspot_tickets",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "Assunto da Tarefa (Subject)",
				Name:        "subject",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: Ligar para cliente ou {{ $json.task_title }}",
				Description: "Título da atividade / tarefa.",
			},
			{
				DisplayName: "Observações / Corpo da Tarefa",
				Name:        "body",
				Type:        "string",
				Required:    false,
				Placeholder: "Notas da reunião ou instruções de follow-up...",
				Description: "Descrição detalhada da tarefa.",
			},
			{
				DisplayName: "Prioridade (Priority)",
				Name:        "priority",
				Type:        "select",
				Default:     "NONE",
				Options: []node_definition.OptionValue{
					{Name: "Nenhuma (NONE)", Value: "NONE"},
					{Name: "Baixa (LOW)", Value: "LOW"},
					{Name: "Média (MEDIUM)", Value: "MEDIUM"},
					{Name: "Alta (HIGH)", Value: "HIGH"},
				},
				Description: "Nível de prioridade da tarefa.",
			},
			{
				DisplayName: "Status da Tarefa",
				Name:        "status",
				Type:        "select",
				Default:     "NOT_STARTED",
				Options: []node_definition.OptionValue{
					{Name: "Não Iniciada (NOT_STARTED)", Value: "NOT_STARTED"},
					{Name: "Em Progresso (IN_PROGRESS)", Value: "IN_PROGRESS"},
					{Name: "Concluída (COMPLETED)", Value: "COMPLETED"},
				},
				Description: "Status atual da tarefa.",
			},
			VariableNameProperty("hubspotCreateTask"),
		},
	}
}

func ExecuteCreateTask(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getHubspotToken(params)
	if err != nil {
		return nil, err
	}

	subjectRaw, _ := params.Data["subject"].(string)
	subject, _ := template.Render(subjectRaw, params.Context)
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return nil, fmt.Errorf("subject da tarefa é obrigatório")
	}

	props := map[string]any{
		"hs_task_subject": subject,
	}

	if bodyRaw, ok := params.Data["body"].(string); ok && bodyRaw != "" {
		body, _ := template.Render(bodyRaw, params.Context)
		if body != "" {
			props["hs_task_body"] = body
		}
	}

	priority, _ := params.Data["priority"].(string)
	if priority == "" {
		priority = "NONE"
	}
	props["hs_task_priority"] = priority

	status, _ := params.Data["status"].(string)
	if status == "" {
		status = "NOT_STARTED"
	}
	props["hs_task_status"] = status

	bodyMap := map[string]any{
		"properties": props,
	}

	respBytes, statusCode, err := hubspotRequest(ctx, token, "POST", "/crm/v3/objects/tasks", nil, bodyMap)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "hubspotCreateTask"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
