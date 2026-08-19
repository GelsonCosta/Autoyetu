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
// Descriptor for Validate Phone & Carrier
// -----------------------------------------------------------------------------

func GetValidatePhoneDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ANGOLA_API_VALIDATE_PHONE",
		DisplayName:    "Angola API: Validar Telefone & Operadora",
		Description:    "Valida números de telefone de Angola e identifica automaticamente a operadora (Unitel, Movicel, Africell).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "angola_api",
		GroupID:        "angola_validation",
		Tags:           []string{"angola", "telefone", "operadora", "unitel", "movicel", "africell", "validar"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Número de Telefone",
				Name:        "phone",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: +244923000000 ou 923000000",
				Description: "Número de telefone angolano com ou sem indicativo +244.",
			},
			OptionalBaseURLProperty,
			VariableNameProperty("validatePhone"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Validate Phone & Carrier
// -----------------------------------------------------------------------------

func ExecuteValidatePhone(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	rawPhone, _ := template.Render(getString(params.Data, "phone", ""), params.Context)
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", defaultAngolaAPIBaseURL), params.Context)
	varName := getString(params.Data, "variableName", "validatePhone")

	cleanPhone := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(rawPhone), " ", ""), "-", "")
	if cleanPhone == "" {
		return nil, fmt.Errorf("o número de telefone é obrigatório")
	}

	matches := phoneRegex.FindStringSubmatch(cleanPhone)
	isValid := len(matches) == 2

	operator := "Desconhecida"
	nationalNumber := ""
	internationalNumber := ""

	if isValid {
		nationalNumber = matches[1] // ex: 923000000
		internationalNumber = "+244" + nationalNumber
		prefix := nationalNumber[:2]

		switch prefix {
		case "92", "93", "94", "95":
			operator = "Unitel"
		case "91", "97", "99":
			operator = "Movicel"
		case "90", "96":
			operator = "Africell"
		default:
			operator = "Desconhecida / Outra"
		}
	}

	resultMap := map[string]any{
		"isValid":             isValid,
		"phone":               cleanPhone,
		"operator":            operator,
		"nationalFormat":      nationalNumber,
		"internationalFormat": internationalNumber,
		"countryCode":         "+244",
	}

	// Tenta enriquecer com a API remota se disponível
	path := fmt.Sprintf("/validate/phone/%s", nationalNumber)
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
