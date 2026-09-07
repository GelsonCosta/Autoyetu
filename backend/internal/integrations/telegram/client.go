package telegram

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"mime/multipart"
	"net/http"
	"regexp"
	"strconv"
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
	Required:    false,
	Default:     "{{ $json.chat.id }}",
	Placeholder: "{{ $json.chat.id }} ou deixe vazio para automático",
	Description: "ID único do chat, utilizador ou canal. Se vazio, detecta automaticamente o chat de origem.",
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
		if pMap, ok := payload.(map[string]any); ok {
			if cid, exists := pMap["chat_id"]; exists {
				pMap["chat_id"] = toTelegramChatID(cid)
			}
		}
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
	if v, ok := data[key]; ok && v != nil {
		switch val := v.(type) {
		case string:
			return val
		case float64:
			return fmt.Sprintf("%d", int64(val))
		case int:
			return fmt.Sprintf("%d", val)
		case int64:
			return fmt.Sprintf("%d", val)
		default:
			return fmt.Sprintf("%v", val)
		}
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

// toTelegramChatID converte o chatId para int64 se for numérico, ou mantém como string se for @canal
func toTelegramChatID(v any) any {
	if v == nil {
		return v
	}
	switch val := v.(type) {
	case int64:
		return val
	case int:
		return int64(val)
	case float64:
		return int64(val)
	case string:
		s := strings.TrimSpace(val)
		if id, err := strconv.ParseInt(s, 10, 64); err == nil {
			return id
		}
		return s
	default:
		s := fmt.Sprintf("%v", v)
		if id, err := strconv.ParseInt(s, 10, 64); err == nil {
			return id
		}
		return s
	}
}

var (
	reCodeBlock      = regexp.MustCompile("(?s)```(\\w+)?\\n?([\\s\\S]*?)```")
	reInlineCode     = regexp.MustCompile("`([^`\\n]+)`")
	reHeader         = regexp.MustCompile("(?m)^(#{1,6})\\s+(.+)$")
	reBoldAsterisk   = regexp.MustCompile(`\*\*([^\*\n]+?)\*\*`)
	reBoldUnder      = regexp.MustCompile(`__([^_\n]+?)__`)
	reItalicAsterisk = regexp.MustCompile(`(?:^|[\s(])\*([^*\n\s](?:[^*\n]*?[^*\n\s])?)\*(?:[\s.,!?;:)]|$)`)
	reStrikethrough  = regexp.MustCompile(`~~([^~\n]+?)~~`)
	reMarkdownLink   = regexp.MustCompile(`\[([^\]\n]+)\]\((https?://[^)\s]+)\)`)
	reExistingHTML   = regexp.MustCompile(`(?i)</?(?:b|strong|i|em|u|ins|s|strike|del|tg-spoiler|code|pre|blockquote)(?:\s+[^>]*)?>|<a\s+href="[^"]*">|</a>`)
)

// MarkdownToTelegramHTML converte formatação Markdown padrão de IAs (DeepSeek, OpenAI, Gemini)
// em tags HTML válidas e seguras reconhecidas pelo Telegram Bot API.
func MarkdownToTelegramHTML(input string) string {
	if strings.TrimSpace(input) == "" {
		return input
	}

	// 1. Isola blocos de código para não alterar sintaxe dentro de snippets
	var codeBlocks []string
	text := reCodeBlock.ReplaceAllStringFunc(input, func(m string) string {
		sub := reCodeBlock.FindStringSubmatch(m)
		lang := ""
		code := m
		if len(sub) > 2 {
			lang = strings.TrimSpace(sub[1])
			code = strings.Trim(sub[2], "\r\n")
		}
		escaped := html.EscapeString(code)
		placeholder := fmt.Sprintf("\x00TG_CODE_BLOCK_%d\x00", len(codeBlocks))
		if lang != "" {
			codeBlocks = append(codeBlocks, fmt.Sprintf("<pre><code class=\"language-%s\">%s</code></pre>", html.EscapeString(lang), escaped))
		} else {
			codeBlocks = append(codeBlocks, fmt.Sprintf("<pre><code>%s</code></pre>", escaped))
		}
		return placeholder
	})

	// 2. Isola código inline `...`
	var inlineCodes []string
	text = reInlineCode.ReplaceAllStringFunc(text, func(m string) string {
		sub := reInlineCode.FindStringSubmatch(m)
		code := m
		if len(sub) > 1 {
			code = sub[1]
		}
		escaped := html.EscapeString(code)
		placeholder := fmt.Sprintf("\x00TG_INLINE_CODE_%d\x00", len(inlineCodes))
		inlineCodes = append(inlineCodes, fmt.Sprintf("<code>%s</code>", escaped))
		return placeholder
	})

	// 3. Protege tags HTML válidas que já existam
	var existingTags []string
	text = reExistingHTML.ReplaceAllStringFunc(text, func(tag string) string {
		placeholder := fmt.Sprintf("\x00TG_HTML_TAG_%d\x00", len(existingTags))
		existingTags = append(existingTags, tag)
		return placeholder
	})

	// 4. Escapa caracteres HTML especiais (<, >, &) no restante do texto
	text = html.EscapeString(text)

	// 5. Converte Markdown
	// Cabeçalhos (# Título -> <b>Título</b>)
	text = reHeader.ReplaceAllString(text, "<b>$2</b>")

	// Negrito (**texto** ou __texto__ -> <b>texto</b>)
	text = reBoldAsterisk.ReplaceAllString(text, "<b>$1</b>")
	text = reBoldUnder.ReplaceAllString(text, "<b>$1</b>")

	// Itálico (*texto*)
	text = reItalicAsterisk.ReplaceAllString(text, " <i>$1</i> ")

	// Tachado (~~texto~~ -> <s>texto</s>)
	text = reStrikethrough.ReplaceAllString(text, "<s>$1</s>")

	// Links ([texto](url) -> <a href="url">texto</a>)
	text = reMarkdownLink.ReplaceAllString(text, `<a href="$2">$1</a>`)

	// 6. Restaura tags HTML pré-existentes
	for i, tag := range existingTags {
		placeholder := fmt.Sprintf("\x00TG_HTML_TAG_%d\x00", i)
		text = strings.ReplaceAll(text, placeholder, tag)
	}

	// 7. Restaura inline code
	for i, ic := range inlineCodes {
		placeholder := fmt.Sprintf("\x00TG_INLINE_CODE_%d\x00", i)
		text = strings.ReplaceAll(text, placeholder, ic)
	}

	// 8. Restaura blocos de código
	for i, cb := range codeBlocks {
		placeholder := fmt.Sprintf("\x00TG_CODE_BLOCK_%d\x00", i)
		text = strings.ReplaceAll(text, placeholder, cb)
	}

	return strings.TrimSpace(text)
}

