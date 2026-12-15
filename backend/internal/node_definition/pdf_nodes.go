package node_definition

// ─── PDF NODES ────────────────────────────────────────────────────────────────
//
// Geração de documentos PDF nativa. O github.com/go-pdf/fpdf escreve o PDF em Go
// puro — sem browser, sem binários externos e sem chamada a um serviço de
// conversão — o que era o único caminho possível para o documento que acompanha
// um processo: a fatura que segue por email depois do pagamento, o recibo
// devolvido num webhook, o relatório do fecho do dia.
//
// O documento é escrito no storage e publicado em $binary com a mesma forma que
// uma resposta HTTP binária, para que os nós que enviam ficheiros o consumam sem
// passos intermédios.

const (
	pdfRootCategoryID = "data_transformation"
	pdfIntegrationID  = "pdf_ops"
	pdfGroupID        = "pdf_actions"
)

// ─── PDF_GENERATE ─────────────────────────────────────────────────────────────

var PDFGenerateDescriptor = NodeDescriptor{
	Type:           "PDF_GENERATE",
	DisplayName:    "Gerar PDF",
	Description:    "Compõe um documento A4 com título, parágrafos de texto e uma tabela a partir de um array do contexto, e guarda-o como ficheiro PDF. O resultado fica em $binary, pronto para ser anexado a um email ou devolvido num webhook. Sem conteúdo nenhum o nó falha, para que ninguém receba uma folha em branco sem explicação.",
	Icon:           "file-text",
	Category:       "transform",
	RootCategoryID: pdfRootCategoryID,
	IntegrationID:  pdfIntegrationID,
	GroupID:        pdfGroupID,
	Tags:           []string{"pdf", "documento", "relatório", "fatura", "recibo", "gerar", "ficheiro", "tabela"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Título",
			Name:        "title",
			Type:        "string",
			Placeholder: "e.g. {{ $json.empresa }} — Fatura {{ $json.numero }}",
			Description: "Cabeçalho do documento, centrado e a negrito. Aceita templates ({{ $json.campo }}). Deixa-o vazio para não escrever título.",
		},
		{
			DisplayName: "Subtítulo",
			Name:        "subtitle",
			Type:        "string",
			Placeholder: "e.g. Período de {{ $json.mes }}/{{ $json.ano }}",
			Description: "Linha por baixo do título, em itálico e mais pequena. Serve para a data, o número do documento ou o nome do cliente. Aceita templates.",
		},
		{
			DisplayName: "Texto",
			Name:        "text",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 5},
			Placeholder: "e.g. {{ $json.mensagem }}",
			Description: "Parágrafos de texto corrido, um por linha; as linhas em branco são ignoradas e as linhas longas quebram automaticamente. Aceita templates.",
		},
		{
			DisplayName: "Caminho da Tabela",
			Name:        "tablePath",
			Type:        "string",
			Placeholder: "e.g. fatura.linhas",
			Description: "Caminho do array a escrever como tabela, dentro do contexto do workflow (sem chavetas). Cada objeto do array é uma linha e as suas chaves são as colunas.",
		},
		{
			DisplayName: "Colunas",
			Name:        "columns",
			Type:        "string",
			Placeholder: "e.g. descricao, quantidade, preco, total",
			Description: "Nomes das colunas, separados por vírgulas, pela ordem em que devem aparecer. Se ficar vazio, são usadas todas as chaves das linhas ordenadas alfabeticamente, para que o mesmo array produza sempre a mesma tabela.",
		},
		{
			DisplayName: "Nome do Ficheiro",
			Name:        "fileName",
			Type:        "string",
			Default:     "documento.pdf",
			Placeholder: "e.g. fatura-FT-2026-1.pdf",
			Description: "Nome com que o ficheiro fica guardado e aparece no $binary. A extensão .pdf é acrescentada se faltar. Aceita templates.",
		},
		{
			DisplayName: "Orientação",
			Name:        "orientation",
			Type:        "options",
			Default:     "P",
			Options: []OptionValue{
				{Name: "Retrato", Value: "P"},
				{Name: "Paisagem", Value: "L"},
			},
			Description: "Paisagem dá mais largura à tabela; usa-a quando tiveres muitas colunas. O papel é sempre A4.",
		},
		variableNameProperty("pdf", "fileName"),
	},
}
