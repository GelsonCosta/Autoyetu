package google_gmail

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	json "github.com/goccy/go-json"
)

const (
	gmailAPIBaseURL = "https://gmail.googleapis.com/gmail/v1/users/me"
	gmailIcon       = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gmail-2026/default.svg"
)

var gmailHTTPClient = &http.Client{
	Timeout: 45 * time.Second,
}

// CredentialProperty is the standard Google Account selector property
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Google Account",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Select your connected Google OAuth2 account.",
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

// getOAuthAccessToken retrieves and decrypts the OAuth2 token from the database, auto-refreshing if expired
func getOAuthAccessToken(params orchestrator.ExecutorParams) (string, error) {
	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return "", fmt.Errorf("nenhuma credencial do Google selecionada (credentialId obrigatório)")
	}
	if params.DB == nil {
		return "", fmt.Errorf("conexão com o banco de dados indisponível no executor")
	}

	var cred model.Credential
	if err := params.DB.Unscoped().Where("id = ?", credID).First(&cred).Error; err != nil {
		return "", fmt.Errorf("credencial '%s' não encontrada: %w", credID, err)
	}

	// Auto-refresh token if expired
	tok, err := oauthmanager.GetValidToken(params.DB, &cred)
	if err == nil && tok != "" {
		return tok, nil
	}

	if cred.AccessToken != nil && *cred.AccessToken != "" {
		decrypted, err := encryption.Decrypt(*cred.AccessToken)
		if err == nil {
			return decrypted, nil
		}
		return *cred.AccessToken, nil
	}

	if cred.Value != "" {
		decrypted, err := encryption.Decrypt(cred.Value)
		if err == nil {
			var credData map[string]any
			if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
				if tok, ok := credData["accessToken"].(string); ok && tok != "" {
					return tok, nil
				}
				if tok, ok := credData["token"].(string); ok && tok != "" {
					return tok, nil
				}
			}
		}
	}

	return "", fmt.Errorf("a credencial selecionada não possui um token de acesso OAuth2 válido")
}

// gmailRequest performs an authenticated HTTP request to the Gmail REST API
func gmailRequest(ctx context.Context, token, method, path string, queryParams url.Values, bodyPayload any) ([]byte, int, error) {
	fullURL := gmailAPIBaseURL + path
	if len(queryParams) > 0 {
		fullURL += "?" + queryParams.Encode()
	}

	var bodyReader io.Reader
	if bodyPayload != nil {
		switch v := bodyPayload.(type) {
		case []byte:
			bodyReader = bytes.NewReader(v)
		case string:
			bodyReader = strings.NewReader(v)
		default:
			jsonBytes, err := json.Marshal(v)
			if err != nil {
				return nil, 0, fmt.Errorf("falha ao serializar payload JSON: %w", err)
			}
			bodyReader = bytes.NewReader(jsonBytes)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("falha ao criar requisição para API do Gmail: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	if bodyPayload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}

	resp, err := gmailHTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("chamada à API do Gmail falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("falha ao ler resposta da API do Gmail: %w", err)
	}

	if resp.StatusCode >= 400 {
		return respBytes, resp.StatusCode, fmt.Errorf("erro da API do Gmail (%d): %s", resp.StatusCode, string(respBytes))
	}

	return respBytes, resp.StatusCode, nil
}

// MIME Email Builder options
type EmailMessageOptions struct {
	From        string
	To          string
	Cc          string
	Bcc         string
	Subject     string
	Body        string
	IsHTML      bool
	ThreadID    string
	InReplyTo   string
	References  string
	Attachments []string // Property names under $binary to attach
	WfContext   orchestrator.WorkflowContext
}

func encodeMimeHeader(s string) string {
	isASCII := true
	for i := 0; i < len(s); i++ {
		if s[i] > 127 {
			isASCII = false
			break
		}
	}
	if isASCII {
		return s
	}
	return mime.BEncoding.Encode("UTF-8", s)
}

// buildMimeMessage formats an RFC 2822 email message and returns Base64URL encoded string
func buildMimeMessage(ctx context.Context, opts EmailMessageOptions) (string, error) {
	var buf bytes.Buffer

	// Headers
	if opts.From != "" {
		buf.WriteString(fmt.Sprintf("From: %s\r\n", encodeMimeHeader(opts.From)))
	}
	buf.WriteString(fmt.Sprintf("To: %s\r\n", opts.To))
	if opts.Cc != "" {
		buf.WriteString(fmt.Sprintf("Cc: %s\r\n", opts.Cc))
	}
	if opts.Bcc != "" {
		buf.WriteString(fmt.Sprintf("Bcc: %s\r\n", opts.Bcc))
	}
	buf.WriteString(fmt.Sprintf("Subject: %s\r\n", encodeMimeHeader(opts.Subject)))
	if opts.InReplyTo != "" {
		buf.WriteString(fmt.Sprintf("In-Reply-To: %s\r\n", opts.InReplyTo))
	}
	if opts.References != "" {
		buf.WriteString(fmt.Sprintf("References: %s\r\n", opts.References))
	}
	buf.WriteString("MIME-Version: 1.0\r\n")

	// Collect attachments from $binary in workflow context
	binaryAttachments := getAllBinaryObjects(opts.WfContext, opts.Attachments)

	contentType := "text/plain; charset=UTF-8"
	if opts.IsHTML {
		contentType = "text/html; charset=UTF-8"
	}

	if len(binaryAttachments) == 0 {
		// Simple message without attachments
		buf.WriteString(fmt.Sprintf("Content-Type: %s\r\n", contentType))
		buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
		buf.WriteString(base64.StdEncoding.EncodeToString([]byte(opts.Body)))
	} else {
		// Multipart message with attachments
		mpWriter := multipart.NewWriter(&buf)
		buf.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=%s\r\n\r\n", mpWriter.Boundary()))

		// Text/HTML body part
		bodyHeader := make(textproto.MIMEHeader)
		bodyHeader.Set("Content-Type", contentType)
		bodyHeader.Set("Content-Transfer-Encoding", "base64")
		part, err := mpWriter.CreatePart(bodyHeader)
		if err != nil {
			return "", fmt.Errorf("falha ao criar parte do corpo MIME: %w", err)
		}
		_, _ = part.Write([]byte(base64.StdEncoding.EncodeToString([]byte(opts.Body))))

		// Attachment parts
		adapter := storage.GetDefaultAdapter()
		for _, binObj := range binaryAttachments {
			mimeType := binObj.MimeType
			if mimeType == "" {
				ext := filepath.Ext(binObj.FileName)
				mimeType = mime.TypeByExtension(ext)
				if mimeType == "" {
					mimeType = "application/octet-stream"
				}
			}

			attHeader := make(textproto.MIMEHeader)
			attHeader.Set("Content-Type", fmt.Sprintf("%s; name=\"%s\"", mimeType, binObj.FileName))
			attHeader.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", binObj.FileName))
			attHeader.Set("Content-Transfer-Encoding", "base64")

			attPart, err := mpWriter.CreatePart(attHeader)
			if err != nil {
				continue
			}

			if adapter != nil {
				stream, err := adapter.Read(ctx, binObj.StoragePath)
				if err == nil {
					fileBytes, _ := io.ReadAll(stream)
					stream.Close()
					enc := base64.StdEncoding.EncodeToString(fileBytes)
					// Split base64 into 76-char lines
					for i := 0; i < len(enc); i += 76 {
						end := i + 76
						if end > len(enc) {
							end = len(enc)
						}
						_, _ = attPart.Write([]byte(enc[i:end] + "\r\n"))
					}
				}
			}
		}
		_ = mpWriter.Close()
	}

	return base64.URLEncoding.EncodeToString(buf.Bytes()), nil
}

func getAllBinaryObjects(wfCtx orchestrator.WorkflowContext, requestedProps []string) []storage.BinaryObject {
	if wfCtx == nil {
		return nil
	}
	binRaw, ok := wfCtx["$binary"]
	if !ok || binRaw == nil {
		return nil
	}

	var binMap map[string]any
	switch v := binRaw.(type) {
	case map[string]any:
		binMap = v
	case map[string]storage.BinaryObject:
		binMap = make(map[string]any)
		for k, obj := range v {
			binMap[k] = obj
		}
	}

	parseObj := func(val any) (storage.BinaryObject, bool) {
		if val == nil {
			return storage.BinaryObject{}, false
		}
		if direct, ok := val.(storage.BinaryObject); ok && direct.StoragePath != "" {
			return direct, true
		}
		jb, err := json.Marshal(val)
		if err != nil {
			return storage.BinaryObject{}, false
		}
		var parsed storage.BinaryObject
		if err := json.Unmarshal(jb, &parsed); err == nil && parsed.StoragePath != "" {
			return parsed, true
		}
		return storage.BinaryObject{}, false
	}

	var results []storage.BinaryObject
	seenPaths := make(map[string]bool)

	// 1. Se propriedades ou nomes de arquivo específicos foram solicitados
	if len(requestedProps) > 0 {
		for _, prop := range requestedProps {
			prop = strings.TrimSpace(prop)
			if prop == "" {
				continue
			}
			// Busca direta pela chave no $binary (ex: "data")
			if val, exists := binMap[prop]; exists {
				if obj, ok := parseObj(val); ok && !seenPaths[obj.StoragePath] {
					seenPaths[obj.StoragePath] = true
					results = append(results, obj)
					continue
				}
			}
			// Busca pelo nome do arquivo (ex: "RESUMOSistema.pdf")
			for _, val := range binMap {
				if obj, ok := parseObj(val); ok && strings.EqualFold(obj.FileName, prop) && !seenPaths[obj.StoragePath] {
					seenPaths[obj.StoragePath] = true
					results = append(results, obj)
					break
				}
			}
		}
	}

	// 2. Se nenhuma foi encontrada por nome específico ou se attachments estava em branco, anexa todos os arquivos binários do contexto
	if len(results) == 0 && len(binMap) > 0 {
		for _, val := range binMap {
			if obj, ok := parseObj(val); ok && !seenPaths[obj.StoragePath] {
				seenPaths[obj.StoragePath] = true
				results = append(results, obj)
			}
		}
	}

	return results
}
