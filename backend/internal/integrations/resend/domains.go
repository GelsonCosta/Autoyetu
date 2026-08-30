package resend

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// === RESEND LIST DOMAINS ===

func GetListDomainsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "RESEND_LIST_DOMAINS",
		DisplayName:    "Resend - Listar Domínios",
		Description:    "Lista os domínios configurados no Resend e seu status de verificação DNS (DKIM, SPF).",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "resend",
		GroupID:        "resend_domains",
		Icon:           icon,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			VariableNameProperty("resendListDomains"),
		},
	}
}

func ExecuteListDomains(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getResendToken(params)
	if err != nil {
		return nil, err
	}

	respBytes, statusCode, err := resendRequest(ctx, token, "GET", "/domains", nil, nil)
	if err != nil {
		return nil, err
	}

	var parsedResp struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(respBytes, &parsedResp); err != nil {
		return nil, err
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "resendListDomains"
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"status":      statusCode,
			"domains":     parsedResp.Data,
			"total_found": len(parsedResp.Data),
		},
	}, nil
}
