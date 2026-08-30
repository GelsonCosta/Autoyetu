package tally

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

// === 1. TALLY GET FORM ===

func GetGetFormDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TALLY_GET_FORM",
		DisplayName:    "Tally - Obter Detalhes do Formulário",
		Description:    "Recupera as configurações, campos e metadados de um formulário do Tally.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "tally",
		GroupID:        "tally_forms",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			FormProperty,
			VariableNameProperty("tallyGetForm"),
		},
	}
}

func ExecuteGetForm(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getTallyToken(params)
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
	respBytes, statusCode, err := tallyRequest(ctx, token, "GET", endpoint, nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "tallyGetForm"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}

// === 2. TALLY LIST SUBMISSIONS ===

func GetListSubmissionsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TALLY_LIST_SUBMISSIONS",
		DisplayName:    "Tally - Listar Submissões / Respostas",
		Description:    "Recupera o histórico de respostas preenchidas em um formulário do Tally.",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "tally",
		GroupID:        "tally_forms",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			FormProperty,
			{
				DisplayName: "Limite Máximo (limit)",
				Name:        "limit",
				Type:        "number",
				Default:     25,
				Required:    false,
				Description: "Quantidade máxima de respostas a retornar.",
			},
			VariableNameProperty("tallyListSubmissions"),
		},
	}
}

func ExecuteListSubmissions(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getTallyToken(params)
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

	if lim, ok := params.Data["limit"].(float64); ok && lim > 0 {
		queryParams.Set("limit", strconv.Itoa(int(lim)))
	} else if limInt, ok := params.Data["limit"].(int); ok && limInt > 0 {
		queryParams.Set("limit", strconv.Itoa(limInt))
	} else {
		queryParams.Set("limit", "25")
	}

	endpoint := fmt.Sprintf("/forms/%s/submissions", formID)
	respBytes, statusCode, err := tallyRequest(ctx, token, "GET", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp map[string]any
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		parsedResp = map[string]any{"raw": string(respBytes)}
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "tallyListSubmissions"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status": statusCode,
			"data":   parsedResp,
		},
	}, nil
}
