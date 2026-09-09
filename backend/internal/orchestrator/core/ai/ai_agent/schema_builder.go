package ai_agent

import (
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// BuildOpenAIToolSchema builds an OpenAPI Function Calling definition for a tool via schema reflection
func BuildOpenAIToolSchema(t ToolDefinition) map[string]any {
	sanitizedName := sanitizeToolName(t.Name)
	props, reqFields, desc := buildToolPropertiesAndDescription(t, false)

	paramsObj := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(reqFields) > 0 {
		paramsObj["required"] = reqFields
	}

	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        sanitizedName,
			"description": desc,
			"parameters":  paramsObj,
		},
	}
}

// BuildGeminiToolSchema builds a Gemini Function Declaration for a tool via schema reflection
func BuildGeminiToolSchema(t ToolDefinition) map[string]any {
	sanitizedName := sanitizeToolName(t.Name)
	props, reqFields, desc := buildToolPropertiesAndDescription(t, true)

	paramsObj := map[string]any{
		"type":       "OBJECT",
		"properties": props,
	}
	if len(reqFields) > 0 {
		paramsObj["required"] = reqFields
	}

	return map[string]any{
		"name":        sanitizedName,
		"description": desc,
		"parameters":  paramsObj,
	}
}

// buildToolPropertiesAndDescription inspects NodeDescriptor.Properties or builtin types
func buildToolPropertiesAndDescription(t ToolDefinition, isGemini bool) (map[string]any, []string, string) {
	effectiveDesc := t.Description

	// 0. Built-in: MCP (Model Context Protocol) tool with explicit JSON Schema
	if (t.Type == "mcp" || t.InputSchema != nil) && len(t.InputSchema) > 0 {
		props, req := parseMCPInputSchema(t.InputSchema, isGemini)
		return props, req, effectiveDesc
	}

	// 1. Built-in: Code sandbox tool
	if t.Type == "code" {
		codeType := "string"
		argsType := "object"
		if isGemini {
			codeType = "STRING"
			argsType = "OBJECT"
		}
		props := map[string]any{
			"code": map[string]any{
				"type":        codeType,
				"description": "O código JavaScript a ser executado no sandbox QuickJS. O script DEVE conter 'return' com o resultado final (ex: 'const arr = []; for(let i=1; i<=5; i++) { arr.push(i); } return arr;').",
			},
			"args": map[string]any{
				"type":        argsType,
				"description": "Objeto JSON opcional com parâmetros de entrada para o script.",
			},
		}
		if effectiveDesc == "" {
			effectiveDesc = "Executa um script JavaScript arbitrário em um sandbox seguro e retorna o resultado."
		}
		return props, []string{"code"}, effectiveDesc
	}

	// 2. Built-in: HTTP fetcher tool
	if t.Type == "http" {
		strType := "string"
		objType := "object"
		if isGemini {
			strType = "STRING"
			objType = "OBJECT"
		}
		props := map[string]any{
			"url": map[string]any{
				"type":        strType,
				"description": "URL completa da requisição HTTP (ex: https://api.exemplo.com/dados).",
			},
			"method": map[string]any{
				"type":        strType,
				"description": "Método HTTP a utilizar (GET, POST, PUT, DELETE, PATCH). Padrão é GET.",
				"enum":        []string{"GET", "POST", "PUT", "DELETE", "PATCH"},
			},
			"headers": map[string]any{
				"type":        objType,
				"description": "Cabeçalhos HTTP em objeto chave-valor.",
			},
			"body": map[string]any{
				"type":        objType,
				"description": "Corpo da requisição JSON para métodos POST, PUT ou PATCH.",
			},
			"query": map[string]any{
				"type":        strType,
				"description": "Query string ou termo de busca opcional.",
			},
		}
		var req []string
		if t.URL == "" && (t.NodeData == nil || t.NodeData["url"] == nil || fmt.Sprint(t.NodeData["url"]) == "") {
			req = append(req, "url")
		}
		if effectiveDesc == "" {
			effectiveDesc = "Realiza requisições HTTP RESTful a endpoints e APIs externas."
		}
		return props, req, effectiveDesc
	}

	// 3. Built-in: Knowledge Base Retriever
	if t.Type == "retriever" {
		strType := "string"
		if isGemini {
			strType = "STRING"
		}
		props := map[string]any{
			"query": map[string]any{
				"type":        strType,
				"description": "Consulta de busca semântica ou palavras-chave na base de conhecimento.",
			},
		}
		if effectiveDesc == "" {
			effectiveDesc = "Consulta a base vetorial de conhecimento e documentos internos."
		}
		return props, []string{"query"}, effectiveDesc
	}

	// 4. Built-in: Call Workflow
	if t.Type == "workflow" {
		objType := "object"
		if isGemini {
			objType = "OBJECT"
		}
		props := map[string]any{
			"args": map[string]any{
				"type":        objType,
				"description": "Dados de entrada em JSON a repassar para a execução do sub-workflow.",
			},
		}
		if effectiveDesc == "" {
			effectiveDesc = "Invoca e executa um sub-workflow secundário registrado."
		}
		return props, nil, effectiveDesc
	}

	// 5. Universal Node Reflection via NodeDescriptor.Properties
	targetNodeType := t.TargetNode
	if targetNodeType == "" {
		targetNodeType = t.Name
	}

	desc, ok := lookupDescriptor(targetNodeType)
	if ok {
		// Consolidate effective description including user AI instructions
		if fullPrompt := desc.GetEffectiveToolDescription(t.NodeData); fullPrompt != "" {
			effectiveDesc = fullPrompt
		} else if effectiveDesc == "" {
			effectiveDesc = desc.Description
		}

		props := make(map[string]any)
		var reqFields []string

		for _, prop := range desc.Properties {
			// Skip internal system-level properties
			if shouldSkipProperty(prop) {
				continue
			}

			propSchema := buildPropertySchema(prop, t.NodeData, isGemini)
			props[prop.Name] = propSchema

			// Check if required
			if prop.Required {
				// If the user already configured a non-empty value in the canvas node, don't mandate it for the LLM
				if !isAlreadyConfigured(prop.Name, t.NodeData) {
					reqFields = append(reqFields, prop.Name)
				}
			}
		}

		if len(props) > 0 {
			return props, reqFields, effectiveDesc
		}
	}

	// 6. Generic Fallback if descriptor properties are unavailable
	return buildGenericFallbackProps(effectiveDesc, isGemini)
}

func lookupDescriptor(nodeType string) (node_definition.NodeDescriptor, bool) {
	if desc, ok := node_definition.GetGlobalDescriptor(nodeType); ok {
		return desc, true
	}
	trimmed := strings.TrimSpace(nodeType)
	if desc, ok := node_definition.GetGlobalDescriptor(trimmed); ok {
		return desc, true
	}
	upper := strings.ToUpper(trimmed)
	if desc, ok := node_definition.GetGlobalDescriptor(upper); ok {
		return desc, true
	}
	return node_definition.NodeDescriptor{}, false
}

func shouldSkipProperty(prop node_definition.NodeProperty) bool {
	pName := strings.ToLower(strings.TrimSpace(prop.Name))
	pType := strings.ToLower(strings.TrimSpace(prop.Type))

	if pName == "credentialid" || pType == "credential" || strings.HasSuffix(pName, "credentialid") {
		return true
	}
	if pName == "variablename" || pName == "aidescription" {
		return true
	}
	return false
}

func isAlreadyConfigured(propName string, nodeData map[string]any) bool {
	if nodeData == nil {
		return false
	}
	val, exists := nodeData[propName]
	if !exists || val == nil {
		return false
	}
	if s, ok := val.(string); ok && strings.TrimSpace(s) == "" {
		return false
	}
	return true
}

func buildPropertySchema(prop node_definition.NodeProperty, nodeData map[string]any, isGemini bool) map[string]any {
	schemaType := mapType(prop.Type, isGemini)
	schema := map[string]any{
		"type": schemaType,
	}

	// Description and context enrichment
	desc := prop.Description
	if desc == "" {
		desc = prop.DisplayName
	}
	if prop.Placeholder != "" && !strings.Contains(desc, prop.Placeholder) {
		desc += fmt.Sprintf(" (ex: %s)", prop.Placeholder)
	}

	if isAlreadyConfigured(prop.Name, nodeData) {
		configuredVal := nodeData[prop.Name]
		desc += fmt.Sprintf(" [Pré-configurado no workflow: %v. Opcional - envie apenas se desejar sobrescrever]", configuredVal)
	}

	// Add special hints for media and recipients
	lowerName := strings.ToLower(prop.Name)
	if strings.Contains(lowerName, "document") || strings.Contains(lowerName, "file") ||
		strings.Contains(lowerName, "binary") || strings.Contains(lowerName, "attachment") ||
		strings.Contains(lowerName, "photo") || strings.Contains(lowerName, "media") {
		desc += " DICA: Se você baixou um arquivo em um passo anterior (ex: Google Drive), passe 'data' ou o nome do arquivo que ele será enviado automaticamente."
	}
	if lowerName == "to" || lowerName == "chatid" || lowerName == "channelid" || lowerName == "recipient" {
		desc += " Identificador do destinatário (telefone, chat ID ou canal de destino)."
	}

	schema["description"] = strings.TrimSpace(desc)

	// Enum Options
	if len(prop.Options) > 0 {
		var enumVals []string
		for _, opt := range prop.Options {
			if opt.Value != nil {
				enumVals = append(enumVals, fmt.Sprint(opt.Value))
			}
		}
		if len(enumVals) > 0 {
			schema["enum"] = enumVals
		}
	}

	return schema
}

func mapType(pType string, isGemini bool) string {
	lower := strings.ToLower(strings.TrimSpace(pType))
	if isGemini {
		switch lower {
		case "string", "resourcelocator", "options":
			return "STRING"
		case "number", "integer":
			return "NUMBER"
		case "boolean":
			return "BOOLEAN"
		case "json", "keyvaluepairs":
			return "OBJECT"
		case "collection":
			return "ARRAY"
		default:
			return "STRING"
		}
	}

	switch lower {
	case "string", "resourcelocator", "options":
		return "string"
	case "number", "integer":
		return "number"
	case "boolean":
		return "boolean"
	case "json", "keyvaluepairs":
		return "object"
	case "collection":
		return "array"
	default:
		return "string"
	}
}

func buildGenericFallbackProps(desc string, isGemini bool) (map[string]any, []string, string) {
	strType := "string"
	objType := "object"
	if isGemini {
		strType = "STRING"
		objType = "OBJECT"
	}

	props := map[string]any{
		"query": map[string]any{
			"type":        strType,
			"description": "Parâmetro principal ou consulta para a ferramenta.",
		},
		"to": map[string]any{
			"type":        strType,
			"description": "Destinatário, identificador de canal ou telefone (se aplicável).",
		},
		"subject": map[string]any{
			"type":        strType,
			"description": "Assunto ou título (se aplicável).",
		},
		"message": map[string]any{
			"type":        strType,
			"description": "Corpo, mensagem ou texto principal (se aplicável).",
		},
		"input": map[string]any{
			"type":        objType,
			"description": "Dados estruturados em JSON para parâmetros complexos.",
		},
	}

	return props, nil, desc
}

func parseMCPInputSchema(schema map[string]any, isGemini bool) (map[string]any, []string) {
	rawProps, _ := schema["properties"].(map[string]any)
	if rawProps == nil {
		rawProps = make(map[string]any)
	}

	var reqFields []string
	if reqRaw, ok := schema["required"].([]string); ok {
		reqFields = reqRaw
	} else if reqAny, ok := schema["required"].([]any); ok {
		for _, item := range reqAny {
			if s, ok := item.(string); ok {
				reqFields = append(reqFields, s)
			}
		}
	}

	props := make(map[string]any)
	for k, v := range rawProps {
		if propDef, ok := v.(map[string]any); ok {
			pCopy := make(map[string]any)
			for pk, pv := range propDef {
				pCopy[pk] = pv
			}
			if isGemini {
				if tVal, ok := pCopy["type"].(string); ok {
					pCopy["type"] = strings.ToUpper(tVal)
				}
				if items, ok := pCopy["items"].(map[string]any); ok {
					itemsCopy := make(map[string]any)
					for ik, iv := range items {
						itemsCopy[ik] = iv
					}
					if itType, ok := itemsCopy["type"].(string); ok {
						itemsCopy["type"] = strings.ToUpper(itType)
					}
					pCopy["items"] = itemsCopy
				}
			}
			props[k] = pCopy
		}
	}

	return props, reqFields
}
