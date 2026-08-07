package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

var RespondToWebhookDescriptor = NodeDescriptor{
	Type:           "RESPOND_TO_WEBHOOK",
	DisplayName:    "Respond to Webhook",
	Description:    "Sends a custom HTTP response to the original webhook caller.",
	Icon:           "corner-up-left",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{}, // Não tem saídas, termina o fluxo
	Properties: []NodeProperty{
		{
			DisplayName: "Status Code",
			Name:        "statusCode",
			Type:        "number",
			Default:     float64(200),
			Description: "HTTP status code to return (e.g. 200, 404, 500).",
		},
		{
			DisplayName: "Response Body",
			Name:        "body",
			Type:        "json",
			Default:     `{ "message": "Success" }`,
			Description: "The JSON body to send back. Use {{ }} for variables.",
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
