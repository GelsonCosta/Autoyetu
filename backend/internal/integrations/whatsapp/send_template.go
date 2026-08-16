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
// Descriptor for Send Template Action
// -----------------------------------------------------------------------------

func GetSendTemplateDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "WHATSAPP_SEND_TEMPLATE",
		DisplayName:    "WhatsApp: Send Template",
		Description:    "Envia uma mensagem baseada em um modelo (template) pré-aprovado pela Meta com suporte a variáveis.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "whatsapp",
		GroupID:        "whatsapp_messages",
		Tags:           []string{"whatsapp", "template", "hsm", "meta", "send"},
		Version:        1,
		Inputs:         []node_definition.PortDef{{Name: "main", Type: "main"}},
		Outputs:        []node_definition.PortDef{{Name: "main", Type: "main"}},
		Properties: []node_definition.NodeProperty{
			CredentialProperty,
			PhoneNumberIdProperty,
			RecipientProperty,
			{
				DisplayName: "Template Name",
				Name:        "templateName",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. confirmacao_pedido ou hello_world",
				Description: "Nome exato do modelo cadastrado e aprovado no WhatsApp Business Manager.",
			},
			{
				DisplayName: "Language Code",
				Name:        "languageCode",
				Type:        "string",
				Default:     "pt_PT",
				Placeholder: "e.g. pt_PT, pt_BR, en_US",
				Description: "Código do idioma do template aprovado.",
			},
			{
				DisplayName: "Body Parameters (Comma separated)",
				Name:        "bodyParameters",
				Type:        "string",
				Placeholder: "e.g. João, #1042, 2500 Kz",
				Description: "Valores para substituir as variáveis {{1}}, {{2}}, {{3}} no corpo do template.",
			},
			{
				DisplayName: "Header Image / Document URL (Opcional)",
				Name:        "headerMediaUrl",
				Type:        "string",
				Placeholder: "https://example.com/comprovativo.pdf",
				Description: "URL de mídia caso o template possua cabeçalho de imagem, vídeo ou documento.",
			},
			VariableNameProperty("sendTemplate"),
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Send Template Action
// -----------------------------------------------------------------------------

func ExecuteSendTemplate(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	token, err := getAccessToken(params)
	if err != nil {
		return nil, err
	}

	phoneID, _ := template.Render(getString(params.Data, "phoneNumberId", ""), params.Context)
	to, _ := template.Render(getString(params.Data, "to", ""), params.Context)
	tplName, _ := template.Render(getString(params.Data, "templateName", ""), params.Context)
	langCode, _ := template.Render(getString(params.Data, "languageCode", "pt_PT"), params.Context)
	bodyParamsStr, _ := template.Render(getString(params.Data, "bodyParameters", ""), params.Context)
	headerMediaURL, _ := template.Render(getString(params.Data, "headerMediaUrl", ""), params.Context)
	varName := getString(params.Data, "variableName", "sendTemplate")

	if phoneID == "" || to == "" || tplName == "" {
		return nil, fmt.Errorf("phoneNumberId, to e templateName são obrigatórios")
	}

	components := make([]map[string]any, 0)

	// 1. Header Media Component
	if headerMediaURL != "" {
		components = append(components, map[string]any{
			"type": "header",
			"parameters": []map[string]any{
				{
					"type": "image",
					"image": map[string]string{
						"link": headerMediaURL,
					},
				},
			},
		})
	}

	// 2. Body Parameters Component
	if bodyParamsStr != "" {
		paramItems := make([]map[string]string, 0)
		for _, p := range strings.Split(bodyParamsStr, ",") {
			trimmed := strings.TrimSpace(p)
			if trimmed != "" {
				paramItems = append(paramItems, map[string]string{
					"type": "text",
					"text": trimmed,
				})
			}
		}
		if len(paramItems) > 0 {
			components = append(components, map[string]any{
				"type":       "body",
				"parameters": paramItems,
			})
		}
	}

	templateObj := map[string]any{
		"name": tplName,
		"language": map[string]string{
			"code": langCode,
		},
	}
	if len(components) > 0 {
		templateObj["components"] = components
	}

	body := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                cleanPhoneNumber(to),
		"type":              "template",
		"template":          templateObj,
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
