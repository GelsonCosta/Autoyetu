package ai_agent

import (
	"context"
	"fmt"
	"log"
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

// resolveConnectedTools collects all tool definitions passed from connected tool sub-nodes or action nodes
func resolveConnectedTools(params orchestrator.ExecutorParams) []ToolDefinition {
	var tools []ToolDefinition

	addTool := func(raw map[string]any) {
		if tDef, ok := raw["ai_tool_definition"].(map[string]any); ok && tDef != nil {
			name := maputil.GetString(tDef, "name", "")
			desc := maputil.GetString(tDef, "description", "")
			tType := maputil.GetString(tDef, "type", "")
			nodeID := maputil.GetString(tDef, "nodeId", "")
			if nodeID == "" {
				nodeID = maputil.GetString(raw, "id", "")
			}
			if name != "" {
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
					NodeData:    maputil.GetMap(tDef, "nodeData"),
				})
			}
		} else if isTool := maputil.GetBool(raw, "isTool", false); isTool {
			nodeName := maputil.GetString(raw, "name", "action_tool")
			sanitizedName := sanitizeToolName(nodeName)
			desc := fmt.Sprintf("Executes the '%s' integration action autonomously.", nodeName)
			nodeID := maputil.GetString(raw, "nodeId", maputil.GetString(raw, "id", ""))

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

	if params.Context != nil {
		addTool(params.Context)
	}
	for _, item := range params.InputItems {
		addTool(item)
	}

	return tools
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
