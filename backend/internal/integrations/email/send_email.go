package email

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Send Email Action
// -----------------------------------------------------------------------------

func GetSendEmailDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "EMAIL_SEND_EMAIL",
		DisplayName:    "Email: Send Email (SMTP)",
		Description:    "Envia e-mails formatados (HTML ou texto simples) com suporte a CC, CCO e anexos de arquivos.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "email",
		GroupID:        "email_actions",
		Tags:           []string{"email", "smtp", "send", "mail", "message"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "To (Destinatários)",
				Name:        "to",
				Type:        "string",
				Required:    true,
				Placeholder: "cliente@exemplo.com, gestor@empresa.com",
				Description: "E-mails dos destinatários separados por vírgula.",
			},
			{
				DisplayName: "Subject (Assunto)",
				Name:        "subject",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. Fatura {{ $json.id }} disponível",
			},
			{
				DisplayName: "HTML Body",
				Name:        "html",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 6},
				Placeholder: "<p>Olá <b>{{ $json.nome }}</b>,</p><p>O seu pedido foi processado com sucesso!</p>",
				Description: "Conteúdo principal do e-mail em formato HTML.",
			},
			{
				DisplayName: "Plain Text Body (Opcional)",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Placeholder: "Versão em texto puro para clientes sem suporte a HTML...",
			},
			{
				DisplayName: "CC (Cópia)",
				Name:        "cc",
				Type:        "string",
				Placeholder: "financeiro@empresa.com",
			},
			{
				DisplayName: "BCC (Cópia Oculta)",
				Name:        "bcc",
				Type:        "string",
				Placeholder: "auditoria@empresa.com",
			},
			{
				DisplayName: "Attachments from $binary (Opcional)",
				Name:        "attachments",
				Type:        "string",
				Placeholder: "data, fatura",
				Description: "Nomes dos campos em $binary a incluir como anexos (separados por vírgula).",
			},
			VariableNameProperty("sendEmail"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Email Action
// -----------------------------------------------------------------------------

func ExecuteSendEmail(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveEmailConfig(params)
	if err != nil {
		return nil, err
	}

	toStr, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	subject, _ := template.Render(getString(params.Data, "subject", ""), params.Context)
	htmlBody, _ := template.Render(getString(params.Data, "html", ""), params.Context)
	textBody, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	ccStr, _ := template.Render(getString(params.Data, "cc", ""), params.Context)
	bccStr, _ := template.Render(getString(params.Data, "bcc", ""), params.Context)
	attachStr, _ := template.Render(getString(params.Data, "attachments", ""), params.Context)
	varName := getString(params.Data, "variableName", "sendEmail")

	if toStr == "" || subject == "" {
		return nil, fmt.Errorf("os campos 'to' e 'subject' são obrigatórios")
	}

	toList := parseEmailList(toStr)
	ccList := parseEmailList(ccStr)
	bccList := parseEmailList(bccStr)

	allRecipients := make([]string, 0, len(toList)+len(ccList)+len(bccList))
	allRecipients = append(allRecipients, toList...)
	allRecipients = append(allRecipients, ccList...)
	allRecipients = append(allRecipients, bccList...)

	fromHeader := cfg.FromEmail
	if cfg.FromName != "" {
		fromHeader = fmt.Sprintf("%s <%s>", cfg.FromName, cfg.FromEmail)
	}

	boundary := fmt.Sprintf("=_autoyetu_%d", time.Now().UnixNano())
	altBoundary := fmt.Sprintf("=_alt_%d", time.Now().UnixNano())

	var msgBuffer bytes.Buffer

	// Headers
	msgBuffer.WriteString(fmt.Sprintf("From: %s\r\n", fromHeader))
	msgBuffer.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(toList, ", ")))
	if len(ccList) > 0 {
		msgBuffer.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(ccList, ", ")))
	}
	msgBuffer.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msgBuffer.WriteString("MIME-Version: 1.0\r\n")
	msgBuffer.WriteString(fmt.Sprintf("Date: %s\r\n", time.Now().Format(time.RFC1123Z)))
	msgBuffer.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=\"%s\"\r\n\r\n", boundary))

	// Body Part (multipart/alternative)
	msgBuffer.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	msgBuffer.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", altBoundary))

	// Plain Text
	if textBody != "" {
		msgBuffer.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
		msgBuffer.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		msgBuffer.WriteString("Content-Transfer-Encoding: 7bit\r\n\r\n")
		msgBuffer.WriteString(textBody)
		msgBuffer.WriteString("\r\n\r\n")
	}

	// HTML
	if htmlBody != "" {
		msgBuffer.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
		msgBuffer.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		msgBuffer.WriteString("Content-Transfer-Encoding: 7bit\r\n\r\n")
		msgBuffer.WriteString(htmlBody)
		msgBuffer.WriteString("\r\n\r\n")
	}

	msgBuffer.WriteString(fmt.Sprintf("--%s--\r\n", altBoundary))

	// Attachments from $binary
	if attachStr != "" {
		if binMap, ok := params.Context["$binary"].(map[string]any); ok && binMap != nil {
			adapter := storage.GetDefaultAdapter()
			for _, key := range parseEmailList(attachStr) {
				if rawBin, exists := binMap[key]; exists && adapter != nil {
					binBytes, _ := json.Marshal(rawBin)
					var binObj storage.BinaryObject
					_ = json.Unmarshal(binBytes, &binObj)

					if binObj.StoragePath != "" {
						fileReader, err := adapter.Read(ctx, binObj.StoragePath)
						if err == nil {
							dataBuffer := new(bytes.Buffer)
							_, _ = dataBuffer.ReadFrom(fileReader)
							fileReader.Close()

							fileName := binObj.FileName
							if fileName == "" {
								fileName = "anexo.bin"
							}
							mimeType := binObj.MimeType
							if mimeType == "" {
								mimeType = mime.TypeByExtension(filepath.Ext(fileName))
								if mimeType == "" {
									mimeType = "application/octet-stream"
								}
							}

							encoded := base64.StdEncoding.EncodeToString(dataBuffer.Bytes())

							msgBuffer.WriteString(fmt.Sprintf("--%s\r\n", boundary))
							msgBuffer.WriteString(fmt.Sprintf("Content-Type: %s; name=\"%s\"\r\n", mimeType, fileName))
							msgBuffer.WriteString("Content-Transfer-Encoding: base64\r\n")
							msgBuffer.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n\r\n", fileName))

							// Wrap base64 lines at 76 chars
							for i := 0; i < len(encoded); i += 76 {
								end := i + 76
								if end > len(encoded) {
									end = len(encoded)
								}
								msgBuffer.WriteString(encoded[i:end] + "\r\n")
							}
							msgBuffer.WriteString("\r\n")
						}
					}
				}
			}
		}
	}

	msgBuffer.WriteString(fmt.Sprintf("--%s--\r\n", boundary))

	if err := sendSMTPMessage(cfg, cfg.FromEmail, allRecipients, msgBuffer.Bytes()); err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"sent":       true,
			"from":       cfg.FromEmail,
			"to":         toList,
			"subject":    subject,
			"recipients": len(allRecipients),
		},
	}, nil
}

func parseEmailList(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	list := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			list = append(list, trimmed)
		}
	}
	return list
}
