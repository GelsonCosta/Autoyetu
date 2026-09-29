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

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	json "github.com/goccy/go-json"
)

// runGeminiLoop executes the Google Gemini function calling loop.
func runGeminiLoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	maxBudgetTokens int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	apiKey := maputil.GetString(modelCfg, "apiKey", "")
	modelName := maputil.GetString(modelCfg, "model", "gemini-3.8-flash")

	nodeID := params.NodeID
	// "label" is the node's name. "name" is kept as a fallback for nodes saved before the label
	// became canonical, and because some integrations declare it for a provider field.
	nodeName := maputil.GetString(params.Data, "label", maputil.GetString(params.Data, "name", "AI Agent"))
	streamingEnabled := maputil.GetBool(params.Data, "streaming", true) && params.StreamEmitter != nil

	client := &http.Client{Timeout: 60 * time.Second}
	urlStr := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", modelName)

	var steps []IntermediateStep
	usageStats := map[string]any{
		"promptTokens":     0,
		"completionTokens": 0,
		"totalTokens":      0,
		"maxBudgetTokens":  maxBudgetTokens,
		"budgetExceeded":   false,
	}

	contents := make([]map[string]any, 0)
	for _, turn := range chatHistory {
		role := turn.Role
		if role == "assistant" {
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

		temperature := maputil.GetFloat(modelCfg, "temperature", 0.7)
		maxTokens := maputil.GetInt(modelCfg, "maxTokens", 4096)
		if maxTokens <= 0 {
			maxTokens = 4096
		}

		reqBody := map[string]any{
			"contents": contents,
			"generationConfig": map[string]any{
				"temperature":     temperature,
				"maxOutputTokens": maxTokens,
			},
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
			seenFunctionNames := make(map[string]bool)
			for _, t := range tools {
				decl := BuildGeminiToolSchema(t)
				if declName, ok := decl["name"].(string); ok && declName != "" {
					lowerName := strings.ToLower(declName)
					if seenFunctionNames[lowerName] {
						log.Printf("[AI Agent] [Warning] Ignorando ferramenta com nome duplicado para Gemini: '%s'", declName)
						continue
					}
					seenFunctionNames[lowerName] = true
				}
				funcDecls = append(funcDecls, decl)
			}
			if len(funcDecls) > 0 {
				reqBody["tools"] = []map[string]any{
					{"function_declarations": funcDecls},
				}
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

		currentTotalTokens := usageStats["totalTokens"].(int)
		if maxBudgetTokens > 0 && currentTotalTokens > maxBudgetTokens {
			usageStats["budgetExceeded"] = true
			log.Printf("[AI Agent] [Gemini Loop %d/%d] Token budget exceeded: %d tokens consumed (limit: %d). Halting loop.", i+1, maxIterations, currentTotalTokens, maxBudgetTokens)
			budgetNotice := fmt.Sprintf("A execução atingiu o limite configurado de tokens (%d tokens) antes de concluir.", maxBudgetTokens)
			if len(geminiResp.Candidates) > 0 && len(geminiResp.Candidates[0].Content.Parts) > 0 && geminiResp.Candidates[0].Content.Parts[0].Text != "" {
				budgetNotice = geminiResp.Candidates[0].Content.Parts[0].Text + "\n\n⚠️ " + budgetNotice
			}
			if params.StreamEmitter != nil {
				_ = params.StreamEmitter.EmitToken(nodeID, nodeName, "\n\n⚠️ "+budgetNotice)
				_ = params.StreamEmitter.EmitDone(nodeID, nodeName, map[string]any{
					"finishReason": "budget_exceeded",
					"totalTokens":  currentTotalTokens,
				})
			}
			return budgetNotice, true, steps, usageStats, nil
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
			if streamingEnabled {
				_ = params.StreamEmitter.EmitToken(nodeID, nodeName, finalText)
				_ = params.StreamEmitter.EmitDone(nodeID, nodeName, map[string]any{
					"finishReason": "stop",
				})
			}
			return finalText, true, steps, usageStats, nil
		}

		// Agrupa TODAS as respostas de função em um único turno com partes consecutivas
		var functionResponseParts []any
		for _, fc := range functionCallsToExecute {
			argsJSON, _ := json.Marshal(fc.Args)
			log.Printf("[AI Agent] [Gemini Loop %d] Invoking tool '%s' with args: %s", i+1, fc.Name, string(argsJSON))

			targetTool := findToolByName(tools, fc.Name)
			var toolNodeID string
			if targetTool != nil && targetTool.NodeID != "" {
				toolNodeID = targetTool.NodeID
				if params.SSEHub != nil && params.Meta.IsTest {
					params.SSEHub.BroadcastToUser(params.UserID, realtime.Event{
						Type:        "node-status",
						ExecutionID: params.Meta.ExecutionID,
						NodeID:      toolNodeID,
						Status:      orchestrator.NodeStatusLoading,
					})
				}
			}

			toolCallID := fmt.Sprintf("%s_%d", fc.Name, i+1)

			if params.StreamEmitter != nil {
				_ = params.StreamEmitter.Emit(orchestrator.StreamChunk{
					Type:     orchestrator.ChunkTypeToolCall,
					NodeID:   nodeID,
					NodeName: nodeName,
					Content:  fc.Name,
					Data: map[string]any{
						"id":         toolCallID,
						"iteration":  i + 1,
						"tool":       fc.Name,
						"name":       fc.Name,
						"toolNodeId": toolNodeID,
						"args":       fc.Args,
					},
				})
			}
			toolStartTime := time.Now()
			toolResult, execErr := executeToolByName(ctx, fc.Name, string(argsJSON), tools, params)
			toolDuration := time.Since(toolStartTime)
			toolDurationMs := toolDuration.Milliseconds()

			formattedDuration := fmt.Sprintf("%dms", toolDurationMs)
			if toolDurationMs >= 1000 {
				formattedDuration = fmt.Sprintf("%.1fs", float64(toolDurationMs)/1000.0)
			}

			stepErr := ""
			// Trunca de forma consistente e assegura que a resposta seja sempre um Objeto JSON
			var resMap map[string]any
			if execErr != nil {
				stepErr = execErr.Error()
				resMap = map[string]any{"error": execErr.Error()}
				log.Printf("[AI Agent] [Gemini Loop %d] Tool '%s' failed in %s with error: %v", i+1, fc.Name, formattedDuration, execErr)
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
				log.Printf("[AI Agent] [Gemini Loop %d] Tool '%s' finished in %s -> Output: %s", i+1, fc.Name, formattedDuration, truncatedStr)
			}

			if toolNodeID != "" && params.SSEHub != nil && params.Meta.IsTest {
				endStatus := orchestrator.NodeStatusSuccess
				if execErr != nil {
					endStatus = orchestrator.NodeStatusError
				}
				params.SSEHub.BroadcastToUser(params.UserID, realtime.Event{
					Type:        "node-status",
					ExecutionID: params.Meta.ExecutionID,
					NodeID:      toolNodeID,
					Status:      endStatus,
				})
			}

			if params.StreamEmitter != nil {
				_ = params.StreamEmitter.Emit(orchestrator.StreamChunk{
					Type:     orchestrator.ChunkTypeToolResult,
					NodeID:   nodeID,
					NodeName: nodeName,
					Content:  fc.Name,
					Data: map[string]any{
						"id":         toolCallID,
						"iteration":  i + 1,
						"tool":       fc.Name,
						"name":       fc.Name,
						"toolNodeId": toolNodeID,
						"durationMs": toolDurationMs,
						"duration":   formattedDuration,
						"success":    execErr == nil,
						"error":      stepErr,
						"result":     toolResult,
					},
				})
			}

			steps = append(steps, IntermediateStep{
				Iteration:  i + 1,
				Tool:       fc.Name,
				Input:      fc.Args,
				Output:     toolResult,
				Timestamp:  time.Now().Format(time.RFC3339),
				DurationMs: toolDurationMs,
				Duration:   formattedDuration,
				Success:    execErr == nil,
				Error:      stepErr,
			})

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
