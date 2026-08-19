package discord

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
	discordAPIBaseURL  = "https://discord.com/api/v10"
	discordIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/discord/default.svg"
)

var discordHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
}

// CredentialProperty is the standard Discord Bot Token credential selector
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Discord Bot Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Select your connected Discord Bot Token credential.",
}

// GuildIdProperty is the Guild/Server ID property
var GuildIdProperty = node_definition.NodeProperty{
	DisplayName: "Guild (Server) ID",
	Name:        "guildId",
	Type:        "string",
	Required:    true,
	Placeholder: "e.g. 102938475610293847 ou {{ $json.guild_id }}",
	Description: "ID único do Servidor (Guild) do Discord.",
}

// ChannelIdProperty is the Channel ID property
var ChannelIdProperty = node_definition.NodeProperty{
	DisplayName: "Channel ID",
	Name:        "channelId",
	Type:        "string",
	Required:    true,
	Placeholder: "e.g. 987654321098765432 ou {{ $json.channel_id }}",
	Description: "ID único do Canal no Discord.",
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
			return normalizeBotToken(rendered), nil
		}
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial do Discord selecionada (credentialId obrigatório)")
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return normalizeBotToken(decrypted), nil
				}
			}
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"botToken", "token", "accessToken", "apiKey"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return normalizeBotToken(val), nil
							}
						}
					}
					return normalizeBotToken(decrypted), nil
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada não possui um bot token válido para o Discord")
}

func normalizeBotToken(tok string) string {
	tok = strings.TrimSpace(tok)
	if strings.HasPrefix(tok, "Bot ") {
		return tok
	}
	return "Bot " + tok
}

// discordRequest executes an authenticated request against the Discord REST API
func discordRequest(ctx context.Context, botToken, method, path string, payload any) ([]byte, error) {
	fullURL := discordAPIBaseURL + path

	var bodyReader io.Reader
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

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição para o Discord: %w", err)
	}

	req.Header.Set("Authorization", botToken)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := discordHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chamada à API do Discord falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta da API do Discord: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Message string `json:"message"`
			Code    int    `json:"code"`
		}
		if err := json.Unmarshal(respBytes, &apiErr); err == nil && apiErr.Message != "" {
			return respBytes, fmt.Errorf("Discord API [%d]: %s", apiErr.Code, apiErr.Message)
		}
		return respBytes, fmt.Errorf("Discord API retornou erro HTTP %d", resp.StatusCode)
	}

	return respBytes, nil
}

// discordMultipartUpload sends a message with an attached file
func discordMultipartUpload(ctx context.Context, botToken, path, payloadJSON, fileName string, fileReader io.Reader) ([]byte, error) {
	fullURL := discordAPIBaseURL + path

	bodyBuffer := &bytes.Buffer{}
	writer := multipart.NewWriter(bodyBuffer)

	if payloadJSON != "" {
		_ = writer.WriteField("payload_json", payloadJSON)
	}

	if fileReader != nil {
		part, err := writer.CreateFormFile("files[0]", fileName)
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
		return nil, fmt.Errorf("falha ao criar requisição multipart para Discord: %w", err)
	}

	req.Header.Set("Authorization", botToken)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := discordHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chamada multipart ao Discord falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta multipart: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return respBytes, fmt.Errorf("Discord API multipart retornou erro HTTP %d: %s", resp.StatusCode, string(respBytes))
	}

	return respBytes, nil
}

// Helper functions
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
