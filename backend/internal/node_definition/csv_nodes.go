package node_definition

// ─── CSV NODES ────────────────────────────────────────────────────────────────
//
// Conversão entre CSV e objetos JSON. O CSV continua a ser o formato de troca
// mais comum em Angola e Moçambique fora das APIs: extratos bancários, exportações
// do Excel e do Google Sheets, listagens de ERP e os ficheiros que os clientes
// enviam por email. Sem estes nós, qualquer um desses casos obriga a um nó Code.
//
//	with header                     without header
//	nome,valor                      Ana,10
//	Ana,10                          Rui,20
//	  → rows: [{nome:"Ana", ...}]     → rows: [["Ana","10"], ...]
//
// O BOM UTF-8 que o Excel escreve no início do ficheiro é descartado: sem isso o
// primeiro cabeçalho ficaria com ele colado e "{{ $json.csv.rows[0].nome }}" nunca
// resolveria — uma falha silenciosa difícil de diagnosticar.

const (
	csvRootCategoryID = "data_transformation"
	csvIntegrationID  = "csv_ops"
	csvGroupID        = "csv_actions"
)

// ─── CSV_PARSE ────────────────────────────────────────────────────────────────

var CSVParseDescriptor = NodeDescriptor{
	Type:           "CSV_PARSE",
	DisplayName:    "Parse CSV",
	Description:    "Interpreta texto CSV num array de linhas. Com cabeçalho, cada linha vira um objeto chave→valor; sem cabeçalho, cada linha vira um array de strings. Suporta aspas, delimitadores dentro de campos e mudanças de linha dentro de campos. O BOM UTF-8 do início do documento é descartado, para que o primeiro cabeçalho não fique com ele colado. Todas as linhas têm de ter o mesmo número de campos: uma linha torta é um erro, não é descartada em silêncio.",
	Icon:           "table",
	Category:       "transform",
	RootCategoryID: csvRootCategoryID,
	IntegrationID:  csvIntegrationID,
	GroupID:        csvGroupID,
	Tags:           []string{"csv", "parse", "tabela", "excel", "sheets", "converter", "linhas", "extrato"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "CSV",
			Name:        "value",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 5},
			Required:    true,
			Placeholder: "e.g. {{ $json.httpResponse.data }}",
			Description: "Texto CSV a interpretar. Aceita expressões e templates, ou seja, pode vir do corpo de uma resposta HTTP ou de um ficheiro lido antes. Se já vier como array de objetos, não uses este nó.",
		},
		{
			DisplayName: "Delimiter",
			Name:        "delimiter",
			Type:        "string",
			Default:     ",",
			Placeholder: "e.g. ; ou \\t",
			Description: "Caractere que separa os campos. Em Portugal e nos países lusófonos o Excel escreve ponto e vírgula; para tabulações escreve \\t (também aceita a palavra tab).",
		},
		{
			DisplayName: "First Row is Header",
			Name:        "hasHeader",
			Type:        "boolean",
			Default:     true,
			Description: "Quando ligado, a primeira linha dá os nomes dos campos e cada linha seguinte vira um objeto. Quando desligado, não há nomes e cada linha vira um array de strings.",
		},
		variableNameProperty("csv", "rows"),
	},
}

// ─── CSV_BUILD ────────────────────────────────────────────────────────────────

var CSVBuildDescriptor = NodeDescriptor{
	Type:           "CSV_BUILD",
	DisplayName:    "Build CSV",
	Description:    "Converte um array de objetos num documento CSV, pronto para gravar num ficheiro ou enviar como anexo. As colunas são as indicadas em Columns ou, se esse campo ficar vazio, todas as chaves encontradas nas linhas por ordem alfabética — a ordem é fixa para que o mesmo conjunto de dados produza sempre o mesmo documento. Os valores que contenham o delimitador, aspas ou mudanças de linha são escritos entre aspas, como o formato exige.",
	Icon:           "file-spreadsheet",
	Category:       "transform",
	RootCategoryID: csvRootCategoryID,
	IntegrationID:  csvIntegrationID,
	GroupID:        csvGroupID,
	Tags:           []string{"csv", "build", "gerar", "tabela", "excel", "exportar", "anexo", "converter"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Input Path",
			Name:        "inputPath",
			Type:        "string",
			Required:    true,
			Placeholder: "e.g. api.httpResponse.data",
			Description: "Caminho do array a converter, dentro do contexto do workflow (sem chavetas). Um único objeto é tratado como uma linha só.",
		},
		{
			DisplayName: "Delimiter",
			Name:        "delimiter",
			Type:        "string",
			Default:     ",",
			Placeholder: "e.g. ; ou \\t",
			Description: "Caractere que separa os campos. Escreve \\t (ou tab) para separar por tabulações.",
		},
		{
			DisplayName: "Include Header",
			Name:        "includeHeader",
			Type:        "boolean",
			Default:     true,
			Description: "Escreve a primeira linha com os nomes das colunas. Desliga-o para ficheiros que vão ser lidos por posição.",
		},
		{
			DisplayName: "Columns (optional)",
			Name:        "columns",
			Type:        "string",
			Placeholder: "e.g. nif,nome,total",
			Description: "Lista de colunas a escrever, separadas por vírgulas, pela ordem indicada. Se ficar vazia, escrevem-se todas as chaves que apareçam nas linhas, por ordem alfabética. Chaves das linhas que não estejam nesta lista são ignoradas.",
		},
		variableNameProperty("csv", "csv"),
	},
}
