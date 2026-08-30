package typeform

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

// === 1. TRIGGER: ON SUBMISSION ===

func GetOnSubmissionDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TYPEFORM_TRIGGER_ON_SUBMISSION",
		DisplayName:    "Typeform - Nova Resposta no Formulário",
		Description:    "Dispara quando um usuário envia uma nova resposta no formulário selecionado do Typeform.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "typeform_trigger",
		GroupID:        "typeform_triggers",
		Icon:           icon,
		IsTrigger:      true,
		TriggerType:    "polling",
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			FormProperty,
			{
				DisplayName: "Frequência de Verificação (Minutos)",
				Name:        "pollIntervalMinutes",
				Type:        "number",
				Default:     5,
				Required:    false,
				Description: "Intervalo para verificação de novas respostas.",
			},
			VariableNameProperty("typeformSubmission"),
		},
	}
}

func ExecuteOnSubmission(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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
	queryParams.Set("page_size", "10")
	queryParams.Set("completed", "true")

	if lastChecked, ok := params.Data["__last_checked_time"].(string); ok && lastChecked != "" {
		queryParams.Set("since", lastChecked)
	}

	endpoint := fmt.Sprintf("/forms/%s/responses", formID)
	respBytes, statusCode, err := typeformRequest(ctx, token, "GET", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		TotalItems int `json:"total_items"`
		PageCount  int `json:"page_count"`
		Items      []struct {
			ResponseID  string         `json:"response_id"`
			SubmittedAt string         `json:"submitted_at"`
			LandedAt    string         `json:"landed_at"`
			Answers     []any          `json:"answers"`
			Hidden      map[string]any `json:"hidden,omitempty"`
		} `json:"items"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar respostas do Typeform: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "typeformSubmission"
	}

	var firstItem any
	if len(parsedResp.Items) > 0 {
		firstItem = parsedResp.Items[0]
	} else {
		firstItem = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"submission":  firstItem,
			"items":       parsedResp.Items,
			"total_found": len(parsedResp.Items),
			"checked_at":  currentTimeISO,
		},
	}, nil
}
