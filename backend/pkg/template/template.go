package template

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"text/template"
)

var (
	builtins = map[string]bool{
		"if": true, "else": true, "end": true, "range": true, "with": true,
		"index": true, "json": true, "len": true, "and": true, "or": true,
		"not": true, "eq": true, "ne": true, "lt": true, "le": true,
		"gt": true, "ge": true, "printf": true, "sprintf": true, "get": true,
		"default": true, "upper": true, "lower": true, "title": true,
		"trim": true, "split": true, "replace": true,
	}
	exprRegex = regexp.MustCompile(`\{\{\s*([^\}]+?)\s*\}\}`)
)

// normalizeTemplate garante que expressões como {{my.var}} sejam convertidas para {{.my.var}}
func normalizeTemplate(tmpl string) string {
	return exprRegex.ReplaceAllStringFunc(tmpl, func(match string) string {
		sub := exprRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		expr := strings.TrimSpace(sub[1])

		// Se a expressão já começa com '.', '$' ou '(', mantemos
		if strings.HasPrefix(expr, ".") || strings.HasPrefix(expr, "$") || strings.HasPrefix(expr, "(") {
			return "{{" + expr + "}}"
		}

		// Verifica o primeiro token da expressão
		parts := strings.Fields(expr)
		if len(parts) > 0 {
			firstToken := parts[0]
			if builtins[firstToken] {
				return "{{" + expr + "}}"
			}
		}

		// Adiciona o ponto inicial
		return "{{." + expr + "}}"
	})
}

// Render processa um template com os dados do context
// Suporta: {{variable}}, {{.variable}}, {{variable.field.subfield}}, {{json variable}}
func Render(templateStr string, context map[string]any) (string, error) {
	if templateStr == "" {
		return "", nil
	}

	normalizedStr := normalizeTemplate(templateStr)
	normalizedStr = "{{ $node := . }}" + normalizedStr

	funcMap := template.FuncMap{
		"json": func(v any) string {
			bytes, _ := json.Marshal(v)
			return string(bytes)
		},
		"upper":   strings.ToUpper,
		"lower":   strings.ToLower,
		"title":   strings.Title,
		"trim":    strings.TrimSpace,
		"split":   strings.Split,
		"replace": strings.ReplaceAll,
		"default": func(defaultValue, value any) any {
			if value == nil || value == "" {
				return defaultValue
			}
			return value
		},
		"get": func(m any, path string) any {
			parts := strings.Split(path, ".")
			var current any = m
			for _, part := range parts {
				if part == "" {
					continue
				}
				if valMap, ok := current.(map[string]any); ok {
					current = valMap[part]
				} else if valMapAny, ok := current.(map[any]any); ok {
					current = valMapAny[part]
				} else {
					return nil
				}
			}
			return current
		},
	}

	tmpl, err := template.New("expr").Funcs(funcMap).Option("missingkey=zero").Parse(normalizedStr)
	if err != nil {
		return "", fmt.Errorf("template inválido: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, context); err != nil {
		return "", fmt.Errorf("falha ao executar template: %w", err)
	}

	return buf.String(), nil
}

// ExtractVariables retorna nomes das variáveis disponíveis no nível raiz do context
func ExtractVariables(context map[string]any) []string {
	var vars []string
	for k := range context {
		vars = append(vars, k)
	}
	return vars
}
