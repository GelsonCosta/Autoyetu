package template

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"text/template"
	"time"

	json "github.com/goccy/go-json"

	"github.com/google/uuid"
)

// NOVO: Cache global para templates parseados
var templateCache sync.Map

var (
	builtins = map[string]bool{
		"if": true, "else": true, "end": true, "range": true, "with": true,
		"index": true, "json": true, "toJSON": true, "fromJSON": true,
		"len": true, "and": true, "or": true,
		"not": true, "eq": true, "ne": true, "lt": true, "le": true,
		"gt": true, "ge": true, "printf": true, "sprintf": true, "get": true,
		"default": true, "upper": true, "lower": true, "title": true,
		"trim": true, "split": true, "replace": true,
		"join": true, "contains": true, "hasPrefix": true, "hasSuffix": true,
		"add": true, "sub": true, "mul": true, "div": true,
		"ternary": true, "date": true, "uuid": true,
		"base64Encode": true, "base64Decode": true, "base64UrlEncode": true, "base64UrlDecode": true,
		"urlEncode": true, "urlDecode": true,
	}
	exprRegex      = regexp.MustCompile(`\{\{\s*([^\}]+?)\s*\}\}`)
	pathTokenRegex = regexp.MustCompile(`([a-zA-Z_$%][a-zA-Z0-9_$%]*)|\[(\d+)\]`)
	nodeRefRegex   = regexp.MustCompile(`\{\{\s*node\.([0-9a-fA-F\-]{36})\.(.+?)\s*\}\}`)
)

type pathToken struct {
	isIndex bool
	strVal  string
	numVal  int
}

// normalizeNodeRefs converte a sintaxe amigável para UUIDs em uma sintaxe que o text/template do Go entende.
func normalizeNodeRefs(tmpl string) string {
	return nodeRefRegex.ReplaceAllStringFunc(tmpl, func(match string) string {
		sub := nodeRefRegex.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}
		uuid := sub[1]
		path := sub[2]

		if strings.Contains(path, " ") {
			return match
		}

		return fmt.Sprintf(`{{get . "__byNode.%s.%s"}}`, uuid, path)
	})
}

func parsePathTokens(pathStr string) []pathToken {
	matches := pathTokenRegex.FindAllStringSubmatch(pathStr, -1)
	var tokens []pathToken
	for _, m := range matches {
		if m[1] != "" {
			var idx int
			if n, _ := fmt.Sscanf(m[1], "%d", &idx); n == 1 && isOnlyDigits(m[1]) {
				tokens = append(tokens, pathToken{isIndex: true, numVal: idx})
			} else {
				tokens = append(tokens, pathToken{isIndex: false, strVal: m[1]})
			}
		} else if m[2] != "" {
			var idx int
			fmt.Sscanf(m[2], "%d", &idx)
			tokens = append(tokens, pathToken{isIndex: true, numVal: idx})
		}
	}
	return tokens
}

func isOnlyDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return err == nil
}

func splitArgs(expr string) []string {
	var tokens []string
	var current strings.Builder
	inDoubleQuotes := false
	inSingleQuotes := false
	parenDepth := 0
	escaped := false

	for i := 0; i < len(expr); i++ {
		ch := expr[i]

		if escaped {
			current.WriteByte(ch)
			escaped = false
			continue
		}

		if ch == '\\' && (inDoubleQuotes || inSingleQuotes) {
			current.WriteByte(ch)
			escaped = true
			continue
		}

		if ch == '"' && !inSingleQuotes {
			inDoubleQuotes = !inDoubleQuotes
			current.WriteByte(ch)
			continue
		}

		if ch == '\'' && !inDoubleQuotes {
			inSingleQuotes = !inSingleQuotes
			current.WriteByte(ch)
			continue
		}

		if !inDoubleQuotes && !inSingleQuotes {
			if ch == '(' {
				parenDepth++
				current.WriteByte(ch)
				continue
			} else if ch == ')' {
				if parenDepth > 0 {
					parenDepth--
				}
				current.WriteByte(ch)
				continue
			}

			if (ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r') && parenDepth == 0 {
				if current.Len() > 0 {
					tokens = append(tokens, current.String())
					current.Reset()
				}
				continue
			}
		}

		current.WriteByte(ch)
	}

	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}

func normalizeToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	if isNumber(token) ||
		strings.HasPrefix(token, `"`) || strings.HasPrefix(token, `'`) ||
		token == "true" || token == "false" || token == "nil" {
		return token
	}

	if strings.HasPrefix(token, "(") && strings.HasSuffix(token, ")") {
		inner := token[1 : len(token)-1]
		return "(" + convertPathToTemplate(inner) + ")"
	}

	cleanExpr := token
	if strings.HasPrefix(cleanExpr, "$.") {
		cleanExpr = cleanExpr[2:]
	} else if strings.HasPrefix(cleanExpr, "$") && len(cleanExpr) > 1 && cleanExpr[1] != '{' {
		cleanExpr = cleanExpr[1:]
	} else if strings.HasPrefix(cleanExpr, ".") {
		cleanExpr = cleanExpr[1:]
	}

	return fmt.Sprintf(`(get . %q)`, cleanExpr)
}

func convertPathToTemplate(expr string) string {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return ""
	}

	parts := splitArgs(expr)
	if len(parts) > 0 {
		firstToken := parts[0]
		if builtins[firstToken] {
			var normParts []string
			normParts = append(normParts, firstToken)
			for _, arg := range parts[1:] {
				normParts = append(normParts, normalizeToken(arg))
			}
			return strings.Join(normParts, " ")
		}
	}

	return normalizeToken(expr)
}

// IndexValue indexes any slice type.
//
// This used to accept only []any, but the engine publishes slices as []map[string]any (node outputs,
// input items, sandbox results, HTTP payloads...). Every template such as "codigoRegistos.codigoRegistos[0].entity"
// or "items[0].id" therefore resolved to nothing at runtime while the editor preview — which is
// TypeScript and does not care about Go slice types — resolved it correctly. That mismatch is what
// made dynamic values silently disappear from sent emails and messages.
func IndexValue(value any, index int) any {
	if index < 0 {
		return nil
	}

	switch typed := value.(type) {
	case []any:
		if index < len(typed) {
			return typed[index]
		}
		return nil
	case []map[string]any:
		if index < len(typed) {
			return typed[index]
		}
		return nil
	}

	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Slice, reflect.Array:
		if index < reflected.Len() {
			return reflected.Index(index).Interface()
		}
	}

	return nil
}

// normalizeTemplate garante suporte a JSONPath ($.users.data[0].id) e notação de ponto (my.var)
func normalizeTemplate(tmpl string) string {
	return exprRegex.ReplaceAllStringFunc(tmpl, func(match string) string {
		sub := exprRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		expr := strings.TrimSpace(sub[1])

		converted := convertPathToTemplate(expr)
		return "{{" + converted + "}}"
	})
}

// toFloat movida para função de pacote para evitar mutação concorrente em globalFuncMap
func toFloat(v any) float64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case int32:
		return float64(val)
	case string:
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
		return 0
	case bool:
		if val {
			return 1
		}
		return 0
	default:
		return 0
	}
}

// toNumOp movida para função de pacote para evitar mutação concorrente em globalFuncMap
func toNumOp(a, b any, op string) any {
	fa, fb := toFloat(a), toFloat(b)
	var res float64
	switch op {
	case "+":
		res = fa + fb
	case "-":
		res = fa - fb
	case "*":
		res = fa * fb
	case "/":
		if fb == 0 {
			return 0
		}
		res = fa / fb
	}
	if res == float64(int64(res)) {
		return int64(res)
	}
	return res
}

// globalFuncMap é o mapa de funções disponíveis para os templates.
// Declarado globalmente para evitar realocação a cada chamada de Render().
var globalFuncMap = template.FuncMap{
	"json": func(v any) string {
		b, _ := json.Marshal(v)
		return string(b)
	},
	"toJSON": func(v any) string {
		b, _ := json.Marshal(v)
		return string(b)
	},
	"fromJSON": func(s string) any {
		var result any
		_ = json.Unmarshal([]byte(s), &result)
		return result
	},
	"upper":   strings.ToUpper,
	"lower":   strings.ToLower,
	"title":   strings.Title,
	"trim":    strings.TrimSpace,
	"split":   strings.Split,
	"replace": strings.ReplaceAll,
	"join": func(sep string, arr any) string {
		switch v := arr.(type) {
		case []string:
			return strings.Join(v, sep)
		case []any:
			parts := make([]string, len(v))
			for i, item := range v {
				parts[i] = fmt.Sprintf("%v", item)
			}
			return strings.Join(parts, sep)
		default:
			return fmt.Sprintf("%v", arr)
		}
	},
	"contains":  strings.Contains,
	"hasPrefix": strings.HasPrefix,
	"hasSuffix": strings.HasSuffix,
	"ternary": func(cond bool, a, b any) any {
		if cond {
			return a
		}
		return b
	},
	"date": func(format string) string {
		return time.Now().Format(format)
	},
	"uuid": func() string {
		return uuid.New().String()
	},
	"sprintf": fmt.Sprintf,
	"printf":  fmt.Sprintf,
	"base64Encode": func(s string) string {
		return base64.StdEncoding.EncodeToString([]byte(s))
	},
	"base64Decode": func(s string) string {
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return s
		}
		return string(b)
	},
	"base64UrlEncode": func(s string) string {
		return base64.URLEncoding.EncodeToString([]byte(s))
	},
	"base64UrlDecode": func(s string) string {
		b, err := base64.URLEncoding.DecodeString(s)
		if err != nil {
			return s
		}
		return string(b)
	},
	"urlEncode": url.QueryEscape,
	"urlDecode": func(s string) string {
		u, err := url.QueryUnescape(s)
		if err != nil {
			return s
		}
		return u
	},
	"default": func(defaultValue, value any) any {
		if value == nil || value == "" {
			return defaultValue
		}
		return value
	},
	"get": func(m any, path string) any {
		tokens := parsePathTokens(path)
		var current any = m
		for _, tok := range tokens {
			if current == nil {
				return ""
			}
			if tok.isIndex {
				indexed := IndexValue(current, tok.numVal)
				if indexed == nil {
					return ""
				}
				current = indexed
			} else {
				if valMap, ok := current.(map[string]any); ok {
					current = valMap[tok.strVal]
				} else if valMapAny, ok := current.(map[any]any); ok {
					current = valMapAny[tok.strVal]
				} else {
					return ""
				}
			}
		}
		if current == nil {
			return ""
		}
		return current
	},
	"add": func(a, b any) any { return toNumOp(a, b, "+") },
	"sub": func(a, b any) any { return toNumOp(a, b, "-") },
	"mul": func(a, b any) any { return toNumOp(a, b, "*") },
	"div": func(a, b any) any { return toNumOp(a, b, "/") },
}

// Render processa um template com os dados do context
func Render(templateStr string, context map[string]any) (string, error) {
	if templateStr == "" {
		return "", nil
	}

	// Otimização de Cache: Busca pela string original para pular o custo de Regex (normalizeNodeRefs + normalizeTemplate) em cache hits
	var tmpl *template.Template
	if cached, ok := templateCache.Load(templateStr); ok {
		tmpl = cached.(*template.Template)
	} else {
		normalizedStr := normalizeNodeRefs(templateStr)
		normalizedStr = normalizeTemplate(normalizedStr)

		var err error
		tmpl, err = template.New("expr").Funcs(globalFuncMap).Option("missingkey=zero").Parse(normalizedStr)
		if err != nil {
			return "", fmt.Errorf("template inválido: %w", err)
		}
		templateCache.Store(templateStr, tmpl)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, context); err != nil {
		return "", fmt.Errorf("falha ao executar template: %w", err)
	}

	return strings.TrimSpace(buf.String()), nil
}

// Interpolate é um alias para Render
func Interpolate(templateStr string, context map[string]any) (string, error) {
	return Render(templateStr, context)
}

// ExtractVariables retorna nomes das variáveis disponíveis no nível raiz do context
func ExtractVariables(context map[string]any) []string {
	var vars []string
	if context == nil {
		return vars
	}
	for k := range context {
		vars = append(vars, k)
	}
	return vars
}
