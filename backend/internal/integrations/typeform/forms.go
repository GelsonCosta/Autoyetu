package typeform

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

// === 1. TYPEFORM GET FORM ===

func GetGetFormDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TYPEFORM_GET_FORM",
		DisplayName:    "Typeform - Obter Detalhes do Formulário",
		Description:    "Recupera as configurações, campos e metadados de um formulário do Typeform.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "typeform",
		GroupID:        "typeform_forms",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			FormProperty,
			VariableNameProperty("typeformGetForm"),
		},
	}
}

func ExecuteGetForm(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getTypeformToken(params)
	if err != nil {
		return nil, err
	}

	formIDRaw, _ := params.Data["formId"].(string)
	formID, _ := template.Render(formIDRaw, params.Context)
	formID = strings.TrimSpace(formID)
	if formID == "" {
		return nil, fmt.Errorf("formId é obrigatório")
	}

	endpoint := fmt.Sprintf("/forms/%s", formID)
	respBytes, statusCode, err := typeformRequest(ctx, token, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "typeformGetForm"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. TYPEFORM LIST RESPONSES ===

func GetListResponsesDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TYPEFORM_LIST_RESPONSES",
		DisplayName:    "Typeform - Listar Respostas",
		Description:    "Recupera o histórico de respostas submetidas em um formulário do Typeform.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "typeform",
		GroupID:        "typeform_forms",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			FormProperty,
			{
				DisplayName: "Apenas Concluídas (completed)",
				Name:        "completed",
				Type:        "boolean",
				Default:     true,
				Description: "Filtra apenas respostas que foram finalizadas pelo usuário.",
			},
			{
				DisplayName: "Limite Máximo (page_size)",
				Name:        "pageSize",
				Type:        "number",
				Default:     25,
				Required:    false,
				Description: "Quantidade máxima de respostas a retornar (máx: 1000).",
			},
			VariableNameProperty("typeformListResponses"),
		},
	}
}

func ExecuteListResponses(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getTypeformToken(params)
	if err != nil {
		return nil, err
	}

	formIDRaw, _ := params.Data["formId"].(string)
	formID, _ := template.Render(formIDRaw, params.Context)
	formID = strings.TrimSpace(formID)
	if formID == "" {
		return nil, fmt.Errorf("formId é obrigatório")
	}

	queryParams := url.Values{}

	if comp, ok := params.Data["completed"].(bool); ok {
		queryParams.Set("completed", fmt.Sprintf("%t", comp))
	} else {
		queryParams.Set("completed", "true")
	}

	if ps, ok := params.Data["pageSize"].(float64); ok && ps > 0 {
		queryParams.Set("page_size", strconv.Itoa(int(ps)))
	} else if psInt, ok := params.Data["pageSize"].(int); ok && psInt > 0 {
		queryParams.Set("page_size", strconv.Itoa(psInt))
	} else {
		queryParams.Set("page_size", "25")
	}

	endpoint := fmt.Sprintf("/forms/%s/responses", formID)
	respBytes, statusCode, err := typeformRequest(ctx, token, "GET", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "typeformListResponses"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
