package node_definition

// ─── EXCEL (XLSX) NODES ───────────────────────────────────────────────────────
//
// Leitura e escrita de planilhas Excel, sem passar pelo nó Code. Em Angola, o
// Excel é onde os dados de facto vivem: mapas de importação, listagens de
// faturas, controlos de tesouraria e os ficheiros que os clientes enviam por
// e-mail. Sem estes nós, qualquer importação obrigava a sair da plataforma.
//
// O contrato é o mesmo nos dois sentidos: uma linha é um objeto cujas chaves
// são os cabeçalhos, para que uma planilha entre no workflow como qualquer
// outro array de itens e um array de itens saia como planilha.
//
//	| nome | total |      [ { "nome": "Ana", "total": "15000" },
//	| Ana  | 15000 |  →     { "nome": "Rui", "total": "2500" } ]
//	| Rui  | 2500  |
//
// Os valores são lidos e escritos como texto. É a única forma de não perder
// zeros à esquerda: para o Excel, "0001234567" e 1234567 são o mesmo número, e
// é isso que arruína um NIF ou um número de conta bancária.

const (
	xlsxRootCategoryID = "data_transformation"
	xlsxIntegrationID  = "xlsx_ops"
	xlsxGroupID        = "xlsx_actions"
)

// ─── XLSX_READ ────────────────────────────────────────────────────────────────

var XLSXReadDescriptor = NodeDescriptor{
	Type:           "XLSX_READ",
	DisplayName:    "Ler Excel (XLSX)",
	Description:    "Lê uma planilha Excel (XLSX) e devolve as linhas como objetos. Com cabeçalho, cada linha vira um objeto chave→valor; sem cabeçalho, cada linha é um array posicional. Os valores saem sempre como texto, tal como o Excel os mostra, para não perder zeros à esquerda (NIF, conta bancária, código de artigo).",
	Icon:           "table",
	Category:       "transform",
	RootCategoryID: xlsxRootCategoryID,
	IntegrationID:  xlsxIntegrationID,
	GroupID:        xlsxGroupID,
	Tags:           []string{"excel", "xlsx", "planilha", "ler", "importar", "tabela", "folha de cálculo"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Origem do Ficheiro",
			Name:        "source",
			Type:        "options",
			Default:     "binary",
			Options: []OptionValue{
				{Name: "Binário do contexto ($binary)", Value: "binary"},
				{Name: "Base64 no contexto", Value: "path"},
			},
			Description: "De onde vem o ficheiro: do armazenamento de binários, onde os nós de download o deixam, ou de uma string Base64 guardada no contexto.",
		},
		{
			DisplayName:    "Propriedade do Binário",
			Name:           "binaryPropertyName",
			Type:           "string",
			Default:        "data",
			Placeholder:    "e.g. data",
			Description:    "Chave em $binary onde está o ficheiro (o nó HTTP grava em 'data' por omissão). Use {{ $binary }} para confirmar o nome.",
			DisplayOptions: &DisplayRule{Show: map[string][]any{"source": {"binary"}}},
		},
		{
			DisplayName:    "Caminho do Base64",
			Name:           "inputPath",
			Type:           "string",
			Placeholder:    "e.g. ficheiro.base64",
			Description:    "Caminho, no contexto do workflow, para a string Base64 com o conteúdo do ficheiro (sem chavetas).",
			DisplayOptions: &DisplayRule{Show: map[string][]any{"source": {"path"}}},
		},
		{
			DisplayName: "Folha",
			Name:        "sheet",
			Type:        "string",
			Placeholder: "e.g. Faturas",
			Description: "Nome da folha a ler. Deixar vazio lê a primeira folha do livro, que é o caso normal.",
		},
		{
			DisplayName: "Primeira Linha é Cabeçalho",
			Name:        "hasHeader",
			Type:        "boolean",
			Default:     true,
			Description: "Ligado, a primeira linha dá o nome às colunas e cada linha seguinte vira um objeto. Desligado, cada linha é um array posicional e 'headers' sai vazio.",
		},
		variableNameProperty("xlsx", "rows"),
	},
}

// ─── XLSX_BUILD ───────────────────────────────────────────────────────────────

var XLSXBuildDescriptor = NodeDescriptor{
	Type:           "XLSX_BUILD",
	DisplayName:    "Criar Excel (XLSX)",
	Description:    "Cria um ficheiro Excel (XLSX) a partir de um array de linhas e guarda-o em $binary, pronto a enviar por HTTP, e-mail ou webhook. Cada linha é um objeto (chave = coluna) ou um array posicional. Sem a lista de colunas, a ordem é alfabética, para que a mesma entrada produza sempre a mesma planilha.",
	Icon:           "table",
	Category:       "transform",
	RootCategoryID: xlsxRootCategoryID,
	IntegrationID:  xlsxIntegrationID,
	GroupID:        xlsxGroupID,
	Tags:           []string{"excel", "xlsx", "planilha", "criar", "gerar", "exportar", "tabela", "folha de cálculo"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Caminho das Linhas",
			Name:        "inputPath",
			Type:        "string",
			Required:    true,
			Placeholder: "e.g. itens",
			Description: "Caminho do array de linhas no contexto do workflow (sem chavetas). Cada linha pode ser um objeto com as colunas por nome ou um array posicional.",
		},
		{
			DisplayName: "Folha",
			Name:        "sheet",
			Type:        "string",
			Default:     "Sheet1",
			Placeholder: "e.g. Faturas",
			Description: "Nome da folha criada no livro.",
		},
		{
			DisplayName: "Escrever Cabeçalho",
			Name:        "includeHeader",
			Type:        "boolean",
			Default:     true,
			Description: "Escreve a primeira linha com os nomes das colunas. Desligue quando o destino já traz cabeçalho ou não o aceita.",
		},
		{
			DisplayName: "Colunas",
			Name:        "columns",
			Type:        "string",
			Placeholder: "e.g. nome,total,data",
			Description: "Ordem das colunas, separadas por vírgulas. Vazio usa todas as chaves das linhas por ordem alfabética — é o que garante que a mesma entrada produz sempre a mesma planilha.",
		},
		{
			DisplayName: "Nome do Ficheiro",
			Name:        "fileName",
			Type:        "string",
			Default:     "planilha.xlsx",
			Placeholder: "e.g. faturas-{{ $json.mes }}.xlsx",
			Description: "Nome do ficheiro guardado em $binary. Aceita expressões e templates.",
		},
		{
			DisplayName: "Propriedade do Binário",
			Name:        "binaryPropertyName",
			Type:        "string",
			Default:     "data",
			Placeholder: "e.g. data",
			Description: "Chave em $binary onde o ficheiro fica guardado, para os nós seguintes (HTTP, e-mail) o encontrarem.",
		},
		variableNameProperty("xlsx", "fileName"),
	},
}
