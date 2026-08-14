package google_gmail

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"time"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// SendEmailDescriptor defines UI and properties for Gmail Send Email action
var SendEmailDescriptor = node_definition.NodeDescriptor{
	Type:           "GMAIL_SEND_EMAIL",
	DisplayName:    "Send Email",
	Description:    "Sends an email via Google Gmail API",
	Icon:           "/logos/gmail.svg",
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "google_gmail",
	GroupID:        "gmail_actions",
	Version:        1,
	Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
	Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
	Credentials:    []node_definition.CredentialRef{{Name: "googleOAuth", Required: true}},
	Properties: []node_definition.NodeProperty{
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "gmail",
			Placeholder: "e.g. gmail",
			Description: "Reference the email sending response in subsequent nodes: {{gmail.status}}",
		},
		{
			DisplayName: "To",
			Name:        "to",
			Type:        "string",
			Required:    true,
			Placeholder: "recipient@example.com",
			Description: "Email address of the recipient. Accepts comma-separated values or {{variable}}.",
		},
		{
			DisplayName: "Subject",
			Name:        "subject",
			Type:        "string",
			Required:    true,
			Placeholder: "Email Subject",
		},
		{
			DisplayName: "Body",
			Name:        "body",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 6},
			Required:    true,
			Placeholder: "Hello, this is an automated email from Autoyetu!",
		},
	},
}

var gmailHTTPClient = &http.Client{
	Timeout: 30 * time.Second,
}

// SendEmailExecutor handles the execution of sending emails via Gmail
func SendEmailExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	toRaw, _ := data["to"].(string)
	subjectRaw, _ := data["subject"].(string)
	bodyRaw, _ := data["body"].(string)

	if toRaw == "" {
		return nil, fmt.Errorf("o campo 'To' é obrigatório")
	}

	to, err := template.Render(toRaw, params.Context)
	if err != nil {
		return nil, fmt.Errorf("falha ao processar destinatário: %w", err)
	}

	subject, err := template.Render(subjectRaw, params.Context)
	if err != nil {
		return nil, fmt.Errorf("falha ao processar assunto: %w", err)
	}

	body, err := template.Render(bodyRaw, params.Context)
	if err != nil {
		return nil, fmt.Errorf("falha ao processar corpo do email: %w", err)
	}

	token := getOAuthAccessToken(params)
	if token == "" {
		return nil, fmt.Errorf("credencial OAuth do Google não configurada ou sem token de acesso")
	}

	// Cria mensagem MIME RFC 2822
	mimeMsg := fmt.Sprintf("To: %s\r\nSubject: %s\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s", to, subject, body)
	rawEncoded := base64.URLEncoding.EncodeToString([]byte(mimeMsg))

	reqBody, _ := json.Marshal(map[string]string{
		"raw": rawEncoded,
	})

	req, err := http.NewRequestWithContext(ctx, "POST", "https://gmail.googleapis.com/gmail/v1/users/me/messages/send", bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("falha ao preparar requisição Gmail: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := gmailHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chamada à API do Gmail falhou: %w", err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("erro da API do Gmail (%d): %s", resp.StatusCode, string(respBytes))
	}

	var result map[string]any
	_ = json.Unmarshal(respBytes, &result)

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		"status":        "sent",
		"to":            to,
		"subject":       subject,
		"response":      result,
	}, nil
}

func getOAuthAccessToken(params orchestrator.ExecutorParams) string {
	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" || params.DB == nil {
		return ""
	}

	var cred model.Credential
	if err := params.DB.Unscoped().Where("id = ? AND workspace_id = ?", credID, params.WorkspaceID).First(&cred).Error; err != nil {
		return ""
	}

	if cred.AccessToken != nil && *cred.AccessToken != "" {
		decrypted, err := encryption.Decrypt(*cred.AccessToken)
		if err == nil {
			return decrypted
		}
		return *cred.AccessToken
	}

	if cred.Value != "" {
		decrypted, err := encryption.Decrypt(cred.Value)
		if err == nil {
			var credData map[string]any
			if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
				if tok, ok := credData["accessToken"].(string); ok && tok != "" {
					return tok
				}
				if tok, ok := credData["token"].(string); ok && tok != "" {
					return tok
				}
			}
		}
	}
	return ""
}
