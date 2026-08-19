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
// Descriptors for Geography (Provinces & Municipalities)
// -----------------------------------------------------------------------------

func GetProvincesDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ANGOLA_API_GET_PROVINCES",
		DisplayName:    "Angola API: Províncias & Divisão Territorial",
		Description:    "Lista todas as províncias de Angola com suas capitais, áreas e dados territoriais.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "angola_api",
		GroupID:        "angola_geography",
		Tags:           []string{"angola", "províncias", "geografia", "território", "luanda", "benguela", "huambo"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Província Específica (Opcional)",
				Name:        "province",
				Type:        "string",
				Placeholder: "ex: Luanda, Benguela, Huambo...",
				Description: "Deixe em branco para obter todas as 18 províncias.",
			},
			OptionalBaseURLProperty,
			VariableNameProperty("provinces"),
		},
	}
}

func GetMunicipalitiesDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "ANGOLA_API_GET_MUNICIPALITIES",
		DisplayName:    "Angola API: Municípios & Comunas",
		Description:    "Lista os municípios e comunas de uma província específica de Angola.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "angola_api",
		GroupID:        "angola_geography",
		Tags:           []string{"angola", "municípios", "comunas", "geografia", "cidades", "localidades"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Província",
				Name:        "province",
				Type:        "string",
				Required:    true,
				Placeholder: "ex: Luanda, Benguela, Huíla...",
				Description: "Nome ou código da província para listar os municípios.",
			},
			OptionalBaseURLProperty,
			VariableNameProperty("municipalities"),
		},
	}
}

// -----------------------------------------------------------------------------
// Base de dados das 18 Províncias e Municípios de Angola
// -----------------------------------------------------------------------------

var provincesData = []map[string]any{
	{"name": "Bengo", "code": "BO", "capital": "Caxito", "municipalities": []string{"Ambriz", "Bula Atumba", "Dande", "Dembos", "Nambuangongo", "Pango Aluquém"}},
	{"name": "Benguela", "code": "BG", "capital": "Benguela", "municipalities": []string{"Baía Farta", "Balombo", "Benguela", "Bocoio", "Caimbambo", "Catumbela", "Chongoroi", "Cubal", "Ganda", "Lobito"}},
	{"name": "Bié", "code": "BI", "capital": "Cuíto", "municipalities": []string{"Andulo", "Camacupa", "Catabola", "Chinguar", "Chitembo", "Cuemba", "Cunhinga", "Cuíto", "Nharea"}},
	{"name": "Cabinda", "code": "CA", "capital": "Cabinda", "municipalities": []string{"Belize", "Buco-Zau", "Cabinda", "Cacongo"}},
	{"name": "Cuando Cubango", "code": "CC", "capital": "Menongue", "municipalities": []string{"Calai", "Cuangar", "Cuchi", "Cuito Cuanavale", "Dirico", "Mavinga", "Menongue", "Nancova", "Rivungo"}},
	{"name": "Cuanza Norte", "code": "CN", "capital": "N'dalatando", "municipalities": []string{"Ambaca", "Banga", "Bolongongo", "Cambambe", "Cazengo", "Golungo Alto", "Gonguembo", "Lucala", "Quiculungo", "Samba Caju"}},
	{"name": "Cuanza Sul", "code": "CS", "capital": "Sumbe", "municipalities": []string{"Amboim", "Cassongue", "Cela", "Conda", "Ebo", "Libolo", "Mussende", "Porto Amboim", "Quibala", "Quilenda", "Seles", "Sumbe"}},
	{"name": "Cunene", "code": "CU", "capital": "Ondjiva", "municipalities": []string{"Cahama", "Cuanhama", "Curoca", "Cuvelai", "Namacunde", "Ombadja"}},
	{"name": "Huambo", "code": "HA", "capital": "Huambo", "municipalities": []string{"Bailundo", "Caála", "Catchiungo", "Ecunha", "Huambo", "Londuimbali", "Longonjo", "Mungo", "Tchicala Tcholohanga", "Tchinjenje", "Ucuma"}},
	{"name": "Huíla", "code": "HL", "capital": "Lubango", "municipalities": []string{"Caconda", "Cacula", "Caluquembe", "Chiange", "Chibia", "Chicomba", "Chipindo", "Cuvango", "Humpata", "Jamba", "Lubango", "Matala", "Quilengues", "Quipungo"}},
	{"name": "Luanda", "code": "LA", "capital": "Luanda", "municipalities": []string{"Belas", "Cacuaco", "Cazenga", "Icolo e Bengo", "Luanda", "Kilamba Kiaxi", "Quissama", "Talatona", "Viana"}},
	{"name": "Lunda Norte", "code": "LN", "capital": "Dundo", "municipalities": []string{"Cambulo", "Capenda-Camulemba", "Caungula", "Chitato", "Cuango", "Cuílo", "Lóvua", "Lubalo", "Lucapa", "Xá-Muteba"}},
	{"name": "Lunda Sul", "code": "LS", "capital": "Saurimo", "municipalities": []string{"Cacolo", "Dala", "Muconda", "Saurimo"}},
	{"name": "Malanje", "code": "MA", "capital": "Malanje", "municipalities": []string{"Cacuso", "Calandula", "Cambundi-Catembo", "Cangandala", "Caombo", "Cuaba Nzogo", "Cunda-Dia-Baze", "Luquembo", "Malanje", "Marimba", "Massango", "Mucari", "Quela", "Quirima"}},
	{"name": "Moxico", "code": "MO", "capital": "Luena", "municipalities": []string{"Alto Zambeze", "Bundas", "Camanongue", "Léua", "Luacano", "Luau", "Luchazes", "Cameia", "Moxico"}},
	{"name": "Namibe", "code": "NA", "capital": "Moçâmedes", "municipalities": []string{"Bibala", "Camucuio", "Moçâmedes", "Tômbwa", "Virei"}},
	{"name": "Uíge", "code": "UE", "capital": "Uíge", "municipalities": []string{"Alto Cauale", "Ambuíla", "Bembe", "Buengas", "Bungo", "Damba", "Milunga", "Mucaba", "Negage", "Puri", "Quimbele", "Quitexe", "Sanza Pombo", "Songo", "Uíge", "Zombo"}},
	{"name": "Zaire", "code": "ZA", "capital": "M'banza Kongo", "municipalities": []string{"Cuimba", "M'banza Kongo", "Noqui", "N'zeto", "Soyo", "Tomboco"}},
}

// -----------------------------------------------------------------------------
// Executors
// -----------------------------------------------------------------------------

func ExecuteProvinces(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	provinceFilter, _ := template.Render(getString(params.Data, "province", ""), params.Context)
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", defaultAngolaAPIBaseURL), params.Context)
	varName := getString(params.Data, "variableName", "provinces")

	cleanFilter := strings.ToUpper(strings.TrimSpace(provinceFilter))
	list := provincesData

	// Tenta buscar dados atualizados da API
	respBytes, statusCode, err := angolaAPIRequest(ctx, baseURL, "GET", "/geography/provinces", nil, nil)
	if err == nil && statusCode == 200 {
		var apiResp []map[string]any
		if json.Unmarshal(respBytes, &apiResp) == nil && len(apiResp) > 0 {
			list = apiResp
		}
	}

	if cleanFilter != "" {
		for _, p := range list {
			name, _ := p["name"].(string)
			code, _ := p["code"].(string)
			if strings.EqualFold(name, cleanFilter) || strings.EqualFold(code, cleanFilter) {
				return orchestrator.WorkflowContext{
					varName: p,
				}, nil
			}
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"total":     len(list),
			"provinces": list,
		},
	}, nil
}

func ExecuteMunicipalities(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	province, _ := template.Render(getString(params.Data, "province", ""), params.Context)
	varName := getString(params.Data, "variableName", "municipalities")

	cleanProv := strings.TrimSpace(province)
	if cleanProv == "" {
		return nil, fmt.Errorf("o nome da província é obrigatório")
	}

	for _, p := range provincesData {
		name, _ := p["name"].(string)
		code, _ := p["code"].(string)
		if strings.EqualFold(name, cleanProv) || strings.EqualFold(code, cleanProv) {
			return orchestrator.WorkflowContext{
				varName: map[string]any{
					"province":       name,
					"code":           code,
					"capital":        p["capital"],
					"total":          len(p["municipalities"].([]string)),
					"municipalities": p["municipalities"],
				},
			}, nil
		}
	}

	return nil, fmt.Errorf("província '%s' não encontrada na base de dados de Angola", province)
}
