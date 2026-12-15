package executors

import (
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// ─── CSV_PARSE ────────────────────────────────────────────────────────────────

// As três coisas que um CSV real traz e que uma divisão ingénua por vírgulas
// estraga: aspas, vírgulas dentro de campos e mudanças de linha dentro de campos.
func TestCSVParseHandlesQuotesCommasAndNewlines(t *testing.T) {
	const doc = `nome,valor,nota
"Silva, João",1200.50,"linha 1
linha 2"
Maria,300,simples`

	out := runNode(t, CSVParseExecutor, "csv", map[string]any{"value": doc}, nil)

	if out["count"] != 2 {
		t.Fatalf("esperava 2 linhas de dados, veio count=%v", out["count"])
	}

	rows := out["rows"].([]any)
	first, ok := rows[0].(map[string]any)
	if !ok {
		t.Fatalf("com cabeçalho cada linha devia ser um objeto, veio %T", rows[0])
	}
	if first["nome"] != "Silva, João" {
		t.Errorf("a vírgula dentro das aspas faz parte do campo: %q", first["nome"])
	}
	if first["valor"] != "1200.50" {
		t.Errorf("valor errado: %q", first["valor"])
	}
	if first["nota"] != "linha 1\nlinha 2" {
		t.Errorf("a mudança de linha dentro das aspas faz parte do campo: %q", first["nota"])
	}

	headers := out["headers"].([]any)
	if len(headers) != 3 || headers[0] != "nome" || headers[2] != "nota" {
		t.Errorf("cabeçalhos errados: %v", headers)
	}
	if second := rows[1].(map[string]any); second["nome"] != "Maria" {
		t.Errorf("segunda linha errada: %v", second)
	}
}

// O BOM do Excel não se vê no editor, mas fica colado ao primeiro cabeçalho e
// torna "{{ $json.csv.rows[0].nome }}" impossível de escrever.
func TestCSVParseStripsUTF8BOM(t *testing.T) {
	out := runNode(t, CSVParseExecutor, "csv", map[string]any{
		"value": "\ufeffnome,valor\nAna,10",
	}, nil)

	headers := out["headers"].([]any)
	if len(headers) == 0 || headers[0] != "nome" {
		t.Errorf("o primeiro cabeçalho ficou com o BOM colado: %q", headers)
	}

	row := out["rows"].([]any)[0].(map[string]any)
	if _, exists := row["nome"]; !exists {
		t.Errorf("a coluna 'nome' não existe; chaves: %v", keysOf(row))
	}
}

func TestCSVParseWithoutHeaderYieldsRowArrays(t *testing.T) {
	out := runNode(t, CSVParseExecutor, "csv", map[string]any{
		"value":     "Ana,10\nRui,20",
		"hasHeader": false,
	}, nil)

	if out["count"] != 2 {
		t.Fatalf("esperava 2 linhas, veio count=%v", out["count"])
	}

	rows := out["rows"].([]any)
	first, ok := rows[0].([]any)
	if !ok {
		t.Fatalf("sem cabeçalho cada linha devia ser um array de strings, veio %T", rows[0])
	}
	if len(first) != 2 || first[0] != "Ana" || first[1] != "10" {
		t.Errorf("linha errada: %v", first)
	}
	if len(out["headers"].([]any)) != 0 {
		t.Errorf("sem cabeçalho não há nomes a publicar: %v", out["headers"])
	}
}

func TestCSVParseAcceptsSemicolonAndTabDelimiters(t *testing.T) {
	semi := runNode(t, CSVParseExecutor, "csv", map[string]any{
		"value":     "nome;valor\nAna;10",
		"delimiter": ";",
	}, nil)
	if row := semi["rows"].([]any)[0].(map[string]any); row["valor"] != "10" {
		t.Errorf("o delimitador ';' não foi usado: %v", row)
	}

	// As três formas de escrever uma tabulação que aparecem na interface: o
	// escape escrito à mão, a tabulação colada e a palavra.
	for _, delimiter := range []string{`\t`, "\t", "tab"} {
		out := runNode(t, CSVParseExecutor, "csv", map[string]any{
			"value":     "nome\tvalor\nAna\t10",
			"delimiter": delimiter,
		}, nil)
		if row := out["rows"].([]any)[0].(map[string]any); row["valor"] != "10" {
			t.Errorf("o delimitador %q não foi reconhecido como tabulação: %v", delimiter, row)
		}
	}
}

func TestCSVParseRendersTemplateIntoCustomVariable(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"json": map[string]any{"corpo": "a,b\n1,2"}}

	out := runNode(t, CSVParseExecutor, "tabela", map[string]any{
		"value":        "{{ $json.corpo }}",
		"variableName": "tabela",
	}, ctx)

	if out["count"] != 1 {
		t.Errorf("o template não foi resolvido antes da leitura: %v", out)
	}
	if row := out["rows"].([]any)[0].(map[string]any); row["a"] != "1" {
		t.Errorf("linha errada: %v", row)
	}
}

// Só o cabeçalho é um ficheiro válido (vem de uma exportação sem registos), não
// um erro: devolve zero linhas e continua.
func TestCSVParseHeaderOnlyHasNoRows(t *testing.T) {
	out := runNode(t, CSVParseExecutor, "csv", map[string]any{"value": "nome,valor"}, nil)

	if out["count"] != 0 {
		t.Errorf("um CSV só com cabeçalho não tem linhas de dados: %v", out["count"])
	}
	if len(out["headers"].([]any)) != 2 {
		t.Errorf("os cabeçalhos deviam continuar publicados: %v", out["headers"])
	}
}

func TestCSVParseRejectsEmptyDocument(t *testing.T) {
	runNodeErr(t, CSVParseExecutor, map[string]any{"value": "   "})
	// Só o BOM também não é um documento.
	runNodeErr(t, CSVParseExecutor, map[string]any{"value": "\ufeff"})
	runNodeErr(t, CSVParseExecutor, map[string]any{})
}

func TestCSVParseRejectsMultiCharacterDelimiter(t *testing.T) {
	runNodeErr(t, CSVParseExecutor, map[string]any{
		"value":     "a,b\n1,2",
		"delimiter": ";;",
	})
}

// Uma linha com campos a mais está desalinhada: aceitá-la em silêncio daria
// colunas trocadas no resto do ficheiro.
func TestCSVParseRejectsRaggedRows(t *testing.T) {
	runNodeErr(t, CSVParseExecutor, map[string]any{"value": "nome,valor\nAna,10,extra"})
}

// ─── CSV_BUILD ────────────────────────────────────────────────────────────────

func TestCSVBuildFromObjects(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"dados": []any{
		map[string]any{"nome": "Ana", "valor": float64(10)},
		map[string]any{"nome": "Rui, o grande", "valor": float64(20)},
	}}

	out := runNode(t, CSVBuildExecutor, "csv", map[string]any{"inputPath": "dados"}, ctx)

	const want = "nome,valor\nAna,10\n\"Rui, o grande\",20\n"
	if out["csv"] != want {
		t.Errorf("CSV errado:\n  esperado %q\n  obtido   %q", want, out["csv"])
	}
	if out["rows"] != 2 {
		t.Errorf("esperava 2 linhas escritas, veio %v", out["rows"])
	}
}

// A união das chaves sai ordenada: sem isso, a iteração aleatória dos mapas daria
// um ficheiro diferente a cada execução, e o mesmo workflow deixaria de produzir
// o mesmo resultado.
func TestCSVBuildIsDeterministic(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"dados": []any{
		map[string]any{"zeta": "1", "alfa": "2", "meio": "3"},
		map[string]any{"meio": "4", "alfa": "5", "zeta": "6"},
	}}

	first := runNode(t, CSVBuildExecutor, "csv", map[string]any{"inputPath": "dados"}, ctx)["csv"]
	if !strings.HasPrefix(first.(string), "alfa,meio,zeta\n") {
		t.Fatalf("as colunas deviam sair por ordem alfabética: %q", first)
	}

	for range 20 {
		again := runNode(t, CSVBuildExecutor, "csv", map[string]any{"inputPath": "dados"}, ctx)["csv"]
		if again != first {
			t.Fatalf("o CSV mudou entre execuções:\n%q\n---\n%q", first, again)
		}
	}
}

// Um campo que só apareça a meio do array não pode ser descartado: a união de
// chaves existe exatamente para isso, e a ordem é a alfabética.
func TestCSVBuildIncludesKeysOnlyPresentInLaterRows(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"dados": []any{
		map[string]any{"a": "1"},
		map[string]any{"a": "2", "b": "novo"},
	}}

	out := runNode(t, CSVBuildExecutor, "csv", map[string]any{"inputPath": "dados"}, ctx)

	if out["csv"] != "a,b\n1,\n2,novo\n" {
		t.Errorf("CSV errado:\n%q", out["csv"])
	}
}

func TestCSVBuildHonoursExplicitColumnsAndOrder(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"dados": []any{
		map[string]any{"a": "1", "b": "2", "c": "3"},
	}}

	out := runNode(t, CSVBuildExecutor, "csv", map[string]any{
		"inputPath": "dados",
		"columns":   "c, a",
	}, ctx)

	if out["csv"] != "c,a\n3,1\n" {
		t.Errorf("a ordem das colunas indicada pelo utilizador foi ignorada: %q", out["csv"])
	}
}

func TestCSVBuildWithoutHeaderAndWithSemicolon(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"dados": []any{
		map[string]any{"nome": "Ana; a primeira", "valor": float64(10)},
	}}

	out := runNode(t, CSVBuildExecutor, "csv", map[string]any{
		"inputPath":     "dados",
		"delimiter":     ";",
		"includeHeader": false,
	}, ctx)

	if out["csv"] != "\"Ana; a primeira\";10\n" {
		t.Errorf("CSV errado: %q", out["csv"])
	}
}

// Objetos e arrays dentro de uma célula saem em JSON, não no formato do fmt do Go.
// Como esse JSON tem aspas, o campo inteiro vai entre aspas e as de dentro são
// duplicadas — é a forma que o formato define e o Parse volta a ler.
func TestCSVBuildSerialisesNestedValuesAsJSON(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"dados": []any{
		map[string]any{"artigos": []any{map[string]any{"qtd": float64(1)}}},
	}}

	out := runNode(t, CSVBuildExecutor, "csv", map[string]any{"inputPath": "dados"}, ctx)

	if !strings.Contains(out["csv"].(string), `"[{""qtd"":1}]"`) {
		t.Errorf("esperava o array em JSON dentro da célula: %q", out["csv"])
	}
}

func TestCSVBuildAcceptsJSONStringAndSingleObject(t *testing.T) {
	fromJSON := runNode(t, CSVBuildExecutor, "csv", map[string]any{"inputPath": "d"},
		orchestrator.WorkflowContext{"d": `[{"a":"1","b":"2"}]`})
	if fromJSON["csv"] != "a,b\n1,2\n" {
		t.Errorf("JSON em texto devia ser interpretado: %q", fromJSON["csv"])
	}

	fromObject := runNode(t, CSVBuildExecutor, "csv", map[string]any{"inputPath": "d"},
		orchestrator.WorkflowContext{"d": map[string]any{"a": "1"}})
	if fromObject["csv"] != "a\n1\n" {
		t.Errorf("um objeto isolado devia dar uma linha só: %q", fromObject["csv"])
	}
}

func TestCSVBuildRejectsMissingPathAndNonArray(t *testing.T) {
	runNodeErr(t, CSVBuildExecutor, map[string]any{"inputPath": "naoExiste"})

	runNodeErrCtx(t, CSVBuildExecutor, map[string]any{"inputPath": "d"},
		orchestrator.WorkflowContext{"d": float64(3)})

	runNodeErrCtx(t, CSVBuildExecutor, map[string]any{"inputPath": "d"},
		orchestrator.WorkflowContext{"d": "isto não é json"})
}

// ─── IDA E VOLTA ──────────────────────────────────────────────────────────────

// O que o Build escreve, o Parse volta a ler sem perder nada — aspas, vírgulas e
// acentos incluídos.
func TestCSVBuildAndParseRoundTrip(t *testing.T) {
	original := []any{
		map[string]any{"nome": "Silva, João", "nota": `diz "olá"`},
		map[string]any{"nome": "Ana", "nota": "simples"},
	}
	ctx := orchestrator.WorkflowContext{"dados": original}

	document := runNode(t, CSVBuildExecutor, "csv", map[string]any{"inputPath": "dados"}, ctx)["csv"].(string)

	parsed := runNode(t, CSVParseExecutor, "csv", map[string]any{"value": document}, nil)
	rows := parsed["rows"].([]any)

	if parsed["count"] != 2 {
		t.Fatalf("esperava 2 linhas depois da ida e volta, veio %v (%q)", parsed["count"], document)
	}
	if !deepEqualJSON(rows, original) {
		t.Errorf("a ida e volta perdeu informação:\n  antes:  %v\n  depois: %v\n  CSV: %q",
			original, rows, document)
	}
}
