package executors

import (
	"bytes"
	"compress/zlib"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
)

// ─── AUXILIARES ───────────────────────────────────────────────────────────────

// pdfTestContext prepara um storage temporário e um contexto com id de execução,
// para que os ficheiros dos testes não se acumulem no storage real.
func pdfTestContext(t *testing.T) orchestrator.WorkflowContext {
	t.Helper()

	fs, err := storage.NewFilesystemAdapter(t.TempDir())
	if err != nil {
		t.Fatalf("não consegui preparar o storage de teste: %v", err)
	}
	storage.SetDefaultAdapter(fs)

	return orchestrator.WorkflowContext{"__executionId": "exec_pdf_test"}
}

// runPDF executa o nó e devolve o contexto completo, com o $binary incluído.
func runPDF(t *testing.T, data map[string]any, ctx orchestrator.WorkflowContext) orchestrator.WorkflowContext {
	t.Helper()

	if ctx == nil {
		ctx = pdfTestContext(t)
	}

	out, err := PDFGenerateExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "pdf-1",
		Context: ctx,
		Data:    data,
	})
	if err != nil {
		t.Fatalf("executor devolveu erro: %v", err)
	}
	return out
}

// pdfStoredBinary lê o binário publicado em $binary e os bytes que ficaram no
// storage, que é o que o destinatário vai receber.
func pdfStoredBinary(t *testing.T, out orchestrator.WorkflowContext, propName string) (storage.BinaryObject, []byte) {
	t.Helper()

	binMap, ok := out["$binary"].(map[string]any)
	if !ok {
		t.Fatalf("$binary ausente do contexto: %v", out)
	}
	raw, ok := binMap[propName]
	if !ok {
		t.Fatalf("$binary.%s ausente; propriedades: %v", propName, binMap)
	}
	obj, ok := raw.(storage.BinaryObject)
	if !ok {
		t.Fatalf("$binary.%s devia ser um storage.BinaryObject, veio %T", propName, raw)
	}

	stream, err := storage.ReadStream(context.Background(), obj.StoragePath)
	if err != nil {
		t.Fatalf("não consegui ler o ficheiro do storage: %v", err)
	}
	defer func() { _ = stream.Close() }()

	data, err := io.ReadAll(stream)
	if err != nil {
		t.Fatalf("não consegui ler o conteúdo do ficheiro: %v", err)
	}

	return obj, data
}

// pdfInflate descomprime um stream zlib do documento.
func pdfInflate(data []byte) ([]byte, error) {
	reader, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer func() { _ = reader.Close() }()

	return io.ReadAll(reader)
}

// pdfContentText devolve o texto dos content streams do PDF. O fpdf comprime os
// streams, portanto o texto não aparece em claro nos bytes do ficheiro: é aqui
// que se verifica o que foi desenhado e por que ordem.
func pdfContentText(t *testing.T, data []byte) string {
	t.Helper()

	var content strings.Builder
	rest := data
	for {
		start := bytes.Index(rest, []byte("\nstream\n"))
		if start < 0 {
			break
		}
		rest = rest[start+len("\nstream\n"):]

		end := bytes.Index(rest, []byte("\nendstream"))
		if end < 0 {
			break
		}
		raw := rest[:end]
		rest = rest[end:]

		inflated, err := pdfInflate(raw)
		if err != nil {
			// Stream de um recurso que não é texto.
			continue
		}
		content.Write(inflated)
		content.WriteString("\n")
	}

	if content.Len() == 0 {
		t.Fatal("não encontrei nenhum content stream legível no PDF")
	}
	return content.String()
}

// assertPDFOrder verifica que os textos aparecem no documento pela ordem
// indicada. O cabeçalho da tabela é escrito antes das linhas, portanto a
// primeira ocorrência de cada nome corresponde à posição da coluna.
func assertPDFOrder(t *testing.T, content string, parts ...string) {
	t.Helper()

	previousIndex := -1
	previousPart := ""
	for _, part := range parts {
		index := strings.Index(content, part)
		if index < 0 {
			t.Fatalf("%q não aparece no PDF:\n%s", part, content)
		}
		if index < previousIndex {
			t.Errorf("%q aparece antes de %q, fora da ordem pedida", part, previousPart)
		}
		previousIndex = index
		previousPart = part
	}
}

// ─── DOCUMENTO BÁSICO ─────────────────────────────────────────────────────────

func TestPDFGenerateProducesPDFFile(t *testing.T) {
	out := runPDF(t, map[string]any{
		"title": "Fatura FT 2026/1",
		"text":  "Servico prestado em janeiro.",
	}, nil)

	obj, data := pdfStoredBinary(t, out, "data")

	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		preview := data
		if len(preview) > 16 {
			preview = preview[:16]
		}
		t.Fatalf("o ficheiro guardado não é um PDF (primeiros bytes: %q)", preview)
	}
	if !bytes.Contains(data, []byte("%%EOF")) {
		t.Error("o ficheiro não termina como um PDF completo: falta o marcador EOF final")
	}
	if obj.FileName != "documento.pdf" {
		t.Errorf("nome por omissão errado: %q", obj.FileName)
	}
	if obj.MimeType != "application/pdf" {
		t.Errorf("mime errado: %q", obj.MimeType)
	}
	if obj.FileSize != int64(len(data)) {
		t.Errorf("tamanho anunciado %d, bytes lidos %d", obj.FileSize, len(data))
	}

	// O resultado publicado sob o nome da variável.
	pdfOut, ok := out["pdf"].(map[string]any)
	if !ok {
		t.Fatalf("esperava o resultado em 'pdf', veio %T", out["pdf"])
	}
	if pdfOut["fileName"] != "documento.pdf" {
		t.Errorf("fileName errado: %v", pdfOut["fileName"])
	}
	if size, ok := pdfOut["fileSize"].(int64); !ok || size != int64(len(data)) {
		t.Errorf("fileSize errado: %v", pdfOut["fileSize"])
	}
	if pages, ok := pdfOut["pages"].(int); !ok || pages != 1 {
		t.Errorf("esperava 1 página, veio %v", pdfOut["pages"])
	}
}

// As fontes de base de um PDF são cp1252: sem conversão, o acento em UTF-8 ocupa
// dois bytes e sai impresso como dois caracteres ("JoÃ£o").
func TestPDFGenerateEncodesPortugueseAccents(t *testing.T) {
	out := runPDF(t, map[string]any{"title": "Fatura de João"}, nil)

	_, data := pdfStoredBinary(t, out, "data")
	content := pdfContentText(t, data)

	if !strings.Contains(content, "Jo\xe3o") {
		t.Errorf("esperava o acento no byte cp1252 do 'ã':\n%s", content)
	}
	if strings.Contains(content, "João") {
		t.Error("o texto foi escrito em UTF-8, o que imprime dois caracteres no lugar do acento")
	}
}

// ─── TABELA ───────────────────────────────────────────────────────────────────

func TestPDFGenerateTableHonoursColumnOrder(t *testing.T) {
	ctx := pdfTestContext(t)
	ctx["dados"] = []any{
		map[string]any{"cliente": "Aurora Lda", "data": "2026-01-31", "total": float64(2500)},
		map[string]any{"cliente": "Banza & Filhos", "data": "2026-02-01", "total": float64(700)},
	}

	out := runPDF(t, map[string]any{
		"title":     "Vendas de janeiro",
		"tablePath": "dados",
		"columns":   "total, cliente, data",
	}, ctx)

	_, data := pdfStoredBinary(t, out, "data")
	content := pdfContentText(t, data)

	assertPDFOrder(t, content, "total", "cliente", "data")

	if !strings.Contains(content, "Aurora Lda") || !strings.Contains(content, "Banza & Filhos") {
		t.Errorf("as linhas da tabela não estão no documento:\n%s", content)
	}
}

// Sem lista explícita as colunas são as chaves das linhas, ordenadas
// alfabeticamente: a iteração de um mapa em Go é aleatória, e sem esta ordem o
// mesmo array produzia tabelas diferentes a cada execução.
//
// O documento leva a data de criação nos metadados, portanto o que se compara é
// o conteúdo desenhado — que é o que tem de ser estável.
func TestPDFGenerateDefaultColumnOrderIsDeterministic(t *testing.T) {
	ctx := pdfTestContext(t)
	ctx["dados"] = []any{
		map[string]any{"zeta": float64(1), "alfa": "a", "meio": true},
	}

	first := ""
	for run := range 20 {
		out := runPDF(t, map[string]any{"tablePath": "dados"}, ctx)
		_, data := pdfStoredBinary(t, out, "data")
		content := pdfContentText(t, data)

		if run == 0 {
			first = content
			continue
		}
		if content != first {
			t.Fatalf("o documento mudou entre execuções:\n%s\n---\n%s", first, content)
		}
	}

	assertPDFOrder(t, first, "alfa", "meio", "zeta")
}

// Uma descrição longa não pode empurrar as colunas nem sair da página.
func TestPDFGenerateTruncatesLongCellText(t *testing.T) {
	const longText = "Linha de descricao com um texto bastante longo que nao cabe de maneira nenhuma na largura da coluna. "

	ctx := pdfTestContext(t)
	ctx["dados"] = []any{map[string]any{"descricao": strings.Repeat(longText, 20)}}

	repetido := strings.Repeat(longText, 20)

	out := runPDF(t, map[string]any{"tablePath": "dados"}, ctx)
	_, data := pdfStoredBinary(t, out, "data")
	content := pdfContentText(t, data)

	// A asserção óbvia — "não contém longText" — não serve: longText tem ~98
	// caracteres e a coluna deixa passar cerca de uma repetição, portanto uma célula
	// corretamente truncada ainda contém uma cópia inteira do texto.
	if strings.Contains(content, repetido) {
		t.Error("o texto repetido saiu inteiro, sem ser cortado à largura da coluna")
	}
	if !strings.Contains(content, "Linha de descricao") {
		t.Errorf("o início do texto devia sobreviver ao corte:\n%s", content)
	}
	// O tradutor escreve as reticências como o byte 0x85 da cp1252.
	if !strings.Contains(content, "\x85") {
		t.Error("esperava reticências a marcar o texto cortado")
	}

	// A propriedade que interessa não é um comprimento exato — é a célula ser
	// limitada pela coluna e não pelo texto. Duplicar a entrada não pode mudar o
	// documento. Fixar um número aqui só provaria que eu acertei na aritmética da
	// geometria da página, que é precisamente o que este teste não deve medir.
	ctxLongo := pdfTestContext(t)
	ctxLongo["dados"] = []any{map[string]any{"descricao": strings.Repeat(longText, 40)}}
	outLongo := runPDF(t, map[string]any{"tablePath": "dados"}, ctxLongo)
	_, dataLongo := pdfStoredBinary(t, outLongo, "data")
	contentLongo := pdfContentText(t, dataLongo)

	if len(contentLongo) != len(content) {
		t.Errorf("a célula cresce com o texto em vez de ser limitada pela coluna: "+
			"%d caracteres com 20 repetições, %d com 40", len(content), len(contentLongo))
	}
}

// ─── SAÍDA BINÁRIA ────────────────────────────────────────────────────────────

func TestPDFGeneratePublishesBinaryResult(t *testing.T) {
	out := runPDF(t, map[string]any{
		"title":              "Recibo",
		"binaryPropertyName": "documento",
		"fileName":           "recibo-2026-01",
	}, pdfTestContext(t))

	binMap, ok := out["$binary"].(map[string]any)
	if !ok {
		t.Fatalf("$binary ausente do contexto: %v", out)
	}
	if _, exists := binMap["data"]; exists {
		t.Error("com binaryPropertyName=documento, $binary.data não devia existir")
	}

	obj, data := pdfStoredBinary(t, out, "documento")

	// A extensão é acrescentada: é dela que o BinaryObject classifica o ficheiro.
	if obj.FileName != "recibo-2026-01.pdf" {
		t.Errorf("nome do ficheiro errado: %q", obj.FileName)
	}
	if obj.FileSize <= 0 {
		t.Errorf("o ficheiro ficou vazio: %d bytes", obj.FileSize)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Error("o ficheiro guardado não é um PDF")
	}
}

// ─── ERROS ────────────────────────────────────────────────────────────────────

func TestPDFGenerateRejectsMissingTablePath(t *testing.T) {
	runNodeErrCtx(t, PDFGenerateExecutor, map[string]any{
		"title":     "Relatório",
		"tablePath": "naoExiste",
	}, pdfTestContext(t))
}

// Decisão: sem título, texto nem tabela o nó falha em vez de gerar uma página em
// branco. Uma folha em branco só se descobre do lado de quem a recebeu, já
// depois de o workflow ter dado o trabalho por concluído.
func TestPDFGenerateRejectsEmptyDocument(t *testing.T) {
	runNodeErrCtx(t, PDFGenerateExecutor, map[string]any{}, pdfTestContext(t))

	emptyTable := pdfTestContext(t)
	emptyTable["dados"] = []any{}
	runNodeErrCtx(t, PDFGenerateExecutor, map[string]any{"tablePath": "dados"}, emptyTable)
}

// Uma tabela sem colunas não é desenhável, e um valor que não é um array é uma
// configuração enganada: ambos falham com a causa à vista em vez de saírem em
// branco no documento.
func TestPDFGenerateRejectsUndrawableTables(t *testing.T) {
	notAnArray := pdfTestContext(t)
	notAnArray["dados"] = map[string]any{"linha": float64(1)}
	runNodeErrCtx(t, PDFGenerateExecutor, map[string]any{"tablePath": "dados"}, notAnArray)

	withoutColumns := pdfTestContext(t)
	withoutColumns["dados"] = []any{"primeira", "segunda"}
	runNodeErrCtx(t, PDFGenerateExecutor, map[string]any{"tablePath": "dados"}, withoutColumns)
}
