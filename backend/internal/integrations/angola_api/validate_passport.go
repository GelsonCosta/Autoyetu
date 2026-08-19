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
// Descriptor for Validate Passport
// -----------------------------------------------------------------------------

func GetValidatePassportDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ANGOLA_API_VALIDATE_PASSPORT",
		DisplayName:    "Angola API: Validar Passaporte",
		Description:    "Valida o número de passaporte nacional angolano.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "angola_api",
		GroupID:        "angola_validation",
		Tags:           []string{"angola", "passaporte", "viagem", "sme", "validar"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Número do Passaporte",
				Name:        "passport",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: N1234567",
				Description: "Número do passaporte a validar (normalmente uma letra seguida de 7 dígitos).",
			},
			OptionalBaseURLProperty,
			VariableNameProperty("validatePassport"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Validate Passport
// -----------------------------------------------------------------------------

func ExecuteValidatePassport(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	rawPassport, _ := template.Render(getString(params.Data, "passport", ""), params.Context)
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", defaultAngolaAPIBaseURL), params.Context)
	varName := getString(params.Data, "variableName", "validatePassport")

	cleanPassport := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(rawPassport), " ", ""))
	if cleanPassport == "" {
		return nil, fmt.Errorf("o número do passaporte é obrigatório")
	}

	isValid := passportRegex.MatchString(cleanPassport)

	resultMap := map[string]any{
		"isValid":  isValid,
		"passport": cleanPassport,
		"format":   "N0000000",
	}

	// Tenta enriquecer com a API remota se disponível
	path := fmt.Sprintf("/validate/passport/%s", cleanPassport)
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
