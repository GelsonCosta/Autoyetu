package executors

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/go-pdf/fpdf"
	json "github.com/goccy/go-json"
)

// ─── PDF_GENERATE ─────────────────────────────────────────────────────────────
//
// Desenha um documento A4 com cabeçalho, texto corrido e tabela, e publica-o em
// $binary com a mesma forma que uma resposta HTTP binária: o ficheiro vai para o
// storage e o contexto transporta apenas os metadados, para que um documento
// grande não ande a ser copiado de nó em nó.
//
// As medidas estão em milímetros, a unidade com que o documento é criado.

const (
	pdfPageMargin   = 15.0 // margem esquerda, de topo e direita
	pdfBottomMargin = 18.0 // espaço reservado no fundo antes de mudar de página
	pdfRowHeight    = 7.0  // altura de uma linha da tabela
	pdfCellPadding  = 1.5  // folga entre o texto e a borda da célula
	pdfEllipsis     = "…"  // marca o texto cortado por não caber na coluna
)

// PDFGenerateExecutor gera o PDF descrito pelos campos do nó e guarda-o no storage.
func PDFGenerateExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	doc := pdfDocument{
		title:    strings.TrimSpace(renderNodeString(params.Data, "title", params.Context)),
		subtitle: strings.TrimSpace(renderNodeString(params.Data, "subtitle", params.Context)),
		text:     renderNodeString(params.Data, "text", params.Context),
	}

	tablePath := strings.TrimSpace(maputil.GetString(params.Data, "tablePath", ""))
	rows, err := pdfResolveRows(params.Context, tablePath)
	if err != nil {
		return nil, err
	}
	doc.rows = rows

	// Um PDF sem uma única palavra é sempre engano de configuração. Falhamos aqui,
	// onde a causa é visível, em vez de entregar ao destinatário uma folha em
	// branco que ninguém consegue explicar.
	if doc.title == "" && doc.subtitle == "" && strings.TrimSpace(doc.text) == "" && len(doc.rows) == 0 {
		return nil, fmt.Errorf("o PDF não tem conteúdo: preenche o título, o texto ou um caminho de tabela com pelo menos uma linha")
	}

	doc.columns = pdfResolveColumns(maputil.GetString(params.Data, "columns", ""), doc.rows)
	if len(doc.rows) > 0 && len(doc.columns) == 0 {
		return nil, fmt.Errorf("não consegui determinar as colunas da tabela em %q: indica a lista de colunas ou usa um array de objetos", tablePath)
	}

	doc.fileName = pdfFileName(renderNodeString(params.Data, "fileName", params.Context))

	orientation, err := pdfOrientation(maputil.GetString(params.Data, "orientation", "P"))
	if err != nil {
		return nil, err
	}
	doc.orientation = orientation

	buf, pages, err := pdfRender(doc)
	if err != nil {
		return nil, err
	}

	execID := maputil.GetString(params.Context, "__executionId", "exec_direct")
	binObj, err := storage.SaveStream(ctx, execID, doc.fileName, "application/pdf", bytes.NewReader(buf.Bytes()))
	if err != nil {
		return nil, fmt.Errorf("falha ao guardar o PDF no storage: %w", err)
	}

	propName := strings.TrimSpace(maputil.GetString(params.Data, "binaryPropertyName", "data"))
	if propName == "" {
		propName = "data"
	}

	varName := maputil.GetString(params.Data, "variableName", "pdf")
	if varName == "" {
		varName = "pdf"
	}

	result := setPathInContext(map[string]any{}, varName, map[string]any{
		"fileName": binObj.FileName,
		"fileSize": binObj.FileSize,
		"pages":    pages,
	})
	// O binário publica-se na raiz do contexto, tal como no nó de HTTP: é de lá
	// que os nós que enviam ficheiros o vão buscar.
	result["$binary"] = map[string]any{propName: binObj}

	return result, nil
}

// pdfDocument reúne o conteúdo já resolvido que vai ser desenhado.
type pdfDocument struct {
	title       string
	subtitle    string
	text        string
	columns     []string
	rows        []any
	fileName    string
	orientation string
}

// pdfResolveRows lê o array de linhas da tabela a partir do caminho indicado.
func pdfResolveRows(ctx orchestrator.WorkflowContext, path string) ([]any, error) {
	if path == "" {
		return nil, nil
	}

	value := getValueByPath(ctx, path)
	if value == nil {
		return nil, fmt.Errorf("não encontrei nada em %q no contexto do workflow", path)
	}

	// Um caminho pode devolver o array já em texto (uma resposta HTTP lida como
	// texto, por exemplo). Nesse caso interpretamo-lo antes de desenhar.
	if asString, ok := value.(string); ok {
		var decoded []any
		if err := json.Unmarshal([]byte(asString), &decoded); err != nil {
			return nil, fmt.Errorf("o valor em %q é texto e não é um array JSON: %w", path, err)
		}
		value = decoded
	}

	switch typed := value.(type) {
	case []any:
		return typed, nil
	case []map[string]any:
		rows := make([]any, len(typed))
		for i, row := range typed {
			rows[i] = row
		}
		return rows, nil
	default:
		return nil, fmt.Errorf("o valor em %q não é um array de objetos (veio %T)", path, value)
	}
}

// pdfResolveColumns decide as colunas da tabela e por que ordem aparecem. Sem
// lista explícita, usa as chaves de todas as linhas: a iteração de um mapa em Go
// é aleatória, e sem as ordenar o mesmo array produzia tabelas diferentes a cada
// execução — o que estraga qualquer comparação ou reenvio do documento.
func pdfResolveColumns(explicit string, rows []any) []string {
	if columns := pdfSplitList(explicit); len(columns) > 0 {
		return columns
	}

	seen := make(map[string]bool)
	columns := make([]string, 0, 8)
	for _, row := range rows {
		asMap, ok := row.(map[string]any)
		if !ok {
			continue
		}
		for key := range asMap {
			if seen[key] {
				continue
			}
			seen[key] = true
			columns = append(columns, key)
		}
	}
	sort.Strings(columns)

	return columns
}

// pdfSplitList separa uma lista por vírgulas, descartando espaços e entradas vazias.
func pdfSplitList(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// pdfFileName normaliza o nome do ficheiro, garantindo a extensão .pdf.
func pdfFileName(raw string) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		name = "documento.pdf"
	}

	// O nome acaba num cabeçalho Content-Disposition quando o ficheiro é
	// devolvido por um webhook: separadores de caminho e caracteres de controlo
	// não podem passar daqui.
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		name = "documento.pdf"
	}

	// A extensão é o que o BinaryObject usa para classificar o ficheiro guardado.
	if !strings.EqualFold(filepath.Ext(name), ".pdf") {
		name += ".pdf"
	}

	return name
}

// pdfOrientation valida a orientação da página. Um valor desconhecido é um erro
// em vez de um retrato silencioso: um "lanscape" mal escrito daria um documento
// virado ao contrário sem que nada o dissesse.
func pdfOrientation(raw string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "", "P":
		return "P", nil
	case "L":
		return "L", nil
	default:
		return "", fmt.Errorf("orientação %q não suportada: usa \"P\" (retrato) ou \"L\" (paisagem)", raw)
	}
}

// pdfRender desenha o documento e devolve os bytes prontos a guardar e o número
// de páginas escritas.
func pdfRender(doc pdfDocument) (*bytes.Buffer, int, error) {
	pdf := fpdf.New(doc.orientation, "mm", "A4", "")
	pdf.SetMargins(pdfPageMargin, pdfPageMargin, pdfPageMargin)
	pdf.SetAutoPageBreak(true, pdfBottomMargin)
	if doc.title != "" {
		pdf.SetTitle(doc.title, true)
	}

	// As fontes de base do PDF são cp1252: um "ã" em UTF-8 são dois bytes e
	// sairia impresso como dois caracteres. O tradutor do fpdf converte o texto
	// para a codepage antes de o escrevermos, e o que não existir na cp1252 sai
	// como ponto em vez de lixo.
	encode := pdf.UnicodeTranslatorFromDescriptor("cp1252")

	pdf.AddPage()
	pdfDrawHeader(pdf, encode, doc.title, doc.subtitle)
	pdfDrawText(pdf, encode, doc.text)

	if len(doc.columns) > 0 && len(doc.rows) > 0 {
		pdfDrawTable(pdf, encode, doc.columns, doc.rows)
	}

	if err := pdf.Error(); err != nil {
		return nil, 0, fmt.Errorf("falha ao gerar o PDF: %w", err)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, 0, fmt.Errorf("falha ao escrever o PDF: %w", err)
	}

	return &buf, pdf.PageNo(), nil
}

// pdfDrawHeader escreve o título e o subtítulo, centrados, e separa-os do resto
// com uma linha.
func pdfDrawHeader(pdf *fpdf.Fpdf, encode func(string) string, title, subtitle string) {
	if title == "" && subtitle == "" {
		return
	}

	if title != "" {
		pdf.SetFont("Helvetica", "B", 18)
		pdf.SetTextColor(17, 24, 39)
		pdf.MultiCell(0, 9, encode(title), "", "C", false)
	}
	if subtitle != "" {
		pdf.SetFont("Helvetica", "I", 12)
		pdf.SetTextColor(90, 98, 110)
		pdf.MultiCell(0, 6.5, encode(subtitle), "", "C", false)
	}

	width, _ := pdf.GetPageSize()
	y := pdf.GetY() + 2
	pdf.SetDrawColor(210, 214, 220)
	pdf.Line(pdfPageMargin, y, width-pdfPageMargin, y)
	pdf.SetY(y + 3)
}

// pdfDrawText escreve os parágrafos, um por linha do campo de texto.
func pdfDrawText(pdf *fpdf.Fpdf, encode func(string) string, text string) {
	pdf.SetFont("Helvetica", "", 11)
	pdf.SetTextColor(31, 41, 55)

	wrote := false
	for _, paragraph := range strings.Split(text, "\n") {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		if wrote {
			pdf.Ln(2)
		}
		// Largura 0 = até à margem direita; a linha quebra sozinha.
		pdf.MultiCell(0, 5.5, encode(paragraph), "", "L", false)
		wrote = true
	}

	if wrote {
		pdf.Ln(2)
	}
}

// pdfDrawTable desenha a tabela com larguras iguais por coluna. Quando uma linha
// não cabe na página, passa à seguinte e repete o cabeçalho, para que uma tabela
// de várias páginas se continue a ler.
func pdfDrawTable(pdf *fpdf.Fpdf, encode func(string) string, columns []string, rows []any) {
	width, height := pdf.GetPageSize()
	columnWidth := (width - 2*pdfPageMargin) / float64(len(columns))

	pdf.Ln(2)
	pdfDrawTableHeader(pdf, encode, columns, columnWidth)

	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(31, 41, 55)
	for _, row := range rows {
		// A mesma condição com que o fpdf muda de página: mudamos nós primeiro
		// para podermos repetir o cabeçalho.
		if pdf.GetY()+pdfRowHeight > height-pdfBottomMargin {
			pdf.AddPage()
			pdfDrawTableHeader(pdf, encode, columns, columnWidth)
			pdf.SetFont("Helvetica", "", 10)
			pdf.SetTextColor(31, 41, 55)
		}

		asMap, _ := row.(map[string]any)
		for _, column := range columns {
			cell := pdfCellText(pdf, encode, pdfCellValue(asMap, column), columnWidth)
			pdf.CellFormat(columnWidth, pdfRowHeight, cell, "1", 0, "L", false, 0, "")
		}
		pdf.Ln(-1)
	}
}

// pdfDrawTableHeader escreve a linha com os nomes das colunas.
func pdfDrawTableHeader(pdf *fpdf.Fpdf, encode func(string) string, columns []string, columnWidth float64) {
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetTextColor(31, 41, 55)
	pdf.SetFillColor(240, 242, 245)
	for _, column := range columns {
		cell := pdfCellText(pdf, encode, column, columnWidth)
		pdf.CellFormat(columnWidth, pdfRowHeight, cell, "1", 0, "L", true, 0, "")
	}
	pdf.Ln(-1)
}

// pdfCellValue lê o valor de uma coluna. Objetos e arrays aninhados são
// serializados em JSON: a impressão nativa de um mapa ("map[id:1]") não é texto
// que se possa entregar a um cliente.
func pdfCellValue(row map[string]any, column string) string {
	if row == nil {
		return ""
	}

	value := row[column]
	switch value.(type) {
	case map[string]any, []any:
		if encoded, err := json.Marshal(value); err == nil {
			return string(encoded)
		}
	}

	return scalarToString(value)
}

// pdfCellText corta o texto à largura da célula, com reticências, para que uma
// descrição longa não empurre as colunas nem saia da página. A medida é feita
// sobre o texto já convertido para cp1252, que é o que o fpdf realmente mede.
func pdfCellText(pdf *fpdf.Fpdf, encode func(string) string, text string, columnWidth float64) string {
	available := columnWidth - 2*pdfCellPadding
	encoded := encode(text)
	if available <= 0 || pdf.GetStringWidth(encoded) <= available {
		return encoded
	}

	// As reticências contam para a largura: só se aproveita o que sobra delas.
	suffix := encode(pdfEllipsis)
	budget := available - pdf.GetStringWidth(suffix)
	if budget <= 0 {
		return suffix
	}

	// A conversão produz exatamente um byte por carácter, portanto o corte pode
	// ser feito em bytes. A pesquisa binária evita medir todos os prefixos de um
	// texto com milhares de caracteres.
	low, high := 0, len(encoded)
	for low < high {
		mid := (low + high + 1) / 2
		if pdf.GetStringWidth(encoded[:mid]) <= budget {
			low = mid
		} else {
			high = mid - 1
		}
	}

	return strings.TrimRight(encoded[:low], " ") + suffix
}
