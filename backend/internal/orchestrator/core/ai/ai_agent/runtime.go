package ai_agent

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// ToolDefinition defines the metadata and execution spec of an agent tool
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Type        string         `json:"type"` // "custom", "code", "http", "workflow", "retriever", "action"
	TargetNode  string         `json:"targetNodeType,omitempty"`
	Code        string         `json:"code,omitempty"`
	URL         string         `json:"url,omitempty"`
	Method      string         `json:"method,omitempty"`
	Headers     string         `json:"headers,omitempty"`
	QueryParams string         `json:"queryParams,omitempty"`
	Body        string         `json:"body,omitempty"`
	WorkflowID  string         `json:"workflowId,omitempty"`
	NodeData    map[string]any `json:"nodeData,omitempty"`
}

type IntermediateStep struct {
	Iteration int    `json:"iteration"`
	Tool      string `json:"tool"`
	Input     any    `json:"input"`
	Output    any    `json:"output"`
	Timestamp string `json:"timestamp"`
}

// ChatTurn represents a single conversational turn in history
type ChatTurn struct {
	Role    string `json:"role"` // "user" or "assistant"
	Content string `json:"content"`
}

// ExecuteAIAgent is the main executor function for AI_AGENT
func ExecuteAIAgent(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// 0. Set execution timeout from node property (default: 300s / 5min)
	timeoutSec := int(getFloat(params.Data, "timeout", 300))
	if timeoutSec <= 0 {
		timeoutSec = 300
	}
	agentCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	systemPrompt, _ := template.Render(getString(params.Data, "systemMessage", "Você é um assistente autônomo inteligente e prestativo."), params.Context)
	userPromptTpl := getString(params.Data, "userPrompt", "{{ $json.text || $json.message || $json.prompt }}")
	userPrompt, _ := template.Render(userPromptTpl, params.Context)
	maxIterations := int(getFloat(params.Data, "maxIterations", 10))
	if maxIterations <= 0 {
		maxIterations = 10
	}
	returnSteps := getBool(params.Data, "returnIntermediateSteps", true)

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
		return nil, fmt.Errorf("nenhum nó de modelo de linguagem (OpenAI, Gemini ou NVIDIA) está conectado à porta 'model' do AI Agent")
	}

	// 2. Resolve connected Tools
	tools := resolveConnectedTools(params)

	// 3. Resolve connected Memory & Load History
	memoryDef := resolveConnectedMemory(params)
	var chatHistory []ChatTurn
	if memoryDef != nil {
		chatHistory = loadChatHistory(agentCtx, memoryDef, params)
	}

	log.Printf("[AI Agent] [%s] Starting execution | Model: %v | MaxIterations: %d | Tools: %d | Prompt: %q", params.NodeID, modelConfig["model"], maxIterations, len(tools), userPrompt)

	// 4. Execute the Autonomous Reasoning Loop with History
	finalAnswer, completed, steps, usageStats, loopErr := runAgentLoop(agentCtx, modelConfig, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)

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
			name, _ := tDef["name"].(string)
			desc, _ := tDef["description"].(string)
			tType, _ := tDef["type"].(string)
			if name != "" {
				targetNode, _ := tDef["targetNodeType"].(string)
				code, _ := tDef["code"].(string)
				urlStr, _ := tDef["url"].(string)
				method, _ := tDef["method"].(string)
				headers, _ := tDef["headers"].(string)
				queryParams, _ := tDef["queryParams"].(string)
				body, _ := tDef["body"].(string)
				wfID, _ := tDef["workflowId"].(string)
				nodeData, _ := tDef["nodeData"].(map[string]any)

				tools = append(tools, ToolDefinition{
					Name:        name,
					Description: desc,
					Type:        tType,
					TargetNode:  targetNode,
					Code:        code,
					URL:         urlStr,
					Method:      method,
					Headers:     headers,
					QueryParams: queryParams,
					Body:        body,
					WorkflowID:  wfID,
					NodeData:    nodeData,
				})
			}
		} else if isTool, ok := raw["isTool"].(bool); ok && isTool {
			nodeName, _ := raw["name"].(string)
			if nodeName == "" {
				nodeName = "action_tool"
			}
			sanitizedName := sanitizeToolName(nodeName)
			desc := fmt.Sprintf("Executes the '%s' integration action autonomously.", nodeName)

			tools = append(tools, ToolDefinition{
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
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	provider, _ := modelCfg["provider"].(string)

	switch provider {
	case "gemini":
		return runGeminiLoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	case "anthropic":
		return "", false, nil, nil, fmt.Errorf("o provedor Anthropic (Claude) foi descontinuado. Por favor, conecte um modelo OpenAI, Gemini, NVIDIA ou compatível na porta 'model'")
	case "openai", "nvidia", "custom_openai":
		return runOpenAILoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	default:
		return runOpenAILoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	}
}

func sanitizeToolName(name string) string {
	var sb strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			sb.WriteRune(r)
		} else if r == ' ' || r == '.' || r == '/' || r == '(' || r == ')' || r == ':' {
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

// -----------------------------------------------------------------------------
// OpenAI Function Calling Loop (OpenAI, NVIDIA, Local/Custom Models)
// -----------------------------------------------------------------------------

func runOpenAILoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	apiKey, _ := modelCfg["apiKey"].(string)
	modelName, _ := modelCfg["model"].(string)
	temperature, _ := modelCfg["temperature"].(float64)
	baseURL, _ := modelCfg["baseUrl"].(string)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	effectiveSystemPrompt := systemPrompt
	if len(tools) > 0 {
		effectiveSystemPrompt += "\n\nVocê tem acesso a ferramentas/funções especializadas. Quando a solicitação do usuário exigir execução de código, envio de emails, consultas HTTP ou ações externas, execute a ferramenta correspondente."
	}

	messages := []map[string]any{
		{"role": "system", "content": effectiveSystemPrompt},
	}
	for _, turn := range chatHistory {
		messages = append(messages, map[string]any{
			"role":    turn.Role,
			"content": turn.Content,
		})
	}
	messages = append(messages, map[string]any{
		"role":    "user",
		"content": userPrompt,
	})

	openAITools := make([]map[string]any, 0, len(tools))
	for _, t := range tools {
		sanitizedName := sanitizeToolName(t.Name)
		var props map[string]any
		var reqFields []string

		if t.Type == "code" {
			props = map[string]any{
				"code": map[string]any{
					"type":        "string",
					"description": "O código JavaScript a ser executado. O script DEVE conter 'return' com o resultado final (ex: 'const arr = []; for(let i=1; i<=10; i++) { arr.push({ texto: \"sucesso\", numero: i }); } return arr;').",
				},
				"args": map[string]any{
					"type":        "object",
					"description": "Objeto JSON opcional com parâmetros de entrada para o script.",
				},
			}
			reqFields = []string{"code"}
		} else if strings.Contains(strings.ToLower(t.TargetNode), "email") || strings.Contains(strings.ToLower(t.Name), "email") || strings.Contains(strings.ToLower(t.TargetNode), "gmail") || strings.Contains(strings.ToLower(t.Name), "gmail") {
			props = map[string]any{
				"to": map[string]any{
					"type":        "string",
					"description": "Endereço de email do destinatário (ex: usuario@email.com).",
				},
				"subject": map[string]any{
					"type":        "string",
					"description": "Assunto do email.",
				},
				"message": map[string]any{
					"type":        "string",
					"description": "Corpo ou conteúdo da mensagem do email em texto ou HTML.",
				},
			}
			reqFields = []string{"to", "subject", "message"}
		} else if strings.Contains(strings.ToLower(t.TargetNode), "telegram") || strings.Contains(strings.ToLower(t.TargetNode), "whatsapp") {
			props = map[string]any{
				"to": map[string]any{
					"type":        "string",
					"description": "Chat ID ou número do destinatário.",
				},
				"message": map[string]any{
					"type":        "string",
					"description": "Texto da mensagem.",
				},
			}
			reqFields = []string{"to", "message"}
		} else if t.Type == "http" {
			props = map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "Termo de busca ou parâmetro para a requisição HTTP.",
				},
				"input": map[string]any{
					"type":        "object",
					"description": "Parâmetros adicionais para a requisição HTTP.",
				},
			}
		} else {
			props = map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "Parâmetro principal para a ferramenta.",
				},
				"to": map[string]any{
					"type":        "string",
					"description": "Destinatário (se aplicável).",
				},
				"subject": map[string]any{
					"type":        "string",
					"description": "Assunto (se aplicável).",
				},
				"message": map[string]any{
					"type":        "string",
					"description": "Mensagem (se aplicável).",
				},
				"input": map[string]any{
					"type":        "object",
					"description": "Dados estruturados em JSON.",
				},
			}
		}

		paramsObj := map[string]any{
			"type":       "object",
			"properties": props,
		}
		if len(reqFields) > 0 {
			paramsObj["required"] = reqFields
		}

		openAITools = append(openAITools, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        sanitizedName,
				"description": t.Description,
				"parameters":  paramsObj,
			},
		})
	}

	var steps []IntermediateStep
	usageStats := map[string]any{
		"promptTokens":     0,
		"completionTokens": 0,
		"totalTokens":      0,
	}

	client := &http.Client{Timeout: 60 * time.Second}
	endpoint := strings.TrimRight(baseURL, "/") + "/chat/completions"

	for i := 0; i < maxIterations; i++ {
		select {
		case <-ctx.Done():
			return "Tempo limite de execução atingido pelo AI Agent.", false, steps, usageStats, ctx.Err()
		default:
		}

		log.Printf("[AI Agent] [Loop %d/%d] Requesting reasoning from model '%s'...", i+1, maxIterations, modelName)

		maxTokens := 2048
		if mt, ok := modelCfg["maxTokens"].(int); ok && mt > 0 {
			maxTokens = mt
		} else if mtF, ok := modelCfg["maxTokens"].(float64); ok && mtF > 0 {
			maxTokens = int(mtF)
		}

		reqBody := map[string]any{
			"model":       modelName,
			"messages":    messages,
			"temperature": temperature,
			"max_tokens":  maxTokens,
			"stream":      false,
		}
		if len(openAITools) > 0 {
			reqBody["tools"] = openAITools
			reqBody["tool_choice"] = "auto"
			reqBody["parallel_tool_calls"] = false
		}

		reqJSON, err := json.Marshal(reqBody)
		if err != nil {
			return "", false, steps, usageStats, err
		}

		var resp *http.Response
		var respBytes []byte
		var reqErr error

		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return "", false, steps, usageStats, ctx.Err()
				case <-time.After(time.Duration(attempt*1500) * time.Millisecond):
				}
			}

			httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(reqJSON))
			if err != nil {
				return "", false, steps, usageStats, err
			}
			httpReq.Header.Set("Content-Type", "application/json")
			httpReq.Header.Set("Accept", "application/json")
			httpReq.Header.Set("User-Agent", "Autoyetu-Agent/1.0")
			if apiKey != "" {
				httpReq.Header.Set("Authorization", "Bearer "+apiKey)
			}

			if rawHeaders, ok := modelCfg["customHeaders"].(string); ok && strings.TrimSpace(rawHeaders) != "" {
				var hdrMap map[string]string
				if err := json.Unmarshal([]byte(rawHeaders), &hdrMap); err == nil {
					for hk, hv := range hdrMap {
						if !strings.EqualFold(hk, "authorization") {
							httpReq.Header.Set(hk, hv)
						}
					}
				}
			}

			resp, reqErr = client.Do(httpReq)
			if reqErr != nil {
				log.Printf("[AI Agent] [Loop %d] Attempt %d to model '%s' failed: %v", i+1, attempt+1, modelName, reqErr)
				continue
			}

			respBytes, _ = io.ReadAll(resp.Body)
			resp.Body.Close()

			if resp.StatusCode == 503 || resp.StatusCode == 429 {
				log.Printf("[AI Agent] [Loop %d] Server returned %d. Retrying...", i+1, resp.StatusCode)
				continue
			}
			break
		}

		if reqErr != nil {
			if strings.Contains(reqErr.Error(), "context deadline exceeded") || strings.Contains(reqErr.Error(), "Client.Timeout") {
				return "", false, steps, usageStats, fmt.Errorf("o servidor do modelo '%s' demorou para responder (timeout). Recomendamos usar 'meta/llama-3.3-70b-instruct' que possui alocação de GPUs dedicadas de alta velocidade", modelName)
			}
			return "", false, steps, usageStats, fmt.Errorf("falha ao chamar a API do modelo: %w", reqErr)
		}
		if resp != nil && resp.StatusCode >= 400 {
			errStr := string(respBytes)
			if strings.Contains(errStr, "DEGRADED function cannot be invoked") {
				return "", false, steps, usageStats, fmt.Errorf("o modelo '%s' está temporariamente em manutenção ou indisponível no cluster da NVIDIA (DEGRADED function). Altere para 'meta/llama-3.3-70b-instruct' ou conecte o Google Gemini", modelName)
			}
			if strings.Contains(errStr, "Not found for account") {
				return "", false, steps, usageStats, fmt.Errorf("o modelo '%s' requer permissões especiais de conta na NVIDIA NIM. Por favor, utilize os modelos da família Meta Llama (como 'meta/llama-3.3-70b-instruct' ou 'meta/llama-3.1-70b-instruct') que estão liberados para todas as contas", modelName)
			}
			return "", false, steps, usageStats, fmt.Errorf("erro da API do modelo (%d): %s", resp.StatusCode, errStr)
		}

		var openAIResp struct {
			Choices []struct {
				FinishReason string `json:"finish_reason"`
				Message      struct {
					Role      string `json:"role"`
					Content   string `json:"content"`
					ToolCalls []struct {
						ID       string `json:"id"`
						Type     string `json:"type"`
						Function struct {
							Name      string `json:"name"`
							Arguments string `json:"arguments"`
						} `json:"function"`
					} `json:"tool_calls"`
				} `json:"message"`
			} `json:"choices"`
			Usage struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
				TotalTokens      int `json:"total_tokens"`
			} `json:"usage"`
		}

		if err := json.Unmarshal(respBytes, &openAIResp); err != nil {
			return "", false, steps, usageStats, fmt.Errorf("erro ao decodificar resposta da OpenAI: %w", err)
		}

		if openAIResp.Usage.TotalTokens > 0 {
			usageStats["promptTokens"] = usageStats["promptTokens"].(int) + openAIResp.Usage.PromptTokens
			usageStats["completionTokens"] = usageStats["completionTokens"].(int) + openAIResp.Usage.CompletionTokens
			usageStats["totalTokens"] = usageStats["totalTokens"].(int) + openAIResp.Usage.TotalTokens
		}

		if len(openAIResp.Choices) == 0 {
			return "", false, steps, usageStats, fmt.Errorf("OpenAI retornou choices vazio")
		}

		choice := openAIResp.Choices[0]
		msg := choice.Message

		toolCallsToRun := msg.ToolCalls
		if len(toolCallsToRun) == 0 {
			// Fallback para modelos (como Llama 3.1 no NVIDIA NIM ou Ollama) que geram tool calls como texto JSON
			syntheticCalls := extractTextToolCalls(msg.Content, tools)
			if len(syntheticCalls) > 0 {
				toolCallsToRun = syntheticCalls
			} else {
				log.Printf("[AI Agent] [Loop %d] Final response generated: %s", i+1, msg.Content)
				return msg.Content, true, steps, usageStats, nil
			}
		}

		if len(toolCallsToRun) > 1 && (strings.Contains(strings.ToLower(baseURL), "nvidia") || strings.Contains(strings.ToLower(modelName), "llama") || strings.Contains(strings.ToLower(modelName), "mistral")) {
			toolCallsToRun = toolCallsToRun[:1]
		}

		messages = append(messages, map[string]any{
			"role":       "assistant",
			"content":    msg.Content,
			"tool_calls": toolCallsToRun,
		})

		for _, tc := range toolCallsToRun {
			log.Printf("[AI Agent] [Loop %d] Invoking tool '%s' with args: %s", i+1, tc.Function.Name, tc.Function.Arguments)
			toolResult, execErr := executeToolByName(ctx, tc.Function.Name, tc.Function.Arguments, tools, params)

			resultStr := ""
			if execErr != nil {
				resultStr = fmt.Sprintf("Erro ao executar ferramenta %s: %v", tc.Function.Name, execErr)
				log.Printf("[AI Agent] [Loop %d] Tool '%s' returned error: %v", i+1, tc.Function.Name, execErr)
			} else {
				rb, _ := json.Marshal(toolResult)
				resultStr = string(rb)
				log.Printf("[AI Agent] [Loop %d] Tool '%s' finished -> Output: %s", i+1, tc.Function.Name, resultStr)
			}

			// Trunca resultados grandes de forma segura contra corte de runes UTF-8
			resultStr = truncateToolOutput(resultStr, 8192)

			steps = append(steps, IntermediateStep{
				Iteration: i + 1,
				Tool:      tc.Function.Name,
				Input:     tc.Function.Arguments,
				Output:    toolResult,
				Timestamp: time.Now().Format(time.RFC3339),
			})

			messages = append(messages, map[string]any{
				"role":         "tool",
				"tool_call_id": tc.ID,
				"name":         tc.Function.Name,
				"content":      resultStr,
			})
		}
	}

	return "Limite de iterações atingido sem resposta final.", false, steps, usageStats, nil
}

// -----------------------------------------------------------------------------
// Google Gemini Function Calling Loop (Usando Headers e SystemInstruction)
// -----------------------------------------------------------------------------

func runGeminiLoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	apiKey, _ := modelCfg["apiKey"].(string)
	modelName, _ := modelCfg["model"].(string)
	if modelName == "" {
		modelName = "gemini-2.0-flash"
	}

	client := &http.Client{Timeout: 90 * time.Second}
	urlStr := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", modelName)

	var steps []IntermediateStep
	usageStats := map[string]any{
		"promptTokens":     0,
		"completionTokens": 0,
		"totalTokens":      0,
	}

	contents := make([]map[string]any, 0, len(chatHistory)+1)
	for _, turn := range chatHistory {
		role := "user"
		if turn.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{
			"role": role,
			"parts": []any{
				map[string]any{"text": turn.Content},
			},
		})
	}
	contents = append(contents, map[string]any{
		"role": "user",
		"parts": []any{
			map[string]any{"text": userPrompt},
		},
	})

	for i := 0; i < maxIterations; i++ {
		select {
		case <-ctx.Done():
			return "Tempo limite de execução atingido pelo AI Agent.", false, steps, usageStats, ctx.Err()
		default:
		}

		log.Printf("[AI Agent] [Gemini Loop %d/%d] Requesting reasoning from model '%s'...", i+1, maxIterations, modelName)

		reqBody := map[string]any{
			"contents": contents,
		}

		if systemPrompt != "" {
			reqBody["systemInstruction"] = map[string]any{
				"parts": []any{
					map[string]any{"text": systemPrompt},
				},
			}
		}

		if len(tools) > 0 {
			var funcDecls []map[string]any
			for _, t := range tools {
				sanitizedName := sanitizeToolName(t.Name)
				funcDecls = append(funcDecls, map[string]any{
					"name":        sanitizedName,
					"description": t.Description,
					"parameters": map[string]any{
						"type": "OBJECT",
						"properties": map[string]any{
							"query": map[string]any{
								"type":        "STRING",
								"description": "Texto ou parâmetro de consulta para a ferramenta.",
							},
						},
					},
				})
			}
			reqBody["tools"] = []map[string]any{
				{"function_declarations": funcDecls},
			}
		}

		reqJSON, err := json.Marshal(reqBody)
		if err != nil {
			return "", false, steps, usageStats, err
		}

		var resp *http.Response
		var respBytes []byte
		var reqErr error

		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return "", false, steps, usageStats, ctx.Err()
				case <-time.After(time.Duration(attempt*1500) * time.Millisecond):
				}
			}

			httpReq, err := http.NewRequestWithContext(ctx, "POST", urlStr, bytes.NewReader(reqJSON))
			if err != nil {
				return "", false, steps, usageStats, err
			}
			httpReq.Header.Set("Content-Type", "application/json")
			httpReq.Header.Set("x-goog-api-key", apiKey)
			httpReq.Header.Set("User-Agent", "Autoyetu-Agent/1.0")

			resp, reqErr = client.Do(httpReq)
			if reqErr != nil {
				continue
			}

			respBytes, _ = io.ReadAll(resp.Body)
			resp.Body.Close()

			if resp.StatusCode == 503 || resp.StatusCode == 429 {
				continue
			}
			break
		}

		if reqErr != nil {
			return "", false, steps, usageStats, fmt.Errorf("falha ao chamar Gemini API: %w", reqErr)
		}
		if resp != nil && resp.StatusCode >= 400 {
			return "", false, steps, usageStats, fmt.Errorf("erro da Gemini API (%d): %s", resp.StatusCode, string(respBytes))
		}

		var geminiResp struct {
			Candidates []struct {
				Content struct {
					Role  string `json:"role"`
					Parts []struct {
						Text         string `json:"text"`
						FunctionCall *struct {
							Name string         `json:"name"`
							Args map[string]any `json:"args"`
						} `json:"functionCall"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
			UsageMetadata struct {
				PromptTokenCount     int `json:"promptTokenCount"`
				CandidatesTokenCount int `json:"candidatesTokenCount"`
				TotalTokenCount      int `json:"totalTokenCount"`
			} `json:"usageMetadata"`
		}

		if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
			return "", false, steps, usageStats, fmt.Errorf("falha ao decodificar resposta do Gemini: %w", err)
		}

		if geminiResp.UsageMetadata.TotalTokenCount > 0 {
			usageStats["promptTokens"] = usageStats["promptTokens"].(int) + geminiResp.UsageMetadata.PromptTokenCount
			usageStats["completionTokens"] = usageStats["completionTokens"].(int) + geminiResp.UsageMetadata.CandidatesTokenCount
			usageStats["totalTokens"] = usageStats["totalTokens"].(int) + geminiResp.UsageMetadata.TotalTokenCount
		}

		if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
			return "", false, steps, usageStats, fmt.Errorf("Gemini retornou resposta vazia")
		}

		candidateContent := geminiResp.Candidates[0].Content
		parts := candidateContent.Parts

		modelParts := make([]any, 0, len(parts))
		var functionCallsToExecute []struct {
			Name string
			Args map[string]any
		}

		for _, p := range parts {
			if p.FunctionCall != nil {
				modelParts = append(modelParts, map[string]any{
					"functionCall": map[string]any{
						"name": p.FunctionCall.Name,
						"args": p.FunctionCall.Args,
					},
				})
				functionCallsToExecute = append(functionCallsToExecute, struct {
					Name string
					Args map[string]any
				}{
					Name: p.FunctionCall.Name,
					Args: p.FunctionCall.Args,
				})
			} else if p.Text != "" {
				modelParts = append(modelParts, map[string]any{
					"text": p.Text,
				})
			}
		}

		contents = append(contents, map[string]any{
			"role":  "model",
			"parts": modelParts,
		})

		if len(functionCallsToExecute) == 0 {
			var sb strings.Builder
			for _, p := range parts {
				if p.Text != "" {
					sb.WriteString(p.Text)
				}
			}
			finalText := sb.String()
			log.Printf("[AI Agent] [Gemini Loop %d] Final response generated: %s", i+1, finalText)
			return finalText, true, steps, usageStats, nil
		}

		// Agrupa TODAS as respostas de função em um único turno com partes consecutivas
		var functionResponseParts []any
		for _, fc := range functionCallsToExecute {
			argsJSON, _ := json.Marshal(fc.Args)
			log.Printf("[AI Agent] [Gemini Loop %d] Invoking tool '%s' with args: %s", i+1, fc.Name, string(argsJSON))
			toolResult, execErr := executeToolByName(ctx, fc.Name, string(argsJSON), tools, params)

			steps = append(steps, IntermediateStep{
				Iteration: i + 1,
				Tool:      fc.Name,
				Input:     fc.Args,
				Output:    toolResult,
				Timestamp: time.Now().Format(time.RFC3339),
			})

			// Trunca de forma consistente e assegura que a resposta seja sempre um Objeto JSON
			var resMap map[string]any
			if execErr != nil {
				resMap = map[string]any{"error": execErr.Error()}
				log.Printf("[AI Agent] [Gemini Loop %d] Tool '%s' returned error: %v", i+1, fc.Name, execErr)
			} else {
				rawBytes, _ := json.Marshal(toolResult)
				truncatedStr := truncateToolOutput(string(rawBytes), 8192)
				var reParsed any
				if err := json.Unmarshal([]byte(truncatedStr), &reParsed); err == nil {
					if m, ok := reParsed.(map[string]any); ok {
						resMap = m
					} else {
						resMap = map[string]any{"result": reParsed}
					}
				} else {
					resMap = map[string]any{"result": truncatedStr}
				}
				log.Printf("[AI Agent] [Gemini Loop %d] Tool '%s' finished -> Output: %s", i+1, fc.Name, truncatedStr)
			}

			functionResponseParts = append(functionResponseParts, map[string]any{
				"functionResponse": map[string]any{
					"name":     fc.Name,
					"response": resMap,
				},
			})
		}

		contents = append(contents, map[string]any{
			"role":  "function",
			"parts": functionResponseParts,
		})
	}

	return "Limite de iterações do Gemini atingido.", false, steps, usageStats, nil
}

// -----------------------------------------------------------------------------
// Memory Loader & Saver
// -----------------------------------------------------------------------------

func loadChatHistory(ctx context.Context, memoryDef map[string]any, params orchestrator.ExecutorParams) []ChatTurn {
	var history []ChatTurn
	sessionID, _ := memoryDef["sessionId"].(string)
	if sessionID == "" {
		return history
	}

	limit := 10
	if l, ok := memoryDef["contextWindowLength"].(int); ok && l > 0 {
		limit = l
	} else if lF, ok := memoryDef["contextWindowLength"].(float64); ok && lF > 0 {
		limit = int(lF)
	}

	mType, _ := memoryDef["type"].(string)

	// Redis Strategy
	if mType == "redis" && redis.Client != nil {
		key := "chat:session:" + sessionID
		vals, err := redis.Client.LRange(ctx, key, -int64(limit*2), -1).Result()
		if err == nil {
			for _, v := range vals {
				var turn ChatTurn
				if err := json.Unmarshal([]byte(v), &turn); err == nil {
					history = append(history, turn)
				}
			}
			return history
		}
	}

	// PostgreSQL Strategy
	if params.DB != nil {
		var dbMsgs []model.ChatMessage
		err := params.DB.Where("session_id = ?", sessionID).
			Order("created_at desc").
			Limit(limit * 2).
			Find(&dbMsgs).Error
		if err == nil {
			for i := len(dbMsgs) - 1; i >= 0; i-- {
				history = append(history, ChatTurn{
					Role:    dbMsgs[i].Role,
					Content: dbMsgs[i].Content,
				})
			}
		}
	}

	return history
}

func saveChatTurn(ctx context.Context, memoryDef map[string]any, userPrompt, finalAnswer string, params orchestrator.ExecutorParams) {
	sessionID, _ := memoryDef["sessionId"].(string)
	if sessionID == "" {
		return
	}

	mType, _ := memoryDef["type"].(string)

	ttlSec := 86400
	if t, ok := memoryDef["sessionTtl"].(int); ok && t > 0 {
		ttlSec = t
	} else if tF, ok := memoryDef["sessionTtl"].(float64); ok && tF > 0 {
		ttlSec = int(tF)
	}

	// Save to Redis
	if mType == "redis" && redis.Client != nil {
		key := "chat:session:" + sessionID
		uTurn, _ := json.Marshal(ChatTurn{Role: "user", Content: userPrompt})
		aTurn, _ := json.Marshal(ChatTurn{Role: "assistant", Content: finalAnswer})

		pipe := redis.Client.Pipeline()
		pipe.RPush(ctx, key, string(uTurn), string(aTurn))
		pipe.Expire(ctx, key, time.Duration(ttlSec)*time.Second)
		_, _ = pipe.Exec(ctx)
		return
	}

	// Save to PostgreSQL com ordenação cronológica estrita
	if params.DB != nil {
		now := time.Now()
		userMsg := model.ChatMessage{
			ID:         uuid.New().String(),
			SessionID:  sessionID,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Role:       "user",
			Content:    userPrompt,
			CreatedAt:  now,
		}
		asstMsg := model.ChatMessage{
			ID:         uuid.New().String(),
			SessionID:  sessionID,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Role:       "assistant",
			Content:    finalAnswer,
			CreatedAt:  now.Add(2 * time.Millisecond),
		}
		_ = params.DB.Create(&[]model.ChatMessage{userMsg, asstMsg}).Error
	}
}

// -----------------------------------------------------------------------------
// Tool Dispatcher — Delegando para os Executores Centrais Oficiais
// -----------------------------------------------------------------------------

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
	if t.Type == "code" && (strings.Contains(target, "code") || strings.Contains(target, "javascript") || strings.Contains(target, "js")) {
		return true
	}
	if t.Type == "http" && (strings.Contains(target, "http") || strings.Contains(target, "fetch") || strings.Contains(target, "api")) {
		return true
	}
	return false
}

func repairMalformedToolJSON(raw string) string {
	queryIdx := strings.Index(raw, `"query":`)
	if queryIdx == -1 {
		queryIdx = strings.Index(raw, `"code":`)
	}
	if queryIdx != -1 {
		// Localiza o início da string após a chave
		sub := raw[queryIdx+7:]
		firstQuote := strings.Index(sub, `"`)
		if firstQuote != -1 {
			valStart := queryIdx + 7 + firstQuote + 1
			// Localiza o final do valor (antes de outro campo ou fechamento de objeto)
			valEnd := -1
			markers := []string{`", "`, `","`, `",\n`, `",\r`, `"\n}`, `"\r\n}`, `"}`}
			for _, m := range markers {
				if idx := strings.Index(raw[valStart:], m); idx != -1 {
					if valEnd == -1 || idx < valEnd {
						valEnd = idx
					}
				}
			}
			if valEnd != -1 {
				innerContent := raw[valStart : valStart+valEnd]
				var sb strings.Builder
				for i := 0; i < len(innerContent); i++ {
					if innerContent[i] == '"' && (i == 0 || innerContent[i-1] != '\\') {
						sb.WriteByte('\'')
					} else {
						sb.WriteByte(innerContent[i])
					}
				}
				raw = raw[:valStart] + sb.String() + raw[valStart+valEnd:]
			}
		}
	}
	return raw
}

func extractTextToolCalls(content string, tools []ToolDefinition) []struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
} {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return nil
	}

	// Remove formatação de bloco de código markdown (```json ... ```)
	if strings.HasPrefix(trimmed, "```") {
		lines := strings.Split(trimmed, "\n")
		if len(lines) >= 2 {
			if strings.HasPrefix(lines[0], "```") {
				lines = lines[1:]
			}
			if len(lines) > 0 && strings.HasPrefix(lines[len(lines)-1], "```") {
				lines = lines[:len(lines)-1]
			}
			trimmed = strings.TrimSpace(strings.Join(lines, "\n"))
		}
	}

	// Remove tags XML (<tool_call>...</tool_call>)
	if strings.Contains(trimmed, "<tool_call>") {
		start := strings.Index(trimmed, "<tool_call>") + len("<tool_call>")
		end := strings.Index(trimmed, "</tool_call>")
		if end > start {
			trimmed = strings.TrimSpace(trimmed[start:end])
		}
	}

	type rawCall struct {
		Name        string         `json:"name"`
		Tool        string         `json:"tool"`
		Action      string         `json:"action"`
		Function    string         `json:"function"`
		Parameters  map[string]any `json:"parameters"`
		Arguments   map[string]any `json:"arguments"`
		Args        map[string]any `json:"args"`
		Input       map[string]any `json:"input"`
		ActionInput map[string]any `json:"action_input"`
	}

	var parsed rawCall
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		repaired := repairMalformedToolJSON(trimmed)
		_ = json.Unmarshal([]byte(repaired), &parsed)
	}

	targetName := parsed.Name
	if targetName == "" {
		targetName = parsed.Tool
	}
	if targetName == "" {
		targetName = parsed.Action
	}
	if targetName == "" {
		targetName = parsed.Function
	}

		if targetName != "" {
			var argsObj map[string]any
			if parsed.Parameters != nil {
				argsObj = parsed.Parameters
			} else if parsed.Arguments != nil {
				argsObj = parsed.Arguments
			} else if parsed.Args != nil {
				argsObj = parsed.Args
			} else if parsed.Input != nil {
				argsObj = parsed.Input
			} else if parsed.ActionInput != nil {
				argsObj = parsed.ActionInput
			} else {
				var rootMap map[string]any
				if err := json.Unmarshal([]byte(trimmed), &rootMap); err == nil {
					delete(rootMap, "name")
					delete(rootMap, "tool")
					delete(rootMap, "action")
					delete(rootMap, "function")
					argsObj = rootMap
				}
			}

			argsBytes, _ := json.Marshal(argsObj)
			return []struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			}{
				{
					ID:   "call_synthetic_0",
					Type: "function",
					Function: struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					}{
						Name:      targetName,
						Arguments: string(argsBytes),
					},
				},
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
	var targetTool *ToolDefinition
	for i := range tools {
		if matchTool(tools[i], toolName) {
			targetTool = &tools[i]
			break
		}
	}

	if targetTool == nil {
		return nil, fmt.Errorf("ferramenta '%s' não encontrada", toolName)
	}

	var parsedArgs map[string]any
	_ = json.Unmarshal([]byte(argsRaw), &parsedArgs)
	if parsedArgs == nil {
		parsedArgs = map[string]any{"raw": argsRaw}
	}

	switch targetTool.Type {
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

			// Se o script é o placeholder de calculadora padrão e o modelo não enviou nenhum código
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
		return nil, fmt.Errorf("executor de HTTP_REQUEST não disponível")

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
			var docs []model.VectorDocument
			queryText := strings.TrimSpace(fmt.Sprint(parsedArgs["query"]))
			if queryText == "" || queryText == "<nil>" {
				queryText = strings.TrimSpace(argsRaw)
			}

			if queryText != "" && queryText != "{}" {
				params.DB.Where("collection = ? AND (content ILIKE ? OR metadata::text ILIKE ?)", collection, "%"+queryText+"%", "%"+queryText+"%").Limit(5).Find(&docs)
				if len(docs) == 0 {
					words := strings.Fields(queryText)
					if len(words) > 0 {
						params.DB.Where("collection = ? AND content ILIKE ?", collection, "%"+words[0]+"%").Limit(5).Find(&docs)
					}
				}
			} else {
				params.DB.Where("collection = ?", collection).Limit(5).Find(&docs)
			}

			results := make([]map[string]any, 0, len(docs))
			for _, d := range docs {
				results = append(results, map[string]any{
					"content":    d.Content,
					"collection": d.Collection,
				})
			}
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

	default: // Universal integration action node (ex: GOOGLE_GMAIL_SEND_EMAIL, TELEGRAM_SEND_MESSAGE, etc.)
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
			if toVal, ok := parsedArgs["to"].(string); ok && toVal != "" {
				mergedData["to"] = toVal
			}
			if subjVal, ok := parsedArgs["subject"].(string); ok && subjVal != "" {
				mergedData["subject"] = subjVal
			}
			if msgVal, ok := parsedArgs["message"].(string); ok && msgVal != "" {
				mergedData["message"] = msgVal
				mergedData["body"] = msgVal
				mergedData["text"] = msgVal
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
}
