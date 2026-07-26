package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

// RegisterBuiltinNodes registers all built-in node types into the given registry.
func RegisterBuiltinNodes(reg *NodeRegistry) {
	// ── Triggers ──────────────────────────────────────────────
	reg.Register(ManualTriggerDescriptor, executors.ManualTrigger)
	reg.Register(WebhookTriggerDescriptor, executors.WebhookTrigger)

	// ── Actions ───────────────────────────────────────────────
	reg.Register(HTTPRequestDescriptor, executors.HTTPRequest)

	// ── Coming Soon ───────────────────────────────────────────
	reg.RegisterComingSoon(GeminiDescriptor)
	reg.RegisterComingSoon(DiscordDescriptor)
	reg.RegisterComingSoon(SlackDescriptor)
	reg.RegisterComingSoon(GoogleFormTriggerDescriptor)
}

// ─── MANUAL TRIGGER ───────────────────────────────────────────

var ManualTriggerDescriptor = NodeDescriptor{
	Type:        "MANUAL_TRIGGER",
	DisplayName: "Manual Trigger",
	Description: "Runs the flow on clicking a button. Good for getting started quickly.",
	Icon:        "mouse-pointer",
	Category:    "trigger",
	Version:     1,
	Inputs:      []PortDef{},
	Outputs:     []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Manual Trigger",
			Placeholder: "e.g. Start Here",
			Description: "Custom name for this trigger node",
		},
	},
}

// ─── WEBHOOK TRIGGER ──────────────────────────────────────────

var WebhookTriggerDescriptor = NodeDescriptor{
	Type:        "WEBHOOK_TRIGGER",
	DisplayName: "Webhook",
	Description: "Runs the flow when a webhook is received (POST request).",
	Icon:        "webhook",
	Category:    "trigger",
	Version:     1,
	Inputs:      []PortDef{},
	Outputs:     []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Webhook Trigger",
			Placeholder: "e.g. Receive Order",
			Description: "Custom name for this webhook node",
		},
	},
}

// ─── HTTP REQUEST ─────────────────────────────────────────────

var HTTPRequestDescriptor = NodeDescriptor{
	Type:        "HTTP_REQUEST",
	DisplayName: "HTTP Request",
	Description: "Makes an HTTP request to any URL. Supports headers, query parameters, body, auth, and advanced options.",
	Icon:        "globe",
	Category:    "action",
	Version:     1,
	Inputs:      []PortDef{{Name: "main", Type: "main"}},
	Outputs:     []PortDef{{Name: "main", Type: "main"}},
	Credentials: []CredentialRef{{Name: "httpAuth", Required: false}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Placeholder: "e.g. Fetch User Data",
			Description: "Custom name for this node to identify it in execution logs",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "httpRequest",
			Placeholder: "myApiCall",
			Description: "Use this name to reference the result in other nodes: {{variableName.httpResponse.data}}",
		},
		{
			DisplayName: "Method",
			Name:        "method",
			Type:        "options",
			Default:     "GET",
			Required:    true,
			Options: []OptionValue{
				{Name: "GET", Value: "GET"},
				{Name: "POST", Value: "POST"},
				{Name: "PUT", Value: "PUT"},
				{Name: "PATCH", Value: "PATCH"},
				{Name: "DELETE", Value: "DELETE"},
				{Name: "HEAD", Value: "HEAD"},
				{Name: "OPTIONS", Value: "OPTIONS"},
			},
			Description: "The HTTP method to use for this request",
		},
		{
			DisplayName: "URL",
			Name:        "url",
			Type:        "string",
			Required:    true,
			Placeholder: "https://api.example.com/endpoint",
			Description: "The URL to send the request to. Use {{variables}} for dynamic values.",
		},
		// ── Send Headers ──
		{
			DisplayName: "Send Headers",
			Name:        "sendHeaders",
			Type:        "boolean",
			Default:     false,
			Description: "Whether to include custom headers in the request",
		},
		{
			DisplayName: "Headers",
			Name:        "headers",
			Type:        "keyValuePairs",
			Description: "Custom headers to include in the request",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendHeaders": {true}},
			},
		},
		// ── Send Query Parameters ──
		{
			DisplayName: "Send Query Parameters",
			Name:        "sendQueryParams",
			Type:        "boolean",
			Default:     false,
			Description: "Whether to include query parameters in the URL",
		},
		{
			DisplayName: "Query Parameters",
			Name:        "queryParams",
			Type:        "keyValuePairs",
			Description: "Query parameters to append to the URL",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendQueryParams": {true}},
			},
		},
		// ── Send Body ──
		{
			DisplayName: "Send Body",
			Name:        "sendBody",
			Type:        "boolean",
			Default:     false,
			Description: "Whether to include a body in the request",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"method": {"POST", "PUT", "PATCH"}},
			},
		},
		{
			DisplayName: "Content Type",
			Name:        "contentType",
			Type:        "options",
			Default:     "json",
			Options: []OptionValue{
				{Name: "JSON", Value: "json"},
				{Name: "Form URL-encoded", Value: "form-urlencoded"},
				{Name: "Raw / Custom", Value: "raw"},
			},
			Description: "The format of the request body",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendBody": {true}},
			},
		},
		{
			DisplayName: "Body",
			Name:        "body",
			Type:        "json",
			Description: "Request body content. Use {{variables}} for dynamic values.",
			Placeholder: `{"key": "value"}`,
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendBody": {true}},
			},
		},
		// ── Credential ──
		{
			DisplayName: "Credential",
			Name:        "credentialId",
			Type:        "string",
			Description: "Credential to use for authentication (adds Authorization header)",
		},
		// ── Advanced Options (Collection) ──
		{
			DisplayName: "Options",
			Name:        "options",
			Type:        "collection",
			Description: "Advanced request options",
			Properties: []NodeProperty{
				{
					DisplayName: "Timeout (ms)",
					Name:        "timeout",
					Type:        "number",
					Default:     float64(30000),
					Description: "Maximum time to wait for a response in milliseconds",
				},
				{
					DisplayName: "Follow Redirects",
					Name:        "followRedirects",
					Type:        "boolean",
					Default:     true,
					Description: "Whether to automatically follow HTTP redirects",
				},
				{
					DisplayName: "Max Redirects",
					Name:        "maxRedirects",
					Type:        "number",
					Default:     float64(5),
					Description: "Maximum number of redirects to follow",
					DisplayOptions: &DisplayRule{
						Show: map[string][]any{"followRedirects": {true}},
					},
				},
				{
					DisplayName: "Ignore SSL Errors",
					Name:        "ignoreSslErrors",
					Type:        "boolean",
					Default:     false,
					Description: "Allow connections to servers with invalid SSL certificates",
				},
				{
					DisplayName: "Response Format",
					Name:        "responseFormat",
					Type:        "options",
					Default:     "autodetect",
					Options: []OptionValue{
						{Name: "Auto-detect", Value: "autodetect"},
						{Name: "JSON", Value: "json"},
						{Name: "Text", Value: "text"},
					},
					Description: "How to parse the response body",
				},
				{
					DisplayName: "Include Response Headers",
					Name:        "includeHeaders",
					Type:        "boolean",
					Default:     false,
					Description: "Include the response headers in the output data",
				},
				{
					DisplayName: "Continue on Fail",
					Name:        "continueOnFail",
					Type:        "boolean",
					Default:     false,
					Description: "Continue the workflow even if this request fails",
				},
			},
		},
	},
}

// ─── COMING SOON NODES ────────────────────────────────────────

var GeminiDescriptor = NodeDescriptor{
	Type:        "GEMINI",
	DisplayName: "Gemini",
	Description: "Uses Google Gemini to generate text",
	Icon:        "/logos/gemini.svg",
	Category:    "action",
	Version:     1,
	Inputs:      []PortDef{{Name: "main", Type: "main"}},
	Outputs:     []PortDef{{Name: "main", Type: "main"}},
	Properties:  []NodeProperty{},
	ComingSoon:  true,
}

var DiscordDescriptor = NodeDescriptor{
	Type:        "DISCORD",
	DisplayName: "Discord",
	Description: "Send a message to Discord",
	Icon:        "/logos/discord.svg",
	Category:    "action",
	Version:     1,
	Inputs:      []PortDef{{Name: "main", Type: "main"}},
	Outputs:     []PortDef{{Name: "main", Type: "main"}},
	Properties:  []NodeProperty{},
	ComingSoon:  true,
}

var SlackDescriptor = NodeDescriptor{
	Type:        "SLACK",
	DisplayName: "Slack",
	Description: "Send a message to Slack",
	Icon:        "/logos/slack.svg",
	Category:    "action",
	Version:     1,
	Inputs:      []PortDef{{Name: "main", Type: "main"}},
	Outputs:     []PortDef{{Name: "main", Type: "main"}},
	Properties:  []NodeProperty{},
	ComingSoon:  true,
}

var GoogleFormTriggerDescriptor = NodeDescriptor{
	Type:        "GOOGLE_FORM_TRIGGER",
	DisplayName: "Google Form",
	Description: "Runs the flow when a Google Form is submitted",
	Icon:        "/logos/googleform.svg",
	Category:    "trigger",
	Version:     1,
	Inputs:      []PortDef{},
	Outputs:     []PortDef{{Name: "main", Type: "main"}},
	Properties:  []NodeProperty{},
	ComingSoon:  true,
}
