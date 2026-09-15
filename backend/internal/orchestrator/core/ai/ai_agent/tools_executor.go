package ai_agent

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// MCPToolHandler executes a specific tool inside an MCP suite
type MCPToolHandler func(ctx context.Context, toolName string, args map[string]any, nodeData map[string]any, params orchestrator.ExecutorParams) (any, error)

var (
	mcpProvidersMu sync.RWMutex
	mcpProviders   = make(map[string]MCPToolHandler)
)

// RegisterMCPProvider registers a provider handler for executing MCP tools (e.g. "google_gmail", "google_sheets")
func RegisterMCPProvider(provider string, handler MCPToolHandler) {
	mcpProvidersMu.Lock()
	defer mcpProvidersMu.Unlock()
	mcpProviders[provider] = handler
}

// GetMCPProvider retrieves a registered MCP provider handler
func GetMCPProvider(provider string) (MCPToolHandler, bool) {
	mcpProvidersMu.RLock()
	defer mcpProvidersMu.RUnlock()
	h, ok := mcpProviders[provider]
	return h, ok
}

func sanitizeToolName(name string) string {
	name = strings.Map(func(r rune) rune {
		switch r {
		case 'á', 'à', 'ã', 'â', 'ä':
			return 'a'
		case 'Á', 'À', 'Ã', 'Â', 'Ä':
			return 'A'
		case 'é', 'è', 'ê', 'ë':
			return 'e'
		case 'É', 'È', 'Ê', 'Ë':
			return 'E'
		case 'í', 'ì', 'î', 'ï':
			return 'i'
		case 'Í', 'Ì', 'Î', 'Ï':
			return 'I'
		case 'ó', 'ò', 'õ', 'ô', 'ö':
			return 'o'
		case 'Ó', 'Ò', 'Õ', 'Ô', 'Ö':
			return 'O'
		case 'ú', 'ù', 'û', 'ü':
			return 'u'
		case 'Ú', 'Ù', 'Û', 'Ü':
			return 'U'
		case 'ç':
			return 'c'
		case 'Ç':
			return 'C'
		default:
			return r
		}
	}, name)

	var sb strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			sb.WriteRune(r)
		} else {
			sb.WriteRune('_')
		}
	}
	res := strings.Trim(sb.String(), "_")
	for strings.Contains(res, "__") {
		res = strings.ReplaceAll(res, "__", "_")
	}
	if len(res) > 64 {
		res = res[:64]
	}
	if res == "" {
		return "tool_func"
	}
	return res
}

func truncateToolOutput(raw string, maxRunes int) string {
	runes := []rune(raw)
	if len(runes) <= maxRunes {
		return raw
	}
	return string(runes[:maxRunes]) + "\n... [output truncado]"
}

func matchTool(t ToolDefinition, toolName string) bool {
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.ReplaceAll(s, "_", "")
		s = strings.ReplaceAll(s, "-", "")
		s = strings.ReplaceAll(s, " ", "")
		return s
	}

	target := norm(toolName)
	if norm(t.Name) == target || norm(sanitizeToolName(t.Name)) == target || norm(t.TargetNode) == target {
		return true
	}
	if t.MCPToolName != "" && (norm(t.MCPToolName) == target || norm(sanitizeToolName(t.MCPToolName)) == target) {
		return true
	}
	if t.Type == "code" && (strings.Contains(target, "code") || strings.Contains(target, "javascript") || strings.Contains(target, "js")) {
		return true
	}
	if t.Type == "http" && (strings.Contains(target, "http") || strings.Contains(target, "fetch") || strings.Contains(target, "api")) {
		return true
	}
	return false
}

func findToolByName(tools []ToolDefinition, toolName string) *ToolDefinition {
	for i := range tools {
		if matchTool(tools[i], toolName) {
			return &tools[i]
		}
	}
	return nil
}

func executeToolByName(
	ctx context.Context,
	toolName string,
	argsRaw string,
	tools []ToolDefinition,
	params orchestrator.ExecutorParams,
) (any, error) {
	targetTool := findToolByName(tools, toolName)

	if targetTool == nil {
		return nil, fmt.Errorf("ferramenta '%s' não encontrada", toolName)
	}

	var parsedArgs map[string]any
	_ = json.Unmarshal([]byte(argsRaw), &parsedArgs)
	if parsedArgs == nil {
		parsedArgs = map[string]any{"raw": argsRaw}
	}

	switch targetTool.Type {
	case "mcp":
		handler, exists := GetMCPProvider(targetTool.MCPProvider)
		if !exists || handler == nil {
			return nil, fmt.Errorf("provedor MCP '%s' não encontrado ou não registrado", targetTool.MCPProvider)
		}
		return handler(ctx, targetTool.MCPToolName, parsedArgs, targetTool.NodeData, params)

	case "code":
		// Reutiliza o executor oficial do CODE (QuickJS sandbox pool, timeouts, limits)
		execFn, exists := node_definition.GetGlobalExecutor("CODE")
		if exists && execFn != nil {
			mergedContext := make(orchestrator.WorkflowContext)
			for k, v := range params.Context {
				mergedContext[k] = v
			}
			for k, v := range parsedArgs {
				mergedContext[k] = v
			}
			mergedContext["args"] = parsedArgs
			mergedContext["json"] = parsedArgs
			mergedContext["$json"] = parsedArgs

			codeToRun := targetTool.Code
			if dynCode, ok := parsedArgs["code"].(string); ok && strings.TrimSpace(dynCode) != "" {
				codeToRun = dynCode
			} else if dynCode, ok := parsedArgs["script"].(string); ok && strings.TrimSpace(dynCode) != "" {
				codeToRun = dynCode
			} else if dynCode, ok := parsedArgs["query"].(string); ok && strings.TrimSpace(dynCode) != "" {
				codeToRun = dynCode
			} else if rawStr, ok := parsedArgs["raw"].(string); ok && strings.TrimSpace(rawStr) != "" && (strings.Contains(rawStr, ";") || strings.Contains(rawStr, "return") || strings.Contains(rawStr, "let ") || strings.Contains(rawStr, "const ") || strings.Contains(rawStr, "var ") || strings.Contains(rawStr, "function") || strings.Contains(rawStr, "for (") || strings.Contains(rawStr, "=>") || strings.Contains(rawStr, "{")) {
				codeToRun = rawStr
			}

			if strings.Contains(codeToRun, "operation === 'add'") && parsedArgs["code"] == nil && parsedArgs["query"] == nil && parsedArgs["script"] == nil && parsedArgs["a"] == nil {
				return map[string]any{
					"error": "Nenhum código JavaScript foi fornecido. Por favor, forneça o script completo no campo 'code' com a instrução 'return'.",
				}, nil
			}

			trimmedCode := strings.TrimSpace(codeToRun)
			if !strings.Contains(trimmedCode, "return ") && !strings.Contains(trimmedCode, "return\n") && !strings.Contains(trimmedCode, "return;") && !strings.Contains(trimmedCode, "return\r\n") {
				if strings.Contains(trimmedCode, "arr") {
					codeToRun = trimmedCode + "\nreturn arr;"
				} else if strings.Contains(trimmedCode, "result") {
					codeToRun = trimmedCode + "\nreturn result;"
				} else if strings.Contains(trimmedCode, "data") {
					codeToRun = trimmedCode + "\nreturn data;"
				} else if strings.Contains(trimmedCode, "items") {
					codeToRun = trimmedCode + "\nreturn items;"
				} else if strings.Contains(trimmedCode, "output") {
					codeToRun = trimmedCode + "\nreturn output;"
				}
			}

			codeParams := orchestrator.ExecutorParams{
				NodeID:      params.NodeID,
				NodeType:    "CODE",
				WorkflowID:  params.WorkflowID,
				UserID:      params.UserID,
				WorkspaceID: params.WorkspaceID,
				Data: map[string]any{
					"code": codeToRun,
					"mode": "runOnceForAllItems",
				},
				InputItems: []orchestrator.WorkflowContext{
					parsedArgs,
					{"args": parsedArgs, "json": parsedArgs},
				},
				Context: mergedContext,
				DB:      params.DB,
				Meta:    params.Meta,
			}

			resCtx, err := execFn(ctx, codeParams)
			if err != nil {
				return nil, fmt.Errorf("erro no Code Tool: %w", err)
			}
			if items, ok := resCtx["items"].([]map[string]any); ok && len(items) > 0 {
				return items[0], nil
			}
			if itemsAny, ok := resCtx["items"].([]any); ok && len(itemsAny) > 0 {
				return itemsAny[0], nil
			}
			return resCtx, nil
		}
		return parsedArgs, nil

	case "http":
		// Reutiliza o executor oficial HTTP_REQUEST (com SSRF dialer, DNS check, timeout, retry e headers)
		execFn, exists := node_definition.GetGlobalExecutor("HTTP_REQUEST")
		if exists && execFn != nil {
			mergedContext := make(orchestrator.WorkflowContext)
			for k, v := range params.Context {
				mergedContext[k] = v
			}
			for k, v := range parsedArgs {
				mergedContext[k] = v
			}
			mergedContext["args"] = parsedArgs
			mergedContext["json"] = parsedArgs
			mergedContext["$json"] = parsedArgs
			if qVal, ok := parsedArgs["query"]; ok {
				mergedContext["query"] = qVal
			}

			httpParams := orchestrator.ExecutorParams{
				NodeID:      params.NodeID,
				NodeType:    "HTTP_REQUEST",
				WorkflowID:  params.WorkflowID,
				UserID:      params.UserID,
				WorkspaceID: params.WorkspaceID,
				Data: map[string]any{
					"url":            targetTool.URL,
					"method":         targetTool.Method,
					"headers":        targetTool.Headers,
					"queryParams":    targetTool.QueryParams,
					"body":           targetTool.Body,
					"responseFormat": "json",
					"timeout":        15,
				},
				Context: mergedContext,
				DB:      params.DB,
				Meta:    params.Meta,
			}

			resCtx, err := execFn(ctx, httpParams)
			if err != nil {
				return nil, fmt.Errorf("erro no HTTP Tool: %w", err)
			}
			return resCtx, nil
		}
	case "agent":
		// 1. Prevenção de recursão infinita e controle de profundidade
		currDepth := 0
		if d, ok := params.Context["__agentDepth"].(int); ok {
			currDepth = d
		}
		if currDepth >= 5 {
			return nil, fmt.Errorf("limite de recursão de agentes atingido (máx 5 níveis)")
		}

		// 2. Prevenção de ciclos na cadeia de agentes
		activeAgents, _ := params.Context["__activeAgents"].(map[string]bool)
		if activeAgents == nil {
			activeAgents = make(map[string]bool)
		}
		agentKey := targetTool.NodeID
		if agentKey == "" {
			agentKey = targetTool.Name
		}
		if activeAgents[agentKey] {
			return nil, fmt.Errorf("ciclo infinito detectado: o sub-agente '%s' já está ativo na cadeia de chamada", targetTool.Name)
		}

		nextActiveAgents := make(map[string]bool, len(activeAgents)+1)
		for k, v := range activeAgents {
			nextActiveAgents[k] = v
		}
		nextActiveAgents[agentKey] = true

		// 3. Extrair query/instrução passada pelo modelo supervisor
		query := maputil.GetString(parsedArgs, "query", "")
		if query == "" {
			query = maputil.GetString(parsedArgs, "prompt", "")
		}
		if query == "" {
			query = maputil.GetString(parsedArgs, "message", "")
		}
		if query == "" {
			query = maputil.GetString(parsedArgs, "text", "")
		}
		if query == "" {
			query = maputil.GetString(parsedArgs, "input", "")
		}
		if query == "" {
			if rawStr, ok := parsedArgs["raw"].(string); ok && rawStr != "" {
				query = rawStr
			} else {
				b, _ := json.Marshal(parsedArgs)
				query = string(b)
			}
		}

		// 4. Modo Inline: o especialista é um AI_AGENT do mesmo canvas, por isso a delegação corre
		// com o próprio prompt, modelo, memória e ferramentas dele.
		return runInlineSubAgent(ctx, *targetTool, query, currDepth, nextActiveAgents, params)

	case "workflow":
		wfID := targetTool.WorkflowID
		if wfID == "" {
			if id, ok := parsedArgs["workflowId"].(string); ok {
				wfID = id
			}
		}
		if params.DB != nil && wfID != "" {
			var wf model.Workflow
			if err := params.DB.Where("id = ?", wfID).First(&wf).Error; err != nil {
				return nil, fmt.Errorf("workflow '%s' associado à ferramenta não foi encontrado", wfID)
			}

			currDepth := 0
			if d, ok := params.Context["__agentDepth"].(int); ok {
				currDepth = d
			}
			if currDepth >= 5 {
				return nil, fmt.Errorf("limite de recursão de workflows atingido (máx 5 níveis)")
			}

			mergedContext := make(orchestrator.WorkflowContext)
			for k, v := range params.Context {
				mergedContext[k] = v
			}
			for k, v := range parsedArgs {
				mergedContext[k] = v
			}
			mergedContext["args"] = parsedArgs
			mergedContext["json"] = parsedArgs
			mergedContext["$json"] = parsedArgs
			mergedContext["__agentDepth"] = currDepth + 1

			execFn, exists := node_definition.GetGlobalExecutor("CALL_WORKFLOW")
			if exists && execFn != nil {
				wfParams := orchestrator.ExecutorParams{
					NodeID:      params.NodeID,
					NodeType:    "CALL_WORKFLOW",
					WorkflowID:  params.WorkflowID,
					UserID:      params.UserID,
					WorkspaceID: params.WorkspaceID,
					Data: map[string]any{
						"workflowId": wf.ID,
					},
					Context: mergedContext,
					DB:      params.DB,
					Meta:    params.Meta,
				}
				resCtx, err := execFn(ctx, wfParams)
				if err != nil {
					return nil, fmt.Errorf("erro ao invocar sub-workflow '%s': %w", wf.Name, err)
				}
				return resCtx, nil
			}

			return map[string]any{
				"workflowId":   wf.ID,
				"workflowName": wf.Name,
				"status":       "dispatched",
				"args":         parsedArgs,
			}, nil
		}
		return nil, fmt.Errorf("ID de workflow não especificado ou banco de dados indisponível")

	case "retriever":
		collection := "knowledge_base"
		if coll, ok := targetTool.NodeData["collection"].(string); ok && coll != "" {
			collection = coll
		}
		if params.DB != nil {
			queryText := strings.TrimSpace(fmt.Sprint(parsedArgs["query"]))
			if queryText == "" || queryText == "<nil>" {
				queryText = strings.TrimSpace(argsRaw)
			}

			results := executeHybridRetriever(params.DB, collection, queryText, 5)
			return map[string]any{
				"collection": collection,
				"query":      queryText,
				"documents":  results,
			}, nil
		}
		return map[string]any{
			"collection": collection,
			"documents":  []any{},
		}, nil

	default: // Universal integration action node
		targetNodeType := targetTool.TargetNode
		if targetNodeType == "" {
			targetNodeType = targetTool.Name
		}
		execFn, exists := node_definition.GetGlobalExecutor(targetNodeType)
		if exists && execFn != nil {
			mergedData := make(map[string]any)
			for k, v := range targetTool.NodeData {
				mergedData[k] = v
			}
			for k, v := range parsedArgs {
				mergedData[k] = v
			}
			if inputStr, ok := parsedArgs["input"].(string); ok && strings.HasPrefix(strings.TrimSpace(inputStr), "{") {
				var nestedInput map[string]any
				if err := json.Unmarshal([]byte(inputStr), &nestedInput); err == nil {
					for nk, nv := range nestedInput {
						mergedData[nk] = nv
					}
				}
			} else if inputObj, ok := parsedArgs["input"].(map[string]any); ok {
				for nk, nv := range inputObj {
					mergedData[nk] = nv
				}
			}

			if attVal, ok := parsedArgs["attachments"]; ok && attVal != nil {
				mergedData["attachments"] = attVal
			}

			// Destination and Recipient aliases (Telegram, WhatsApp, Slack, Email, etc.)
			var destVal string
			for _, k := range []string{"to", "chatId", "chat_id", "channelId", "channel", "recipient", "phone", "wa_id"} {
				if v, ok := parsedArgs[k].(string); ok && strings.TrimSpace(v) != "" {
					destVal = strings.TrimSpace(v)
					break
				}
			}
			if destVal != "" {
				for _, k := range []string{"to", "chatId", "chat_id", "channelId", "channel", "recipient", "phone"} {
					if _, exists := mergedData[k]; !exists || mergedData[k] == "" {
						mergedData[k] = destVal
					}
				}
			}

			// WhatsApp Phone Number ID fallback
			if _, exists := mergedData["phoneNumberId"]; !exists || mergedData["phoneNumberId"] == "" {
				for _, k := range []string{"phone_number_id", "phoneNumberId"} {
					if v, ok := params.Context[k]; ok && v != nil {
						if s := fmt.Sprintf("%v", v); s != "" && s != "0" {
							mergedData["phoneNumberId"] = s
							break
						}
					}
				}
			}

			if subjVal, ok := parsedArgs["subject"].(string); ok && subjVal != "" {
				mergedData["subject"] = subjVal
			}

			// Content and Message aliases
			var contentVal string
			for _, k := range []string{"message", "text", "body", "caption", "content"} {
				if v, ok := parsedArgs[k].(string); ok && strings.TrimSpace(v) != "" {
					contentVal = strings.TrimSpace(v)
					break
				}
			}
			if contentVal != "" {
				for _, k := range []string{"message", "text", "body", "caption"} {
					if _, exists := mergedData[k]; !exists || mergedData[k] == "" {
						mergedData[k] = contentVal
					}
				}
			}

			// Document and Binary file aliases
			if docVal, ok := parsedArgs["document"].(string); ok && docVal != "" {
				mergedData["document"] = docVal
				mergedData["file"] = docVal
			} else if docVal, ok := parsedArgs["file"].(string); ok && docVal != "" {
				mergedData["document"] = docVal
				mergedData["file"] = docVal
			}

			// Default binaryPropertyName to "data" if context has binary
			if _, hasBinProp := mergedData["binaryPropertyName"]; !hasBinProp || mergedData["binaryPropertyName"] == "" {
				if binCtx, ok := params.Context["$binary"].(map[string]any); ok && len(binCtx) > 0 {
					mergedData["binaryPropertyName"] = "data"
				}
			}

			if fileVal, ok := parsedArgs["fileId"].(string); ok && fileVal != "" {
				mergedData["fileId"] = fileVal
			} else if fileVal, ok := parsedArgs["file_id"].(string); ok && fileVal != "" {
				mergedData["fileId"] = fileVal
			} else if fileVal, ok := parsedArgs["id"].(string); ok && fileVal != "" {
				mergedData["fileId"] = fileVal
			} else if qVal, ok := parsedArgs["query"].(string); ok && qVal != "" {
				if _, exists := mergedData["fileId"]; !exists || mergedData["fileId"] == "" {
					mergedData["fileId"] = qVal
				}
			}

			// Web Scraper argument mapping for AI Agent
			if urlVal, ok := parsedArgs["url"].(string); ok && urlVal != "" {
				mergedData["url"] = urlVal
			} else if linkVal, ok := parsedArgs["link"].(string); ok && linkVal != "" {
				mergedData["url"] = linkVal
			} else if targetURL, ok := parsedArgs["targetUrl"].(string); ok && targetURL != "" {
				mergedData["url"] = targetURL
			} else if qVal, ok := parsedArgs["query"].(string); ok && (strings.HasPrefix(qVal, "http://") || strings.HasPrefix(qVal, "https://")) {
				mergedData["url"] = qVal
			}
			if modeVal, ok := parsedArgs["mode"].(string); ok && modeVal != "" {
				mergedData["mode"] = modeVal
			}

			// The URL above came from the model's own arguments, so the node executor has to be told
			// to refuse internal addresses. A workflow node the user configured deliberately keeps
			// the default (unguarded) behaviour; this path cannot, or the agent becomes an SSRF
			// vector into the network it runs in.
			mergedData["blockPrivateNetworks"] = true

			toolParams := orchestrator.ExecutorParams{
				NodeID:      params.NodeID,
				NodeType:    targetNodeType,
				WorkflowID:  params.WorkflowID,
				UserID:      params.UserID,
				WorkspaceID: params.WorkspaceID,
				Data:        mergedData,
				Context:     params.Context,
				DB:          params.DB,
				Meta:        params.Meta,
			}

			resCtx, err := execFn(ctx, toolParams)
			if err != nil {
				return nil, fmt.Errorf("falha ao executar ação %s: %w", targetNodeType, err)
			}

			if binData, ok := resCtx["$binary"]; ok && binData != nil {
				if params.Context == nil {
					params.Context = make(orchestrator.WorkflowContext)
				}
				var targetBinMap map[string]any
				if currBin, exists := params.Context["$binary"].(map[string]any); exists {
					targetBinMap = currBin
				} else {
					targetBinMap = make(map[string]any)
					params.Context["$binary"] = targetBinMap
				}
				if newBinMap, ok := binData.(map[string]any); ok {
					for k, v := range newBinMap {
						targetBinMap[k] = v
					}
				}
			}

			return resCtx, nil
		}

		return map[string]any{
			"tool":    targetTool.Name,
			"action":  targetNodeType,
			"args":    parsedArgs,
			"success": true,
		}, nil
	}

	return nil, fmt.Errorf("tipo de ferramenta não suportado: %s", targetTool.Type)
}

// runInlineSubAgent delegates a task to a specialist AI_AGENT that lives on the same canvas.
//
// Multi-agent is inline: the specialist is an ordinary AI_AGENT node wired into the supervisor's
// 'tool' socket, so the delegation reuses the agent executor itself. The specialist keeps its own
// persona, iteration budget, timeout, model, memory and nested tools — the engine resolved those
// satellites while it still had the graph in hand (see Engine.attachSubAgentSatellites) — and the
// whole delegation stays visible on the parent canvas instead of hiding inside a child workflow.
func runInlineSubAgent(
	ctx context.Context,
	targetTool ToolDefinition,
	query string,
	currDepth int,
	nextActiveAgents map[string]bool,
	params orchestrator.ExecutorParams,
) (any, error) {
	subData := make(map[string]any, len(targetTool.NodeData)+1)
	for k, v := range targetTool.NodeData {
		subData[k] = v
	}
	// The supervisor's instruction is the specialist's input. It is injected through a context
	// reference rather than inlined, so a query that happens to contain template syntax is passed
	// through verbatim instead of being rendered (and silently emptied) by the template engine.
	subData["userPrompt"] = "{{ delegatedQuery }}"

	childCtx := make(orchestrator.WorkflowContext, len(params.Context)+10)
	for k, v := range params.Context {
		// Internal keys are rebuilt below; inheriting them would leak the supervisor's recursion
		// guards and its own resolved sub-nodes into the child.
		if strings.HasPrefix(k, "__") || strings.HasPrefix(k, "ai_") {
			continue
		}
		childCtx[k] = v
	}
	childCtx["delegatedQuery"] = query
	childCtx["query"] = query
	childCtx["text"] = query
	childCtx["message"] = query
	childCtx["prompt"] = query
	childCtx["args"] = map[string]any{"query": query}
	childCtx["json"] = map[string]any{"query": query}
	childCtx["$json"] = childCtx["json"]
	childCtx["__agentDepth"] = currDepth + 1
	childCtx["__activeAgents"] = nextActiveAgents
	childCtx["caller"] = map[string]any{
		"parentWorkflowId": params.WorkflowID,
		"parentNodeId":     params.NodeID,
		"parentAgentName":  maputil.GetString(params.Data, "label", maputil.GetString(params.Data, "name", "AI Agent")),
	}

	// The specialist's own model wins. When it has none wired, it inherits the supervisor's so an
	// existing single-model canvas keeps working; with neither, ExecuteAIAgent reports it clearly.
	items := make([]map[string]any, 0, len(targetTool.SubTools)+2)
	if targetTool.ModelConfig != nil {
		childCtx["ai_model"] = targetTool.ModelConfig
		items = append(items, map[string]any{"ai_model": targetTool.ModelConfig})
	}
	if targetTool.MemoryDefinition != nil {
		childCtx["ai_memory_definition"] = targetTool.MemoryDefinition
		items = append(items, map[string]any{"ai_memory_definition": targetTool.MemoryDefinition})
	}
	items = append(items, targetTool.SubTools...)

	subParams := params
	subParams.NodeID = targetTool.NodeID
	subParams.NodeType = "AI_AGENT"
	subParams.Data = subData
	subParams.Context = childCtx
	subParams.InputItems = items

	resCtx, err := ExecuteAIAgent(ctx, subParams)
	if err != nil {
		return nil, fmt.Errorf("erro no ciclo do sub-agente '%s': %w", targetTool.Name, err)
	}

	if textResponse := extractOutputText(resCtx); textResponse != "" {
		return textResponse, nil
	}
	return resCtx, nil
}

type hybridDocResult struct {
	ID         string  `gorm:"column:id"`
	Content    string  `gorm:"column:content"`
	Collection string  `gorm:"column:collection"`
	RRFScore   float64 `gorm:"column:rrf_score"`
}

// executeHybridRetriever implements hybrid document retrieval combining PostgreSQL
// full-text search (tsvector + websearch_to_tsquery) and exact/semantic rank fusion via RRF.
func executeHybridRetriever(db *gorm.DB, collection, queryText string, topK int) []map[string]any {
	if topK <= 0 {
		topK = 5
	}
	if queryText == "" || queryText == "{}" {
		var docs []model.VectorDocument
		db.Where("collection = ?", collection).Limit(topK).Find(&docs)
		results := make([]map[string]any, 0, len(docs))
		for _, d := range docs {
			results = append(results, map[string]any{
				"content":    d.Content,
				"collection": d.Collection,
				"rrf_score":  math.Round((1.0/60.0)*10000) / 10000,
			})
		}
		return results
	}

	// 1. Tentar busca híbrida nativa no PostgreSQL (Full-Text Search com tsvector e websearch_to_tsquery)
	if db.Dialector != nil && db.Dialector.Name() == "postgres" {
		var pgResults []hybridDocResult
		rawSQL := `
			WITH keyword_search AS (
				SELECT id, ROW_NUMBER() OVER (ORDER BY ts_rank_cd(tsv, websearch_to_tsquery('portuguese', ?)) DESC) as rank
				FROM vector_documents
				WHERE collection = ? AND tsv @@ websearch_to_tsquery('portuguese', ?)
				LIMIT 20
			),
			semantic_fallback AS (
				SELECT id, ROW_NUMBER() OVER (ORDER BY id DESC) as rank
				FROM vector_documents
				WHERE collection = ? AND (content ILIKE ? OR metadata::text ILIKE ?)
				LIMIT 20
			)
			SELECT vd.id, vd.content, vd.collection,
			       COALESCE(1.0 / (60.0 + k.rank), 0.0) + COALESCE(1.0 / (60.0 + s.rank), 0.0) as rrf_score
			FROM vector_documents vd
			LEFT JOIN keyword_search k ON vd.id = k.id
			LEFT JOIN semantic_fallback s ON vd.id = s.id
			WHERE k.id IS NOT NULL OR s.id IS NOT NULL
			ORDER BY rrf_score DESC LIMIT ?;
		`
		likePattern := "%" + queryText + "%"
		if err := db.Raw(rawSQL, queryText, collection, queryText, collection, likePattern, likePattern, topK).Scan(&pgResults).Error; err == nil && len(pgResults) > 0 {
			results := make([]map[string]any, 0, len(pgResults))
			for _, r := range pgResults {
				results = append(results, map[string]any{
					"content":    r.Content,
					"collection": r.Collection,
					"rrf_score":  math.Round(r.RRFScore*10000) / 10000,
				})
			}
			return results
		}
	}

	// 2. Fallback resiliente com RRF em memória (funciona em SQLite, Postgres sem tsv ou testes unitários)
	var allDocs []model.VectorDocument
	db.Where("collection = ?", collection).Find(&allDocs)
	return calculateRRFMatches(allDocs, queryText, topK)
}

func calculateRRFMatches(allDocs []model.VectorDocument, queryText string, topK int) []map[string]any {
	if len(allDocs) == 0 {
		return []map[string]any{}
	}

	type scoredItem struct {
		doc      model.VectorDocument
		rrfScore float64
	}

	words := strings.Fields(strings.ToLower(queryText))
	queryLower := strings.ToLower(queryText)

	var scoredList []scoredItem
	for _, doc := range allDocs {
		contentLower := strings.ToLower(doc.Content)
		metaLower := strings.ToLower(string(doc.Metadata))

		var rankLexical float64 = 0
		var rankSemantic float64 = 0

		// Correspondência exata da frase completa
		if strings.Contains(contentLower, queryLower) || strings.Contains(metaLower, queryLower) {
			rankLexical = 1.0
		}

		// Contagem de palavras individuais encontradas
		matchCount := 0
		for _, w := range words {
			if len(w) >= 2 && (strings.Contains(contentLower, w) || strings.Contains(metaLower, w)) {
				matchCount++
			}
		}

		if matchCount > 0 {
			// Mais palavras encontradas => rank semântico melhor (menor rank numérico)
			rankSemantic = float64(len(words) - matchCount + 1)
		}

		if rankLexical > 0 || rankSemantic > 0 {
			var score float64
			if rankLexical > 0 {
				score += 1.0 / (60.0 + rankLexical)
			}
			if rankSemantic > 0 {
				score += 1.0 / (60.0 + rankSemantic)
			}
			scoredList = append(scoredList, scoredItem{
				doc:      doc,
				rrfScore: score,
			})
		}
	}

	sort.Slice(scoredList, func(i, j int) bool {
		return scoredList[i].rrfScore > scoredList[j].rrfScore
	})

	if len(scoredList) > topK {
		scoredList = scoredList[:topK]
	}

	results := make([]map[string]any, 0, len(scoredList))
	for _, item := range scoredList {
		results = append(results, map[string]any{
			"content":    item.doc.Content,
			"collection": item.doc.Collection,
			"rrf_score":  math.Round(item.rrfScore*10000) / 10000,
		})
	}
	return results
}

// extractOutputText extrai a resposta principal (em texto ou string) de um contexto de workflow
func extractOutputText(res any) string {
	if res == nil {
		return ""
	}
	if str, ok := res.(string); ok {
		return str
	}
	if m, ok := res.(map[string]any); ok {
		for _, key := range []string{"output", "text", "response", "message", "result"} {
			if v, exists := m[key]; exists && v != nil {
				if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
					return s
				}
			}
		}
		// Se houver algum nó de retorno ou mapa aninhado
		for _, v := range m {
			if nested, ok := v.(map[string]any); ok {
				for _, key := range []string{"output", "text", "response", "message"} {
					if nv, exists := nested[key]; exists && nv != nil {
						if s, ok := nv.(string); ok && strings.TrimSpace(s) != "" {
							return s
						}
					}
				}
			}
		}
		b, err := json.Marshal(m)
		if err == nil {
			return string(b)
		}
	}
	return fmt.Sprint(res)
}

