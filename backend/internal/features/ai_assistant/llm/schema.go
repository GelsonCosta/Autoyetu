package llm

import (
	"os"
	"sort"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/plan"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// maxTokensFromEnv returns the completion budget configured by the operator, or 0 for the
// provider default. Bounding the output protects against runaway generations.
func maxTokensFromEnv() int {
	value := strings.TrimSpace(os.Getenv("AI_COPILOT_MAX_TOKENS"))
	if value == "" {
		return 0
	}

	total := 0
	for _, r := range value {
		if r < '0' || r > '9' {
			return 0
		}
		total = total*10 + int(r-'0')
	}
	return total
}

// requestedSchema extracts the JSON Schema from the optional completion options.
func requestedSchema(opts []domain.CompletionOptions) map[string]any {
	if len(opts) == 0 {
		return nil
	}
	return opts[0].JSONSchema
}

// BuildPlanJSONSchema derives a JSON Schema for the plan IR directly from the registry.
//
// The schema is intentionally non-strict about free-form structures ("params"): node parameters
// differ per type and cannot be enumerated generically, so we constrain what actually matters for
// correctness — the capability vocabulary, the branch handles and the architecture naming.
func BuildPlanJSONSchema(workspaceID string) map[string]any {
	capabilityProperty := map[string]any{
		"type":        "string",
		"description": "Capability do passo (ex: HTTP_REQUEST, NOTIFY_SLACK, LOGIC_IF) ou um tipo de nó registado.",
	}
	if vocabulary := CapabilityVocabulary(workspaceID); len(vocabulary) > 0 {
		capabilityProperty["enum"] = vocabulary
	}

	handleDescription := "Porta de saída do passo de origem. Usa 'main' por omissão; nos nós com mais " +
		"do que uma saída, o nome exato está na lista abaixo. " +
		"SWITCH: a porta de cada caso é o NOME que lhe deste no campo name do case (ex: \"alta\"), " +
		"e default para o que não casa — liga cada caso à sua porta, senão tudo cai no default. " +
		"LOOP e LOOP_OVER_ITEMS: 'loop' liga ao corpo e 'done' ao que vem depois; além disso o corpo " +
		"tem de voltar ao nó do loop, senão ele corre uma vez e para. " +
		"MERGE: junta ramos paralelos em portas separadas ('input_0', 'input_1'). NUNCA ligues ramos mutuamente exclusivos de SWITCH ou LOGIC_IF ao mesmo MERGE, pois causa deadlock em tempo de execução."
	if byType := node_definition.OutputHandlesByType(workspaceID); byType != "" {
		handleDescription += " Portas: " + byType + "."
	}
	handleProperty := map[string]any{
		"type":        "string",
		"description": handleDescription,
	}
	// No enum here, deliberately.
	//
	// It was an enum, and it did more harm than good: a SWITCH's branches are named after the cases
	// the node itself declares, so the correct handle is not knowable when this schema is built. The
	// constraint therefore blocked the right answer — first "case_0", then the case names — leaving
	// the model to fall back to "default" for every branch, which routes everything the same way and
	// raises nothing. The real ports are listed in the description, and validateEdges rejects a
	// handle that no node declares.

	paramsDescription := "Parâmetros reais do nó, pelas chaves que o executor lê — não por nomes " +
		"inventados. Consulta get_node_schema para o schema completo de um nó."
	if byType := node_definition.PropertyNamesByType(workspaceID); byType != "" {
		paramsDescription += " Nós core: " + byType + "."
	}

	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"thinking": map[string]any{
				"type":        "string",
				"description": "Raciocínio passo a passo em português (PT-PT/PT-BR).",
			},
			"explanation": map[string]any{
				"type": "string",
				"description": "Resposta mostrada ao utilizador no chat: uma frase de abertura e até 4 " +
					"bullets markdown (\"- \"), um por passo principal, com a ação e o nó que a executa.",
			},
			"architectureType": map[string]any{
				"type": "string",
				"enum": []string{
					string(domain.ArchDeterministic),
					string(domain.ArchAgentic),
					string(domain.ArchMultiAgent),
				},
			},
			"steps": map[string]any{
				"type":        "array",
				"description": "Passos do workflow, pela ordem de execução, começando pelo trigger.",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"id":           map[string]any{"type": "string"},
						"capability":   capabilityProperty,
						"purpose":      map[string]any{"type": "string"},
						"variableName": map[string]any{"type": "string"},
						"params": map[string]any{
							"type":        "object",
							"description": paramsDescription,
						},
					},
					"required": []string{"id", "capability"},
				},
			},
			"connections": map[string]any{
				"type":        "array",
				"description": "Ligações entre passos, referenciando os respetivos 'id'.",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"from":   map[string]any{"type": "string"},
						"to":     map[string]any{"type": "string"},
						"branch": handleProperty,
					},
					"required": []string{"from", "to"},
				},
			},
		},
		"required": []string{"thinking", "explanation", "architectureType", "steps", "connections"},
	}
}

// CapabilityVocabulary is the closed vocabulary accepted in the "capability" field: every curated
// capability plus every registered node type, so uncommon integrations remain expressible.
func CapabilityVocabulary(workspaceID string) []string {
	unique := make(map[string]bool)

	for _, capability := range plan.CapabilityCatalog(workspaceID) {
		unique[capability.ID] = true
	}
	for _, nodeType := range node_definition.AllowedNodeTypes(workspaceID) {
		unique[nodeType] = true
	}

	vocabulary := make([]string, 0, len(unique))
	for entry := range unique {
		vocabulary = append(vocabulary, entry)
	}
	sort.Strings(vocabulary)

	return vocabulary
}

// toGeminiSchema converts a JSON Schema into the OpenAPI subset accepted by Gemini's
// responseSchema (upper-case type names, no additionalProperties/$schema keywords).
func toGeminiSchema(schema map[string]any) map[string]any {
	converted := make(map[string]any, len(schema))

	for key, value := range schema {
		switch key {
		case "additionalProperties", "$schema", "strict":
			continue
		case "type":
			if typeName, ok := value.(string); ok {
				converted[key] = strings.ToUpper(typeName)
				continue
			}
			converted[key] = value
		case "properties":
			props, ok := value.(map[string]any)
			if !ok {
				converted[key] = value
				continue
			}
			inner := make(map[string]any, len(props))
			for name, raw := range props {
				if child, ok := raw.(map[string]any); ok {
					inner[name] = toGeminiSchema(child)
					continue
				}
				inner[name] = raw
			}
			converted[key] = inner
		case "items":
			if child, ok := value.(map[string]any); ok {
				converted[key] = toGeminiSchema(child)
				continue
			}
			converted[key] = value
		default:
			converted[key] = value
		}
	}

	return converted
}
