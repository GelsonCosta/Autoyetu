package whatsapp

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"regexp"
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
	Required:    false,
	Default:     "{{ $json.phone_number_id }}",
	Placeholder: "{{ $json.phone_number_id }} ou deixe vazio para automático",
	Description: "ID do número de telefone configurado na Meta Developers / WhatsApp Business Account. Se vazio, detecta automaticamente.",
}

// RecipientProperty is the recipient's phone number property
var RecipientProperty = node_definition.NodeProperty{
	DisplayName: "Recipient Phone Number (To)",
	Name:        "to",
	Type:        "string",
	Required:    false,
	Default:     "{{ $json.from || $json.to }}",
	Placeholder: "{{ $json.from }} ou 244923456789",
	Description: "Número de telefone do destinatário com código de país (ex: 244 para Angola, 55 para Brasil). Se vazio, responde automaticamente ao remetente.",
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

var (
	reWACodeBlock     = regexp.MustCompile("(?s)```(?:\\w+)?\\n?([\\s\\S]*?)```")
	reWAInlineCode    = regexp.MustCompile("`([^`\\n]+)`")
	reWAHeader        = regexp.MustCompile("(?m)^(#{1,6})\\s+(.+)$")
	reWABold          = regexp.MustCompile(`\*\*([^\*\n]+?)\*\*|__([^_\n]+?)__`)
	reWAStrikethrough = regexp.MustCompile(`~~([^~\n]+?)~~`)
	reWALink          = regexp.MustCompile(`\[([^\]\n]+)\]\((https?://[^)\s]+)\)`)
	reWAHTMLTags      = regexp.MustCompile(`<[^>]+>`)
)

// MarkdownToWhatsAppFormat converte a formatação Markdown padrão de IAs para a sintaxe nativa do WhatsApp (*negrito*, _itálico_, etc)
func MarkdownToWhatsAppFormat(input string) string {
	if strings.TrimSpace(input) == "" {
		return input
	}

	// 1. Isola blocos de código
	var codeBlocks []string
	text := reWACodeBlock.ReplaceAllStringFunc(input, func(m string) string {
		sub := reWACodeBlock.FindStringSubmatch(m)
		code := m
		if len(sub) > 1 {
			code = strings.Trim(sub[1], "\r\n")
		}
		placeholder := fmt.Sprintf("\x00WA_CODE_BLOCK_%d\x00", len(codeBlocks))
		codeBlocks = append(codeBlocks, fmt.Sprintf("```%s```", code))
		return placeholder
	})

	// 2. Isola código inline
	var inlineCodes []string
	text = reWAInlineCode.ReplaceAllStringFunc(text, func(m string) string {
		sub := reWAInlineCode.FindStringSubmatch(m)
		code := m
		if len(sub) > 1 {
			code = sub[1]
		}
		placeholder := fmt.Sprintf("\x00WA_INLINE_CODE_%d\x00", len(inlineCodes))
		inlineCodes = append(inlineCodes, fmt.Sprintf("`%s`", code))
		return placeholder
	})

	// 3. Remove tags HTML residuais (ex: <br>, <b>, </b>)
	text = strings.ReplaceAll(text, "<br>", "\n")
	text = strings.ReplaceAll(text, "<br/>", "\n")
	text = strings.ReplaceAll(text, "<br />", "\n")
	text = reWAHTMLTags.ReplaceAllString(text, "")

	// 4. Cabeçalhos (# Título -> *Título*)
	text = reWAHeader.ReplaceAllString(text, "*$2*")

	// 5. Negrito de IA (**texto** ou __texto__ -> *texto*)
	text = reWABold.ReplaceAllStringFunc(text, func(m string) string {
		sub := reWABold.FindStringSubmatch(m)
		val := ""
		if len(sub) > 1 && sub[1] != "" {
			val = sub[1]
		} else if len(sub) > 2 && sub[2] != "" {
			val = sub[2]
		}
		return "*" + val + "*"
	})

	// 6. Tachado (~~texto~~ -> ~texto~)
	text = reWAStrikethrough.ReplaceAllString(text, "~$1~")

	// 7. Links ([texto](url) -> texto (url))
	text = reWALink.ReplaceAllString(text, "$1 ($2)")

	// 8. Restaura códigos inline
	for i, ic := range inlineCodes {
		placeholder := fmt.Sprintf("\x00WA_INLINE_CODE_%d\x00", i)
		text = strings.ReplaceAll(text, placeholder, ic)
	}

	// 9. Restaura blocos de código
	for i, cb := range codeBlocks {
		placeholder := fmt.Sprintf("\x00WA_CODE_BLOCK_%d\x00", i)
		text = strings.ReplaceAll(text, placeholder, cb)
	}

	return strings.TrimSpace(text)
}

