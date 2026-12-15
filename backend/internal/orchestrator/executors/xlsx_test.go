package executors

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	json "github.com/goccy/go-json"
	"github.com/xuri/excelize/v2"
)

// ─── APOIO ────────────────────────────────────────────────────────────────────

// armazenamentoTemporario aponta o armazenamento de binários para uma pasta
// temporária: estes nós escrevem ficheiros a sério, e o repositório não é sítio
// para eles.
func armazenamentoTemporario(t *testing.T) {
	t.Helper()

	tempDir, err := os.MkdirTemp("", "autoyetu_xlsx_blob_test_*")
	if err != nil {
		t.Fatalf("falha ao criar a pasta temporária: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tempDir) })

	fs, err := storage.NewFilesystemAdapter(tempDir)
	if err != nil {
		t.Fatalf("falha ao criar o adaptador de armazenamento: %v", err)
	}
	storage.SetDefaultAdapter(fs)
}

// executarXLSX corre um executor e devolve o contexto completo, para que o teste
// possa seguir o $binary publicado até ao nó seguinte, como faria o motor.
func executarXLSX(t *testing.T, exec func(context.Context, orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error), data map[string]any, wf orchestrator.WorkflowContext) orchestrator.WorkflowContext {
	t.Helper()

	if wf == nil {
		wf = orchestrator.WorkflowContext{}
	}
	out, err := exec(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "xlsx-1",
		Context: wf,
		Data:    data,
	})
	if err != nil {
		t.Fatalf("executor devolveu erro: %v", err)
	}
	return out
}

// lerBinario lê os bytes do ficheiro publicado em $binary.
func lerBinario(t *testing.T, out orchestrator.WorkflowContext, propName string) []byte {
	t.Helper()

	binMap, ok := out["$binary"].(map[string]any)
	if !ok {
		t.Fatalf("esperava $binary no contexto de saída; veio: %v", out)
	}
	binObj, ok := binMap[propName].(storage.BinaryObject)
	if !ok {
		t.Fatalf("esperava um storage.BinaryObject em $binary.%s, veio %T", propName, binMap[propName])
	}

	stream, err := storage.ReadStream(context.Background(), binObj.StoragePath)
	if err != nil {
		t.Fatalf("falha ao ler o ficheiro do armazenamento: %v", err)
	}
	defer func() { _ = stream.Close() }()

	data, err := io.ReadAll(stream)
	if err != nil {
		t.Fatalf("falha ao ler os bytes do ficheiro: %v", err)
	}
	return data
}

// mesmoJSON compara duas estruturas pela forma canónica. Um map[string]any não
// tem ordem, portanto comparar os mapas diretamente não serviria.
func mesmoJSON(a, b any) bool {
	left, errLeft := json.Marshal(a)
	if errLeft != nil {
		return false
	}
	right, errRight := json.Marshal(b)
	if errRight != nil {
		return false
	}
	return string(left) == string(right)
}

// ─── IDA E VOLTA ──────────────────────────────────────────────────────────────

// A garantia mais forte que estes dois nós podem dar: o que o Build escreve, o
// Read volta a ler sem perder nada — incluindo a folha e a contagem.
func TestXLSXBuildReadRoundTrip(t *testing.T) {
	armazenamentoTemporario(t)

	linhas := []any{
		map[string]any{"nome": "João Manuel", "nif": "0001234567", "total": "15000"},
		map[string]any{"nome": "Ana Paulo", "nif": "0009876543", "total": "2500"},
	}

	built := executarXLSX(t, XLSXBuildExecutor, map[string]any{
		"inputPath": "dados.linhas",
		"sheet":     "Faturas",
		"fileName":  "faturas.xlsx",
	}, orchestrator.WorkflowContext{"dados": map[string]any{"linhas": linhas}})

	resumo, ok := built["xlsx"].(map[string]any)
	if !ok {
		t.Fatalf("esperava o resumo em 'xlsx', veio %T", built["xlsx"])
	}
	if resumo["fileName"] != "faturas.xlsx" {
		t.Errorf("nome do ficheiro errado: %v", resumo["fileName"])
	}
	if size, ok := resumo["fileSize"].(int64); !ok || size <= 0 {
		t.Errorf("o ficheiro devia ter tamanho: %v", resumo["fileSize"])
	}
	if resumo["rows"] != 2 {
		t.Errorf("o nó devia contar 2 linhas escritas, veio %v", resumo["rows"])
	}

	// O nó seguinte vai buscar o ficheiro a $binary, tal como num workflow real.
	read := runNode(t, XLSXReadExecutor, "xlsx", map[string]any{"source": "binary"},
		orchestrator.WorkflowContext{"$binary": built["$binary"]})

	if read["sheet"] != "Faturas" {
		t.Errorf("a folha lida devia ser a que foi escrita: %v", read["sheet"])
	}
	if read["count"] != 2 {
		t.Errorf("esperava 2 linhas lidas, vieram %v", read["count"])
	}
	if !mesmoJSON([]any{"nif", "nome", "total"}, read["headers"]) {
		t.Errorf("os cabeçalhos deviam ser as colunas escritas: %v", read["headers"])
	}
	if !mesmoJSON(linhas, read["rows"]) {
		t.Errorf("a ida e volta perdeu informação:\n  antes:  %v\n  depois: %v", linhas, read["rows"])
	}
}

// Sem cabeçalho não há nomes para dar às colunas: cada linha é um array na
// posição em que foi escrita.
func TestXLSXBuildReadPositionalRows(t *testing.T) {
	armazenamentoTemporario(t)

	linhas := []any{
		[]any{"Ana", "15000"},
		[]any{"Rui", "2500"},
	}

	built := executarXLSX(t, XLSXBuildExecutor, map[string]any{"inputPath": "dados.linhas"},
		orchestrator.WorkflowContext{"dados": map[string]any{"linhas": linhas}})

	read := runNode(t, XLSXReadExecutor, "xlsx", map[string]any{"source": "binary", "hasHeader": false},
		orchestrator.WorkflowContext{"$binary": built["$binary"]})

	if read["count"] != 2 {
		t.Errorf("esperava 2 linhas, vieram %v", read["count"])
	}
	if headers, ok := read["headers"].([]any); !ok || len(headers) != 0 {
		t.Errorf("sem cabeçalho, 'headers' devia sair vazio: %v", read["headers"])
	}

	rows, ok := read["rows"].([]any)
	if !ok {
		t.Fatalf("'rows' devia ser um array, veio %T", read["rows"])
	}
	primeira, ok := rows[0].([]any)
	if !ok {
		t.Fatalf("com hasHeader=false cada linha devia ser um array, veio %T", rows[0])
	}
	if len(primeira) != 2 || primeira[0] != "Ana" || primeira[1] != "15000" {
		t.Errorf("primeira linha errada: %v", primeira)
	}
}

// Um ficheiro que chega em Base64 no contexto (uma API que só fala JSON) lê-se
// tão bem como um que venha do armazenamento.
func TestXLSXReadFromBase64InContext(t *testing.T) {
	armazenamentoTemporario(t)

	built := executarXLSX(t, XLSXBuildExecutor, map[string]any{
		"inputPath": "dados.linhas",
		"fileName":  "relatorio.xlsx",
	}, orchestrator.WorkflowContext{"dados": map[string]any{"linhas": []any{
		map[string]any{"nome": "Ana", "total": "15000"},
	}}})

	encoded := base64.StdEncoding.EncodeToString(lerBinario(t, built, "data"))

	read := runNode(t, XLSXReadExecutor, "xlsx", map[string]any{
		"source":    "path",
		"inputPath": "ficheiro.conteudo",
	}, orchestrator.WorkflowContext{"ficheiro": map[string]any{"conteudo": encoded}})

	if read["count"] != 1 {
		t.Fatalf("esperava 1 linha, vieram %v", read["count"])
	}
	row := read["rows"].([]any)[0].(map[string]any)
	if row["nome"] != "Ana" || row["total"] != "15000" {
		t.Errorf("linha errada: %v", row)
	}
}

// ─── DETERMINISMO ─────────────────────────────────────────────────────────────

// A iteração de um mapa em Go é aleatória. Sem ordenar as colunas, o mesmo array
// produzia planilhas diferentes a cada execução — e qualquer conciliação ou
// comparação de ficheiros deixaria de fazer sentido.
func TestXLSXBuildIsDeterministic(t *testing.T) {
	armazenamentoTemporario(t)

	linhas := []any{
		map[string]any{"total": "15000", "nome": "Ana", "nif": "0001234567"},
		map[string]any{"nif": "0002222222", "total": "99", "nome": "Rui"},
	}
	ctx := orchestrator.WorkflowContext{"dados": map[string]any{"linhas": linhas}}

	built := executarXLSX(t, XLSXBuildExecutor, map[string]any{"inputPath": "dados.linhas"}, ctx)
	first := lerBinario(t, built, "data")

	for i := range 20 {
		again := lerBinario(t, executarXLSX(t, XLSXBuildExecutor, map[string]any{"inputPath": "dados.linhas"}, ctx), "data")
		if !bytes.Equal(first, again) {
			t.Fatalf("a planilha mudou na execução %d:\n%q\n---\n%q", i+2, first, again)
		}
	}

	read := runNode(t, XLSXReadExecutor, "xlsx", map[string]any{"source": "binary"},
		orchestrator.WorkflowContext{"$binary": built["$binary"]})

	if !mesmoJSON([]any{"nif", "nome", "total"}, read["headers"]) {
		t.Errorf("sem lista de colunas, a ordem devia ser alfabética: %v", read["headers"])
	}
}

func TestXLSXBuildHonoursColumnOrder(t *testing.T) {
	armazenamentoTemporario(t)

	linhas := []any{map[string]any{"nome": "Ana", "total": "15000", "nif": "0001234567"}}

	built := executarXLSX(t, XLSXBuildExecutor, map[string]any{
		"inputPath": "dados.linhas",
		"columns":   "total, nome ,total", // com espaços e uma repetição
	}, orchestrator.WorkflowContext{"dados": map[string]any{"linhas": linhas}})

	read := runNode(t, XLSXReadExecutor, "xlsx", map[string]any{"source": "binary"},
		orchestrator.WorkflowContext{"$binary": built["$binary"]})

	if !mesmoJSON([]any{"total", "nome"}, read["headers"]) {
		t.Errorf("as colunas deviam sair pela ordem indicada e sem repetições: %v", read["headers"])
	}
}

func TestXLSXBuildWithoutHeaderStartsAtFirstRow(t *testing.T) {
	armazenamentoTemporario(t)

	built := executarXLSX(t, XLSXBuildExecutor, map[string]any{
		"inputPath":     "dados.linhas",
		"columns":       "total,nome",
		"includeHeader": false,
	}, orchestrator.WorkflowContext{"dados": map[string]any{"linhas": []any{
		map[string]any{"nome": "Ana", "total": "15000"},
	}}})

	// Ficheiro real: sem cabeçalho, a primeira linha do Excel é mesmo um valor.
	book, err := excelize.OpenReader(bytes.NewReader(lerBinario(t, built, "data")))
	if err != nil {
		t.Fatalf("falha ao abrir o ficheiro gerado: %v", err)
	}
	defer func() { _ = book.Close() }()

	rows, err := book.GetRows("Sheet1")
	if err != nil {
		t.Fatalf("falha ao ler a folha: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("esperava uma única linha (a dos dados), vieram %d: %v", len(rows), rows)
	}
	if rows[0][0] != "15000" || rows[0][1] != "Ana" {
		t.Errorf("linha errada: %v", rows[0])
	}
}

// ─── CABEÇALHOS REPETIDOS OU AUSENTES ─────────────────────────────────────────

// Caso real de uma planilha preenchida à mão: a mesma coluna duas vezes e uma
// coluna com dados mas sem cabeçalho. Sem os desambiguar, a segunda "total"
// sobrescrevia a primeira e o dado perdia-se em silêncio.
func TestXLSXReadDisambiguatesRepeatedAndBlankHeaders(t *testing.T) {
	armazenamentoTemporario(t)

	book := excelize.NewFile()
	defer func() { _ = book.Close() }()

	if err := book.SetSheetRow("Sheet1", "A1", &[]any{"nome", "total", "total", ""}); err != nil {
		t.Fatalf("falha ao escrever o cabeçalho: %v", err)
	}
	if err := book.SetSheetRow("Sheet1", "A2", &[]any{"Ana", "10", "20", "x"}); err != nil {
		t.Fatalf("falha ao escrever a linha de dados: %v", err)
	}
	buf, err := book.WriteToBuffer()
	if err != nil {
		t.Fatalf("falha ao gerar o ficheiro: %v", err)
	}

	binObj, err := storage.SaveStream(context.Background(), "exec_xlsx_teste", "cabecalhos.xlsx", xlsxContentType, bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("falha ao guardar o ficheiro: %v", err)
	}

	out := runNode(t, XLSXReadExecutor, "xlsx", map[string]any{"source": "binary"},
		orchestrator.WorkflowContext{"$binary": map[string]any{"data": binObj}})

	if !mesmoJSON([]any{"nome", "total", "total_2", "D"}, out["headers"]) {
		t.Errorf("cabeçalhos repetidos ou em falta deviam ser desambiguados: %v", out["headers"])
	}

	row := out["rows"].([]any)[0].(map[string]any)
	if row["total"] != "10" || row["total_2"] != "20" {
		t.Errorf("uma coluna 'total' sobrescreveu a outra: %v", row)
	}
	if row["D"] != "x" {
		t.Errorf("a coluna sem cabeçalho devia ficar sob a letra da coluna: %v", row)
	}
}

// ─── ERROS ────────────────────────────────────────────────────────────────────

// Sem ficheiro não há nada para ler. Falhar aqui, onde a causa é visível, é
// melhor do que devolver zero linhas e deixar o workflow correr vazio.
func TestXLSXReadRejectsUnusableBinary(t *testing.T) {
	armazenamentoTemporario(t)

	// Sem $binary nenhum no contexto.
	runNodeErr(t, XLSXReadExecutor, map[string]any{"source": "binary"})

	// $binary existe, mas com outra propriedade.
	runNodeErrCtx(t, XLSXReadExecutor, map[string]any{"source": "binary", "binaryPropertyName": "documento"},
		orchestrator.WorkflowContext{"$binary": map[string]any{"data": storage.BinaryObject{StoragePath: "exec/x.xlsx"}}})

	// A referência aponta para um caminho que já não existe no armazenamento.
	runNodeErrCtx(t, XLSXReadExecutor, map[string]any{"source": "binary"},
		orchestrator.WorkflowContext{"$binary": map[string]any{
			"data": storage.BinaryObject{StoragePath: "nao/existe.xlsx", FileName: "nao-existe.xlsx"},
		}})

	// O ficheiro existe, mas não é um XLSX — devolver linhas vazias seria pior do
	// que dizer que o ficheiro não abre.
	binObj, err := storage.SaveStream(context.Background(), "exec_xlsx_teste", "nao-e-xlsx.xlsx", xlsxContentType, strings.NewReader("isto não é um ficheiro xlsx"))
	if err != nil {
		t.Fatalf("falha ao guardar o ficheiro: %v", err)
	}
	runNodeErrCtx(t, XLSXReadExecutor, map[string]any{"source": "binary"},
		orchestrator.WorkflowContext{"$binary": map[string]any{"data": binObj}})
}

func TestXLSXReadRejectsMissingOrInvalidBase64(t *testing.T) {
	armazenamentoTemporario(t)

	// Caminho que não existe no contexto.
	runNodeErrCtx(t, XLSXReadExecutor, map[string]any{"source": "path", "inputPath": "naoExiste"},
		orchestrator.WorkflowContext{})

	// Caminho vazio.
	runNodeErrCtx(t, XLSXReadExecutor, map[string]any{"source": "path"},
		orchestrator.WorkflowContext{})

	// O valor existe mas não é texto.
	runNodeErrCtx(t, XLSXReadExecutor, map[string]any{"source": "path", "inputPath": "ficheiro"},
		orchestrator.WorkflowContext{"ficheiro": map[string]any{"conteudo": "x"}})

	// O valor é texto mas não é Base64.
	runNodeErrCtx(t, XLSXReadExecutor, map[string]any{"source": "path", "inputPath": "ficheiro"},
		orchestrator.WorkflowContext{"ficheiro": "isto não é base64!"})
}

// Uma folha pedida pelo nome que não existe no ficheiro: ler a primeira em
// silêncio daria dados errados sem que ninguém percebesse porquê.
func TestXLSXReadRejectsUnknownSheet(t *testing.T) {
	armazenamentoTemporario(t)

	built := executarXLSX(t, XLSXBuildExecutor, map[string]any{"inputPath": "dados.linhas"},
		orchestrator.WorkflowContext{"dados": map[string]any{"linhas": []any{
			map[string]any{"nome": "Ana"},
		}}})

	runNodeErrCtx(t, XLSXReadExecutor, map[string]any{"source": "binary", "sheet": "Janeiro"},
		orchestrator.WorkflowContext{"$binary": built["$binary"]})
}

func TestXLSXBuildRejectsUnusableInput(t *testing.T) {
	armazenamentoTemporario(t)

	// Caminho em falta, caminho inexistente e array vazio.
	runNodeErr(t, XLSXBuildExecutor, map[string]any{})
	runNodeErr(t, XLSXBuildExecutor, map[string]any{"inputPath": "naoExiste"})
	runNodeErrCtx(t, XLSXBuildExecutor, map[string]any{"inputPath": "linhas"},
		orchestrator.WorkflowContext{"linhas": []any{}})

	// Texto que não é um array JSON.
	runNodeErrCtx(t, XLSXBuildExecutor, map[string]any{"inputPath": "linhas"},
		orchestrator.WorkflowContext{"linhas": "só texto"})

	// Linhas que não são objetos nem arrays.
	runNodeErrCtx(t, XLSXBuildExecutor, map[string]any{"inputPath": "linhas"},
		orchestrator.WorkflowContext{"linhas": []any{float64(1)}})

	// Objetos sem chaves nenhumas: não há colunas que se possam escrever.
	runNodeErrCtx(t, XLSXBuildExecutor, map[string]any{"inputPath": "linhas"},
		orchestrator.WorkflowContext{"linhas": []any{map[string]any{}}})
}
