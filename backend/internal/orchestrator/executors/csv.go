package executors

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	json "github.com/goccy/go-json"
)

// csvBOM é o Byte Order Mark que o Excel escreve no início dos ficheiros UTF-8.
// Não é visível no editor, mas fica colado ao primeiro cabeçalho: sem o remover,
// a coluna "nome" de um ficheiro exportado do Excel chama-se "\ufeffnome" e o
// caminho "{{ $json.csv.rows[0].nome }}" nunca resolve — uma falha silenciosa,
// porque o valor até aparece quando se olha para o resultado.
const csvBOM = "\ufeff"

// csvDelimiter lê o delimitador do nó e normaliza as formas de escrever tabulação
// que aparecem na interface. O texto pode chegar como "\t" (o escape escrito à
// mão, o mais comum) ou como uma tabulação literal colada no campo; os dois são
// aceites. Um delimitador de mais de um caractere é erro de configuração, não um
// valor a adivinhar — o encoding/csv trabalha com um único rune.
func csvDelimiter(data map[string]any, key string, def rune) (rune, error) {
	raw := maputil.GetString(data, key, "")

	// A tabulação literal é reconhecida antes do TrimSpace, que a apagaria.
	if raw == "\t" {
		return '\t', nil
	}

	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def, nil
	}
	if raw == `\t` || strings.EqualFold(raw, "tab") {
		return '\t', nil
	}

	runes := []rune(raw)
	if len(runes) != 1 {
		return 0, fmt.Errorf("o delimitador tem de ser um único caractere, não %q", raw)
	}
	switch runes[0] {
	case '"', '\r', '\n':
		return 0, fmt.Errorf("%q não pode ser usado como delimitador de CSV", raw)
	}
	return runes[0], nil
}

// ─── CSV_PARSE ────────────────────────────────────────────────────────────────

func CSVParseExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	content := strings.TrimPrefix(renderNodeString(params.Data, "value", params.Context), csvBOM)
	if strings.TrimSpace(content) == "" {
		return nil, fmt.Errorf("o documento CSV é obrigatório")
	}

	delimiter, err := csvDelimiter(params.Data, "delimiter", ',')
	if err != nil {
		return nil, err
	}

	hasHeader := maputil.GetBool(params.Data, "hasHeader", true)

	reader := csv.NewReader(strings.NewReader(content))
	reader.Comma = delimiter
	// Todas as linhas têm de ter o mesmo número de campos (o padrão do
	// encoding/csv). Numa tabela exportada isto é sempre verdade, e quando não é,
	// é porque um campo tem um delimitador não escapado: nesse caso os dados a
	// partir daí estariam desalinhados, e um erro é melhor do que um mapa com as
	// colunas trocadas.
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV inválido: %w", err)
	}

	// Inicializados como slices vazios para que o JSON saia [] e não null: quem
	// consome o contexto costuma iterar sobre estes campos.
	headers := []any{}
	rows := make([]any, 0, len(records))

	if hasHeader {
		if len(records) > 0 {
			// Os nomes são aparados: são frequentes os cabeçalhos exportados com
			// espaços à volta, e cada um deles seria um caminho " nome" impossível
			// de escrever numa expressão. Cabeçalhos repetidos: fica o último valor,
			// porque o objeto só pode ter uma chave com esse nome.
			rawHeaders := records[0]
			headerNames := make([]string, len(rawHeaders))
			for i, header := range rawHeaders {
				headerNames[i] = strings.TrimSpace(header)
				headers = append(headers, headerNames[i])
			}

			for _, record := range records[1:] {
				row := make(map[string]any, len(headerNames))
				for i, name := range headerNames {
					if i < len(record) {
						row[name] = record[i]
						continue
					}
					row[name] = ""
				}
				rows = append(rows, row)
			}
		}
	} else {
		for _, record := range records {
			row := make([]any, len(record))
			for i, value := range record {
				row[i] = value
			}
			rows = append(rows, row)
		}
	}

	varName := maputil.GetString(params.Data, "variableName", "csv")
	if varName == "" {
		varName = "csv"
	}

	return setPathInContext(map[string]any{}, varName, map[string]any{
		"rows":    rows,
		"count":   len(rows),
		"headers": headers,
	}), nil
}

// ─── CSV_BUILD ────────────────────────────────────────────────────────────────

func CSVBuildExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	inputPath := maputil.GetString(params.Data, "inputPath", "")
	if strings.TrimSpace(inputPath) == "" {
		return nil, fmt.Errorf("o caminho do array a converter é obrigatório")
	}

	value := getValueByPath(params.Context, inputPath)
	if value == nil {
		return nil, fmt.Errorf("não encontrei nada em %q no contexto do workflow", inputPath)
	}

	// Um caminho pode devolver o JSON já em texto (um nó HTTP que não interpretou
	// a resposta, por exemplo). Nesse caso interpretamo-lo antes de converter.
	if asString, ok := value.(string); ok {
		var decoded any
		if err := json.Unmarshal([]byte(asString), &decoded); err != nil {
			return nil, fmt.Errorf("o valor em %q é texto e não é JSON válido: %w", inputPath, err)
		}
		value = decoded
	}

	rows, err := csvRowsFromValue(value, inputPath)
	if err != nil {
		return nil, err
	}

	delimiter, err := csvDelimiter(params.Data, "delimiter", ',')
	if err != nil {
		return nil, err
	}

	includeHeader := maputil.GetBool(params.Data, "includeHeader", true)

	columns := csvColumnList(maputil.GetString(params.Data, "columns", ""))
	if len(columns) == 0 {
		// Sem colunas indicadas, escrevem-se todas as chaves encontradas nas linhas,
		// por ordem alfabética. A ordenação é o que torna o resultado determinístico:
		// a iteração de mapas em Go é aleatória, e o mesmo conjunto de dados
		// produziria um CSV diferente a cada execução.
		columns = csvUnionColumns(rows)
	}

	// Sem colunas e com linhas: as linhas são objetos vazios, que não têm nada
	// para escrever. Um CSV de linhas em branco seria um resultado enganador.
	// (Linhas que sejam valores soltos, sem serem objetos, escrevem-se numa só
	// coluna — nesse caso não há nomes a determinar, mas há dados a escrever.)
	if len(columns) == 0 && csvHasObjectRow(rows) {
		return nil, fmt.Errorf("as linhas em %q são objetos sem campos: não há colunas para escrever", inputPath)
	}

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Comma = delimiter

	if includeHeader && len(columns) > 0 {
		if err := writer.Write(columns); err != nil {
			return nil, fmt.Errorf("falha ao escrever o cabeçalho do CSV: %w", err)
		}
	}

	dataRows := 0
	for _, row := range rows {
		record := make([]string, 0, len(columns))
		if asMap, isObject := row.(map[string]any); isObject {
			for _, column := range columns {
				record = append(record, csvCellString(asMap[column]))
			}
		} else {
			// Uma linha que não seja um objeto (por exemplo, um array de strings)
			// não tem chaves: escreve-se como um campo só.
			record = append(record, csvCellString(row))
		}

		if err := writer.Write(record); err != nil {
			return nil, fmt.Errorf("falha ao escrever a linha %d do CSV: %w", dataRows+1, err)
		}
		dataRows++
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("falha ao gerar o CSV: %w", err)
	}

	varName := maputil.GetString(params.Data, "variableName", "csv")
	if varName == "" {
		varName = "csv"
	}

	return setPathInContext(map[string]any{}, varName, map[string]any{
		"csv":  buf.String(),
		"rows": dataRows,
	}), nil
}

// csvRowsFromValue aceita as formas que aparecem na prática: um array de objetos
// (o caso normal), um array de valores soltos, ou um único objeto tratado como
// uma linha só. Qualquer outra coisa não é uma tabela e é um erro.
func csvRowsFromValue(value any, path string) ([]any, error) {
	switch typed := value.(type) {
	case []any:
		return typed, nil
	case []map[string]any:
		rows := make([]any, len(typed))
		for i, row := range typed {
			rows[i] = row
		}
		return rows, nil
	case map[string]any:
		return []any{typed}, nil
	default:
		return nil, fmt.Errorf("o valor em %q é %T e não um array de linhas", path, value)
	}
}

// csvColumnList lê a lista de colunas indicada pelo utilizador ("nif, nome, total").
// A ordem é a escrita, e é preservada: é ela que dá a ordem das colunas no ficheiro.
func csvColumnList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}

	columns := make([]string, 0, strings.Count(raw, ",")+1)
	seen := map[string]struct{}{}
	for _, part := range strings.Split(raw, ",") {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		if _, duplicate := seen[name]; duplicate {
			continue
		}
		seen[name] = struct{}{}
		columns = append(columns, name)
	}
	return columns
}

// csvUnionColumns reúne as chaves de todas as linhas e ordena-as. É a união, e não
// apenas as chaves da primeira linha, para que um campo que só apareça a meio do
// array não seja descartado em silêncio.
func csvUnionColumns(rows []any) []string {
	seen := map[string]any{}
	for _, row := range rows {
		if asMap, isObject := row.(map[string]any); isObject {
			for key := range asMap {
				seen[key] = nil
			}
		}
	}
	return sortedMapKeys(seen)
}

// csvHasObjectRow diz se alguma linha é um objeto. Distingue "não há campos em
// lado nenhum" (erro) de "as linhas são valores soltos" (uma coluna só).
func csvHasObjectRow(rows []any) bool {
	for _, row := range rows {
		if _, isObject := row.(map[string]any); isObject {
			return true
		}
	}
	return false
}

// csvCellString escreve um valor dentro de uma célula. Objetos e arrays vão em
// JSON, a única forma textual que não perde a estrutura: o fmt.Sprint de um mapa
// daria "map[artigo:A qtd:1]" em Go, que não é legível nem reprocessável.
func csvCellString(value any) string {
	switch value.(type) {
	case map[string]any, []any, []map[string]any:
		if encoded, err := json.Marshal(value); err == nil {
			return string(encoded)
		}
		return fmt.Sprint(value)
	default:
		return scalarToString(value)
	}
}
