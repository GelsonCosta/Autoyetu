package executors

import (
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// ─── XML_PARSE ────────────────────────────────────────────────────────────────

// A convenção completa num só documento: atributos, filho simples, irmãos
// repetidos que viram array, e texto.
func TestXMLParseConvention(t *testing.T) {
	const doc = `<fatura id="FT 2026/1" moeda="AOA">
  <cliente>João Manuel</cliente>
  <linha><desc>Serviço</desc><qtd>2</qtd></linha>
  <linha><desc>Taxa</desc><qtd>1</qtd></linha>
</fatura>`

	out := runNode(t, XMLParseExecutor, "xml", map[string]any{"value": doc}, nil)

	if out["root"] != "fatura" {
		t.Errorf("elemento raiz errado: %v", out["root"])
	}

	data, ok := out["data"].(map[string]any)
	if !ok {
		t.Fatalf("'data' devia ser um objeto, veio %T", out["data"])
	}
	fatura, ok := data["fatura"].(map[string]any)
	if !ok {
		t.Fatalf("esperava a chave 'fatura' com o conteúdo, veio %T", data["fatura"])
	}

	if fatura["@id"] != "FT 2026/1" {
		t.Errorf("atributo '@id' errado: %v", fatura["@id"])
	}
	if fatura["@moeda"] != "AOA" {
		t.Errorf("atributo '@moeda' errado: %v", fatura["@moeda"])
	}

	// Um elemento só com texto vira string, não objeto.
	if fatura["cliente"] != "João Manuel" {
		t.Errorf("'cliente' devia ser a string simples, veio %T: %v", fatura["cliente"], fatura["cliente"])
	}

	// Irmãos com o mesmo nome têm de virar array — perder um deles em silêncio seria
	// o pior resultado possível numa fatura com várias linhas.
	linhas, ok := fatura["linha"].([]any)
	if !ok {
		t.Fatalf("'linha' devia ser um array por haver dois irmãos, veio %T", fatura["linha"])
	}
	if len(linhas) != 2 {
		t.Fatalf("esperava 2 linhas, vieram %d", len(linhas))
	}
	primeira := linhas[0].(map[string]any)
	if primeira["desc"] != "Serviço" || primeira["qtd"] != "2" {
		t.Errorf("primeira linha errada: %v", primeira)
	}
}

// Texto que coexiste com atributos não cabe numa string: vai para "#text".
func TestXMLParseMixedContentUsesTextKey(t *testing.T) {
	out := runNode(t, XMLParseExecutor, "xml", map[string]any{
		"value": `<nota tipo="credito">Texto solto</nota>`,
	}, nil)

	data := out["data"].(map[string]any)
	nota := data["nota"].(map[string]any)

	if nota["@tipo"] != "credito" {
		t.Errorf("atributo perdido: %v", nota["@tipo"])
	}
	if nota["#text"] != "Texto solto" {
		t.Errorf("o texto devia estar em '#text', veio %v", nota)
	}
}

func TestXMLParseSkipsNamespaceDeclarations(t *testing.T) {
	out := runNode(t, XMLParseExecutor, "xml", map[string]any{
		"value": `<nota xmlns="urn:x" xmlns:ns="urn:y" id="1">a</nota>`,
	}, nil)

	data := out["data"].(map[string]any)
	nota := data["nota"].(map[string]any)

	for key := range nota {
		if strings.Contains(key, "xmlns") {
			t.Errorf("declaração xmlns devia ter sido descartada, ficou %q", key)
		}
	}
	if nota["@id"] != "1" {
		t.Errorf("atributo normal devia sobreviver: %v", nota)
	}
}

// Caso real: ler um campo de uma resposta SOAP. Os prefixos de namespace são
// resolvidos, portanto o caminho fica "Envelope" e não "soap:Envelope".
func TestXMLParseSOAPResponse(t *testing.T) {
	const soap = `<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <GetBalanceResponse>
      <Account>0001234567</Account>
      <Balance>1500.00</Balance>
    </GetBalanceResponse>
  </soap:Body>
</soap:Envelope>`

	out := runNode(t, XMLParseExecutor, "xml", map[string]any{"value": soap}, nil)
	data := out["data"].(map[string]any)

	envelope, ok := data["Envelope"].(map[string]any)
	if !ok {
		t.Fatalf("esperava a chave 'Envelope' sem prefixo; chaves: %v", keysOf(data))
	}
	body := envelope["Body"].(map[string]any)
	resp := body["GetBalanceResponse"].(map[string]any)

	if resp["Balance"] != "1500.00" {
		t.Errorf("saldo errado: %v", resp["Balance"])
	}
	if resp["Account"] != "0001234567" {
		t.Errorf("conta errada: %v", resp["Account"])
	}
}

func TestXMLParseCanDropAttributes(t *testing.T) {
	out := runNode(t, XMLParseExecutor, "xml", map[string]any{
		"value":             `<fatura id="1"><total>100</total></fatura>`,
		"includeAttributes": false,
	}, nil)

	data := out["data"].(map[string]any)
	fatura := data["fatura"].(map[string]any)

	if _, exists := fatura["@id"]; exists {
		t.Error("com includeAttributes=false os atributos deviam ser descartados")
	}
	if fatura["total"] != "100" {
		t.Errorf("os elementos deviam sobreviver: %v", fatura)
	}
}

func TestXMLParseRendersTemplate(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"json": map[string]any{"corpo": `<a><b>7</b></a>`}}

	out := runNode(t, XMLParseExecutor, "xml", map[string]any{"value": "{{ $json.corpo }}"}, ctx)

	data := out["data"].(map[string]any)
	if data["a"].(map[string]any)["b"] != "7" {
		t.Errorf("o template não foi resolvido antes da leitura: %v", data)
	}
}

// Um segundo elemento raiz é um documento malformado. Aceitá-lo descartaria o
// segundo em silêncio.
func TestXMLParseRejectsMultipleRoots(t *testing.T) {
	runNodeErr(t, XMLParseExecutor, map[string]any{
		"value": `<a>1</a><b>2</b>`,
	})
}

func TestXMLParseRejectsEmptyAndMalformed(t *testing.T) {
	runNodeErr(t, XMLParseExecutor, map[string]any{"value": `<a><b></a>`})
	runNodeErr(t, XMLParseExecutor, map[string]any{"value": `   `})
}

// ─── XML_BUILD ────────────────────────────────────────────────────────────────

func TestXMLBuildFromObject(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"dados": map[string]any{
		"fatura": map[string]any{
			"@id":     "FT 2026/1",
			"cliente": "João Manuel",
			"total":   float64(15000),
		},
	}}

	out := runNode(t, XMLBuildExecutor, "xml", map[string]any{
		"inputPath": "dados",
	}, ctx)

	document, ok := out["xml"].(string)
	if !ok {
		t.Fatalf("'xml' devia ser uma string, veio %T", out["xml"])
	}

	for _, expected := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`id="FT 2026/1"`,
		`<cliente>João Manuel</cliente>`,
		`<total>15000</total>`,
	} {
		if !strings.Contains(document, expected) {
			t.Errorf("falta %q no XML gerado:\n%s", expected, document)
		}
	}

	if out["root"] != "fatura" {
		t.Errorf("a raiz devia ter sido inferida do objeto: %v", out["root"])
	}
}

// O número inteiro não pode sair como "15000.000000": float64 vem do JSON e é o
// formato que aparece numa fatura.
func TestXMLBuildFormatsIntegralNumbers(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"d": map[string]any{"v": map[string]any{"n": float64(2)}}}

	out := runNode(t, XMLBuildExecutor, "xml", map[string]any{"inputPath": "d"}, ctx)
	document := out["xml"].(string)

	if !strings.Contains(document, "<n>2</n>") {
		t.Errorf("esperava <n>2</n>, veio:\n%s", document)
	}
}

func TestXMLBuildExpandsArraysIntoRepeatedElements(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"d": map[string]any{
		"lista": map[string]any{
			"item": []any{"a", "b", "c"},
		},
	}}

	out := runNode(t, XMLBuildExecutor, "xml", map[string]any{"inputPath": "d"}, ctx)
	document := out["xml"].(string)

	if strings.Count(document, "<item>") != 3 {
		t.Errorf("esperava três elementos <item>:\n%s", document)
	}
}

// O determinismo importa: o mesmo objeto tem de produzir o mesmo documento, ou
// qualquer coisa a jusante que assine ou compare por hash deixa de funcionar.
func TestXMLBuildIsDeterministic(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"d": map[string]any{
		"f": map[string]any{"@z": "1", "@a": "2", "m": "x", "b": "y"},
	}}

	first := runNode(t, XMLBuildExecutor, "xml", map[string]any{"inputPath": "d"}, ctx)["xml"]
	for range 20 {
		again := runNode(t, XMLBuildExecutor, "xml", map[string]any{"inputPath": "d"}, ctx)["xml"]
		if again != first {
			t.Fatalf("o XML mudou entre execuções:\n%s\n---\n%s", first, again)
		}
	}
}

func TestXMLBuildHonoursDeclarationAndPrettyToggles(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"d": map[string]any{"a": map[string]any{"b": "1"}}}

	compact := runNode(t, XMLBuildExecutor, "xml", map[string]any{
		"inputPath":   "d",
		"declaration": false,
		"pretty":      false,
	}, ctx)["xml"].(string)

	if strings.Contains(compact, "<?xml") {
		t.Errorf("declaration=false devia omitir o cabeçalho: %s", compact)
	}
	if strings.Contains(compact, "\n") {
		t.Errorf("pretty=false não devia indentar: %s", compact)
	}
}

func TestXMLBuildExplicitRootOverridesInference(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"d": map[string]any{"a": "1", "b": "2"}}

	out := runNode(t, XMLBuildExecutor, "xml", map[string]any{
		"inputPath":   "d",
		"rootElement": "Envelope",
	}, ctx)

	if out["root"] != "Envelope" {
		t.Errorf("raiz explícita ignorada: %v", out["root"])
	}
}

// Uma chave JSON inválida como nome de elemento produziria XML malformado em
// silêncio, e o erro só apareceria do outro lado da integração.
func TestXMLBuildRejectsInvalidElementName(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"d": map[string]any{
		"raiz": map[string]any{"total (AOA)": "100"},
	}}

	runNodeErrCtx(t, XMLBuildExecutor, map[string]any{"inputPath": "d"}, ctx)
}

func TestXMLBuildRejectsMissingPath(t *testing.T) {
	runNodeErr(t, XMLBuildExecutor, map[string]any{"inputPath": "naoExiste"})
}

// Um caminho pode devolver JSON em texto — um nó HTTP que não interpretou a
// resposta, por exemplo.
func TestXMLBuildAcceptsJSONString(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"d": `{"raiz":{"a":"1"}}`}

	out := runNode(t, XMLBuildExecutor, "xml", map[string]any{"inputPath": "d"}, ctx)

	if !strings.Contains(out["xml"].(string), "<a>1</a>") {
		t.Errorf("JSON em texto devia ser interpretado:\n%s", out["xml"])
	}
}

// ─── IDA E VOLTA ──────────────────────────────────────────────────────────────

// A garantia mais forte que estes dois nós podem dar: o que o Parse lê, o Build
// volta a escrever sem perder nada.
func TestXMLParseAndBuildRoundTrip(t *testing.T) {
	const doc = `<fatura id="FT 2026/1" moeda="AOA"><cliente>João Manuel</cliente><linha><desc>Serviço</desc><qtd>2</qtd></linha><linha><desc>Taxa</desc><qtd>1</qtd></linha></fatura>`

	parsed := runNode(t, XMLParseExecutor, "xml", map[string]any{"value": doc}, nil)

	ctx := orchestrator.WorkflowContext{"origem": parsed["data"]}
	rebuilt := runNode(t, XMLBuildExecutor, "xml", map[string]any{
		"inputPath":   "origem",
		"declaration": false,
		"pretty":      false,
	}, ctx)["xml"].(string)

	// Reinterpretar o resultado tem de devolver exatamente a mesma estrutura.
	reparsed := runNode(t, XMLParseExecutor, "xml", map[string]any{"value": rebuilt}, nil)

	originalData := parsed["data"].(map[string]any)
	rebuiltData := reparsed["data"].(map[string]any)

	if !deepEqualJSON(originalData, rebuiltData) {
		t.Errorf("a ida e volta perdeu informação:\n  antes:   %v\n  depois:  %v\n  XML: %s",
			originalData, rebuiltData, rebuilt)
	}
}

// deepEqualJSON compara duas estruturas via serialização. Um map[string]any não
// tem ordem, portanto comparar os mapas diretamente não serve; o json.Marshal
// ordena as chaves e dá uma forma canónica suficiente.
func deepEqualJSON(a, b any) bool {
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
