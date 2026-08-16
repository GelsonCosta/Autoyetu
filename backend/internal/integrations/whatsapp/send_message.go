package whatsapp

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Send Message Action
// -----------------------------------------------------------------------------

func GetSendMessageDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_SEND_MESSAGE",
		DisplayName:    "WhatsApp: Send Message",
		Description:    "Envia uma mensagem de texto no WhatsApp através da Cloud API da Meta.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_messages",
		Tags:           []string{"whatsapp", "message", "send", "text", "cloud"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			PhoneNumberIdProperty,
			RecipientProperty,
			{
				DisplayName: "Message Text",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Required:    true,
				Placeholder: "Olá! Agradecemos pelo seu contacto.",
				Description: "Corpo do texto a enviar para o contato.",
			},
			{
				DisplayName: "Preview URL",
				Name:        "previewUrl",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, gera automaticamente miniatura caso haja links no texto.",
			},
			VariableNameProperty("sendMessage"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Message Action
// -----------------------------------------------------------------------------

func ExecuteSendMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAccessToken(params)
	if err != nil {
		return nil, err
	}

	phoneID, _ := template.Render(getString(params.Data, "phoneNumberId", ""), params.Context)
	to, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	text, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	previewURL := getBool(params.Data, "previewUrl", true)
	varName := getString(params.Data, "variableName", "sendMessage")

	if phoneID == "" || to == "" || text == "" {
		return nil, fmt.Errorf("phoneNumberId, to e text são obrigatórios")
	}

	body := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                cleanPhoneNumber(to),
		"type":              "text",
		"text": map[string]any{
			"preview_url": previewURL,
			"body":        text,
		},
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
