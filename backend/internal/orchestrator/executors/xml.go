package executors

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	json "github.com/goccy/go-json"
)

// Convenção de mapeamento XML ↔ JSON, partilhada pelos dois nós:
//
//	<fatura id="FT 2026/1">      {
//	  <cliente>João</cliente>      "fatura": {
//	  <linha>1</linha>               "@id": "FT 2026/1",
//	  <linha>2</linha>               "cliente": "João",
//	</fatura>                        "linha": ["1", "2"]
//	                             }
//	                           }
//
// Atributos levam o prefixo "@", o texto que coexiste com atributos ou filhos vai
// para "#text", irmãos com o mesmo nome tornam-se um array, e um elemento só com
// texto vira string simples.
const (
	xmlAttrPrefix = "@"
	xmlTextKey    = "#text"
)

// xmlNameRegex valida nomes de elementos e atributos antes de os escrever. O
// encoding/xml não valida nomes: uma chave JSON como "total (AOA)" produziria XML
// malformado em silêncio, e o erro só apareceria do outro lado da integração.
var xmlNameRegex = regexp.MustCompile(`^[A-Za-z_:][A-Za-z0-9._:\-]*$`)

// xmlFrame é um elemento em construção durante a leitura do token stream.
type xmlFrame struct {
	name     string
	attrs    map[string]any
	children map[string]any
	text     strings.Builder
}

// addChild acrescenta um filho, promovendo a array quando o nome se repete.
func (f *xmlFrame) addChild(name string, value any) {
	existing, exists := f.children[name]
	if !exists {
		f.children[name] = value
		return
	}
	if arr, ok := existing.([]any); ok {
		f.children[name] = append(arr, value)
		return
	}
	f.children[name] = []any{existing, value}
}

// value consolida o frame no valor JSON correspondente.
func (f *xmlFrame) value() any {
	text := strings.TrimSpace(f.text.String())

	if len(f.attrs) == 0 && len(f.children) == 0 {
		return text
	}

	result := make(map[string]any, len(f.attrs)+len(f.children)+1)
	maps.Copy(result, f.attrs)
	maps.Copy(result, f.children)
	if text != "" {
		result[xmlTextKey] = text
	}
	return result
}

// isNamespaceAttr reconhece as declarações xmlns, que são ruído na leitura de
// dados (uma resposta SOAP traz três ou quatro) e não têm contrapartida útil.
func isNamespaceAttr(a xml.Attr) bool {
	return a.Name.Local == "xmlns" || a.Name.Space == "xmlns"
}

// localName devolve a parte do nome a seguir ao prefixo de namespace, se existir.
// É a parte que as regras de nomes XML validam: em "soap:Envelope" só "Envelope"
// tem de ser um nome válido.
func localName(name string) string {
	if _, after, found := strings.Cut(name, ":"); found {
		return after
	}
	return name
}

// ─── XML_PARSE ────────────────────────────────────────────────────────────────

func XMLParseExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	raw := renderNodeString(params.Data, "value", params.Context)
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("o documento XML é obrigatório")
	}

	includeAttributes := true
	if _, present := params.Data["includeAttributes"]; present {
		includeAttributes = maputil.GetBool(params.Data, "includeAttributes", true)
	}

	parsed, rootName, err := parseXMLDocument([]byte(raw), includeAttributes)
	if err != nil {
		return nil, err
	}

	varName := maputil.GetString(params.Data, "variableName", "xml")
	if varName == "" {
		varName = "xml"
	}

	return setPathInContext(map[string]any{}, varName, map[string]any{
		"data": parsed,
		"root": rootName,
	}), nil
}

// parseXMLDocument lê o documento do token stream e devolve o objeto com a chave
// do elemento raiz, mais o nome desse elemento.
func parseXMLDocument(data []byte, includeAttributes bool) (map[string]any, string, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))

	var stack []*xmlFrame
	var rootValue any
	var rootName string
	foundRoot := false

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, "", fmt.Errorf("XML inválido: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			// Um segundo elemento ao nível da raiz é um documento malformado.
			// Aceitá-lo em silêncio descartaria dados sem avisar ninguém.
			if foundRoot && len(stack) == 0 {
				return nil, "", fmt.Errorf(
					"o documento tem mais de um elemento raiz (%q e %q); XML bem formado tem exatamente um",
					rootName, t.Name.Local)
			}

			frame := &xmlFrame{name: t.Name.Local, children: map[string]any{}}
			if includeAttributes {
				attrs := map[string]any{}
				for _, a := range t.Attr {
					if isNamespaceAttr(a) {
						continue
					}
					attrs[xmlAttrPrefix+a.Name.Local] = a.Value
				}
				if len(attrs) > 0 {
					frame.attrs = attrs
				}
			}
			stack = append(stack, frame)

		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text.Write(t)
			}

		case xml.EndElement:
			if len(stack) == 0 {
				continue
			}
			frame := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			value := frame.value()

			if len(stack) == 0 {
				rootValue = value
				rootName = frame.name
				foundRoot = true
			} else {
				stack[len(stack)-1].addChild(frame.name, value)
			}
		}
	}

	if !foundRoot {
		return nil, "", fmt.Errorf("o documento XML não tem nenhum elemento raiz")
	}

	return map[string]any{rootName: rootValue}, rootName, nil
}

// ─── XML_BUILD ────────────────────────────────────────────────────────────────

func XMLBuildExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	inputPath := maputil.GetString(params.Data, "inputPath", "")
	if strings.TrimSpace(inputPath) == "" {
		return nil, fmt.Errorf("o caminho do objeto a converter é obrigatório")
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

	rootName := strings.TrimSpace(maputil.GetString(params.Data, "rootElement", ""))
	declaration := true
	if _, present := params.Data["declaration"]; present {
		declaration = maputil.GetBool(params.Data, "declaration", true)
	}
	pretty := true
	if _, present := params.Data["pretty"]; present {
		pretty = maputil.GetBool(params.Data, "pretty", true)
	}

	document, usedRoot, err := buildXMLDocument(value, rootName, declaration, pretty)
	if err != nil {
		return nil, err
	}

	varName := maputil.GetString(params.Data, "variableName", "xml")
	if varName == "" {
		varName = "xml"
	}

	return setPathInContext(map[string]any{}, varName, map[string]any{
		"xml":  document,
		"root": usedRoot,
	}), nil
}

// buildXMLDocument serializa o valor e devolve também o nome de raiz efivamente
// usado, que pode ter sido inferido do objeto.
func buildXMLDocument(value any, rootName string, declaration, pretty bool) (string, string, error) {
	content := value

	// Sem raiz explícita, um objeto com uma só chave já diz qual é o elemento raiz.
	if rootName == "" {
		if asMap, ok := value.(map[string]any); ok && len(asMap) == 1 {
			for k, v := range asMap {
				rootName = k
				content = v
			}
		}
	}
	if rootName == "" {
		rootName = "root"
	}

	if !xmlNameRegex.MatchString(localName(rootName)) {
		return "", "", fmt.Errorf("%q não é um nome de elemento XML válido", rootName)
	}

	var buf bytes.Buffer
	if declaration {
		buf.WriteString(xml.Header)
	}

	enc := xml.NewEncoder(&buf)
	if pretty {
		enc.Indent("", "  ")
	}

	if err := writeXMLElement(enc, rootName, content); err != nil {
		return "", "", err
	}
	if err := enc.Flush(); err != nil {
		return "", "", fmt.Errorf("falha ao finalizar o XML: %w", err)
	}

	return buf.String(), rootName, nil
}

// writeXMLElement escreve um valor sob o nome de elemento indicado.
func writeXMLElement(enc *xml.Encoder, name string, value any) error {
	if !xmlNameRegex.MatchString(localName(name)) {
		return fmt.Errorf("%q não é um nome de elemento XML válido", name)
	}

	switch typed := value.(type) {
	case []any:
		// Um array é um elemento repetido, não um elemento com filhos numerados.
		for _, item := range typed {
			if err := writeXMLElement(enc, name, item); err != nil {
				return err
			}
		}
		return nil

	case map[string]any:
		keys := sortedMapKeys(typed)

		start := xml.StartElement{Name: xml.Name{Local: name}}
		for _, k := range keys {
			if !strings.HasPrefix(k, xmlAttrPrefix) {
				continue
			}
			attrName := strings.TrimPrefix(k, xmlAttrPrefix)
			if !xmlNameRegex.MatchString(localName(attrName)) {
				return fmt.Errorf("%q não é um nome de atributo XML válido", attrName)
			}
			start.Attr = append(start.Attr, xml.Attr{
				Name:  xml.Name{Local: attrName},
				Value: scalarToString(typed[k]),
			})
		}

		if err := enc.EncodeToken(start); err != nil {
			return fmt.Errorf("falha ao escrever <%s>: %w", name, err)
		}

		if text, ok := typed[xmlTextKey]; ok {
			if err := enc.EncodeToken(xml.CharData([]byte(scalarToString(text)))); err != nil {
				return fmt.Errorf("falha ao escrever o texto de <%s>: %w", name, err)
			}
		}

		for _, k := range keys {
			if strings.HasPrefix(k, xmlAttrPrefix) || k == xmlTextKey {
				continue
			}
			if err := writeXMLElement(enc, k, typed[k]); err != nil {
				return err
			}
		}

		return enc.EncodeToken(start.End())

	default:
		start := xml.StartElement{Name: xml.Name{Local: name}}
		if err := enc.EncodeToken(start); err != nil {
			return fmt.Errorf("falha ao escrever <%s>: %w", name, err)
		}
		if text := scalarToString(value); text != "" {
			if err := enc.EncodeToken(xml.CharData([]byte(text))); err != nil {
				return fmt.Errorf("falha ao escrever o texto de <%s>: %w", name, err)
			}
		}
		return enc.EncodeToken(start.End())
	}
}

// sortedMapKeys ordena as chaves para que o XML seja determinístico. Sem isto, a
// ordem dos atributos e dos elementos seguiria a iteração do mapa — que em Go é
// aleatória — e o mesmo objeto produziria documentos diferentes a cada execução.
func sortedMapKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// scalarToString converte um valor escalar para o texto que aparece no XML.
// Números inteiros saem sem parte decimal: 2 e não 2.000000.
func scalarToString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case bool:
		return strconv.FormatBool(typed)
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(typed), 'f', -1, 32)
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case json.Number:
		return typed.String()
	default:
		return fmt.Sprintf("%v", typed)
	}
}
