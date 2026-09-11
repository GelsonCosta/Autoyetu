package llm

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	json "github.com/goccy/go-json"
)

// OpenAIClient implements domain.ILLMClient for OpenAI, DeepSeek, Ollama, etc.
type OpenAIClient struct {
	apiKey  string
	baseURL string
	model   string
}

// NewOpenAIClient creates a new OpenAI compatible client
func NewOpenAIClient(apiKey, baseURL, model string) *OpenAIClient {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	if model == "" {
		model = "gpt-4.1"
	}
	return &OpenAIClient{
		apiKey:  apiKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
	}
}

// StreamCompletion streams responses from OpenAI compatible API
func (oc *OpenAIClient) StreamCompletion(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	onChunk func(chunk string) error,
) (string, error) {
	client := &http.Client{Timeout: 120 * time.Second}
	urlStr := fmt.Sprintf("%s/chat/completions", oc.baseURL)

	payloadMessages := make([]map[string]any, 0, len(messages)+1)
	if systemPrompt != "" {
		payloadMessages = append(payloadMessages, map[string]any{
			"role":    "system",
			"content": systemPrompt,
		})
	}
	for _, m := range messages {
		payloadMessages = append(payloadMessages, map[string]any{
			"role":    string(m.Role),
			"content": m.Content,
		})
	}

	reqBody := map[string]any{
		"model":       oc.model,
		"messages":    payloadMessages,
		"temperature": 0.2,
		"stream":      true,
		"response_format": map[string]any{
			"type": "json_object",
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", urlStr, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if oc.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", oc.apiKey))
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return "", fmt.Errorf("LLM API error (status %d): %v", resp.StatusCode, errResp)
	}

	var accumulated strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		dataStr := strings.TrimPrefix(line, "data: ")
		if strings.TrimSpace(dataStr) == "" || dataStr == "[DONE]" {
			continue
		}

		var chunkObj struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}

		if err := json.Unmarshal([]byte(dataStr), &chunkObj); err == nil {
			for _, choice := range chunkObj.Choices {
				if choice.Delta.Content != "" {
					accumulated.WriteString(choice.Delta.Content)
					if onChunk != nil {
						_ = onChunk(choice.Delta.Content)
					}
				}
			}
		}
	}

	return accumulated.String(), scanner.Err()
}
