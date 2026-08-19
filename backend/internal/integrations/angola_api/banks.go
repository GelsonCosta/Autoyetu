package angola_api

import (
	"context"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Commercial Banks
// -----------------------------------------------------------------------------

func GetBanksDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ANGOLA_API_GET_BANKS",
		DisplayName:    "Angola API: Bancos Comerciais",
		Description:    "Lista os bancos comerciais registados em Angola com códigos bancários, SWIFT e informações institucionais.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "angola_api",
		GroupID:        "angola_finance",
		Tags:           []string{"angola", "bancos", "bai", "bfa", "bic", "bpc", "finanças", "swift", "iban"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Filtrar por Nome/Código (Opcional)",
				Name:        "search",
				Type:        "string",
				Placeholder: "ex: BAI, BFA, 0040...",
				Description: "Filtre por nome, sigla ou código do banco.",
			},
			OptionalBaseURLProperty,
			VariableNameProperty("banks"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Commercial Banks
// -----------------------------------------------------------------------------

func ExecuteBanks(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	searchQuery, _ := template.Render(getString(params.Data, "search", ""), params.Context)
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", defaultAngolaAPIBaseURL), params.Context)
	varName := getString(params.Data, "variableName", "banks")

	cleanSearch := strings.ToUpper(strings.TrimSpace(searchQuery))

	fallbackBanks := []map[string]any{
		{"code": "0040", "sigla": "BAI", "name": "Banco Angolano de Investimentos", "swift": "BAINLUAI"},
		{"code": "0006", "sigla": "BFA", "name": "Banco de Fomento Angola", "swift": "BFAGLUAI"},
		{"code": "0051", "sigla": "BIC", "name": "Banco BIC Angola", "swift": "BPCIATLU"},
		{"code": "0010", "sigla": "BPC", "name": "Banco de Poupança e Crédito", "swift": "BPCLATLU"},
		{"code": "0055", "sigla": "ATLANTICO", "name": "Banco Millennium Atlântico", "swift": "BMAOATLU"},
		{"code": "0044", "sigla": "SOL", "name": "Banco Sol", "swift": "BSOLATLU"},
		{"code": "0054", "sigla": "SBA", "name": "Standard Bank Angola", "swift": "SBICLUAI"},
		{"code": "0047", "sigla": "KEVE", "name": "Banco Keve", "swift": "BKEVATLU"},
		{"code": "0058", "sigla": "BCI", "name": "Banco de Comércio e Indústria", "swift": "BCIDATLU"},
		{"code": "0060", "sigla": "VTB", "name": "Banco VTB África", "swift": "VTBLATLU"},
		{"code": "0063", "sigla": "BNI", "name": "Banco de Negócios Internacional", "swift": "BNIOATLU"},
		{"code": "0064", "sigla": "BISTP", "name": "Banco Internacional de São Tomé e Príncipe (Angola)", "swift": "BISTATLU"},
		{"code": "0067", "sigla": "BIR", "name": "Banco de Investimento Rural", "swift": "BIRAATLU"},
		{"code": "0069", "sigla": "YETU", "name": "Banco Yetu", "swift": "BYETATLU"},
	}

	banksList := fallbackBanks

	// Tenta buscar dados atualizados da API
	respBytes, statusCode, err := angolaAPIRequest(ctx, baseURL, "GET", "/finance/banks", nil, nil)
	if err == nil && statusCode == 200 {
		var apiResp []map[string]any
		if json.Unmarshal(respBytes, &apiResp) == nil && len(apiResp) > 0 {
			banksList = apiResp
		}
	}

	var filtered []map[string]any
	if cleanSearch != "" {
		for _, b := range banksList {
			name, _ := b["name"].(string)
			sigla, _ := b["sigla"].(string)
			code, _ := b["code"].(string)
			if strings.Contains(strings.ToUpper(name), cleanSearch) ||
				strings.Contains(strings.ToUpper(sigla), cleanSearch) ||
				strings.Contains(code, cleanSearch) {
				filtered = append(filtered, b)
			}
		}
	} else {
		filtered = banksList
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"total": len(filtered),
			"banks": filtered,
		},
	}, nil
}
