package tally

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
		Type:           "TALLY_TRIGGER_ON_SUBMISSION",
		DisplayName:    "Tally - Nova Resposta no Formulário",
		Description:    "Dispara quando um usuário preenche e envia uma nova resposta no formulário Tally.",
		Category:       "app_trigger",
		RootCategoryID: "app_trigger",
		IntegrationID:  "tally_trigger",
		GroupID:        "tally_triggers",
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
			VariableNameProperty("tallySubmission"),
		},
	}
}

func ExecuteOnSubmission(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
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
	queryParams.Set("limit", "10")

	endpoint := fmt.Sprintf("/forms/%s/submissions", formID)
	respBytes, statusCode, err := tallyRequest(ctx, token, "GET", endpoint, queryParams, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Submissions []map[string]any `json:"submissions"`
		TotalCount  int              `json:"totalCount"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, fmt.Errorf("falha ao interpretar submissões do Tally: %w", err)
	}

	currentTimeISO := time.Now().UTC().Format(time.RFC3339)
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "tallySubmission"
	}

	var firstItem any
	if len(parsedResp.Submissions) > 0 {
		firstItem = parsedResp.Submissions[0]
	} else {
		firstItem = map[string]any{}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"submission":  firstItem,
			"submissions": parsedResp.Submissions,
			"total_found": len(parsedResp.Submissions),
			"checked_at":  currentTimeISO,
		},
	}, nil
}
