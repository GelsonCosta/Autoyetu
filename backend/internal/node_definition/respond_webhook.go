package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

var RespondToWebhookDescriptor = NodeDescriptor{
	Type:           "RESPOND_TO_WEBHOOK",
	DisplayName:    "Respond to Webhook",
	Description:    "Sends a custom HTTP response (JSON, Text, Binary File, or Redirect) to the original webhook caller and optionally continues workflow execution in the background.",
	Icon:           "corner-up-left",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}}, // Permite continuar tarefas em background após responder
	Properties: []NodeProperty{
		{
			DisplayName: "Respond With",
			Name:        "respondWith",
			Type:        "options",
			Default:     "firstItem",
			Description: "What data to send in the HTTP response body.",
			Options: []OptionValue{
				{Name: "First Incoming Item JSON", Value: "firstItem", Description: "Responde com o primeiro item JSON recebido como entrada."},
				{Name: "All Incoming Items JSON", Value: "allItems", Description: "Responde com o array completo de itens de entrada."},
				{Name: "Custom (JSON / Text / HTML)", Value: "custom", Description: "Corpo de resposta personalizado com suporte a templates."},
				{Name: "Binary File ($binary)", Value: "binary", Description: "Devolve um arquivo binário do workflow diretamente como stream HTTP."},
				{Name: "Stream (Server-Sent Events Relay)", Value: "stream", Description: "Transmite eventos e tokens de streaming diretamente para o webhook original."},
				{Name: "Redirect (301 / 302)", Value: "redirect", Description: "Redireciona a requisição HTTP para outra URL."},
			},
		},
		{
			DisplayName: "Status Code",
			Name:        "statusCode",
			Type:        "number",
			Default:     float64(200),
			Description: "HTTP status code to return (e.g. 200, 201, 302, 400, 404, 500).",
		},
		{
			DisplayName: "Response Body",
			Name:        "body",
			Type:        "json",
			Default:     `{ "message": "Success" }`,
			Description: "The custom body to send back. Use {{ }} for expressions and variables.",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"respondWith": {"custom"}},
			},
		},
		{
			DisplayName: "Binary Property Name",
			Name:        "binaryPropertyName",
			Type:        "string",
			Default:     "data",
			Placeholder: "e.g. data or documento",
			Description: "The name of the binary property in $binary to send (e.g. $binary.data).",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"respondWith": {"binary"}},
			},
		},
		{
			DisplayName: "Redirect URL",
			Name:        "redirectUrl",
			Type:        "string",
			Placeholder: "https://example.com/thank-you",
			Description: "The destination URL for HTTP redirection.",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"respondWith": {"redirect"}},
			},
		},
		{
			DisplayName: "Response Headers",
			Name:        "headers",
			Type:        "collection",
			Description: "Custom response headers to send back.",
			Properties: []NodeProperty{
				{
					DisplayName: "Name",
					Name:        "name",
					Type:        "string",
					Placeholder: "Content-Type",
				},
				{
					DisplayName: "Value",
					Name:        "value",
					Type:        "string",
					Placeholder: "application/json",
				},
			},
		},
	},
}

func RegisterRespondToWebhookNode(reg *NodeRegistry) {
	reg.Register(RespondToWebhookDescriptor, executors.RespondToWebhookExecutor)
}
