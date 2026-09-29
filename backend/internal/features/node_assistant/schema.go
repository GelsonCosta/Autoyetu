// Package node_assistant writes custom node definitions from a description.
//
// It is a sibling of the workflow copilot rather than part of it: that one plans a graph and
// compiles an IR, and this one authors a descriptor plus the code that reads it. They share the
// model client, the streaming events and the shape of the tool loop, and nothing else.
package node_assistant

// DescriptorSchema is the contract for a custom node's descriptor.
//
// It is defined here, in Go, because two consumers need the same answer: the model, which is
// constrained by it while generating, and the editor, which validates the descriptor JSON tab
// against it. It used to exist only as a hand-written copy in the frontend, which had already
// drifted — its property-type enum rejected `credential`, a type the form has always rendered.
func DescriptorSchema() map[string]any {
	return map[string]any{
		"type":        "object",
		"description": "Definição do nó: o que o formulário mostra e como o nó se apresenta no canvas.",
		"required":    []string{"type", "displayName", "category", "properties"},
		"properties": map[string]any{
			"type": map[string]any{
				"type":        "string",
				"description": "Identificador único em maiúsculas, ex: CUSTOM_APPYPAY_CREATE_INVOICE.",
			},
			"displayName": map[string]any{
				"type":        "string",
				"description": "Título mostrado no seletor de nós e no canvas. Curto, 2 a 4 palavras.",
			},
			"description": map[string]any{
				"type":        "string",
				"description": "Uma frase sobre o que o nó faz.",
			},
			"icon": map[string]any{
				"type":        "string",
				"description": "Nome de ícone Lucide (globe, bot, zap, box, code, hash, file-text).",
			},
			"category": map[string]any{
				"type":        "string",
				"enum":        []string{"action", "transform", "trigger", "flow"},
				"description": "action para nós que fazem algo, transform para os que só alteram dados.",
			},
			"rootCategoryId": map[string]any{"type": "string"},
			"groupId":        map[string]any{"type": "string"},
			"version":        map[string]any{"type": "number", "default": 1},
			"inputs":         portsSchema("Portas de entrada. Normalmente uma só, chamada main."),
			"outputs":        portsSchema("Portas de saída. Normalmente uma só, chamada main."),
			"properties": map[string]any{
				"type": "array",
				"description": "Os campos do formulário. Cada um vira um valor em $params dentro do código — " +
					"os nomes têm de ser exatamente os que o código lê.",
				"items": map[string]any{
					"type":     "object",
					"required": []string{"displayName", "name", "type"},
					"properties": map[string]any{
						"displayName": map[string]any{"type": "string", "description": "Etiqueta acima do campo."},
						"name": map[string]any{
							"type":        "string",
							"description": "Chave lida no código como $params.<name>. camelCase, sem acentos nem espaços.",
						},
						"type": map[string]any{
							"type": "string",
							"enum": []string{
								"string", "number", "boolean", "options", "json",
								"keyValuePairs", "collection", "credential", "resourceLocator", "javascript",
							},
							"description": "credential desenha o seletor de credenciais do workspace.",
						},
						"default":     map[string]any{"description": "Valor inicial do campo."},
						"required":    map[string]any{"type": "boolean", "default": false},
						"description": map[string]any{"type": "string", "description": "Texto de ajuda sob o campo."},
						"placeholder": map[string]any{"type": "string"},
						"group": map[string]any{
							"type": "string", "enum": []string{"parameter", "setting"}, "default": "parameter",
						},
						"options": map[string]any{
							"type":        "array",
							"description": "Só para type=options.",
							"items": map[string]any{
								"type":     "object",
								"required": []string{"name", "value"},
								"properties": map[string]any{
									"name":        map[string]any{"type": "string"},
									"value":       map[string]any{},
									"description": map[string]any{"type": "string"},
								},
							},
						},
						"displayOptions": map[string]any{
							"type":        "object",
							"description": "Mostra o campo só quando outro tem certo valor: {\"show\":{\"authType\":[\"bearer\"]}}.",
						},
					},
				},
			},
		},
	}
}

// BuildDraftJSONSchema constrains the copilot's whole answer, not just the descriptor: the two
// artefacts it writes have to arrive together, so they are one object.
func BuildDraftJSONSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"thinking", "explanation", "descriptor", "executionConfig"},
		"properties": map[string]any{
			"thinking": map[string]any{
				"type":        "string",
				"description": "Raciocínio em português (PT-PT): que campos o nó precisa e o que o código faz.",
			},
			"explanation": map[string]any{
				"type": "string",
				"description": "Resposta ao utilizador: uma frase de abertura e até 4 bullets markdown, " +
					"um por campo ou decisão principal.",
			},
			"descriptor": DescriptorSchema(),
			"executionConfig": map[string]any{
				"type":        "object",
				"description": "Para nós CODE: {\"code\": \"...\"}. Para os outros tipos, a configuração do executor.",
				"properties": map[string]any{
					"code": map[string]any{
						"type": "string",
						"description": "JavaScript do nó. Lê $params.<campo>, $json, $credentials; escreve com " +
							"return {...} e pode usar console.log e await $http({...}).",
					},
				},
			},
		},
	}
}

func portsSchema(description string) map[string]any {
	return map[string]any{
		"type":        "array",
		"description": description,
		"items": map[string]any{
			"type":     "object",
			"required": []string{"name", "type"},
			"properties": map[string]any{
				"name": map[string]any{"type": "string"},
				"type": map[string]any{"type": "string", "default": "main"},
			},
		},
	}
}
