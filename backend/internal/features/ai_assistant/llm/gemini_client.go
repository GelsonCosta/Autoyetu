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

// GeminiClient implements domain.ILLMClient for Google Gemini
type GeminiClient struct {
	apiKey string
	model  string
}

// NewGeminiClient creates a new Gemini client
func NewGeminiClient(apiKey, model string) *GeminiClient {
	if model == "" {
		model = "gemini-2.5-flash"
	}
	return &GeminiClient{
		apiKey: apiKey,
		model:  model,
	}
}

// StreamCompletion streams responses from Gemini API
func (gc *GeminiClient) StreamCompletion(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	onChunk func(chunk string) error,
) (string, error) {
	client := &http.Client{Timeout: 120 * time.Second}
	urlStr := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:streamGenerateContent?key=%s&alt=sse",
		gc.model,
		gc.apiKey,
	)

	contents := make([]map[string]any, 0, len(messages))
	for _, m := range messages {
		role := string(m.Role)
		if role == "assistant" {
			role = "model"
		} else if role == "system" {
			role = "user"
		}
		contents = append(contents, map[string]any{
			"role": role,
			"parts": []any{
				map[string]any{"text": m.Content},
			},
		})
	}

	reqBody := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []any{
				map[string]any{"text": systemPrompt},
			},
		},
		"contents": contents,
		"generationConfig": map[string]any{
			"temperature":      0.2,
			"responseMimeType": "application/json",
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

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return "", fmt.Errorf("gemini API error (status %d): %v", resp.StatusCode, errResp)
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
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}

		if err := json.Unmarshal([]byte(dataStr), &chunkObj); err == nil {
			for _, cand := range chunkObj.Candidates {
				for _, part := range cand.Content.Parts {
					if part.Text != "" {
						accumulated.WriteString(part.Text)
						if onChunk != nil {
							_ = onChunk(part.Text)
						}
					}
				}
			}
		}
	}

	return accumulated.String(), scanner.Err()
}
