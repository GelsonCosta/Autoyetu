package whatsapp

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Send Message and Wait Action
// -----------------------------------------------------------------------------

func GetSendMessageAndWaitDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_SEND_AND_WAIT",
		DisplayName:    "WhatsApp: Send Message and Wait for Response",
		Description:    "Envia uma mensagem com botões interativos no WhatsApp e aguarda a resposta do contato.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_messages",
		Tags:           []string{"whatsapp", "message", "interactive", "buttons", "wait"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			PhoneNumberIdProperty,
			RecipientProperty,
			{
				DisplayName: "Body Text",
				Name:        "bodyText",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Placeholder: "Olá! Deseja confirmar o seu agendamento?",
			},
			{
				DisplayName: "Buttons (Comma separated, max 3)",
				Name:        "buttons",
				Type:        "string",
				Default:     "Confirmar, Cancelar",
				Placeholder: "Confirmar, Reagendar, Cancelar",
				Description: "Texto dos botões de resposta rápida (máximo 3 botões permitidos pelo WhatsApp).",
			},
			{
				DisplayName: "Header Text (Opcional)",
				Name:        "headerText",
				Type:        "string",
				Placeholder: "Confirmação de Agendamento",
			},
			{
				DisplayName: "Footer Text (Opcional)",
				Name:        "footerText",
				Type:        "string",
				Placeholder: "Selecione uma das opções acima.",
			},
			VariableNameProperty("sendAndWait"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Message and Wait Action
// -----------------------------------------------------------------------------

func ExecuteSendMessageAndWait(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAccessToken(params)
	if err != nil {
		return nil, err
	}

	phoneID, _ := template.Render(getString(params.Data, "phoneNumberId", ""), params.Context)
	to, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	bodyText, _ := template.Render(getString(params.Data, "bodyText", ""), params.Context)
	headerText, _ := template.Render(getString(params.Data, "headerText", ""), params.Context)
	footerText, _ := template.Render(getString(params.Data, "footerText", ""), params.Context)
	buttonsStr, _ := template.Render(getString(params.Data, "buttons", "Confirmar, Cancelar"), params.Context)
	varName := getString(params.Data, "variableName", "sendAndWait")

	if phoneID == "" || to == "" || bodyText == "" {
		return nil, fmt.Errorf("phoneNumberId, to e bodyText são obrigatórios")
	}

	buttonList := make([]map[string]any, 0)
	rawParts := strings.Split(buttonsStr, ",")
	for i, p := range rawParts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" && len(buttonList) < 3 {
			buttonList = append(buttonList, map[string]any{
				"type": "reply",
				"reply": map[string]string{
					"id":    fmt.Sprintf("btn_%d", i+1),
					"title": trimmed,
				},
			})
		}
	}

	interactiveObj := map[string]any{
		"type": "button",
		"body": map[string]string{"text": bodyText},
		"action": map[string]any{
			"buttons": buttonList,
		},
	}
	if headerText != "" {
		interactiveObj["header"] = map[string]string{
			"type": "text",
			"text": headerText,
		}
	}
	if footerText != "" {
		interactiveObj["footer"] = map[string]string{
			"text": footerText,
		}
	}

	body := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                cleanPhoneNumber(to),
		"type":              "interactive",
		"interactive":       interactiveObj,
	}

	respBytes, err := whatsappRequest(ctx, token, "POST", fmt.Sprintf("/%s/messages", phoneID), body)
	if err != nil {
		return nil, err
	}

	var res map[string]any
	_ = json.Unmarshal(respBytes, &res)

	return orchestrator.WorkflowContext{
		varName: res,
	}, nil
}
