package telegram

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)


const (
	telegramAPIBaseURL  = "https://api.telegram.org/bot"
	telegramFileBaseURL = "https://api.telegram.org/file/bot"
	telegramIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/telegram/default.svg"
)

var telegramHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
}

// CredentialProperty is the standard Telegram Bot Credential property
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Telegram Bot Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Select your connected Telegram Bot Token credential.",
}

// ChatIdProperty is the standard Chat ID property for Telegram nodes
var ChatIdProperty = node_definition.NodeProperty{
	DisplayName: "Chat ID",
	Name:        "chatId",
	Type:        "string",
	Required:    true,
	Placeholder: "e.g. 123456789 ou @canal_publico ou {{ $json.chat.id }}",
	Description: "ID único do chat, usuário, grupo ou @nome_do_canal.",
}

// VariableNameProperty creates a standard Variable Name property
func VariableNameProperty(defaultName string) node_definition.NodeProperty {
	return node_definition.NodeProperty{
		DisplayName: "Variable Name",
		Name:        "variableName",
		Type:        "string",
		Default:     defaultName,
		Placeholder: fmt.Sprintf("e.g. %s", defaultName),
		Description: fmt.Sprintf("Reference this node's output in subsequent nodes: {{%s.data}}", defaultName),
	}
}

// getBotToken resolves the bot token from the credential ID or direct param
func getBotToken(params orchestrator.ExecutorParams) (string, error) {
	if rawToken, ok := params.Data["botToken"].(string); ok && rawToken != "" {
		rendered, _ := template.Render(rawToken, params.Context)
		if rendered != "" {
			return strings.TrimSpace(rendered), nil
		}
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial do Telegram selecionada (credentialId obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return strings.TrimSpace(decrypted), nil
				}
			}
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"botToken", "token", "accessToken", "apiKey"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return strings.TrimSpace(val), nil
							}
						}
					}
					// If it's a plain string token
					return strings.TrimSpace(decrypted), nil
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada não possui um token de bot válido")
}

// telegramRequest executes a Telegram Bot API method
func telegramRequest(ctx context.Context, botToken, method string, payload any) ([]byte, error) {
	fullURL := fmt.Sprintf("%s%s/%s", telegramAPIBaseURL, botToken, method)

	var bodyReader io.Reader
	var contentType string = "application/json; charset=utf-8"

	if payload != nil {
		switch v := payload.(type) {
		case []byte:
			bodyReader = bytes.NewReader(v)
		case string:
			bodyReader = strings.NewReader(v)
		default:
			jsonBytes, err := json.Marshal(v)
			if err != nil {
				return nil, fmt.Errorf("falha ao serializar payload JSON: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBytes)
		}
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição para a API do Telegram: %w", err)
	}

	if payload != nil {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := telegramHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chamada à API do Telegram falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta da API do Telegram: %w", err)
	}

	var tgResponse struct {
		OK          bool   `json:"ok"`
		ErrorCode   int    `json:"error_code"`
		Description string `json:"description"`
	}
	_ = json.Unmarshal(respBytes, &tgResponse)

	if !tgResponse.OK {
		if tgResponse.Description != "" {
			return respBytes, fmt.Errorf("Telegram API [%d]: %s", tgResponse.ErrorCode, tgResponse.Description)
		}
		return respBytes, fmt.Errorf("Telegram API retornou erro HTTP %d", resp.StatusCode)
	}

	return respBytes, nil
}

// telegramMultipartRequest executes a multipart form data request for uploading media
func telegramMultipartRequest(ctx context.Context, botToken, method, fieldName, fileName string, fileReader io.Reader, formFields map[string]string) ([]byte, error) {
	fullURL := fmt.Sprintf("%s%s/%s", telegramAPIBaseURL, botToken, method)

	bodyBuffer := &bytes.Buffer{}
	writer := multipart.NewWriter(bodyBuffer)

	for k, v := range formFields {
		_ = writer.WriteField(k, v)
	}

	if fileReader != nil {
		part, err := writer.CreateFormFile(fieldName, fileName)
		if err != nil {
			return nil, fmt.Errorf("falha ao criar form file multipart: %w", err)
		}
		if _, err := io.Copy(part, fileReader); err != nil {
			return nil, fmt.Errorf("falha ao copiar bytes do ficheiro: %w", err)
		}
	}

	_ = writer.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bodyBuffer)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição multipart: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := telegramHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chamada à API do Telegram falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta: %w", err)
	}

	var tgResponse struct {
		OK          bool   `json:"ok"`
		ErrorCode   int    `json:"error_code"`
		Description string `json:"description"`
	}
	_ = json.Unmarshal(respBytes, &tgResponse)

	if !tgResponse.OK {
		return respBytes, fmt.Errorf("Telegram API [%d]: %s", tgResponse.ErrorCode, tgResponse.Description)
	}

	return respBytes, nil
}

// Helper parsing functions
func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getBool(data map[string]any, key string, def bool) bool {
	if v, ok := data[key].(bool); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}

func parseJSONOrRaw(val string) any {
	if val == "" {
		return nil
	}
	var res any
	if err := json.Unmarshal([]byte(val), &res); err == nil {
		return res
	}
	return val
}
