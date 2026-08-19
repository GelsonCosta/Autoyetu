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
// Descriptor for Validate BI
// -----------------------------------------------------------------------------

func GetValidateBIDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ANGOLA_API_VALIDATE_BI",
		DisplayName:    "Angola API: Validar Bilhete de Identidade (BI)",
		Description:    "Valida a estrutura do Bilhete de Identidade angolano e extrai a província de emissão e detalhes.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "angola_api",
		GroupID:        "angola_validation",
		Tags:           []string{"angola", "bi", "validar", "documento", "identidade", "cidadão"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Número do BI",
				Name:        "bi",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: 007261942LA048",
				Description: "Número do Bilhete de Identidade a validar (aceita tags dinâmicas como {{ $json.bi }}).",
			},
			OptionalBaseURLProperty,
			VariableNameProperty("validateBI"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Validate BI
// -----------------------------------------------------------------------------

func ExecuteValidateBI(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	rawBI, _ := template.Render(getString(params.Data, "bi", ""), params.Context)
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", defaultAngolaAPIBaseURL), params.Context)
	varName := getString(params.Data, "variableName", "validateBI")

	cleanBI := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(rawBI), " ", ""))
	if cleanBI == "" {
		return nil, fmt.Errorf("o número do BI é obrigatório")
	}

	matches := biRegex.FindStringSubmatch(cleanBI)
	isValidFormat := len(matches) == 4

	provinceCode := ""
	provinceName := "Desconhecida"
	if isValidFormat {
		provinceCode = matches[2]
		if name, ok := provinceCodeMap[provinceCode]; ok {
			provinceName = name
		}
	}

	resultMap := map[string]any{
		"isValid":      isValidFormat,
		"bi":           cleanBI,
		"provinceCode": provinceCode,
		"province":     provinceName,
		"format":       "000000000XX000",
	}

	// Tenta enriquecer com a API remota se disponível
	path := fmt.Sprintf("/validate/bi/%s", cleanBI)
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
