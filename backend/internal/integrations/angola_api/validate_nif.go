package angola_api

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Validate NIF
// -----------------------------------------------------------------------------

func GetValidateNIFDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ANGOLA_API_VALIDATE_NIF",
		DisplayName:    "Angola API: Validar NIF",
		Description:    "Valida o Número de Identificação Fiscal (NIF) individual ou empresarial de Angola.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "angola_api",
		GroupID:        "angola_validation",
		Tags:           []string{"angola", "nif", "fiscal", "validar", "empresa", "agt"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Número do NIF",
				Name:        "nif",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 5417000000 ou 007261942LA048",
				Description: "NIF singular (BI) ou coletivo/empresa (10 dígitos começando com 5).",
			},
			OptionalBaseURLProperty,
			VariableNameProperty("validateNIF"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Validate NIF
// -----------------------------------------------------------------------------

func ExecuteValidateNIF(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	rawNIF, _ := template.Render(getString(params.Data, "nif", ""), params.Context)
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", defaultAngolaAPIBaseURL), params.Context)
	varName := getString(params.Data, "variableName", "validateNIF")

	cleanNIF := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(rawNIF), " ", ""))
	if cleanNIF == "" {
		return nil, fmt.Errorf("o número do NIF é obrigatório")
	}

	isIndividual := biRegex.MatchString(cleanNIF)
	isCompany := len(cleanNIF) == 10 && (strings.HasPrefix(cleanNIF, "5") || strings.HasPrefix(cleanNIF, "7") || strings.HasPrefix(cleanNIF, "6"))

	isValid := isIndividual || isCompany
	nifType := "unknown"
	if isIndividual {
		nifType = "singular"
	} else if isCompany {
		nifType = "coletivo"
	}

	resultMap := map[string]any{
		"isValid": isValid,
		"nif":     cleanNIF,
		"type":    nifType,
	}

	// Tenta enriquecer com a API remota se disponível
	path := fmt.Sprintf("/validate/nif/%s", cleanNIF)
	respBytes, statusCode, err := angolaAPIRequest(ctx, baseURL, "GET", path, nil, nil)
	if err == nil && statusCode == 200 {
		var apiResp map[string]any
		if json.Unmarshal(respBytes, &apiResp) == nil {
			for k, v := range apiResp {
				resultMap[k] = v
			}
		}
	}

	return orchestrator.WorkflowContext{
		varName: resultMap,
	}, nil
}
