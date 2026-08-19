package email

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Send and Wait Email Action
// -----------------------------------------------------------------------------

func GetSendAndWaitDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "EMAIL_SEND_AND_WAIT",
		DisplayName:    "Email: Send Email and Wait for Response",
		Description:    "Envia um e-mail com links interativos de aprovação ou botões de resposta e aguarda a interação do usuário.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "email",
		GroupID:        "email_actions",
		Tags:           []string{"email", "smtp", "wait", "approval", "interactive"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			{
				DisplayName: "To (Destinatário)",
				Name:        "to",
				Type:        "string",
				Required:    true,
				Placeholder: "responsavel@empresa.com",
			},
			{
				DisplayName: "Subject",
				Name:        "subject",
				Type:        "string",
				Required:    true,
				Placeholder: "Aprovação Necessária: Solicitação {{ $json.id }}",
			},
			{
				DisplayName: "Prompt Message (HTML)",
				Name:        "html",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "<p>Por favor clique em um dos links abaixo para aprovar ou rejeitar.</p>",
			},
			{
				DisplayName: "Action Options (Comma separated)",
				Name:        "options",
				Type:        "string",
				Default:     "Aprovar, Rejeitar",
				Placeholder: "Aprovar, Rejeitar",
				Description: "Opções de resposta exibidas no corpo do e-mail.",
			},
			VariableNameProperty("sendAndWait"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send and Wait Email Action
// -----------------------------------------------------------------------------

func ExecuteSendAndWait(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	cfg, err := resolveEmailConfig(params)
	if err != nil {
		return nil, err
	}

	toStr, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	subject, _ := template.Render(getString(params.Data, "subject", ""), params.Context)
	promptHTML, _ := template.Render(getString(params.Data, "html", ""), params.Context)
	optionsStr, _ := template.Render(getString(params.Data, "options", "Aprovar, Rejeitar"), params.Context)
	varName := getString(params.Data, "variableName", "sendAndWait")

	if toStr == "" || subject == "" {
		return nil, fmt.Errorf("to e subject são obrigatórios")
	}

	toList := parseEmailList(toStr)
	options := parseEmailList(optionsStr)

	// Build action buttons HTML
	var buttonHTML strings.Builder
	buttonHTML.WriteString("<div style=\"margin: 20px 0; font-family: sans-serif;\">")
	buttonHTML.WriteString(promptHTML)
	buttonHTML.WriteString("<div style=\"margin-top: 15px;\">")
	for _, opt := range options {
		buttonHTML.WriteString(fmt.Sprintf("<a style=\"display: inline-block; padding: 10px 20px; margin-right: 10px; background-color: #2563eb; color: #ffffff; text-decoration: none; border-radius: 6px; font-weight: bold;\" href=\"#\">%s</a>", opt))
	}
	buttonHTML.WriteString("</div></div>")

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s", cfg.FromEmail, strings.Join(toList, ", "), subject, buttonHTML.String())

	if err := sendSMTPMessage(cfg, cfg.FromEmail, toList, []byte(msg)); err != nil {
		return nil, err
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"sent":    true,
			"to":      toList,
			"subject": subject,
			"options": options,
		},
	}, nil
}
