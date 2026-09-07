package deepseek

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// ExecuteDeepSeek is the central executor for the DEEPSEEK Action node
func ExecuteDeepSeek(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey, err := resolveDeepSeekToken(params)
	if err != nil {
		return nil, err
	}

	action := parseParamString(params.Data, "action", params.Context, "chat")
	baseURL := parseParamString(params.Data, "baseUrl", params.Context, defaultBaseURL)
	varName := parseParamString(params.Data, "variableName", params.Context, "deepseek")
	if varName == "" {
		varName = "deepseek"
	}

	// Model & Hyperparameters
	model := parseParamString(params.Data, "model", params.Context, defaultChatModel)
	temperature := parseParamFloat(params.Data, "temperature", params.Context, 0.7)
	maxTokens := int(parseParamFloat(params.Data, "maxTokens", params.Context, 4096))

	var outputResult map[string]any

	switch action {
	case "chat":
		outputResult, err = executeChat(ctx, apiKey, baseURL, model, temperature, maxTokens, params)
	case "reasoning":
		outputResult, err = executeReasoning(ctx, apiKey, baseURL, model, temperature, maxTokens, params)
	case "structured_json":
		outputResult, err = executeStructuredJSON(ctx, apiKey, baseURL, model, temperature, maxTokens, params)
	case "vision":
		outputResult, err = executeVision(ctx, apiKey, baseURL, model, temperature, maxTokens, params)
	case "code":
		outputResult, err = executeCode(ctx, apiKey, baseURL, model, temperature, maxTokens, params)
	case "summarize":
		outputResult, err = executeSummarize(ctx, apiKey, baseURL, model, temperature, maxTokens, params)
	case "classify":
		outputResult, err = executeClassify(ctx, apiKey, baseURL, model, temperature, maxTokens, params)
	case "translate":
		outputResult, err = executeTranslate(ctx, apiKey, baseURL, model, temperature, maxTokens, params)
	default:
		outputResult, err = executeChat(ctx, apiKey, baseURL, model, temperature, maxTokens, params)
	}

	if err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext(outputResult), nil
}

// -----------------------------------------------------------------------------
// 1. CHAT & GERAÇÃO DE TEXTO
// -----------------------------------------------------------------------------

func executeChat(ctx context.Context, apiKey, baseURL, model string, temp float64, maxTokens int, params orchestrator.ExecutorParams) (map[string]any, error) {
	prompt := parseParamString(params.Data, "prompt", params.Context, "")
	if prompt == "" {
		prompt = parseParamString(params.Data, "text", params.Context, "")
	}
	if prompt == "" {
		return nil, fmt.Errorf("o campo 'prompt' ou 'text' é obrigatório para a ação de Chat")
	}

	systemMsg := parseParamString(params.Data, "systemMessage", params.Context, "")

	messages := make([]ChatMessage, 0, 2)
	if systemMsg != "" {
		messages = append(messages, ChatMessage{Role: "system", Content: systemMsg})
	}
	messages = append(messages, ChatMessage{Role: "user", Content: prompt})

	req := ChatCompletionRequest{
		Model:       model,
		Messages:    messages,
		Temperature: &temp,
		MaxTokens:   &maxTokens,
	}

	resp, err := CallDeepSeekChat(ctx, apiKey, baseURL, req)
	if err != nil {
		return nil, err
	}

	content := ""
	finishReason := ""
	if len(resp.Choices) > 0 {
		content = fmt.Sprintf("%v", resp.Choices[0].Message.Content)
		finishReason = resp.Choices[0].FinishReason
	}

	return map[string]any{
		"text":         content,
		"model":        resp.Model,
		"finishReason": finishReason,
		"usage": map[string]any{
			"totalTokens":      resp.Usage.TotalTokens,
			"promptTokens":     resp.Usage.PromptTokens,
			"completionTokens": resp.Usage.CompletionTokens,
		},
		"success": true,
	}, nil
}

// -----------------------------------------------------------------------------
// 2. RACIOCÍNIO PROFUNDO & LÓGICA (DEEPSEEK-R1 / V4 PRO)
// -----------------------------------------------------------------------------

func executeReasoning(ctx context.Context, apiKey, baseURL, model string, temp float64, maxTokens int, params orchestrator.ExecutorParams) (map[string]any, error) {
	prompt := parseParamString(params.Data, "prompt", params.Context, "")
	if prompt == "" {
		prompt = parseParamString(params.Data, "text", params.Context, "")
	}
	if prompt == "" {
		return nil, fmt.Errorf("o campo 'prompt' é obrigatório para a ação de Raciocínio Profundo")
	}

	systemMsg := parseParamString(params.Data, "systemMessage", params.Context, "")
	returnProcess := parseParamBool(params.Data, "returnReasoningProcess", params.Context, true)

	// If model was default chat, upgrade to deepseek-reasoner for R1 CoT
	if model == "deepseek-v4-pro" || model == "deepseek-chat" {
		model = defaultReasonerModel
	}

	messages := make([]ChatMessage, 0, 2)
	if systemMsg != "" {
		messages = append(messages, ChatMessage{Role: "system", Content: systemMsg})
	}
	messages = append(messages, ChatMessage{Role: "user", Content: prompt})

	req := ChatCompletionRequest{
		Model:     model,
		Messages:  messages,
		MaxTokens: &maxTokens,
	}

	// DeepSeek-R1 (deepseek-reasoner) enforces specific behavior on temperature; omit if reasoning
	if model != "deepseek-reasoner" {
		req.Temperature = &temp
	}

	resp, err := CallDeepSeekChat(ctx, apiKey, baseURL, req)
	if err != nil {
		return nil, err
	}

	content := ""
	reasoningContent := ""
	if len(resp.Choices) > 0 {
		content = fmt.Sprintf("%v", resp.Choices[0].Message.Content)
		reasoningContent = resp.Choices[0].Message.ReasoningContent
	}

	result := map[string]any{
		"text":         content,
		"model":        resp.Model,
		"finishReason": resp.Choices[0].FinishReason,
		"usage": map[string]any{
			"totalTokens":      resp.Usage.TotalTokens,
			"promptTokens":     resp.Usage.PromptTokens,
			"completionTokens": resp.Usage.CompletionTokens,
		},
		"success": true,
	}

	if returnProcess {
		result["reasoning"] = reasoningContent
	}

	return result, nil
}

// -----------------------------------------------------------------------------
// 3. EXTRAÇÃO & JSON ESTRUTURADO
// -----------------------------------------------------------------------------

func executeStructuredJSON(ctx context.Context, apiKey, baseURL, model string, temp float64, maxTokens int, params orchestrator.ExecutorParams) (map[string]any, error) {
	inputText := parseParamString(params.Data, "jsonInputText", params.Context, "")
	if inputText == "" {
		inputText = parseParamString(params.Data, "text", params.Context, "")
	}
	if inputText == "" {
		return nil, fmt.Errorf("o campo 'jsonInputText' (texto de entrada) é obrigatório para extração de JSON")
	}

	schemaExample := parseParamString(params.Data, "jsonSchemaExample", params.Context, "")

	systemPrompt := "Você é um extrator de dados de alta precisão. Analise o texto fornecido e retorne estritamente um único objeto JSON válido, sem texto introdutório, sem explicações e sem blocos markdown fora do JSON."
	if schemaExample != "" {
		systemPrompt += fmt.Sprintf("\n\nSiga estritamente este formato ou schema JSON:\n%s", schemaExample)
	}

	userPrompt := fmt.Sprintf("Extraia as informações do texto abaixo no formato JSON solicitado:\n\n%s", inputText)

	req := ChatCompletionRequest{
		Model: model,
		Messages: []ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature:    &temp,
		MaxTokens:      &maxTokens,
		ResponseFormat: &ResponseFormat{Type: "json_object"},
	}

	resp, err := CallDeepSeekChat(ctx, apiKey, baseURL, req)
	if err != nil {
		return nil, err
	}

	rawContent := ""
	if len(resp.Choices) > 0 {
		rawContent = strings.TrimSpace(fmt.Sprintf("%v", resp.Choices[0].Message.Content))
	}

	// Clean markdown backticks if returned
	cleanJSON := cleanJSONMarkdown(rawContent)

	var parsedData any
	if err := json.Unmarshal([]byte(cleanJSON), &parsedData); err != nil {
		// If direct unmarshal fails, fallback to raw string
		parsedData = map[string]any{"raw": cleanJSON, "parseError": err.Error()}
	}

	result := map[string]any{
		"data":    parsedData,
		"text":    cleanJSON,
		"model":   resp.Model,
		"success": true,
		"usage": map[string]any{
			"totalTokens":      resp.Usage.TotalTokens,
			"promptTokens":     resp.Usage.PromptTokens,
			"completionTokens": resp.Usage.CompletionTokens,
		},
	}

	// If parsedData is a map, also spread keys into result for instant {{$json.key}} access
	if mapData, ok := parsedData.(map[string]any); ok {
		for k, v := range mapData {
			if _, exists := result[k]; !exists {
				result[k] = v
			}
		}
	}

	return result, nil
}

// -----------------------------------------------------------------------------
// 4. VISÃO COMPUTACIONAL & OCR (MULTIMODAL)
// -----------------------------------------------------------------------------

func executeVision(ctx context.Context, apiKey, baseURL, model string, temp float64, maxTokens int, params orchestrator.ExecutorParams) (map[string]any, error) {
	imageSource := parseParamString(params.Data, "imageSource", params.Context, "url")
	imageUrl := parseParamString(params.Data, "imageUrl", params.Context, "")
	imageBase64 := parseParamString(params.Data, "imageBase64", params.Context, "")
	visionPrompt := parseParamString(params.Data, "visionPrompt", params.Context, "Descreva detalhadamente esta imagem e extraia todo o texto visível.")

	var targetImageURL string
	if imageSource == "base64" || (imageBase64 != "" && imageUrl == "") {
		if !strings.HasPrefix(imageBase64, "data:") {
			targetImageURL = fmt.Sprintf("data:image/jpeg;base64,%s", imageBase64)
		} else {
			targetImageURL = imageBase64
		}
	} else {
		targetImageURL = imageUrl
	}

	if targetImageURL == "" {
		return nil, fmt.Errorf("a URL da imagem ou conteúdo Base64 é obrigatório para a ação de Visão")
	}

	// Force vision model if not already set
	if !strings.Contains(model, "vision") {
		model = defaultVisionModel
	}

	multimodalContent := []MultimodalContentPart{
		{Type: "text", Text: visionPrompt},
		{Type: "image_url", ImageURL: &ImageURLParam{URL: targetImageURL}},
	}

	req := ChatCompletionRequest{
		Model: model,
		Messages: []ChatMessage{
			{Role: "user", Content: multimodalContent},
		},
		Temperature: &temp,
		MaxTokens:   &maxTokens,
	}

	resp, err := CallDeepSeekChat(ctx, apiKey, baseURL, req)
	if err != nil {
		return nil, err
	}

	content := ""
	if len(resp.Choices) > 0 {
		content = fmt.Sprintf("%v", resp.Choices[0].Message.Content)
	}

	return map[string]any{
		"text":    content,
		"model":   resp.Model,
		"success": true,
		"usage": map[string]any{
			"totalTokens":      resp.Usage.TotalTokens,
			"promptTokens":     resp.Usage.PromptTokens,
			"completionTokens": resp.Usage.CompletionTokens,
		},
	}, nil
}

// -----------------------------------------------------------------------------
// 5. ASSISTENTE DE CÓDIGO & SQL
// -----------------------------------------------------------------------------

func executeCode(ctx context.Context, apiKey, baseURL, model string, temp float64, maxTokens int, params orchestrator.ExecutorParams) (map[string]any, error) {
	task := parseParamString(params.Data, "codeTask", params.Context, "generate")
	lang := parseParamString(params.Data, "codeLanguage", params.Context, "JavaScript / TypeScript")
	input := parseParamString(params.Data, "codeInput", params.Context, "")
	if input == "" {
		input = parseParamString(params.Data, "prompt", params.Context, "")
	}
	if input == "" {
		return nil, fmt.Errorf("o campo 'codeInput' ou descrição da tarefa é obrigatório")
	}

	systemPrompt := fmt.Sprintf("Você é um engenheiro de software sênior especialista em %s. Forneça soluções de código de nível de produção, limpas, seguras e bem documentadas.", lang)

	var userPrompt string
	switch task {
	case "sql":
		systemPrompt = "Você é um administrador de banco de dados e engenheiro de dados especialista em SQL. Gere consultas SQL otimizadas e seguras contra injeção SQL."
		userPrompt = fmt.Sprintf("Dialeto SQL: %s\nRequisito da consulta:\n%s\n\nGere apenas a consulta SQL com uma breve explicação.", lang, input)
	case "explain":
		userPrompt = fmt.Sprintf("Linguagem: %s\nExplique o funcionamento, complexidade e arquitetura do código abaixo de forma didática:\n\n```\n%s\n```", lang, input)
	case "refactor":
		userPrompt = fmt.Sprintf("Linguagem: %s\nRefatore o código abaixo melhorando legibilidade, modularidade, desempenho e boas práticas:\n\n```\n%s\n```", lang, input)
	case "fix_bugs":
		userPrompt = fmt.Sprintf("Linguagem: %s\nAnalise o código abaixo, identifique os bugs ou exceções, explique a causa raiz e apresente o código corrigido:\n\n```\n%s\n```", lang, input)
	default:
		userPrompt = fmt.Sprintf("Linguagem: %s\nDesenvolva uma solução completa para o seguinte requisito:\n\n%s", lang, input)
	}

	req := ChatCompletionRequest{
		Model: model,
		Messages: []ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: &temp,
		MaxTokens:   &maxTokens,
	}

	resp, err := CallDeepSeekChat(ctx, apiKey, baseURL, req)
	if err != nil {
		return nil, err
	}

	fullText := ""
	if len(resp.Choices) > 0 {
		fullText = fmt.Sprintf("%v", resp.Choices[0].Message.Content)
	}

	extractedCode := extractCodeBlock(fullText)

	return map[string]any{
		"code":          extractedCode,
		"text":          fullText,
		"task":          task,
		"language":      lang,
		"model":         resp.Model,
		"success":       true,
		"usage": map[string]any{
			"totalTokens":      resp.Usage.TotalTokens,
			"promptTokens":     resp.Usage.PromptTokens,
			"completionTokens": resp.Usage.CompletionTokens,
		},
	}, nil
}

// -----------------------------------------------------------------------------
// 6. SUMARIZAÇÃO & SÍNTESE
// -----------------------------------------------------------------------------

func executeSummarize(ctx context.Context, apiKey, baseURL, model string, temp float64, maxTokens int, params orchestrator.ExecutorParams) (map[string]any, error) {
	content := parseParamString(params.Data, "summarizeContent", params.Context, "")
	if content == "" {
		content = parseParamString(params.Data, "text", params.Context, "")
	}
	if content == "" {
		return nil, fmt.Errorf("o conteúdo a ser sumarizado ('summarizeContent') é obrigatório")
	}

	format := parseParamString(params.Data, "summaryFormat", params.Context, "bullets")
	length := parseParamString(params.Data, "summaryLength", params.Context, "medium")

	systemPrompt := "Você é um especialista em síntese e extração de conhecimento. Sua função é condensar textos preservando os pontos mais importantes e sem perder fidelidade aos fatos."

	userPrompt := fmt.Sprintf("Formato desejado: %s\nExtensão: %s\n\nTexto a ser resumido:\n%s", format, length, content)

	req := ChatCompletionRequest{
		Model: model,
		Messages: []ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: &temp,
		MaxTokens:   &maxTokens,
	}

	resp, err := CallDeepSeekChat(ctx, apiKey, baseURL, req)
	if err != nil {
		return nil, err
	}

	summaryText := ""
	if len(resp.Choices) > 0 {
		summaryText = fmt.Sprintf("%v", resp.Choices[0].Message.Content)
	}

	return map[string]any{
		"summary": summaryText,
		"text":    summaryText,
		"format":  format,
		"length":  length,
		"model":   resp.Model,
		"success": true,
		"usage": map[string]any{
			"totalTokens":      resp.Usage.TotalTokens,
			"promptTokens":     resp.Usage.PromptTokens,
			"completionTokens": resp.Usage.CompletionTokens,
		},
	}, nil
}

// -----------------------------------------------------------------------------
// 7. CLASSIFICAÇÃO & SENTIMENTO
// -----------------------------------------------------------------------------

func executeClassify(ctx context.Context, apiKey, baseURL, model string, temp float64, maxTokens int, params orchestrator.ExecutorParams) (map[string]any, error) {
	content := parseParamString(params.Data, "classifyContent", params.Context, "")
	if content == "" {
		content = parseParamString(params.Data, "text", params.Context, "")
	}
	if content == "" {
		return nil, fmt.Errorf("o conteúdo a ser classificado ('classifyContent') é obrigatório")
	}

	categories := parseParamString(params.Data, "classifyCategories", params.Context, "Suporte, Vendas, Dúvida, Reclamação, Outro")
	detectSentiment := parseParamBool(params.Data, "detectSentiment", params.Context, true)
	detectUrgency := parseParamBool(params.Data, "detectUrgency", params.Context, true)

	systemPrompt := `Você é um classificador semântico automático de alta precisão.
Analise a mensagem do usuário e retorne estritamente um objeto JSON no seguinte formato:
{
  "category": "uma das categorias fornecidas",
  "sentiment": "Positivo, Neutro ou Negativo",
  "urgency": "Baixa, Média, Alta ou Crítica",
  "confidence": 0.95,
  "justification": "breve justificativa da classificação em 1 frase"
}`

	userPrompt := fmt.Sprintf("Categorias permitidas: %s\nDetectar sentimento: %v\nDetectar urgência: %v\n\nMensagem a classificar:\n%s", categories, detectSentiment, detectUrgency, content)

	req := ChatCompletionRequest{
		Model: model,
		Messages: []ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature:    &temp,
		MaxTokens:      &maxTokens,
		ResponseFormat: &ResponseFormat{Type: "json_object"},
	}

	resp, err := CallDeepSeekChat(ctx, apiKey, baseURL, req)
	if err != nil {
		return nil, err
	}

	rawText := ""
	if len(resp.Choices) > 0 {
		rawText = strings.TrimSpace(fmt.Sprintf("%v", resp.Choices[0].Message.Content))
	}

	cleanJSON := cleanJSONMarkdown(rawText)
	var classification map[string]any
	if err := json.Unmarshal([]byte(cleanJSON), &classification); err != nil {
		classification = map[string]any{
			"category":      "Indeterminado",
			"sentiment":     "Neutro",
			"urgency":       "Média",
			"confidence":    0.5,
			"justification": rawText,
		}
	}

	result := map[string]any{
		"category":      classification["category"],
		"sentiment":     classification["sentiment"],
		"urgency":       classification["urgency"],
		"confidence":    classification["confidence"],
		"justification": classification["justification"],
		"text":          rawText,
		"model":         resp.Model,
		"success":       true,
		"usage": map[string]any{
			"totalTokens":      resp.Usage.TotalTokens,
			"promptTokens":     resp.Usage.PromptTokens,
			"completionTokens": resp.Usage.CompletionTokens,
		},
	}

	return result, nil
}

// -----------------------------------------------------------------------------
// 8. TRADUÇÃO & LOCALIZAÇÃO
// -----------------------------------------------------------------------------

func executeTranslate(ctx context.Context, apiKey, baseURL, model string, temp float64, maxTokens int, params orchestrator.ExecutorParams) (map[string]any, error) {
	text := parseParamString(params.Data, "translateText", params.Context, "")
	if text == "" {
		text = parseParamString(params.Data, "text", params.Context, "")
	}
	if text == "" {
		return nil, fmt.Errorf("o texto a ser traduzido ('translateText') é obrigatório")
	}

	targetLang := parseParamString(params.Data, "targetLanguage", params.Context, "Português")
	tone := parseParamString(params.Data, "translationTone", params.Context, "professional")

	systemPrompt := fmt.Sprintf("Você é um tradutor diplomado e especialista em localização multilíngue. Traduza com máxima fidelidade e naturalidade para o idioma: %s. Tom requerido: %s. Retorne apenas o texto traduzido sem notas ou comentários adicionais.", targetLang, tone)

	req := ChatCompletionRequest{
		Model: model,
		Messages: []ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: text},
		},
		Temperature: &temp,
		MaxTokens:   &maxTokens,
	}

	resp, err := CallDeepSeekChat(ctx, apiKey, baseURL, req)
	if err != nil {
		return nil, err
	}

	translated := ""
	if len(resp.Choices) > 0 {
		translated = strings.TrimSpace(fmt.Sprintf("%v", resp.Choices[0].Message.Content))
	}

	return map[string]any{
		"translatedText": translated,
		"text":           translated,
		"targetLanguage": targetLang,
		"tone":           tone,
		"model":          resp.Model,
		"success":        true,
		"usage": map[string]any{
			"totalTokens":      resp.Usage.TotalTokens,
			"promptTokens":     resp.Usage.PromptTokens,
			"completionTokens": resp.Usage.CompletionTokens,
		},
	}, nil
}

// -----------------------------------------------------------------------------
// Helpers & Utilities
// -----------------------------------------------------------------------------

var codeBlockRegex = regexp.MustCompile("(?s)```(?:[a-zA-Z0-9_-]+)?\\s*\n?(.*?)\n?```")

func extractCodeBlock(raw string) string {
	matches := codeBlockRegex.FindStringSubmatch(raw)
	if len(matches) > 1 && strings.TrimSpace(matches[1]) != "" {
		return strings.TrimSpace(matches[1])
	}
	return strings.TrimSpace(raw)
}

func cleanJSONMarkdown(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "```json") {
		trimmed = strings.TrimPrefix(trimmed, "```json")
	} else if strings.HasPrefix(trimmed, "```") {
		trimmed = strings.TrimPrefix(trimmed, "```")
	}
	if strings.HasSuffix(trimmed, "```") {
		trimmed = strings.TrimSuffix(trimmed, "```")
	}
	return strings.TrimSpace(trimmed)
}

func parseParamString(data map[string]any, key string, ctx orchestrator.WorkflowContext, defaultVal string) string {
	if val, ok := data[key]; ok && val != nil {
		str := fmt.Sprintf("%v", val)
		if strings.Contains(str, "{{") {
			rendered, err := template.Render(str, ctx)
			if err == nil && rendered != "" {
				return rendered
			}
		}
		if str != "" {
			return str
		}
	}
	return defaultVal
}

func parseParamFloat(data map[string]any, key string, ctx orchestrator.WorkflowContext, defaultVal float64) float64 {
	if val, ok := data[key]; ok && val != nil {
		switch v := val.(type) {
		case float64:
			return v
		case float32:
			return float64(v)
		case int:
			return float64(v)
		case int64:
			return float64(v)
		case string:
			if strings.Contains(v, "{{") {
				rendered, err := template.Render(v, ctx)
				if err == nil && rendered != "" {
					var f float64
					if _, err := fmt.Sscanf(rendered, "%f", &f); err == nil {
						return f
					}
				}
			}
			var f float64
			if _, err := fmt.Sscanf(v, "%f", &f); err == nil {
				return f
			}
		}
	}
	return defaultVal
}

func parseParamBool(data map[string]any, key string, ctx orchestrator.WorkflowContext, defaultVal bool) bool {
	if val, ok := data[key]; ok && val != nil {
		switch v := val.(type) {
		case bool:
			return v
		case string:
			vLower := strings.ToLower(strings.TrimSpace(v))
			if vLower == "true" || vLower == "1" {
				return true
			}
			if vLower == "false" || vLower == "0" {
				return false
			}
		}
	}
	return defaultVal
}
