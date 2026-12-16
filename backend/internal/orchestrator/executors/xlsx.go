package executors

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	json "github.com/goccy/go-json"
	"github.com/xuri/excelize/v2"
)

// ─── EXCEL (XLSX) NODES ──────────────────────────────────────────────────────
//
// Ler e escrever planilhas sem sair da plataforma. Uma linha é um objeto cujas
// chaves são os cabeçalhos, o que faz uma planilha entrar no workflow como
// qualquer outro array de itens.
//
//	| nome | total |      [ { "nome": "Ana", "total": "15000" },
//	| Ana  | 15000 |  →     { "nome": "Rui", "total": "2500" } ]
//	| Rui  | 2500  |
//
// Os dois nós trabalham com texto. É a única forma de não perder zeros à
// esquerda: para o Excel, "0001234567" e 1234567 são o mesmo número, e é isso
// que arruína um NIF ou um número de conta bancária.

// xlsxContentType é o MIME do livro OOXML (xlsx). Fica aqui porque o storage o
// usa para classificar o ficheiro e os nós de envio o repetem no Content-Type.
const xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// ─── XLSX_READ ────────────────────────────────────────────────────────────────

func XLSXReadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	if params.Context == nil {
		params.Context = orchestrator.WorkflowContext{}
	}

	source := strings.ToLower(strings.TrimSpace(maputil.GetString(params.Data, "source", "binary")))
	if source == "" {
		source = "binary"
	}

	var (
		reader io.Reader
		closer io.Closer
	)

	switch source {
	case "binary":
		propName := strings.TrimSpace(maputil.GetString(params.Data, "binaryPropertyName", "data"))
		if propName == "" {
			propName = "data"
		}

		binObj, found := xlsxBinaryFromContext(params.Context, propName)
		if !found {
			return nil, fmt.Errorf("não encontrei nenhum ficheiro em $binary.%s: liga este nó a um nó que produza o ficheiro (HTTP, Criar Excel, PDF) ou usa a origem Base64", propName)
		}

		stream, err := storage.ReadStream(ctx, binObj.StoragePath)
		if err != nil {
			return nil, fmt.Errorf("falha ao abrir %q no armazenamento: %w", binObj.FileName, err)
		}
		reader, closer = stream, stream

	case "path":
		inputPath := strings.TrimSpace(maputil.GetString(params.Data, "inputPath", ""))
		if inputPath == "" {
			return nil, fmt.Errorf("o caminho do ficheiro em Base64 é obrigatório quando a origem é Base64")
		}

		raw := getValueByPath(params.Context, inputPath)
		if raw == nil {
			return nil, fmt.Errorf("não encontrei nada em %q no contexto do workflow", inputPath)
		}
		encoded, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("o valor em %q devia ser a string Base64 do ficheiro (veio %T)", inputPath, raw)
		}

		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
		if err != nil {
			return nil, fmt.Errorf("o valor em %q não é Base64 válido: %w", inputPath, err)
		}
		reader = bytes.NewReader(decoded)

	default:
		return nil, fmt.Errorf("origem desconhecida: %q (usa \"binary\" ou \"path\")", source)
	}

	if closer != nil {
		defer func() { _ = closer.Close() }()
	}

	book, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("o ficheiro não é um XLSX válido: %w", err)
	}
	defer func() { _ = book.Close() }()

	sheet, err := xlsxResolveSheet(book, maputil.GetString(params.Data, "sheet", ""))
	if err != nil {
		return nil, err
	}

	grid, err := book.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler a folha %q: %w", sheet, err)
	}

	hasHeader := true
	if _, present := params.Data["hasHeader"]; present {
		hasHeader = maputil.GetBool(params.Data, "hasHeader", true)
	}

	rows, headers := xlsxRowsToObjects(grid, hasHeader)

	varName := maputil.GetString(params.Data, "variableName", "xlsx")
	if varName == "" {
		varName = "xlsx"
	}

	return setPathInContext(map[string]any{}, varName, map[string]any{
		"rows":    rows,
		"count":   len(rows),
		"headers": headers,
		"sheet":   sheet,
	}), nil
}

// xlsxBinaryFromContext procura o ficheiro em $binary, que é onde os nós que
// produzem binários (HTTP, Criar Excel, PDF) publicam os metadados do ficheiro.
// É deliberadamente independente do helper do nó HTTP: aqui só é preciso
// encontrar o ficheiro, não interpretá-lo.
func xlsxBinaryFromContext(wf orchestrator.WorkflowContext, propName string) (storage.BinaryObject, bool) {
	if wf == nil {
		return storage.BinaryObject{}, false
	}

	binMap, ok := wf["$binary"].(map[string]any)
	if !ok {
		return storage.BinaryObject{}, false
	}

	// O objeto chega tipado quando vem do nó anterior, mas chega como mapa JSON
	// quando o contexto foi serializado entre execuções.
	switch typed := binMap[propName].(type) {
	case storage.BinaryObject:
		return typed, typed.StoragePath != ""
	case map[string]any:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return storage.BinaryObject{}, false
		}
		var obj storage.BinaryObject
		if err := json.Unmarshal(encoded, &obj); err != nil || obj.StoragePath == "" {
			return storage.BinaryObject{}, false
		}
		return obj, true
	default:
		return storage.BinaryObject{}, false
	}
}

// xlsxResolveSheet decide que folha é lida. Sem nome indicado usa a primeira,
// que é a que o Excel mostra ao abrir o ficheiro.
func xlsxResolveSheet(book *excelize.File, sheet string) (string, error) {
	name := strings.TrimSpace(sheet)
	list := book.GetSheetList()

	if name == "" {
		if len(list) == 0 {
			return "", fmt.Errorf("o ficheiro XLSX não tem nenhuma folha")
		}
		return list[0], nil
	}

	// GetSheetIndex devolve -1, sem erro, quando a folha não existe.
	if index, err := book.GetSheetIndex(name); err != nil || index < 0 {
		return "", fmt.Errorf("a folha %q não existe no ficheiro (folhas: %s)", name, strings.Join(list, ", "))
	}
	return name, nil
}

// xlsxRowsToObjects converte a grelha lida do ficheiro nas linhas do contexto.
// Com cabeçalho, cada linha vira um objeto chave→valor; sem cabeçalho, cada
// linha fica um array posicional, porque não há nomes para lhe dar.
func xlsxRowsToObjects(grid [][]string, hasHeader bool) ([]any, []any) {
	rows := make([]any, 0, len(grid))
	headers := []any{}

	if !hasHeader {
		for _, row := range grid {
			cells := make([]any, len(row))
			for i, value := range row {
				cells[i] = value
			}
			rows = append(rows, cells)
		}
		return rows, headers
	}

	if len(grid) == 0 {
		return rows, headers
	}

	// A planilha pode ter colunas com dados e sem cabeçalho (o Excel descarta o
	// texto vazio, por isso a linha do cabeçalho até pode ser mais curta do que
	// as outras). Nada se deita fora: a coluna fica sob a letra que o Excel lhe
	// dá, e 'headers' cobre todas as chaves que as linhas trazem.
	headerRow := grid[0]
	width := len(headerRow)
	for _, row := range grid[1:] {
		if len(row) > width {
			width = len(row)
		}
	}

	// Cabeçalhos repetidos são vulgares numa planilha preenchida à mão. Sem os
	// desambiguar, a segunda coluna "total" sobrescreveria a primeira e o dado
	// perdia-se sem que nada o dissesse.
	seen := make(map[string]bool, width)
	names := make([]string, width)
	for i := range width {
		name := ""
		if i < len(headerRow) {
			name = strings.TrimSpace(headerRow[i])
		}
		if name == "" {
			name = xlsxColumnLetter(i)
		}
		name = xlsxUniqueHeader(name, seen)
		names[i] = name
		headers = append(headers, name)
	}

	for _, row := range grid[1:] {
		obj := make(map[string]any, len(names))
		for i, name := range names {
			if i < len(row) {
				obj[name] = row[i]
			} else {
				// A célula vazia fica com a chave presente: quem consome a linha
				// não tem de testar se a coluna existe.
				obj[name] = ""
			}
		}
		rows = append(rows, obj)
	}

	return rows, headers
}

// xlsxUniqueHeader devolve um nome de coluna ainda livre, acrescentando um
// sufixo quando o nome já foi usado (total, total_2, total_3).
func xlsxUniqueHeader(name string, seen map[string]bool) string {
	if !seen[name] {
		seen[name] = true
		return name
	}
	for n := 2; ; n++ {
		candidate := fmt.Sprintf("%s_%d", name, n)
		if !seen[candidate] {
			seen[candidate] = true
			return candidate
		}
	}
}

// xlsxColumnLetter devolve a letra da coluna (A, B, … AA) na posição indicada,
// para que uma coluna sem cabeçalho tenha um nome estável e reconhecível.
func xlsxColumnLetter(index int) string {
	if name, err := excelize.ColumnNumberToName(index + 1); err == nil {
		return name
	}
	return fmt.Sprintf("coluna_%d", index+1)
}

// ─── XLSX_BUILD ───────────────────────────────────────────────────────────────

func XLSXBuildExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	if params.Context == nil {
		params.Context = orchestrator.WorkflowContext{}
	}

	inputPath := strings.TrimSpace(maputil.GetString(params.Data, "inputPath", ""))
	if inputPath == "" {
		return nil, fmt.Errorf("o caminho das linhas a escrever é obrigatório")
	}

	rows, err := xlsxRowsFromContext(params.Context, inputPath)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("não há nenhuma linha para escrever: %q está vazio", inputPath)
	}

	columns := xlsxResolveColumns(maputil.GetString(params.Data, "columns", ""), rows)

	// Sem lista de colunas, estas vêm das chaves das linhas. Se as linhas forem
	// objetos sem chave nenhuma, não há planilha possível — e um ficheiro vazio
	// entregue ao destinatário era pior do que este erro.
	if len(columns) == 0 && xlsxRowsAreObjects(rows) {
		return nil, fmt.Errorf("não consegui determinar as colunas em %q: as linhas não têm chaves e não foi indicada uma lista de colunas", inputPath)
	}

	sheet := strings.TrimSpace(maputil.GetString(params.Data, "sheet", "Sheet1"))
	if sheet == "" {
		sheet = "Sheet1"
	}

	includeHeader := true
	if _, present := params.Data["includeHeader"]; present {
		includeHeader = maputil.GetBool(params.Data, "includeHeader", true)
	}

	fileName := xlsxFileName(renderNodeString(params.Data, "fileName", params.Context))

	book := excelize.NewFile()
	defer func() { _ = book.Close() }()

	// NewFile traz sempre uma folha chamada "Sheet1"; é essa que recebe o nome
	// pedido, para não ficar um livro com uma folha a mais.
	if sheet != "Sheet1" {
		if err := book.SetSheetName("Sheet1", sheet); err != nil {
			return nil, fmt.Errorf("nome de folha inválido: %q: %w", sheet, err)
		}
	}

	line := 1
	if includeHeader && len(columns) > 0 {
		for i, column := range columns {
			if err := xlsxWriteCell(book, sheet, i+1, line, column); err != nil {
				return nil, err
			}
		}
		line++
	}

	for _, row := range rows {
		switch typed := row.(type) {
		case map[string]any:
			for i, column := range columns {
				if err := xlsxWriteCell(book, sheet, i+1, line, xlsxCellText(typed[column])); err != nil {
					return nil, err
				}
			}
		case []any:
			// Linha posicional: escreve-se pela ordem em que veio, sem cabeçalho
			// próprio, porque não há nomes que lhe correspondam.
			for i, value := range typed {
				if err := xlsxWriteCell(book, sheet, i+1, line, xlsxCellText(value)); err != nil {
					return nil, err
				}
			}
		default:
			return nil, fmt.Errorf("a linha %d não é um objeto nem um array (veio %T)", line, row)
		}
		line++
	}

	buf, err := book.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("falha ao gerar o ficheiro XLSX: %w", err)
	}

	execID := maputil.GetString(params.Context, "__executionId", "exec_direct")
	binObj, err := storage.SaveStream(ctx, execID, fileName, xlsxContentType, bytes.NewReader(buf.Bytes()))
	if err != nil {
		return nil, fmt.Errorf("falha ao guardar a planilha no armazenamento: %w", err)
	}

	propName := strings.TrimSpace(maputil.GetString(params.Data, "binaryPropertyName", "data"))
	if propName == "" {
		propName = "data"
	}

	varName := maputil.GetString(params.Data, "variableName", "xlsx")
	if varName == "" {
		varName = "xlsx"
	}

	result := setPathInContext(map[string]any{}, varName, map[string]any{
		"fileName": binObj.FileName,
		"fileSize": binObj.FileSize,
		"rows":     len(rows),
	})
	// O ficheiro publica-se na raiz do contexto, tal como no nó de HTTP: é de lá
	// que os nós que enviam ficheiros o vão buscar.
	result["$binary"] = map[string]any{propName: binObj}

	return result, nil
}

// xlsxRowsFromContext lê o array de linhas a partir do caminho indicado.
func xlsxRowsFromContext(wf orchestrator.WorkflowContext, path string) ([]any, error) {
	value := getValueByPath(wf, path)
	if value == nil {
		return nil, fmt.Errorf("não encontrei nada em %q no contexto do workflow", path)
	}

	// O caminho pode devolver o array já em texto (uma resposta HTTP lida como
	// texto, por exemplo). Nesse caso interpretamo-lo antes de escrever.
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
		return nil, fmt.Errorf("o valor em %q não é um array de linhas (veio %T)", path, value)
	}
}

// xlsxResolveColumns decide as colunas da planilha e por que ordem aparecem. Sem
// lista explícita, usa as chaves de todas as linhas: a iteração de um mapa em Go
// é aleatória, e sem as ordenar o mesmo array produzia planilhas diferentes a
// cada execução — o que estraga qualquer comparação, reenvio ou conciliação.
func xlsxResolveColumns(explicit string, rows []any) []string {
	if columns := xlsxSplitList(explicit); len(columns) > 0 {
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

// xlsxSplitList separa uma lista por vírgulas, descartando espaços, entradas
// vazias e repetições — duas colunas com o mesmo nome dariam dois cabeçalhos
// iguais, que é precisamente o que a leitura depois tem de desambiguar.
func xlsxSplitList(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
	}
	return out
}

// xlsxRowsAreObjects diz se as linhas trazem as colunas por nome.
func xlsxRowsAreObjects(rows []any) bool {
	for _, row := range rows {
		if _, ok := row.(map[string]any); ok {
			return true
		}
	}
	return false
}

// xlsxWriteCell escreve um valor numa célula, com o endereço calculado a partir
// da posição: 1,1 é A1.
func xlsxWriteCell(book *excelize.File, sheet string, column, line int, value string) error {
	cell, err := excelize.CoordinatesToCellName(column, line)
	if err != nil {
		return fmt.Errorf("referência de célula inválida (coluna %d, linha %d): %w", column, line, err)
	}
	if err := book.SetCellValue(sheet, cell, value); err != nil {
		return fmt.Errorf("falha ao escrever em %s!%s: %w", sheet, cell, err)
	}
	return nil
}

// xlsxCellText converte um valor do contexto no texto que vai para a célula.
// Escalares saem na forma natural (15000 e não 1.5e+04); objetos e arrays saem
// como JSON, porque uma célula só guarda texto e "map[total:100]" seria lixo
// silencioso na planilha de quem recebe o ficheiro.
func xlsxCellText(value any) string {
	switch value.(type) {
	case nil, string, bool, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64, float32, float64, json.Number:
		return scalarToString(value)
	}

	if encoded, err := json.Marshal(value); err == nil {
		return string(encoded)
	}
	return scalarToString(value)
}

// xlsxFileName normaliza o nome do ficheiro e garante a extensão .xlsx.
func xlsxFileName(raw string) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		name = "planilha.xlsx"
	}

	// O nome segue num cabeçalho Content-Disposition quando o ficheiro é enviado
	// por webhook: separadores de caminho e caracteres de controlo não podem
	// passar daqui.
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		name = "planilha.xlsx"
	}

	// A extensão é o que o BinaryObject usa para classificar o ficheiro guardado.
	if !strings.EqualFold(filepath.Ext(name), ".xlsx") {
		name += ".xlsx"
	}

	return name
}
