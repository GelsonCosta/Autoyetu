package ai_agent

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// ExecuteAIAgent is the main executor function for AI_AGENT
func ExecuteAIAgent(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// 0. Set execution timeout from node property (default: 300s / 5min)
	timeoutSec := maputil.GetInt(params.Data, "timeout", 300)
	if timeoutSec <= 0 {
		timeoutSec = 300
	}
	agentCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	systemPrompt, _ := template.Render(maputil.GetString(params.Data, "systemMessage", "Você é um assistente autônomo inteligente e prestativo."), params.Context)
	userPromptTpl := maputil.GetString(params.Data, "userPrompt", "{{ $json.text || $json.message || $json.prompt }}")
	userPrompt, _ := template.Render(userPromptTpl, params.Context)
	maxIterations := maputil.GetInt(params.Data, "maxIterations", 10)
	if maxIterations <= 0 {
		maxIterations = 10
	}
	maxBudgetTokens := maputil.GetInt(params.Data, "maxBudgetTokens", 50000)
	if maxBudgetTokens <= 0 {
		maxBudgetTokens = 50000
	}
	returnSteps := maputil.GetBool(params.Data, "returnIntermediateSteps", true)

	if userPrompt == "" {
		if rawText, ok := params.Context["text"].(string); ok && rawText != "" {
			userPrompt = rawText
		} else if rawPrompt, ok := params.Context["prompt"].(string); ok && rawPrompt != "" {
			userPrompt = rawPrompt
		} else if rawMsg, ok := params.Context["message"].(string); ok && rawMsg != "" {
			userPrompt = rawMsg
		}
	}

	if userPrompt == "" {
		userPrompt = "Olá! Como posso ajudar você hoje?"
	}

	// 1. Resolve connected AI Model
	modelConfig := resolveConnectedModel(params)
	if modelConfig == nil {
		return nil, fmt.Errorf("nenhum nó de modelo de linguagem (OpenAI, Gemini, DeepSeek ou NVIDIA) está conectado à porta 'model' do AI Agent")
	}

	// 2. Resolve connected Tools
	tools := resolveConnectedTools(params)

	// 3. Resolve connected Memory & Load History
	memoryDef := resolveConnectedMemory(params)
	var chatHistory []ChatTurn
	if memoryDef != nil {
		chatHistory = loadChatHistory(agentCtx, memoryDef, params)
	}

	log.Printf("[AI Agent] [%s] Starting execution | Model: %v | MaxIterations: %d | MaxBudgetTokens: %d | Tools: %d | Prompt: %q", params.NodeID, modelConfig["model"], maxIterations, maxBudgetTokens, len(tools), userPrompt)

	// 4. Execute the Autonomous Reasoning Loop with History
	finalAnswer, completed, steps, usageStats, loopErr := runAgentLoop(agentCtx, modelConfig, systemPrompt, userPrompt, chatHistory, tools, maxIterations, maxBudgetTokens, params)

	log.Printf("[AI Agent] [%s] Completed execution in %d iterations | Success: %v", params.NodeID, len(steps)+1, completed)

	// 5. Save Current Turn to Memory ONLY if completed successfully
	if memoryDef != nil && finalAnswer != "" && loopErr == nil && completed {
		saveChatTurn(context.Background(), memoryDef, userPrompt, finalAnswer, params)
	}

	result := map[string]any{
		"output":          finalAnswer,
		"text":            finalAnswer,
		"iterations":      len(steps) + 1,
		"model":           modelConfig["model"],
		"provider":        modelConfig["provider"],
		"historyIncluded": len(chatHistory),
		"usage":           usageStats,
	}

	// Forward chat/sender metadata from incoming items (e.g. Telegram chat, chatId, from, sessionId)
	var incoming map[string]any
	if len(params.InputItems) > 0 && params.InputItems[0] != nil {
		incoming = params.InputItems[0]
	} else if params.Context != nil {
		incoming = params.Context
	}

	if incoming != nil {
		for _, k := range []string{"chat", "chat_id", "chatId", "chatIdStr", "from", "sessionId", "session_id", "userId", "user_id", "placeholder_message_id", "placeholderMessageId", "placeholder_chat_id"} {
			if v, exists := incoming[k]; exists && v != nil {
				result[k] = v
			}
		}
		for _, varOutput := range incoming {
			if nested, ok := varOutput.(map[string]any); ok {
				for _, k := range []string{"chat", "chat_id", "chatId", "chatIdStr", "from", "placeholder_message_id", "placeholderMessageId", "placeholder_chat_id"} {
					if _, alreadySet := result[k]; !alreadySet {
						if v, exists := nested[k]; exists && v != nil {
							result[k] = v
						}
					}
				}
			}
		}
	}

	if returnSteps {
		result["intermediateSteps"] = steps
	}

	if loopErr != nil {
		result["error"] = loopErr.Error()
		result["success"] = false
		return orchestrator.WorkflowContext(result), loopErr
	}

	if !completed {
		result["error"] = "Limite de iterações atingido sem resposta conclusiva"
		result["success"] = false
		return orchestrator.WorkflowContext(result), fmt.Errorf("limite de iterações atingido sem resposta final")
	}

	result["success"] = true
	return orchestrator.WorkflowContext(result), nil
}

// resolveConnectedMemory checks if a memory definition was passed from sub-nodes
func resolveConnectedMemory(params orchestrator.ExecutorParams) map[string]any {
	if m, ok := params.Context["ai_memory_definition"].(map[string]any); ok && m != nil {
		return m
	}
	for _, item := range params.InputItems {
		if m, ok := item["ai_memory_definition"].(map[string]any); ok && m != nil {
			return m
		}
	}
	return nil
}

// resolveConnectedModel checks if a model config was passed in context or params
func resolveConnectedModel(params orchestrator.ExecutorParams) map[string]any {
	if m, ok := params.Context["ai_model"].(map[string]any); ok && m != nil {
		return m
	}
	for _, item := range params.InputItems {
		if m, ok := item["ai_model"].(map[string]any); ok && m != nil {
			return m
		}
	}
	return nil
}

// ResolveConnectedTools collects all tool definitions passed from connected tool sub-nodes or action nodes,
// guaranteeing that tools are properly deduplicated and all function names exposed to LLMs are unique.
func ResolveConnectedTools(params orchestrator.ExecutorParams) []ToolDefinition {
	var tools []ToolDefinition
	seenIdentity := make(map[string]bool)

	addTool := func(raw map[string]any) {
		if raw == nil {
			return
		}
		if tDef, ok := raw["ai_tool_definition"].(map[string]any); ok && tDef != nil {
			name := maputil.GetString(tDef, "name", "")
			desc := maputil.GetString(tDef, "description", "")
			tType := maputil.GetString(tDef, "type", "")
			nodeID := maputil.GetString(tDef, "nodeId", "")
			if nodeID == "" {
				nodeID = maputil.GetString(raw, "id", "")
			}
			// Support for MCP Tool Suites (e.g. Google Gmail MCP, Sheets MCP, etc.)
			if tType == "mcp" {
				provider := maputil.GetString(tDef, "provider", "")
				nodeData := maputil.GetMap(tDef, "nodeData")
				if nodeData == nil {
					nodeData = make(map[string]any)
				}
				if credID := maputil.GetString(tDef, "credentialId", ""); credID != "" {
					nodeData["credentialId"] = credID
				}

				unpackTools := func(toolList []any) {
					for _, item := range toolList {
						if toolMap, ok := item.(map[string]any); ok {
							tName := maputil.GetString(toolMap, "name", "")
							tDesc := maputil.GetString(toolMap, "description", "")
							tSchema := maputil.GetMap(toolMap, "inputSchema")
							if tName != "" {
								idKey := fmt.Sprintf("mcp:%s:%s", provider, tName)
								if seenIdentity[idKey] {
									continue
								}
								seenIdentity[idKey] = true

								tools = append(tools, ToolDefinition{
									NodeID:      nodeID,
									Name:        tName,
									Description: tDesc,
									Type:        "mcp",
									MCPProvider: provider,
									MCPToolName: tName,
									InputSchema: tSchema,
									NodeData:    nodeData,
								})
							}
						}
					}
				}

				if rawTools, ok := tDef["tools"].([]any); ok && len(rawTools) > 0 {
					unpackTools(rawTools)
					return
				}

				if rawToolsMap, ok := tDef["tools"].([]map[string]any); ok && len(rawToolsMap) > 0 {
					var anyList []any
					for _, m := range rawToolsMap {
						anyList = append(anyList, m)
					}
					unpackTools(anyList)
					return
				}
			}

			if name != "" {
				idKey := ""
				if nodeID != "" {
					idKey = fmt.Sprintf("node:%s:%s", nodeID, name)
				} else if targetNodeType := maputil.GetString(tDef, "targetNodeType", ""); targetNodeType != "" {
					idKey = fmt.Sprintf("target:%s", targetNodeType)
				} else {
					idKey = fmt.Sprintf("name:%s:%s", tType, name)
				}
				if seenIdentity[idKey] {
					return
				}
				seenIdentity[idKey] = true

				tSchema := maputil.GetMap(tDef, "inputSchema")
				if tType == "agent" && len(tSchema) == 0 {
					tSchema = map[string]any{
						"type": "object",
						"properties": map[string]any{
							"query": map[string]any{
								"type":        "string",
								"description": "Instrução, pergunta ou tarefa detalhada para o sub-agente especialista executar.",
							},
							"context": map[string]any{
								"type":        "string",
								"description": "Dados ou contexto adicional opcional para o sub-agente.",
							},
						},
						"required": []string{"query"},
					}
				}

				tools = append(tools, ToolDefinition{
					NodeID:      nodeID,
					Name:        name,
					Description: desc,
					Type:        tType,
					TargetNode:  maputil.GetString(tDef, "targetNodeType", ""),
					Code:        maputil.GetString(tDef, "code", ""),
					URL:         maputil.GetString(tDef, "url", ""),
					Method:      maputil.GetString(tDef, "method", ""),
					Headers:     maputil.GetString(tDef, "headers", ""),
					QueryParams: maputil.GetString(tDef, "queryParams", ""),
					Body:        maputil.GetString(tDef, "body", ""),
					WorkflowID:  maputil.GetString(tDef, "workflowId", ""),
					MCPProvider: maputil.GetString(tDef, "mcpProvider", ""),
					MCPToolName: maputil.GetString(tDef, "mcpToolName", ""),
					InputSchema: tSchema,
					NodeData:    maputil.GetMap(tDef, "nodeData"),
					// An inline specialist carries its satellites next to its node data; without them
					// the delegated run would have no model of its own to reason with.
					ModelConfig:      maputil.GetMap(tDef, "modelConfig"),
					MemoryDefinition: maputil.GetMap(tDef, "memoryDefinition"),
					SubTools:         toToolItemList(tDef["subTools"]),
				})
			}
		} else if isTool := maputil.GetBool(raw, "isTool", false); isTool {
			nodeName := maputil.GetString(raw, "name", "action_tool")
			nodeID := maputil.GetString(raw, "nodeId", maputil.GetString(raw, "id", ""))
			idKey := fmt.Sprintf("istool:%s:%s", nodeID, nodeName)
			if seenIdentity[idKey] {
				return
			}
			seenIdentity[idKey] = true

			sanitizedName := sanitizeToolName(nodeName)
			desc := fmt.Sprintf("Executes the '%s' integration action autonomously.", nodeName)

			tools = append(tools, ToolDefinition{
				NodeID:      nodeID,
				Name:        sanitizedName,
				Description: desc,
				Type:        "action",
				TargetNode:  nodeName,
				NodeData:    raw,
			})
		}
	}

	// Always prioritize InputItems (direct socket inputs from workflow DAG edges).
	// Only inspect params.Context if InputItems is empty, because engine_execution
	// mirrors InputItems[0] into Context["json"] / Context["$json"], which would cause duplicate tool additions.
	if len(params.InputItems) > 0 {
		for _, item := range params.InputItems {
			addTool(item)
		}
	} else if params.Context != nil {
		addTool(params.Context)
	}

	return ensureUniqueToolDefinitions(tools)
}

// toToolItemList normalises the nested tool items of an inline specialist.
//
// The engine passes them as a []map[string]any while everything is in memory, but a definition that
// went through a snapshot comes back as []any — both shapes have to survive.
func toToolItemList(raw any) []map[string]any {
	switch typed := raw.(type) {
	case []map[string]any:
		return typed
	case []any:
		items := make([]map[string]any, 0, len(typed))
		for _, entry := range typed {
			if item, ok := entry.(map[string]any); ok {
				items = append(items, item)
			}
		}
		return items
	default:
		return nil
	}
}

// ensureUniqueToolDefinitions ensures each ToolDefinition has a unique, sanitized name for LLM Function Calling.
func ensureUniqueToolDefinitions(tools []ToolDefinition) []ToolDefinition {
	var uniqueTools []ToolDefinition
	seenSanitized := make(map[string]int)

	for _, t := range tools {
		baseSanitized := sanitizeToolName(t.Name)
		count := seenSanitized[strings.ToLower(baseSanitized)]
		if count > 0 {
			// Disambiguate name collision by appending _2, _3, etc.
			t.Name = fmt.Sprintf("%s_%d", baseSanitized, count+1)
		} else {
			t.Name = baseSanitized
		}
		seenSanitized[strings.ToLower(baseSanitized)]++
		if strings.ToLower(t.Name) != strings.ToLower(baseSanitized) {
			seenSanitized[strings.ToLower(t.Name)]++
		}

		uniqueTools = append(uniqueTools, t)
	}
	return uniqueTools
}

func resolveConnectedTools(params orchestrator.ExecutorParams) []ToolDefinition {
	return ResolveConnectedTools(params)
}

// runAgentLoop executes the multi-turn function calling cycle
func runAgentLoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	maxBudgetTokens int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	provider := maputil.GetString(modelCfg, "provider", "")

	switch provider {
	case "gemini":
		return runGeminiLoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, maxBudgetTokens, params)
	case "anthropic":
		return "", false, nil, nil, fmt.Errorf("o provedor Anthropic (Claude) foi descontinuado. Por favor, conecte um modelo OpenAI, Gemini, NVIDIA ou compatível na porta 'model'")
	case "openai", "nvidia", "deepseek", "custom_openai":
		return runOpenAILoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, maxBudgetTokens, params)
	default:
		return runOpenAILoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, maxBudgetTokens, params)
	}
}
