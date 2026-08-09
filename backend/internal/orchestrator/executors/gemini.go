package executors

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// OTIMIZAÇÃO: Cliente HTTP global reutilizando conexões (Keep-Alive)
var geminiHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
	},
}

// GeminiTextMessage executa um prompt de texto no Gemini.
func GeminiTextMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	apiKey := getGeminiAPIKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("credential for Google Gemini not configured")
	}

	model := getStr(data, "model", "gemini-1.5-flash")
	promptRaw := getStr(data, "prompt", "")
	if promptRaw == "" {
		return nil, fmt.Errorf("prompt is required")
	}

	prompt, err := template.Render(promptRaw, params.Context)
	if err != nil {
		return nil, fmt.Errorf("failed to render prompt: %w", err)
	}

	temperature := getFloat(data, "temperature", 0.7)

	body := map[string]any{
		"contents": []map[string]any{
			{
				"parts": []map[string]any{
					{"text": prompt},
				},
			},
		},
		"generationConfig": map[string]any{
			"temperature": temperature,
		},
	}
	bodyBytes, _ := json.Marshal(body)

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, apiKey)
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := geminiHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gemini API error %d: %s", resp.StatusCode, string(respBody))
	}

	var result map[string]any
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse gemini response: %w", err)
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		"response":      result,
		"model":         model,
		"prompt":        prompt,
		"rawResponse":   string(respBody),
	}, nil
}

func getGeminiAPIKey(params orchestrator.ExecutorParams) string {
	credentialID := getStr(params.Data, "credentialId", "")
	if credentialID == "" || params.DB == nil {
		return ""
	}

	var cred model.Credential
	if err := params.DB.Unscoped().Where("id = ? AND workspace_id = ?", credentialID, params.WorkspaceID).First(&cred).Error; err != nil {
		return ""
	}

	decrypted, err := encryption.Decrypt(cred.Value)
	if err != nil {
		return ""
	}
	return decrypted
}
