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

	"github.com/buke/quickjs-go"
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
	systemPrompt, _ := template.Render(getString(params.Data, "systemMessage", "Você é um assistente autônomo inteligente e prestativo."), params.Context)
	userPromptTpl := getString(params.Data, "userPrompt", "{{ $json.text || $json.message || $json.prompt }}")
	userPrompt, _ := template.Render(userPromptTpl, params.Context)
	maxIterations := int(getFloat(params.Data, "maxIterations", 10))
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
		return nil, fmt.Errorf("nenhum nó de modelo de linguagem (OpenAI, Gemini ou Anthropic) está conectado à porta 'model' do AI Agent")
	}

	// 2. Resolve connected Tools
	tools := resolveConnectedTools(params)

	// 3. Resolve connected Memory & Load History
	memoryDef := resolveConnectedMemory(params)
	var chatHistory []ChatTurn
	if memoryDef != nil {
		chatHistory = loadChatHistory(ctx, memoryDef, params)
	}

	// 4. Execute the Autonomous Reasoning Loop with History
	finalAnswer, steps, err := runAgentLoop(ctx, modelConfig, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	if err != nil {
		return nil, err
	}

	// 5. Save Current Turn to Memory
	if memoryDef != nil && finalAnswer != "" {
		saveChatTurn(ctx, memoryDef, userPrompt, finalAnswer, params)
	}

	result := map[string]any{
		"output":          finalAnswer,
		"text":            finalAnswer,
		"iterations":      len(steps) + 1,
		"model":           modelConfig["model"],
		"provider":        modelConfig["provider"],
		"historyIncluded": len(chatHistory),
	}

	if returnSteps {
		result["intermediateSteps"] = steps
	}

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
				url, _ := tDef["url"].(string)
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
					URL:         url,
					Method:      method,
					Headers:     headers,
					QueryParams: queryParams,
					Body:        body,
					WorkflowID:  wfID,
					NodeData:    nodeData,
				})
			}
		} else if isTool, ok := raw["isTool"].(bool); ok && isTool {
			// Universal Action Node as Tool
			nodeName, _ := raw["name"].(string)
			if nodeName == "" {
				nodeName = "action_tool"
			}
			sanitizedName := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(nodeName), " ", "_"))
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
) (string, []IntermediateStep, error) {
	provider, _ := modelCfg["provider"].(string)

	switch provider {
	case "openai":
		return runOpenAILoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	case "gemini":
		return runGeminiLoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	case "anthropic":
		return runAnthropicLoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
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

// -----------------------------------------------------------------------------
// OpenAI Function Calling Loop
// -----------------------------------------------------------------------------

func runOpenAILoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, []IntermediateStep, error) {
	apiKey, _ := modelCfg["apiKey"].(string)
	modelName, _ := modelCfg["model"].(string)
	temperature, _ := modelCfg["temperature"].(float64)
	baseURL, _ := modelCfg["baseUrl"].(string)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	messages := []map[string]any{
		{"role": "system", "content": systemPrompt},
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
		openAITools = append(openAITools, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        sanitizedName,
				"description": t.Description,
				"parameters": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query": map[string]any{
							"type":        "string",
							"description": "Texto, query ou parâmetro principal para a ferramenta.",
						},
						"to": map[string]any{
							"type":        "string",
							"description": "Endereço de email do destinatário (se for ferramenta de envio de email ou mensagem).",
						},
						"subject": map[string]any{
							"type":        "string",
							"description": "Assunto ou título da mensagem / email.",
						},
						"message": map[string]any{
							"type":        "string",
							"description": "Corpo ou conteúdo completo da mensagem / email.",
						},
						"fileId": map[string]any{
							"type":        "string",
							"description": "ID ou nome do ficheiro (para download, leitura ou manipulação no Drive/Storage).",
						},
						"input": map[string]any{
							"type":        "object",
							"description": "Dados estruturados em JSON para envio à ferramenta.",
						},
					},
				},
			},
		})
	}

	var steps []IntermediateStep
	client := &http.Client{Timeout: 120 * time.Second}
	endpoint := strings.TrimRight(baseURL, "/") + "/chat/completions"

	log.Printf("[AI Agent] Iniciando loop com modelo '%s' em '%s' (ferramentas: %d, maxIter: %d)", modelName, endpoint, len(openAITools), maxIterations)

	for i := 0; i < maxIterations; i++ {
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
			return "", nil, err
		}

		var resp *http.Response
		var respBytes []byte
		var reqErr error

		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				log.Printf("[AI Agent] [Iteração %d/%d] Retentando chamada após erro temporário da API (tentativa %d/3 em 2.5s)...", i+1, maxIterations, attempt+1)
				time.Sleep(2500 * time.Millisecond)
			}

			httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(reqJSON))
			if err != nil {
				return "", nil, err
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
						httpReq.Header.Set(hk, hv)
					}
				}
			}

			t0 := time.Now()
			log.Printf("[AI Agent] [Iteração %d/%d] Enviando requisição para %s (mensagens: %d)...", i+1, maxIterations, endpoint, len(messages))

			resp, reqErr = client.Do(httpReq)
			elapsed := time.Since(t0)
			if reqErr != nil {
				log.Printf("[AI Agent] [Iteração %d/%d] ERRO na chamada após %v: %v", i+1, maxIterations, elapsed, reqErr)
				continue
			}

			respBytes, _ = io.ReadAll(resp.Body)
			resp.Body.Close()

			log.Printf("[AI Agent] [Iteração %d/%d] Resposta recebida em %v (HTTP %d, %d bytes)", i+1, maxIterations, elapsed, resp.StatusCode, len(respBytes))

			// Se for 503 (ResourceExhausted) ou 429 (Rate limit), tenta novamente com backoff
			if resp.StatusCode == 503 || resp.StatusCode == 429 {
				log.Printf("[AI Agent] Aviso da API (%d): %s. Aguardando liberação de slots...", resp.StatusCode, string(respBytes))
				continue
			}
			break
		}

		if reqErr != nil {
			return "", nil, fmt.Errorf("falha ao chamar OpenAI API: %w", reqErr)
		}
		if resp != nil && resp.StatusCode >= 400 {
			log.Printf("[AI Agent] ERRO da API (%d): %s", resp.StatusCode, string(respBytes))
			return "", nil, fmt.Errorf("erro da OpenAI API (%d): %s", resp.StatusCode, string(respBytes))
		}

		var openAIResp struct {
			Choices []struct {
				Message struct {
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
		}

		if err := json.Unmarshal(respBytes, &openAIResp); err != nil {
			return "", nil, fmt.Errorf("erro ao decodificar resposta da OpenAI: %w", err)
		}

		if len(openAIResp.Choices) == 0 {
			return "", nil, fmt.Errorf("OpenAI retornou choices vazio")
		}

		msg := openAIResp.Choices[0].Message
		if len(msg.ToolCalls) == 0 {
			log.Printf("[AI Agent] [Iteração %d/%d] Resposta final de texto gerada com sucesso (%d caracteres)", i+1, maxIterations, len(msg.Content))
			return msg.Content, steps, nil
		}

		log.Printf("[AI Agent] [Iteração %d/%d] IA solicitou %d tool call(s)", i+1, maxIterations, len(msg.ToolCalls))

		toolCallsToRun := msg.ToolCalls
		if len(toolCallsToRun) > 1 && (strings.Contains(strings.ToLower(baseURL), "nvidia") || strings.Contains(strings.ToLower(modelName), "llama") || strings.Contains(strings.ToLower(modelName), "mistral")) {
			log.Printf("[AI Agent] Limitando execução para 1 tool call neste turno devido a restrição do modelo (%s)", modelName)
			toolCallsToRun = toolCallsToRun[:1]
		}

		// Append assistant message with tool calls
		messages = append(messages, map[string]any{
			"role":       "assistant",
			"content":    msg.Content,
			"tool_calls": toolCallsToRun,
		})

		// Execute all requested tool calls
		for _, tc := range toolCallsToRun {
			tToolStart := time.Now()
			log.Printf("[AI Agent] Executando ferramenta '%s' com argumentos: %s", tc.Function.Name, tc.Function.Arguments)
			toolResult, execErr := executeToolByName(ctx, tc.Function.Name, tc.Function.Arguments, tools, params)
			log.Printf("[AI Agent] Ferramenta '%s' finalizada em %v (Erro: %v)", tc.Function.Name, time.Since(tToolStart), execErr)

			resultStr := ""
			if execErr != nil {
				resultStr = fmt.Sprintf("Erro ao executar ferramenta %s: %v", tc.Function.Name, execErr)
			} else {
				rb, _ := json.Marshal(toolResult)
				resultStr = string(rb)
			}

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

	return "Limite de iterações atingido sem resposta final.", steps, nil
}

// -----------------------------------------------------------------------------
// Google Gemini Function Calling Loop
// -----------------------------------------------------------------------------

func runGeminiLoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, []IntermediateStep, error) {
	apiKey, _ := modelCfg["apiKey"].(string)
	modelName, _ := modelCfg["model"].(string)
	if modelName == "" {
		modelName = "gemini-2.0-flash"
	}

	client := &http.Client{Timeout: 120 * time.Second}
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", modelName, apiKey)

	var steps []IntermediateStep
	contents := []map[string]any{
		{
			"role": "user",
			"parts": []any{
				map[string]any{"text": systemPrompt},
			},
		},
	}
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
		reqBody := map[string]any{
			"contents": contents,
		}

		if len(tools) > 0 {
			var funcDecls []map[string]any
			for _, t := range tools {
				funcDecls = append(funcDecls, map[string]any{
					"name":        t.Name,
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
			return "", nil, err
		}

		httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(reqJSON))
		if err != nil {
			return "", nil, err
		}
		httpReq.Header.Set("Content-Type", "application/json")

		t0 := time.Now()
		log.Printf("[AI Agent - Gemini] [Iteração %d/%d] Enviando requisição para %s...", i+1, maxIterations, modelName)

		resp, err := client.Do(httpReq)
		elapsed := time.Since(t0)
		if err != nil {
			log.Printf("[AI Agent - Gemini] [Iteração %d/%d] ERRO após %v: %v", i+1, maxIterations, elapsed, err)
			return "", nil, fmt.Errorf("falha ao chamar Gemini API após %v: %w", elapsed, err)
		}

		respBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		log.Printf("[AI Agent - Gemini] [Iteração %d/%d] Resposta recebida em %v (Status %d)", i+1, maxIterations, elapsed, resp.StatusCode)

		if resp.StatusCode >= 400 {
			log.Printf("[AI Agent - Gemini] ERRO da API (%d): %s", resp.StatusCode, string(respBytes))
			return "", nil, fmt.Errorf("erro da Gemini API (%d): %s", resp.StatusCode, string(respBytes))
		}

		var geminiResp struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text         string `json:"text"`
						FunctionCall *struct {
							Name string         `json:"name"`
							Args map[string]any `json:"args"`
						} `json:"functionCall"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}

		if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
			return "", nil, fmt.Errorf("falha ao decodificar resposta do Gemini: %w", err)
		}

		if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
			return "", nil, fmt.Errorf("Gemini retornou resposta vazia")
		}

		parts := geminiResp.Candidates[0].Content.Parts
		hasFuncCall := false

		for _, p := range parts {
			if p.FunctionCall != nil {
				hasFuncCall = true
				argsJSON, _ := json.Marshal(p.FunctionCall.Args)
				toolResult, execErr := executeToolByName(ctx, p.FunctionCall.Name, string(argsJSON), tools, params)

				steps = append(steps, IntermediateStep{
					Iteration: i + 1,
					Tool:      p.FunctionCall.Name,
					Input:     p.FunctionCall.Args,
					Output:    toolResult,
					Timestamp: time.Now().Format(time.RFC3339),
				})

				resMap := map[string]any{"response": toolResult}
				if execErr != nil {
					resMap = map[string]any{"error": execErr.Error()}
				}

				contents = append(contents, map[string]any{
					"role": "function",
					"parts": []any{
						map[string]any{
							"functionResponse": map[string]any{
								"name":     p.FunctionCall.Name,
								"response": resMap,
							},
						},
					},
				})
			}
		}

		if !hasFuncCall {
			var sb strings.Builder
			for _, p := range parts {
				if p.Text != "" {
					sb.WriteString(p.Text)
				}
			}
			return sb.String(), steps, nil
		}
	}

	return "Limite de iterações do Gemini atingido.", steps, nil
}

// -----------------------------------------------------------------------------
// Anthropic Claude Function Calling Loop
// -----------------------------------------------------------------------------

func runAnthropicLoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, []IntermediateStep, error) {
	apiKey, _ := modelCfg["apiKey"].(string)
	modelName, _ := modelCfg["model"].(string)
	if modelName == "" {
		modelName = "claude-3-5-sonnet-20241022"
	}
	maxTokens := int(getFloat(modelCfg, "maxTokens", 4096))

	client := &http.Client{Timeout: 120 * time.Second}
	url := "https://api.anthropic.com/v1/messages"

	var steps []IntermediateStep
	messages := make([]map[string]any, 0, len(chatHistory)+1)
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

	claudeTools := make([]map[string]any, 0, len(tools))
	for _, t := range tools {
		claudeTools = append(claudeTools, map[string]any{
			"name":        t.Name,
			"description": t.Description,
			"input_schema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "Texto ou parâmetro de consulta.",
					},
				},
			},
		})
	}

	for i := 0; i < maxIterations; i++ {
		reqBody := map[string]any{
			"model":      modelName,
			"max_tokens": maxTokens,
			"system":     systemPrompt,
			"messages":   messages,
		}
		if len(claudeTools) > 0 {
			reqBody["tools"] = claudeTools
		}

		reqJSON, err := json.Marshal(reqBody)
		if err != nil {
			return "", nil, err
		}

		httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(reqJSON))
		if err != nil {
			return "", nil, err
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("x-api-key", apiKey)
		httpReq.Header.Set("anthropic-version", "2023-06-01")

		resp, err := client.Do(httpReq)
		if err != nil {
			return "", nil, fmt.Errorf("falha ao chamar Anthropic API: %w", err)
		}
		defer resp.Body.Close()

		respBytes, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 400 {
			return "", nil, fmt.Errorf("erro da Anthropic API (%d): %s", resp.StatusCode, string(respBytes))
		}

		var claudeResp struct {
			Content []struct {
				Type  string         `json:"type"`
				Text  string         `json:"text,omitempty"`
				ID    string         `json:"id,omitempty"`
				Name  string         `json:"name,omitempty"`
				Input map[string]any `json:"input,omitempty"`
			} `json:"content"`
			StopReason string `json:"stop_reason"`
		}

		if err := json.Unmarshal(respBytes, &claudeResp); err != nil {
			return "", nil, fmt.Errorf("falha ao decodificar resposta do Claude: %w", err)
		}

		hasToolUse := false
		var textContent strings.Builder

		for _, item := range claudeResp.Content {
			switch item.Type {
			case "text":
				textContent.WriteString(item.Text)
			case "tool_use":
				hasToolUse = true
				argsJSON, _ := json.Marshal(item.Input)
				toolResult, execErr := executeToolByName(ctx, item.Name, string(argsJSON), tools, params)

				steps = append(steps, IntermediateStep{
					Iteration: i + 1,
					Tool:      item.Name,
					Input:     item.Input,
					Output:    toolResult,
					Timestamp: time.Now().Format(time.RFC3339),
				})

				resStr := ""
				if execErr != nil {
					resStr = fmt.Sprintf("Erro: %v", execErr)
				} else {
					rb, _ := json.Marshal(toolResult)
					resStr = string(rb)
				}

				messages = append(messages, map[string]any{
					"role": "user",
					"content": []any{
						map[string]any{
							"type":        "tool_result",
							"tool_use_id": item.ID,
							"content":     resStr,
						},
					},
				})
			}
		}

		if !hasToolUse {
			return textContent.String(), steps, nil
		}
	}

	return "Limite de iterações do Claude atingido.", steps, nil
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

	// PostgreSQL / Window Strategy
	if params.DB != nil {
		var dbMsgs []model.ChatMessage
		err := params.DB.Where("session_id = ?", sessionID).
			Order("created_at desc").
			Limit(limit * 2).
			Find(&dbMsgs).Error
		if err == nil {
			// Reverse order to chronological (oldest to newest)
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

	// Save to Redis
	if mType == "redis" && redis.Client != nil {
		key := "chat:session:" + sessionID
		ttlSec := 86400
		if t, ok := memoryDef["sessionTtl"].(int); ok && t > 0 {
			ttlSec = t
		}

		uTurn, _ := json.Marshal(ChatTurn{Role: "user", Content: userPrompt})
		aTurn, _ := json.Marshal(ChatTurn{Role: "assistant", Content: finalAnswer})

		pipe := redis.Client.Pipeline()
		pipe.RPush(ctx, key, string(uTurn), string(aTurn))
		pipe.Expire(ctx, key, time.Duration(ttlSec)*time.Second)
		_, _ = pipe.Exec(ctx)
		return
	}

	// Save to PostgreSQL
	if params.DB != nil {
		userMsg := model.ChatMessage{
			ID:         uuid.New().String(),
			SessionID:  sessionID,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Role:       "user",
			Content:    userPrompt,
			CreatedAt:  time.Now(),
		}
		asstMsg := model.ChatMessage{
			ID:         uuid.New().String(),
			SessionID:  sessionID,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Role:       "assistant",
			Content:    finalAnswer,
			CreatedAt:  time.Now(),
		}
		_ = params.DB.Create(&[]model.ChatMessage{userMsg, asstMsg}).Error
	}
}


// -----------------------------------------------------------------------------
// Tool Dispatcher
// -----------------------------------------------------------------------------

func executeToolByName(
	ctx context.Context,
	toolName string,
	argsRaw string,
	tools []ToolDefinition,
	params orchestrator.ExecutorParams,
) (any, error) {
	var targetTool *ToolDefinition
	for i := range tools {
		if tools[i].Name == toolName || sanitizeToolName(tools[i].Name) == toolName {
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
		script := targetTool.Code
		if strings.TrimSpace(script) == "" {
			return parsedArgs, nil
		}

		rt := quickjs.NewRuntime()
		defer rt.Close()
		qCtx := rt.NewContext()
		defer qCtx.Close()

		argsBytes, _ := json.Marshal(parsedArgs)
		qCtx.Globals().Set("__argsJSON", qCtx.String(string(argsBytes)))

		wrappedCode := fmt.Sprintf(`(function() {
			const args = JSON.parse(__argsJSON);
			const $input = { all: () => [args], first: () => args };
			%s
		})()`, script)

		val := qCtx.Eval(wrappedCode, quickjs.EvalAwait(true))
		if val == nil {
			return nil, fmt.Errorf("quickjs eval returned nil")
		}
		defer val.Free()

		if val.IsException() || qCtx.HasException() {
			return nil, fmt.Errorf("erro de execução no Code Tool: %w", qCtx.Exception())
		}

		var res any
		jsonStr := val.JSONStringify()
		if jsonStr != "" && jsonStr != "undefined" {
			_ = json.Unmarshal([]byte(jsonStr), &res)
			return res, nil
		}
		return val.String(), nil

	case "http":
		endpoint := targetTool.URL
		for k, v := range parsedArgs {
			endpoint = strings.ReplaceAll(endpoint, fmt.Sprintf("{{ %s }}", k), fmt.Sprint(v))
			endpoint = strings.ReplaceAll(endpoint, fmt.Sprintf("{{%s}}", k), fmt.Sprint(v))
		}
		method := strings.ToUpper(targetTool.Method)
		if method == "" {
			method = "GET"
		}

		var reqBody io.Reader
		if targetTool.Body != "" && (method == "POST" || method == "PUT" || method == "PATCH") {
			renderedBody := targetTool.Body
			for k, v := range parsedArgs {
				renderedBody = strings.ReplaceAll(renderedBody, fmt.Sprintf("{{ %s }}", k), fmt.Sprint(v))
				renderedBody = strings.ReplaceAll(renderedBody, fmt.Sprintf("{{%s}}", k), fmt.Sprint(v))
			}
			reqBody = bytes.NewBufferString(renderedBody)
		} else if method == "POST" || method == "PUT" || method == "PATCH" {
			b, _ := json.Marshal(parsedArgs)
			reqBody = bytes.NewBuffer(b)
		}

		httpReq, err := http.NewRequestWithContext(ctx, method, endpoint, reqBody)
		if err != nil {
			return nil, err
		}

		if targetTool.Headers != "" {
			renderedHeaders := targetTool.Headers
			for k, v := range parsedArgs {
				renderedHeaders = strings.ReplaceAll(renderedHeaders, fmt.Sprintf("{{ %s }}", k), fmt.Sprint(v))
				renderedHeaders = strings.ReplaceAll(renderedHeaders, fmt.Sprintf("{{%s}}", k), fmt.Sprint(v))
			}
			var headerMap map[string]string
			if err := json.Unmarshal([]byte(renderedHeaders), &headerMap); err == nil {
				for hk, hv := range headerMap {
					httpReq.Header.Set(hk, hv)
				}
			}
		}
		if httpReq.Header.Get("Content-Type") == "" && reqBody != nil {
			httpReq.Header.Set("Content-Type", "application/json")
		}

		client := &http.Client{Timeout: 15 * time.Second}
		resp, err := client.Do(httpReq)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		var parsedJSON any
		if err := json.Unmarshal(b, &parsedJSON); err == nil {
			return parsedJSON, nil
		}
		return string(b), nil

	case "workflow":
		wfID := targetTool.WorkflowID
		if wfID == "" {
			if id, ok := parsedArgs["workflowId"].(string); ok {
				wfID = id
			}
		}
		if params.DB != nil && wfID != "" {
			var wf model.Workflow
			if err := params.DB.Where("id = ?", wfID).First(&wf).Error; err == nil {
				return map[string]any{
					"workflowId":   wf.ID,
					"workflowName": wf.Name,
					"status":       "dispatched",
					"args":         parsedArgs,
					"success":      true,
				}, nil
			}
		}
		return map[string]any{
			"workflowId": wfID,
			"status":     "dispatched",
			"args":       parsedArgs,
		}, nil

	case "retriever":
		collection := "knowledge_base"
		if coll, ok := targetTool.NodeData["collection"].(string); ok && coll != "" {
			collection = coll
		}
		if params.DB != nil {
			var docs []model.VectorDocument
			queryText := fmt.Sprint(parsedArgs["query"])
			if queryText == "" || queryText == "<nil>" {
				queryText = argsRaw
			}
			params.DB.Where("collection = ?", collection).Limit(4).Find(&docs)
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

	default: // custom node or universal action node (ex: GMAIL_SEND_EMAIL, TELEGRAM_SEND_MESSAGE, etc.)
		if targetTool.TargetNode != "" {
			execFn, exists := node_definition.GetGlobalExecutor(targetTool.TargetNode)
			if exists && execFn != nil {
				mergedData := make(map[string]any)
				for k, v := range targetTool.NodeData {
					mergedData[k] = v
				}
				for k, v := range parsedArgs {
					mergedData[k] = v
				}
				// Desempacota se o LLM enviou argumentos JSON aninhados em input (string ou objeto)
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
					NodeType:    targetTool.TargetNode,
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
					log.Printf("[AI Agent] Erro executando ação '%s': %v", targetTool.TargetNode, err)
					return nil, fmt.Errorf("falha ao executar ação %s: %w", targetTool.TargetNode, err)
				}
				log.Printf("[AI Agent] Ação '%s' executada com SUCESSO!", targetTool.TargetNode)

				// Se o nó gerou $binary (ex: Google Drive Download), propaga para as próximas ferramentas (ex: Gmail Send)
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
					log.Printf("[AI Agent] $binary sincronizado para as próximas ferramentas (%d anexo(s) disponível(is))", len(targetBinMap))
				}

				return resCtx, nil
			}
		}

		return map[string]any{
			"tool":    targetTool.Name,
			"action":  targetTool.TargetNode,
			"args":    parsedArgs,
			"success": true,
		}, nil

	}
}
