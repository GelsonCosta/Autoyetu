package whatsapp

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
	graphAPIBaseURL     = "https://graph.facebook.com/v20.0"
	whatsappIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/whatsapp/default.svg"
)

var whatsappHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
}

// CredentialProperty is the standard WhatsApp Cloud API credential selector
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "WhatsApp Cloud Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Select your connected WhatsApp Cloud API Token credential.",
}

// PhoneNumberIdProperty is the Phone Number ID property
var PhoneNumberIdProperty = node_definition.NodeProperty{
	DisplayName: "Phone Number ID",
	Name:        "phoneNumberId",
	Type:        "string",
	Required:    true,
	Placeholder: "e.g. 104829104819201 ou {{ $json.phone_number_id }}",
	Description: "ID do número de telefone configurado na Meta Developers / WhatsApp Business Account.",
}

// RecipientProperty is the recipient's phone number property
var RecipientProperty = node_definition.NodeProperty{
	DisplayName: "Recipient Phone Number (To)",
	Name:        "to",
	Type:        "string",
	Required:    true,
	Placeholder: "e.g. 244923456789 ou 5511999999999 ou {{ $json.telefone }}",
	Description: "Número de telefone do destinatário com código de país (ex: 244 para Angola, 55 para Brasil).",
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

// getAccessToken resolves the permanent or temporary System User Access Token
func getAccessToken(params orchestrator.ExecutorParams) (string, error) {
	if rawToken, ok := params.Data["accessToken"].(string); ok && rawToken != "" {
		rendered, _ := template.Render(rawToken, params.Context)
		if rendered != "" {
			return strings.TrimSpace(rendered), nil
		}
	}

	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial do WhatsApp selecionada (credentialId obrigatório)")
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
						for _, k := range []string{"accessToken", "token", "apiKey", "systemUserToken"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return strings.TrimSpace(val), nil
							}
						}
					}
					return strings.TrimSpace(decrypted), nil
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada não possui um token de acesso válido para a WhatsApp Cloud API")
}

// whatsappRequest executes an authenticated request against Meta Graph API
func whatsappRequest(ctx context.Context, token, method, path string, payload any) ([]byte, error) {
	fullURL := graphAPIBaseURL + path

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
		return nil, fmt.Errorf("falha ao criar requisição para a WhatsApp Cloud API: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := whatsappHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chamada à WhatsApp Cloud API falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta da WhatsApp Cloud API: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr struct {
			Error struct {
				Message   string `json:"message"`
				Type      string `json:"type"`
				Code      int    `json:"code"`
				ErrorSub  int    `json:"error_subcode"`
				FBTraceID string `json:"fbtrace_id"`
			} `json:"error"`
		}
		if err := json.Unmarshal(respBytes, &apiErr); err == nil && apiErr.Error.Message != "" {
			return respBytes, fmt.Errorf("WhatsApp API [%d]: %s", apiErr.Error.Code, apiErr.Error.Message)
		}
		return respBytes, fmt.Errorf("WhatsApp API retornou status HTTP %d", resp.StatusCode)
	}

	return respBytes, nil
}

// whatsappMultipartUpload executes a multipart media upload to WhatsApp Cloud API
func whatsappMultipartUpload(ctx context.Context, token, phoneNumberID, mimeType, fileName string, fileReader io.Reader) ([]byte, error) {
	fullURL := fmt.Sprintf("%s/%s/media", graphAPIBaseURL, phoneNumberID)

	bodyBuffer := &bytes.Buffer{}
	writer := multipart.NewWriter(bodyBuffer)

	_ = writer.WriteField("messaging_product", "whatsapp")
	_ = writer.WriteField("type", mimeType)

	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar campo multipart file: %w", err)
	}
	if _, err := io.Copy(part, fileReader); err != nil {
		return nil, fmt.Errorf("falha ao copiar bytes do ficheiro: %w", err)
	}
	_ = writer.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bodyBuffer)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar requisição de upload: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := whatsappHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upload de mídia falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("falha ao ler resposta de upload: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return respBytes, fmt.Errorf("falha no upload de mídia (HTTP %d): %s", resp.StatusCode, string(respBytes))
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

func cleanPhoneNumber(phone string) string {
	var b strings.Builder
	for _, ch := range phone {
		if ch >= '0' && ch <= '9' {
			b.WriteRune(ch)
		}
	}
	return b.String()
}
