package ai_agent

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	json "github.com/goccy/go-json"
)

// runOpenAILoop executes the OpenAI compatible (OpenAI, NVIDIA NIM, Local/Ollama) function calling loop.
func runOpenAILoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	provider := maputil.GetString(modelCfg, "provider", "")
	apiKey := maputil.GetString(modelCfg, "apiKey", "")
	modelName := maputil.GetString(modelCfg, "model", "")
	if modelName == "meta/llama-3.1-70b-instruct" || modelName == "meta/llama-3.3-70b-instruct" {
		modelName = "meta/llama-3.2-90b-vision-instruct"
	}
	if modelName == "" {
		if provider == "deepseek" {
			modelName = "deepseek-v4-pro"
		} else {
			modelName = "gpt-4.1"
		}
	}
	temperature := maputil.GetFloat(modelCfg, "temperature", 0.7)
	baseURL := maputil.GetString(modelCfg, "baseUrl", "")
	if baseURL == "" {
		if provider == "deepseek" {
			baseURL = "https://api.deepseek.com"
		} else {
			baseURL = "https://api.openai.com/v1"
		}
	}

	nodeID := params.NodeID
	nodeName := maputil.GetString(params.Data, "name", "AI Agent")
	streamingEnabled := maputil.GetBool(params.Data, "streaming", true) && params.StreamEmitter != nil

	isReasoningModel := strings.HasPrefix(modelName, "o1") || strings.HasPrefix(modelName, "o3")
	systemRole := "system"
	if isReasoningModel {
		systemRole = "developer"
	}

	effectiveSystemPrompt := systemPrompt
	if len(tools) > 0 {
		effectiveSystemPrompt += "\n\nVocê tem acesso a ferramentas/funções especializadas. Quando a solicitação do usuário exigir execução de código, envio de emails, consultas HTTP ou ações externas, execute a ferramenta correspondente."
	}

	var activeChatID string
	for _, k := range []string{"chat_id", "chatId", "chatIdStr", "from", "phone", "sender"} {
		if v, exists := params.Context[k]; exists && v != nil {
			if s := strings.TrimSpace(fmt.Sprintf("%v", v)); s != "" && s != "0" {
				activeChatID = s
				break
			}
		}
	}
	if activeChatID == "" && len(params.InputItems) > 0 && params.InputItems[0] != nil {
		for _, k := range []string{"chat_id", "chatId", "chatIdStr", "from", "phone", "sender"} {
			if v, exists := params.InputItems[0][k]; exists && v != nil {
				if s := strings.TrimSpace(fmt.Sprintf("%v", v)); s != "" && s != "0" {
					activeChatID = s
					break
				}
			}
		}
	}
	if activeChatID != "" {
		effectiveSystemPrompt += fmt.Sprintf("\n\nINFORMAÇÃO DA CONVERSA ATUAL:\nO usuário está em interação direta consigo pelo canal de chat. O identificador de destino (Chat ID) dele é: %s.\nSempre que o usuário solicitar o envio de arquivos, contratos, documentos ou mensagens para ele, utilize este identificador (%s) no campo 'to' das ferramentas de envio (ou deixe em branco), e execute o envio imediatamente sem perguntar o Chat ID ao usuário.", activeChatID, activeChatID)
	}

	messages := []map[string]any{
		{"role": systemRole, "content": effectiveSystemPrompt},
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
		} else if strings.Contains(strings.ToLower(t.TargetNode), "scraper") || strings.Contains(strings.ToLower(t.Name), "scraper") {
			props = map[string]any{
				"url": map[string]any{
					"type":        "string",
					"description": "URL completa da página web a ser raspada ou lida (ex: https://noticias.ao/artigo).",
				},
				"mode": map[string]any{
					"type":        "string",
					"description": "Modo de extração: 'markdown' (padrão, texto limpo para leitura), 'metadata' (título e tags SEO), 'links' (todos os links), ou 'table' (tabelas de dados).",
				},
			}
			reqFields = []string{"url"}
		} else if strings.Contains(strings.ToLower(t.TargetNode), "telegram") || strings.Contains(strings.ToLower(t.TargetNode), "whatsapp") {
			props = map[string]any{
				"to": map[string]any{
					"type":        "string",
					"description": "Chat ID ou número do destinatário.",
				},
				"message": map[string]any{
					"type":        "string",
					"description": "Texto ou legenda da mensagem.",
				},
			}
			reqFields = []string{"to"}
			targetLower := strings.ToLower(t.TargetNode + " " + t.Name)
			if strings.Contains(targetLower, "document") || strings.Contains(targetLower, "file") ||
				strings.Contains(targetLower, "photo") || strings.Contains(targetLower, "video") ||
				strings.Contains(targetLower, "audio") {
				props["document"] = map[string]any{
					"type":        "string",
					"description": "Nome do campo em $binary (ex: 'data'), nome do arquivo ou URL do documento. Se você já baixou o arquivo em um passo anterior (ex: Google Drive Download), passe 'data' ou deixe vazio que ele será enviado automaticamente.",
				}
				props["caption"] = map[string]any{
					"type":        "string",
					"description": "Legenda descritiva para acompanhar o documento/mídia.",
				}
			}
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

		maxTokens := maputil.GetInt(modelCfg, "maxTokens", 2048)
		if maxTokens <= 0 {
			maxTokens = 2048
		}

		reqBody := map[string]any{
			"model":    modelName,
			"messages": messages,
			"stream":   streamingEnabled,
		}
		if streamingEnabled {
			reqBody["stream_options"] = map[string]any{"include_usage": true}
		}
		if isReasoningModel {
			reqBody["max_completion_tokens"] = maxTokens
		} else {
			reqBody["max_tokens"] = maxTokens
			reqBody["temperature"] = temperature
		}

		if len(openAITools) > 0 && modelName != "deepseek-reasoner" {
			reqBody["tools"] = openAITools
			reqBody["tool_choice"] = "auto"
			reqBody["parallel_tool_calls"] = false
		} else if len(openAITools) > 0 && modelName == "deepseek-reasoner" {
			log.Printf("[AI Agent] Notice: 'deepseek-reasoner' does not support function calling on current API. Tool calls omitted for this iteration.")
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
			if streamingEnabled {
				httpReq.Header.Set("Accept", "text/event-stream")
			} else {
				httpReq.Header.Set("Accept", "application/json")
			}
			httpReq.Header.Set("User-Agent", "Autoyetu-Agent/1.0")
			if apiKey != "" {
				httpReq.Header.Set("Authorization", "Bearer "+apiKey)
			}

			if rawHeaders := maputil.GetString(modelCfg, "customHeaders", ""); strings.TrimSpace(rawHeaders) != "" {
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

			if resp.StatusCode == 503 || resp.StatusCode == 429 {
				log.Printf("[AI Agent] [Loop %d] Server returned %d. Retrying...", i+1, resp.StatusCode)
				respBytes, _ = io.ReadAll(resp.Body)
				resp.Body.Close()
				continue
			}
			if resp.StatusCode >= 400 {
				respBytes, _ = io.ReadAll(resp.Body)
				resp.Body.Close()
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
			if resp.StatusCode == 410 || strings.Contains(errStr, "has reached its end of life") || strings.Contains(errStr, "no longer available") {
				return "", false, steps, usageStats, fmt.Errorf("o modelo '%s' foi descontinuado pelo provedor (status 410 Gone). Por favor, selecione 'meta/llama-3.3-70b-instruct' no nó do modelo para continuar", modelName)
			}
			if strings.Contains(errStr, "DEGRADED function cannot be invoked") {
				return "", false, steps, usageStats, fmt.Errorf("o modelo '%s' está temporariamente em manutenção ou indisponível no cluster da NVIDIA (DEGRADED function). Altere para 'meta/llama-3.3-70b-instruct' ou conecte o Google Gemini", modelName)
			}
			if strings.Contains(errStr, "Not found for account") {
				return "", false, steps, usageStats, fmt.Errorf("o modelo '%s' requer permissões especiais de conta na NVIDIA NIM. Por favor, utilize os modelos da família Meta Llama (como 'meta/llama-3.3-70b-instruct') que estão liberados para todas as contas", modelName)
			}
			return "", false, steps, usageStats, fmt.Errorf("erro da API do modelo (%d): %s", resp.StatusCode, errStr)
		}

		var msg OpenAIMsg
		if streamingEnabled {
			streamMsg, pTok, cTok, tTok, streamErr := readOpenAIStream(ctx, resp.Body, nodeID, nodeName, params.StreamEmitter)
			resp.Body.Close()
			if streamErr != nil {
				log.Printf("[AI Agent] [Loop %d] Streaming failed (%v). Retrying non-streaming...", i+1, streamErr)
				continue
			}
			msg = *streamMsg
			if tTok > 0 {
				usageStats["promptTokens"] = usageStats["promptTokens"].(int) + pTok
				usageStats["completionTokens"] = usageStats["completionTokens"].(int) + cTok
				usageStats["totalTokens"] = usageStats["totalTokens"].(int) + tTok
			}
		} else {
			respBytes, _ = io.ReadAll(resp.Body)
			resp.Body.Close()

			var openAIResp struct {
				Choices []struct {
					FinishReason string    `json:"finish_reason"`
					Message      OpenAIMsg `json:"message"`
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
			msg = choice.Message
		}

		if msg.ReasoningContent != "" {
			log.Printf("[AI Agent] [Reasoning Process] %s", truncateToolOutput(msg.ReasoningContent, 500))
		}

		toolCallsToRun := msg.ToolCalls
		if len(toolCallsToRun) == 0 {
			// Fallback para modelos que geram tool calls como texto JSON
			syntheticCalls := extractTextToolCalls(msg.Content)
			if len(syntheticCalls) > 0 {
				toolCallsToRun = syntheticCalls
			} else {
				respText := msg.Content
				if respText == "" && msg.ReasoningContent != "" {
					respText = msg.ReasoningContent
				}
				log.Printf("[AI Agent] [Loop %d] Final response generated: %s", i+1, respText)
				if params.StreamEmitter != nil {
					if !streamingEnabled {
						_ = params.StreamEmitter.EmitToken(nodeID, nodeName, respText)
					}
					_ = params.StreamEmitter.EmitDone(nodeID, nodeName, map[string]any{
						"finishReason": "stop",
					})
				}
				return respText, true, steps, usageStats, nil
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
			if params.StreamEmitter != nil {
				_ = params.StreamEmitter.EmitToolCall(nodeID, nodeName, tc.Function.Name, tc.Function.Arguments)
			}
			toolStartTime := time.Now()
			toolResult, execErr := executeToolByName(ctx, tc.Function.Name, tc.Function.Arguments, tools, params)
			toolDuration := time.Since(toolStartTime)
			toolDurationMs := toolDuration.Milliseconds()

			formattedDuration := fmt.Sprintf("%dms", toolDurationMs)
			if toolDurationMs >= 1000 {
				formattedDuration = fmt.Sprintf("%.1fs", float64(toolDurationMs)/1000.0)
			}

			resultStr := ""
			stepErr := ""
			if execErr != nil {
				stepErr = execErr.Error()
				resultStr = fmt.Sprintf("Erro ao executar ferramenta %s: %v", tc.Function.Name, execErr)
				log.Printf("[AI Agent] [Loop %d] Tool '%s' failed in %s with error: %v", i+1, tc.Function.Name, formattedDuration, execErr)
			} else {
				rb, _ := json.Marshal(toolResult)
				resultStr = string(rb)
				log.Printf("[AI Agent] [Loop %d] Tool '%s' finished in %s -> Output: %s", i+1, tc.Function.Name, formattedDuration, resultStr)
			}

			if params.StreamEmitter != nil {
				_ = params.StreamEmitter.EmitToolResult(nodeID, nodeName, tc.Function.Name, toolResult)
			}

			// Trunca resultados grandes de forma segura contra corte de runes UTF-8
			resultStr = truncateToolOutput(resultStr, 8192)

			steps = append(steps, IntermediateStep{
				Iteration:  i + 1,
				Tool:       tc.Function.Name,
				Input:      tc.Function.Arguments,
				Output:     toolResult,
				Timestamp:  time.Now().Format(time.RFC3339),
				DurationMs: toolDurationMs,
				Duration:   formattedDuration,
				Success:    execErr == nil,
				Error:      stepErr,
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

func extractTextToolCalls(content string) []OpenAIToolCall {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return nil
	}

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
		return []OpenAIToolCall{
			{
				ID:   "call_synthetic_0",
				Type: "function",
				Function: OpenAIFunctionCallDesc{
					Name:      targetName,
					Arguments: string(argsBytes),
				},
			},
		}
	}

	return nil
}

func repairMalformedToolJSON(raw string) string {
	queryIdx := strings.Index(raw, `"query":`)
	if queryIdx == -1 {
		queryIdx = strings.Index(raw, `"code":`)
	}
	if queryIdx != -1 {
		sub := raw[queryIdx+7:]
		firstQuote := strings.Index(sub, `"`)
		if firstQuote != -1 {
			valStart := queryIdx + 7 + firstQuote + 1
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

// -----------------------------------------------------------------------------
// Streaming SSE Parser
// -----------------------------------------------------------------------------

type streamDeltaChoice struct {
	Index int `json:"index"`
	Delta struct {
		Role             string `json:"role"`
		Content          string `json:"content"`
		ReasoningContent string `json:"reasoning_content"`
		ToolCalls        []struct {
			Index int    `json:"index"`
			ID    string `json:"id"`
			Type  string `json:"type"`
			Function struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			} `json:"function"`
		} `json:"tool_calls"`
	} `json:"delta"`
	FinishReason string `json:"finish_reason"`
}

type openAIStreamChunk struct {
	Choices []streamDeltaChoice `json:"choices"`
	Usage   *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

func readOpenAIStream(
	ctx context.Context,
	body io.Reader,
	nodeID, nodeName string,
	emitter orchestrator.StreamEmitter,
) (*OpenAIMsg, int, int, int, error) {
	reader := bufio.NewReader(body)
	var fullContent strings.Builder
	var fullReasoning strings.Builder

	type toolAccumulator struct {
		id       string
		callType string
		name     strings.Builder
		args     strings.Builder
	}
	toolMap := make(map[int]*toolAccumulator)
	var toolIndices []int

	promptTokens := 0
	completionTokens := 0
	totalTokens := 0

	for {
		select {
		case <-ctx.Done():
			return nil, promptTokens, completionTokens, totalTokens, ctx.Err()
		default:
		}

		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return nil, promptTokens, completionTokens, totalTokens, err
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, ":") {
			if err == io.EOF {
				break
			}
			continue
		}

		if strings.HasPrefix(trimmed, "data:") {
			payload := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
			if payload == "[DONE]" {
				break
			}

			var chunk openAIStreamChunk
			if jsonErr := json.Unmarshal([]byte(payload), &chunk); jsonErr != nil {
				if err == io.EOF {
					break
				}
				continue
			}

			if chunk.Error != nil && chunk.Error.Message != "" {
				return nil, promptTokens, completionTokens, totalTokens, fmt.Errorf("%s", chunk.Error.Message)
			}

			if chunk.Usage != nil {
				if chunk.Usage.PromptTokens > 0 {
					promptTokens = chunk.Usage.PromptTokens
				}
				if chunk.Usage.CompletionTokens > 0 {
					completionTokens = chunk.Usage.CompletionTokens
				}
				if chunk.Usage.TotalTokens > 0 {
					totalTokens = chunk.Usage.TotalTokens
				}
			}

			for _, choice := range chunk.Choices {
				delta := choice.Delta
				if delta.ReasoningContent != "" {
					fullReasoning.WriteString(delta.ReasoningContent)
					if emitter != nil {
						_ = emitter.EmitThought(nodeID, nodeName, delta.ReasoningContent)
					}
				}
				if delta.Content != "" {
					fullContent.WriteString(delta.Content)
					if emitter != nil {
						_ = emitter.EmitToken(nodeID, nodeName, delta.Content)
					}
				}
				for _, tc := range delta.ToolCalls {
					acc, exists := toolMap[tc.Index]
					if !exists {
						acc = &toolAccumulator{id: tc.ID, callType: tc.Type}
						toolMap[tc.Index] = acc
						toolIndices = append(toolIndices, tc.Index)
					}
					if tc.ID != "" {
						acc.id = tc.ID
					}
					if tc.Type != "" {
						acc.callType = tc.Type
					}
					if tc.Function.Name != "" {
						acc.name.WriteString(tc.Function.Name)
					}
					if tc.Function.Arguments != "" {
						acc.args.WriteString(tc.Function.Arguments)
					}
				}
			}
		}

		if err == io.EOF {
			break
		}
	}

	sort.Ints(toolIndices)
	var assembledTools []OpenAIToolCall
	for _, idx := range toolIndices {
		acc := toolMap[idx]
		cType := acc.callType
		if cType == "" {
			cType = "function"
		}
		assembledTools = append(assembledTools, OpenAIToolCall{
			ID:   acc.id,
			Type: cType,
			Function: OpenAIFunctionCallDesc{
				Name:      acc.name.String(),
				Arguments: acc.args.String(),
			},
		})
	}

	msg := &OpenAIMsg{
		Role:             "assistant",
		Content:          fullContent.String(),
		ReasoningContent: fullReasoning.String(),
		ToolCalls:        assembledTools,
	}

	return msg, promptTokens, completionTokens, totalTokens, nil
}

