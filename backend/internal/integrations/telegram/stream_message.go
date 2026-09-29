package telegram

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Stream AI Response to Telegram
// -----------------------------------------------------------------------------

func GetStreamAIMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "TELEGRAM_STREAM_AI_MESSAGE",
		DisplayName:    "Telegram: Stream AI Response",
		Description:    "Gera resposta com IA (DeepSeek, OpenAI) e envia com digitação em tempo real e streaming contínuo no Telegram.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "telegram",
		GroupID:        "telegram_message_actions",
		Tags:           []string{"telegram", "ai", "stream", "chat", "deepseek", "typing"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			ChatIdProperty,
			{
				DisplayName: "AI Provider",
				Name:        "aiProvider",
				Type:        "options",
				Default:     "deepseek",
				Options: []node_definition.OptionValue{
					{Name: "DeepSeek", Value: "deepseek"},
					{Name: "OpenAI", Value: "openai"},
				},
				Description: "Provedor de IA para gerar o streaming de resposta.",
			},
			{
				DisplayName: "Credencial da IA (DeepSeek / OpenAI)",
				Name:        "aiCredentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial DeepSeek ou OpenAI cadastrada no sistema.",
			},
			{
				DisplayName: "Modelo DeepSeek",
				Name:        "model",
				Type:        "options",
				Default:     "deepseek-chat",
				Options: []node_definition.OptionValue{
					{Name: "DeepSeek-V4 Pro (Flagship 1.6T, alta precisão, raciocínio e código)", Value: "deepseek-v4-pro"},
					{Name: "DeepSeek-V4 Flash (284B ultra-rápido, 1M contexto, alta eficiência)", Value: "deepseek-v4-flash"},
					{Name: "DeepSeek-R1 / Reasoner (Raciocínio reflexivo profundo Chain-of-Thought)", Value: "deepseek-reasoner"},
					{Name: "DeepSeek-V3 / Chat (deepseek-chat, estável e económico)", Value: "deepseek-chat"},
				},
				Description: "Modelo DeepSeek a utilizar para gerar a resposta.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"aiProvider": {"deepseek"},
					},
				},
			},
			{
				DisplayName: "Modelo OpenAI",
				Name:        "model",
				Type:        "options",
				Default:     "gpt-4o-mini",
				Options: []node_definition.OptionValue{
					{Name: "GPT-4o (Mais capaz, multimodal)", Value: "gpt-4o"},
					{Name: "GPT-4o Mini (Rápido e económico)", Value: "gpt-4o-mini"},
					{Name: "GPT-4 Turbo (Alta precisão, contexto longo)", Value: "gpt-4-turbo"},
					{Name: "GPT-3.5 Turbo (Rápido e acessível)", Value: "gpt-3.5-turbo"},
				},
				Description: "Modelo OpenAI a utilizar para gerar a resposta.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"aiProvider": {"openai"},
					},
				},
			},
			{
				DisplayName: "Prompt / Pergunta do Utilizador",
				Name:        "prompt",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Default:     "{{ $json.text }}",
				Placeholder: "{{ $json.text }}",
				Description: "Texto ou pergunta que será enviada para a IA.",
			},
			{
				DisplayName: "System Message",
				Name:        "systemMessage",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Default:     "Você é um assistente do Telegram prestativo, inteligente e conciso.",
				Description: "Instruções do comportamento e personalidade do Bot.",
			},
			{
				DisplayName: "Mensagem Inicial (Placeholder)",
				Name:        "placeholder",
				Type:        "string",
				Default:     "✍️ A pensar...",
				Description: "Texto exibido enquanto a IA inicia o processamento.",
			},
			VariableNameProperty("streamReply"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Stream AI Response to Telegram
// -----------------------------------------------------------------------------

func ExecuteStreamAIMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	botToken, err := getBotToken(params)
	if err != nil {
		return nil, err
	}

	chatId := resolveParam(params.Data, "chatId", "", params.Context)

	if chatId == "" {
		// Fallback 1: aliases planos no context raiz (mergeados pelo engine quando trigger não tem varName,
		// ou expostos directamente — agora o trigger expõe chatIdStr como string plana no context raiz)
		for _, key := range []string{"chatIdStr", "chatId", "chat_id"} {
			if v, ok := params.Context[key]; ok && v != nil {
				s := telegramIDToString(v)
				if s != "" && s != "0" {
					chatId = s
					break
				}
			}
		}
	}

	if chatId == "" {
		// Fallback 2: procurar dentro dos outputs nomeados anteriores (ex: onMessage.chatId ou json.chatId)
		for _, varOutput := range params.Context {
			if nested, ok := varOutput.(map[string]any); ok {
				for _, key := range []string{"chatIdStr", "chatId", "chat_id"} {
					if v, ok := nested[key]; ok && v != nil {
						s := telegramIDToString(v)
						if s != "" && s != "0" {
							chatId = s
							break
						}
					}
				}
				if chatId == "" {
					if chat, ok := nested["chat"].(map[string]any); ok {
						chatId = telegramIDToString(chat["id"])
					}
				}
			}
			if chatId != "" {
				break
			}
		}
	}

	if chatId == "" {
		if chat, ok := params.Context["chat"].(map[string]any); ok {
			chatId = telegramIDToString(chat["id"])
		}
	}

	if chatId == "" || chatId == "0" {
		return nil, fmt.Errorf("chatId é obrigatório — certifica-te que o nó anterior é um trigger do Telegram")
	}

	prompt := resolveParam(params.Data, "prompt", "", params.Context)
	if prompt == "" {
		// Fallback 1: "text" plano no context
		if t, ok := params.Context["text"].(string); ok && t != "" {
			prompt = t
		}
	}
	if prompt == "" {
		// Fallback 2: procurar "text" dentro de outputs nomeados (ex: onMessage.text)
		for _, varOutput := range params.Context {
			if nested, ok := varOutput.(map[string]any); ok {
				if t, ok := nested["text"].(string); ok && t != "" {
					prompt = t
					break
				}
			}
		}
	}
	if prompt == "" {
		return nil, fmt.Errorf("prompt é obrigatório para gerar a resposta de IA")
	}

	systemMsg := resolveParam(params.Data, "systemMessage", "Você é um assistente do Telegram prestativo, inteligente e conciso.", params.Context)
	placeholder := resolveParam(params.Data, "placeholder", "✍️ A pensar...", params.Context)

	aiProvider := getString(params.Data, "aiProvider", "deepseek")
	modelName := getString(params.Data, "model", "deepseek-chat")
	varName := getString(params.Data, "variableName", "streamReply")

	// 1. Resolve Chave da API do Provedor de IA
	aiApiKey := resolveAIApiKey(params, aiProvider)
	if aiApiKey == "" {
		return nil, fmt.Errorf("nenhuma chave de API configurada para o provedor de IA '%s' (configure uma credencial ou a variável de ambiente DEEPSEEK_API_KEY/OPENAI_API_KEY)", aiProvider)
	}

	// 2. Dispara status "typing" imediato no Telegram
	_, _ = telegramRequest(ctx, botToken, "sendChatAction", map[string]any{
		"chat_id": chatId,
		"action":  "typing",
	})

	// 3. Envia a mensagem inicial de placeholder para capturar o message_id
	initRespBytes, err := telegramRequest(ctx, botToken, "sendMessage", map[string]any{
		"chat_id": chatId,
		"text":    placeholder,
	})
	if err != nil {
		return nil, fmt.Errorf("falha ao enviar mensagem inicial no Telegram: %w", err)
	}

	var initResp struct {
		OK     bool `json:"ok"`
		Result struct {
			MessageID int64 `json:"message_id"`
		} `json:"result"`
	}
	if err := json.Unmarshal(initRespBytes, &initResp); err != nil || initResp.Result.MessageID == 0 {
		return nil, fmt.Errorf("não foi possível obter message_id da mensagem inicial do Telegram")
	}
	messageID := initResp.Result.MessageID

	// 4. Prepara URL e Payload para chamada com Streaming SSE
	endpoint := "https://api.deepseek.com/chat/completions"
	if aiProvider == "openai" {
		endpoint = "https://api.openai.com/v1/chat/completions"
	}

	messages := []map[string]string{
		{"role": "system", "content": systemMsg},
		{"role": "user", "content": prompt},
	}

	reqBody := map[string]any{
		"model":    modelName,
		"messages": messages,
		"stream":   true,
	}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("falha ao serializar requisição da IA: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição para IA: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+aiApiKey)

	aiClient := &http.Client{Timeout: 120 * time.Second}
	aiResp, err := aiClient.Do(httpReq)
	if err != nil {
		_, _ = telegramRequest(ctx, botToken, "editMessageText", map[string]any{
			"chat_id":    chatId,
			"message_id": messageID,
			"text":       "⚠️ Erro ao conectar com o serviço de IA.",
		})
		return nil, fmt.Errorf("falha na requisição de streaming à IA: %w", err)
	}
	defer aiResp.Body.Close()

	if aiResp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(aiResp.Body)
		_, _ = telegramRequest(ctx, botToken, "editMessageText", map[string]any{
			"chat_id":    chatId,
			"message_id": messageID,
			"text":       fmt.Sprintf("⚠️ Erro da IA [%d]: %s", aiResp.StatusCode, string(respBody)),
		})
		return nil, fmt.Errorf("IA retornou status %d: %s", aiResp.StatusCode, string(respBody))
	}

	// 5. Loop de leitura com Ticker de Throttle seguro para o Telegram (~1.1s)
	var (
		mu           sync.Mutex
		streamedText strings.Builder
		lastSentText string
		doneChan     = make(chan struct{})
	)

	// Goroutine de atualização periódica no Telegram
	go func() {
		ticker := time.NewTicker(1100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-doneChan:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				mu.Lock()
				current := streamedText.String()
				mu.Unlock()

				trimmed := strings.TrimSpace(current)
				if trimmed != "" && trimmed != lastSentText {
					// Adiciona cursor de digitação ao vivo
					_, _ = telegramRequest(ctx, botToken, "editMessageText", map[string]any{
						"chat_id":    chatId,
						"message_id": messageID,
						"text":       trimmed + " ▋",
					})
					lastSentText = trimmed
				}
			}
		}
	}()

	// Leitor do Stream SSE
	scanner := bufio.NewScanner(aiResp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "data: ") {
			raw := strings.TrimPrefix(line, "data: ")
			if raw == "[DONE]" {
				break
			}

			var chunk struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
				} `json:"choices"`
			}
			if err := json.Unmarshal([]byte(raw), &chunk); err == nil {
				if len(chunk.Choices) > 0 {
					token := chunk.Choices[0].Delta.Content
					if token != "" {
						mu.Lock()
						streamedText.WriteString(token)
						mu.Unlock()

						if params.StreamEmitter != nil {
							_ = params.StreamEmitter.EmitToken(params.NodeID, "Telegram Stream", token)
						}
					}
				}
			}
		}
	}

	// Finaliza a goroutine de throttle
	close(doneChan)

	mu.Lock()
	finalContent := strings.TrimSpace(streamedText.String())
	mu.Unlock()

	if finalContent == "" {
		finalContent = "⚠️ Não foi possível obter uma resposta do modelo."
	}

	// 6. Edição final sem o cursor de digitação
	_, _ = telegramRequest(ctx, botToken, "editMessageText", map[string]any{
		"chat_id":    chatId,
		"message_id": messageID,
		"text":       finalContent,
	})

	if params.StreamEmitter != nil {
		_ = params.StreamEmitter.EmitDone(params.NodeID, "Telegram Stream", map[string]any{
			"message_id": messageID,
			"chat_id":    chatId,
		})
	}

	result := map[string]any{
		"text":       finalContent,
		"message_id": messageID,
		"messageId":  messageID,
		"chat_id":    chatId,
		"chatId":     chatId,
		"model":      modelName,
		"provider":   aiProvider,
	}

	return orchestrator.WorkflowContext{
		varName:      result,
		"text":       finalContent,
		"message_id": messageID,
		"chat_id":    chatId,
	}, nil
}

// resolveAIApiKey busca a chave da API em credenciais ou ambiente
func resolveAIApiKey(params orchestrator.ExecutorParams, provider string) string {
	if credID, ok := params.Data["aiCredentialId"].(string); ok && credID != "" && params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				if dec, err := encryption.Decrypt(*cred.AccessToken); err == nil && dec != "" {
					return strings.TrimSpace(dec)
				}
			}
			if cred.Value != "" {
				if dec, err := encryption.Decrypt(cred.Value); err == nil && dec != "" {
					var data map[string]any
					if err := json.Unmarshal([]byte(dec), &data); err == nil {
						for _, k := range []string{"apiKey", "token", "accessToken"} {
							if v, ok := data[k].(string); ok && v != "" {
								return strings.TrimSpace(v)
							}
						}
					}
					return strings.TrimSpace(dec)
				}
			}
		}
	}

	if directKey, ok := params.Data["apiKey"].(string); ok && directKey != "" {
		r, _ := template.Render(directKey, params.Context)
		if r != "" {
			return strings.TrimSpace(r)
		}
	}

	if provider == "deepseek" {
		if envKey := os.Getenv("DEEPSEEK_API_KEY"); envKey != "" {
			return envKey
		}
	} else if provider == "openai" {
		if envKey := os.Getenv("OPENAI_API_KEY"); envKey != "" {
			return envKey
		}
	}

	return ""
}

func resolveParam(data map[string]any, key, def string, ctx map[string]any) string {
	raw := getString(data, key, def)
	rendered, _ := template.Render(raw, ctx)
	if rendered == "" {
		return def
	}
	return strings.TrimSpace(rendered)
}
