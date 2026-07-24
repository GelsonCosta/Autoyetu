package template

import (
	"bytes"
	"encoding/json"
	"fmt"
	"text/template"
)

// Render processa um template com os dados do context
// Suporta: {{.variable}}, {{.variable.field}}, {{index .array 0}}
func Render(templateStr string, context map[string]any) (string, error) {
	if templateStr == "" {
		return "", nil
	}

	funcMap := template.FuncMap{
		"json": func(v any) string {
			bytes, _ := json.Marshal(v)
			return string(bytes)
		},
	}

	tmpl, err := template.New("expr").Funcs(funcMap).Parse(templateStr)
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
