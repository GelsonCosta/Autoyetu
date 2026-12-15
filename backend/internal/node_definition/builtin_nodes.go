package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

// RegisterBuiltinNodes registers all built-in node types into the given registry.
func RegisterBuiltinNodes(reg *NodeRegistry) {
	// ── Triggers ──────────────────────────────────────────────
	reg.Register(ManualTriggerDescriptor, executors.ManualTrigger)
	reg.Register(WebhookTriggerDescriptor, executors.WebhookTrigger)
	RegisterChatTrigger(reg)
	RegisterCalledByAgentTrigger(reg)
	reg.Register(PollingTriggerDescriptor, executors.PollingTrigger)
	reg.Register(CronTriggerDescriptor, executors.CronTrigger)

	// ── Core ──────────────────────────────────────────────────
	reg.Register(HTTPRequestDescriptor, executors.HTTPRequest)
	reg.Register(CallWorkflowDescriptor, executors.CallWorkflowExecutor)
	reg.Register(WaitNodeDescriptor, executors.WaitExecutor)
	RegisterRespondToWebhookNode(reg)

	// ── Data Transformation ───────────────────────────────────
	reg.Register(IfNodeDescriptor, executors.IfExecutor)
	reg.Register(SwitchNodeDescriptor, executors.SwitchExecutor)
	reg.Register(LoopNodeDescriptor, executors.LoopExecutor)
	reg.Register(LoopOverItemsNodeDescriptor, executors.LoopItemsExecutor)
	reg.Register(MergeNodeDescriptor, executors.MergeExecutor)
	reg.Register(EditFieldsNodeDescriptor, executors.EditFieldsExecutor)
	reg.Register(FilterNodeDescriptor, executors.FilterExecutor)
	reg.Register(AggregateNodeDescriptor, executors.AggregateExecutor)
	reg.Register(SortNodeDescriptor, executors.SortExecutor)
	reg.Register(LimitNodeDescriptor, executors.LimitExecutor)
	reg.Register(RemoveDuplicatesNodeDescriptor, executors.RemoveDuplicatesExecutor)
	reg.Register(DateTimeNodeDescriptor, executors.DateTimeExecutor)
	// ── Crypto & Signatures ───────────────────────────────────
	reg.Register(CryptoHashDescriptor, executors.CryptoHashExecutor)
	reg.Register(CryptoHMACDescriptor, executors.CryptoHMACExecutor)
	reg.Register(CryptoJWTSignDescriptor, executors.CryptoJWTSignExecutor)
	reg.Register(CryptoJWTVerifyDescriptor, executors.CryptoJWTVerifyExecutor)
	// ── XML ───────────────────────────────────────────────────
	reg.Register(XMLParseDescriptor, executors.XMLParseExecutor)
	reg.Register(XMLBuildDescriptor, executors.XMLBuildExecutor)
	// ── CSV ───────────────────────────────────────────────────
	reg.Register(CSVParseDescriptor, executors.CSVParseExecutor)
	reg.Register(CSVBuildDescriptor, executors.CSVBuildExecutor)
	// ── Excel ─────────────────────────────────────────────────
	reg.Register(XLSXReadDescriptor, executors.XLSXReadExecutor)
	reg.Register(XLSXBuildDescriptor, executors.XLSXBuildExecutor)
	// ── PDF ───────────────────────────────────────────────────
	reg.Register(PDFGenerateDescriptor, executors.PDFGenerateExecutor)
	// ── RSS ───────────────────────────────────────────────────
	reg.Register(RSSReadDescriptor, executors.RSSReadExecutor)
	reg.Register(RSSTriggerDescriptor, executors.RSSTriggerExecutor)
	// ── Transferência de ficheiros ────────────────────────────
	reg.Register(SFTPListDescriptor, executors.SFTPListExecutor)
	reg.Register(SFTPDownloadDescriptor, executors.SFTPDownloadExecutor)
	reg.Register(SFTPUploadDescriptor, executors.SFTPUploadExecutor)
	reg.Register(FTPListDescriptor, executors.FTPListExecutor)
	reg.Register(FTPDownloadDescriptor, executors.FTPDownloadExecutor)
	reg.Register(FTPUploadDescriptor, executors.FTPUploadExecutor)
	// ── Utilitários de fluxo ──────────────────────────────────
	reg.Register(NoOpDescriptor, executors.NoOpExecutor)
	reg.Register(StopAndErrorDescriptor, executors.StopAndErrorExecutor)
	reg.Register(SplitOutDescriptor, executors.SplitOutExecutor)
	// ── Code Node (Sandbox) ────────────────────────────────────
	RegisterCodeNode(reg)
	// ── Data Aggregation ──────────────────────────────────────
	RegisterCollectNode(reg)
	// ── Human Review ──────────────────────────────────────────
	reg.Register(WaitApprovalDescriptor, executors.WaitApprovalExecutor)

	// ── Coming Soon Integrations ──────────────────────────────
	reg.RegisterComingSoon(GoogleFormTriggerDescriptor)
}

// ─── MANUAL TRIGGER ───────────────────────────────────────────

var ManualTriggerDescriptor = NodeDescriptor{
	Type:           "MANUAL_TRIGGER",
	DisplayName:    "Manual Trigger",
	Description:    "Runs the flow on clicking a button. Good for getting started quickly.",
	Icon:           "mouse-pointer",
	Category:       "trigger",
	RootCategoryID: "core",
	IntegrationID:  "manual",
	GroupID:        "manual_trigger",
	Version:        1,
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Manual Trigger",
			Placeholder: "e.g. Start Here",
			Description: "Custom name for this trigger node",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "manualTrigger",
			Placeholder: "e.g. manualTrigger",
			Description: "Reference in context: {{manualTrigger.timestamp}}",
		},
	},
}

// ─── WEBHOOK TRIGGER ──────────────────────────────────────────

var WebhookTriggerDescriptor = NodeDescriptor{
	Type:           "WEBHOOK_TRIGGER",
	DisplayName:    "Webhook",
	Description:    "Runs the flow when a webhook is received (HTTP request with Auth & Respond options).",
	Icon:           "webhook",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "webhook_trigger",
	GroupID:        "webhook_trigger",
	Version:        4,
	IsTrigger:      true,
	TriggerType:    "webhook",
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Webhook Trigger",
			Placeholder: "e.g. Receive Order",
			Description: "Custom name for this webhook node",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "webhook",
			Placeholder: "e.g. webhook",
			Description: "Use this name to reference the webhook payload in other nodes: {{webhook.body}} or {{webhook.query}}",
		},
		{
			DisplayName: "HTTP Method",
			Name:        "httpMethod",
			Type:        "options",
			Default:     "POST",
			Description: "The HTTP method to listen for.",
			Group:       "setting",
			Options: []OptionValue{
				{Name: "POST", Value: "POST"},
				{Name: "GET", Value: "GET"},
				{Name: "PUT", Value: "PUT"},
				{Name: "DELETE", Value: "DELETE"},
				{Name: "PATCH", Value: "PATCH"},
				{Name: "HEAD", Value: "HEAD"},
				{Name: "ALL", Value: "ALL"},
			},
		},
		{
			DisplayName: "Webhook Path (Optional)",
			Name:        "webhookPath",
			Type:        "string",
			Placeholder: "e.g. my-custom-endpoint",
			Description: "Custom path for this webhook URL (e.g., /api/webhooks/{id}/my-custom-endpoint). If empty, the system uses the default URL.",
			Group:       "setting",
		},
		{
			DisplayName: "Authentication",
			Name:        "authentication",
			Type:        "options",
			Default:     "none",
			Description: "Require authentication for any service calling your webhook URL.",
			Group:       "setting",
			Options: []OptionValue{
				{Name: "None", Value: "none"},
				{Name: "Basic Auth", Value: "basicAuth"},
				{Name: "Header Auth", Value: "headerAuth"},
				{Name: "JWT Auth", Value: "jwtAuth"},
			},
		},
		{
			DisplayName: "Basic Auth User",
			Name:        "basicAuthUser",
			Type:        "string",
			Placeholder: "e.g. admin",
			Description: "Username required for HTTP Basic Authentication.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"authentication": {"basicAuth"}},
			},
		},
		{
			DisplayName: "Basic Auth Password",
			Name:        "basicAuthPassword",
			Type:        "string",
			Placeholder: "e.g. secretpassword",
			Description: "Password required for HTTP Basic Authentication.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"authentication": {"basicAuth"}},
			},
		},
		{
			DisplayName: "Header Name",
			Name:        "headerAuthName",
			Type:        "string",
			Default:     "X-API-Key",
			Placeholder: "e.g. X-API-Key, Authorization, or X-Telegram-Bot-Api-Secret-Token",
			Description: "Name of the HTTP header to check.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"authentication": {"headerAuth"}},
			},
		},
		{
			DisplayName: "Header Value",
			Name:        "headerAuthValue",
			Type:        "string",
			Placeholder: "e.g. your-secret-token",
			Description: "Expected secret value in the header.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"authentication": {"headerAuth"}},
			},
		},
		{
			DisplayName: "JWT Secret Key",
			Name:        "jwtSecret",
			Type:        "string",
			Placeholder: "e.g. your-256-bit-secret",
			Description: "Secret key used to verify the incoming Bearer JWT token.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"authentication": {"jwtAuth"}},
			},
		},
		{
			DisplayName: "Respond",
			Name:        "respondMode",
			Type:        "options",
			Default:     "immediately",
			Description: "When and how the webhook node responds to the caller.",
			Group:       "setting",
			Options: []OptionValue{
				{Name: "Immediately", Value: "immediately"},
				{Name: "When Last Node Finishes", Value: "lastNode"},
				{Name: "Using 'Respond to Webhook' Node", Value: "respondNode"},
				{Name: "Streaming (Server-Sent Events / LLM Tokens)", Value: "streaming"},
			},
		},
		{
			DisplayName: "Response Code",
			Name:        "responseCode",
			Type:        "number",
			Default:     200,
			Description: "HTTP status code to return.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"respondMode": {"immediately", "lastNode"}},
			},
		},
		{
			DisplayName: "Response Message",
			Name:        "responseData",
			Type:        "string",
			Default:     "Workflow got started",
			Description: "Message returned in the response payload when responding immediately.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"respondMode": {"immediately"}},
			},
		},
		{
			DisplayName: "Require Signature (HMAC)",
			Name:        "requireSignature",
			Type:        "boolean",
			Default:     false,
			Description: "If true, requests must include the X-Autoyetu-Signature header matching the workflow's Webhook Secret.",
			Group:       "setting",
		},
	},
}

// ─── POLLING TRIGGER ──────────────────────────────────────────

var PollingTriggerDescriptor = NodeDescriptor{
	Type:           "POLLING_TRIGGER",
	DisplayName:    "Polling Trigger",
	Description:    "Checks an API for new items on a schedule and triggers the workflow only for new data using Redis deduplication.",
	Icon:           "refresh-cw",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "polling",
	GroupID:        "polling",
	Version:        1,
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Credentials:    []CredentialRef{{Name: "httpAuth", Required: false}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Polling Trigger",
			Description: "Custom name for this trigger node",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "polling",
			Description: "Reference in context: {{polling.polling_items}} or {{polling.count}}",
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
			},
			Description: "HTTP method to poll the endpoint",
		},
		{
			DisplayName: "URL",
			Name:        "url",
			Type:        "string",
			Required:    true,
			Placeholder: "https://api.example.com/items",
			Description: "The API URL to poll for new items",
		},
		{
			DisplayName: "Items Path (JSONPath)",
			Name:        "itemsPath",
			Type:        "string",
			Required:    true,
			Default:     "@this",
			Placeholder: "data.items or @this",
			Description: "JSONPath to the array of items in the API response (e.g. 'data.items' or '@this' for root array).",
		},
		{
			DisplayName: "Unique ID Path",
			Name:        "idPath",
			Type:        "string",
			Required:    true,
			Default:     "id",
			Placeholder: "id",
			Description: "JSONPath (relative to item) for the unique identifier used for Redis deduplication.",
		},
		{
			DisplayName: "Credential",
			Name:        "credentialId",
			Type:        "credential",
			Required:    false,
			Description: "Select an API Key, Bearer Token, or OAuth2 credential for authentication",
		},
		{
			DisplayName: "Authentication Type",
			Name:        "authType",
			Type:        "options",
			Default:     "bearer",
			Options: []OptionValue{
				{Name: "Header (Bearer)", Value: "bearer"},
				{Name: "Query Parameter", Value: "query"},
				{Name: "Header (API Key)", Value: "header"},
				{Name: "Basic Auth", Value: "basic"},
			},
			Description: "How to attach the credential value to the request",
		},
		{
			DisplayName: "Poll Interval",
			Name:        "pollInterval",
			Type:        "options",
			Default:     "5m",
			Options: []OptionValue{
				{Name: "Every 1 Minute", Value: "1m"},
				{Name: "Every 5 Minutes", Value: "5m"},
				{Name: "Every 15 Minutes", Value: "15m"},
				{Name: "Every 1 Hour", Value: "1h"},
				{Name: "Custom Cron Expression", Value: "cron"},
			},
			Description: "How often the system will automatically poll this API for new data",
		},
		{
			DisplayName: "Cron Expression",
			Name:        "cronExpression",
			Type:        "string",
			Placeholder: "*/10 * * * *",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{
					"pollInterval": {"cron"},
				},
			},
			Description: "Standard 5-part cron expression (e.g. '*/10 * * * *' for every 10 minutes)",
		},
	},
}

// ─── CRON TRIGGER ──────────────────────────────────────────────

var CronTriggerDescriptor = NodeDescriptor{
	Type:           "CRON_TRIGGER",
	DisplayName:    "Schedule Trigger (Cron)",
	Description:    "Triggers the workflow automatically on a specified time interval or cron schedule.",
	Icon:           "clock",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "schedule",
	GroupID:        "schedule",
	Version:        1,
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Schedule Trigger",
			Description: "Custom name for this schedule trigger node",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "schedule",
			Description: "Reference in context: {{schedule.timestamp}}",
		},
		{
			DisplayName: "Trigger Interval",
			Name:        "interval",
			Type:        "options",
			Default:     "5m",
			Required:    true,
			Options: []OptionValue{
				{Name: "Every 1 Minute", Value: "1m"},
				{Name: "Every 5 Minutes", Value: "5m"},
				{Name: "Every 15 Minutes", Value: "15m"},
				{Name: "Every 1 Hour", Value: "1h"},
				{Name: "Every Day at Midnight", Value: "0 0 * * *"},
				{Name: "Custom Cron Expression", Value: "cron"},
			},
			Description: "Frequency at which this workflow will run automatically",
		},
		{
			DisplayName: "Cron Expression",
			Name:        "cronExpression",
			Type:        "string",
			Placeholder: "0 9 * * 1-5",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{
					"interval": {"cron"},
				},
			},
			Description: "Standard 5-part cron expression (e.g. '0 9 * * 1-5' for Mon-Fri at 9 AM)",
		},
	},
}

// ─── HTTP REQUEST ─────────────────────────────────────────────

var HTTPRequestDescriptor = NodeDescriptor{
	Type:           "HTTP_REQUEST",
	DisplayName:    "HTTP Request",
	Description:    "Makes an HTTP request to any URL. Supports headers, query parameters, body, auth, and advanced options.",
	Icon:           "globe",
	Category:       "action",
	RootCategoryID: "core",
	IntegrationID:  "http_request",
	GroupID:        "http_requests",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}, {Name: "error", Type: "main"}},
	Credentials:    []CredentialRef{{Name: "httpAuth", Required: false}},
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
				{Name: "Multipart / Form-Data", Value: "multipart"},
				{Name: "Binary File", Value: "binary"},
				{Name: "Raw / Custom", Value: "raw"},
			},
			Description: "The format of the request body",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendBody": {true}},
			},
		},
		{
			DisplayName: "Binary Property to Send",
			Name:        "binaryPropertyToSend",
			Type:        "string",
			Default:     "data",
			Placeholder: "e.g. data or invoice",
			Description: "The $binary property to send as the request body (e.g. data)",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendBody": {true}, "contentType": {"binary"}},
			},
		},
		{
			DisplayName: "Body",
			Name:        "body",
			Type:        "json",
			Description: "Request body content. Use {{variables}} for dynamic values.",
			Placeholder: `{"key": "value"}`,
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendBody": {true}, "contentType": {"json", "form-urlencoded", "raw"}},
			},
		},
		{
			DisplayName: "Credential",
			Name:        "credentialId",
			Type:        "string",
			Description: "Credential to use for authentication (adds Authorization header)",
		},
		{
			DisplayName: "Auth Type",
			Name:        "authType",
			Type:        "options",
			Default:     "bearer",
			Options: []OptionValue{
				{Name: "Bearer Token", Value: "bearer"},
				{Name: "Basic Auth", Value: "basic"},
				{Name: "Custom Header", Value: "header"},
			},
			Description: "How credentials are applied to the request header",
		},
		{
			DisplayName: "Pagination Strategy",
			Name:        "paginationStrategy",
			Type:        "options",
			Default:     "none",
			Options: []OptionValue{
				{Name: "None", Value: "none"},
				{Name: "Cursor / Next URL", Value: "cursor"},
				{Name: "Page Number", Value: "page"},
				{Name: "Offset", Value: "offset"},
			},
			Description: "Automatically fetch multiple pages of results",
		},
		{
			DisplayName: "Next Page Token / Path",
			Name:        "tokenPath",
			Type:        "string",
			Placeholder: "next_cursor (or meta.next_url)",
			Description: "JSON path to extract next page cursor or URL from response body",
			DisplayOptions: &DisplayRule{
				Hide: map[string][]any{"paginationStrategy": {"none"}},
			},
		},
		{
			DisplayName: "Max Pages",
			Name:        "maxPages",
			Type:        "number",
			Default:     float64(5),
			Description: "Maximum number of pages to fetch automatically (max 100)",
			DisplayOptions: &DisplayRule{
				Hide: map[string][]any{"paginationStrategy": {"none"}},
			},
		},
		{
			DisplayName: "Timeout (ms)",
			Name:        "timeout",
			Type:        "number",
			Default:     float64(30000),
			Description: "Maximum time to wait for a response in milliseconds",
			Group:       "setting",
		},
		{
			DisplayName: "Follow Redirects",
			Name:        "followRedirects",
			Type:        "boolean",
			Default:     true,
			Description: "Whether to automatically follow HTTP redirects",
			Group:       "setting",
		},
		{
			DisplayName: "Max Redirects",
			Name:        "maxRedirects",
			Type:        "number",
			Default:     float64(5),
			Description: "Maximum number of redirects to follow",
			Group:       "setting",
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
			Group:       "setting",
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
				{Name: "File / Binary ($binary)", Value: "binary"},
			},
			Description: "How to parse the response body. Selecting 'File / Binary' streams the response directly to storage without RAM overhead.",
			Group:       "setting",
		},
		{
			DisplayName: "Binary Output Property",
			Name:        "binaryPropertyName",
			Type:        "string",
			Default:     "data",
			Placeholder: "e.g. data or invoice",
			Description: "The property under $binary where the file metadata will be placed (accessible as {{node.$binary.data}})",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"responseFormat": {"binary"}},
			},
		},
		{
			DisplayName: "Include Response Headers",
			Name:        "includeHeaders",
			Type:        "boolean",
			Default:     false,
			Description: "Include the response headers in the output data",
			Group:       "setting",
		},
		{
			DisplayName: "Continue on Fail",
			Name:        "continueOnFail",
			Type:        "boolean",
			Default:     false,
			Description: "Continue the workflow through the main port even if this request fails",
			Group:       "setting",
		},
		{
			DisplayName: "Retry on Fail",
			Name:        "retryOnFail",
			Type:        "boolean",
			Default:     false,
			Description: "Retry the request even if the method is non-idempotent (POST, PUT, etc.)",
			Group:       "setting",
		},
		{
			DisplayName: "Max Tries",
			Name:        "maxTries",
			Type:        "number",
			Default:     float64(3),
			Description: "Maximum number of attempts for this node",
			Group:       "setting",
		},
		{
			DisplayName: "Retry Interval (ms)",
			Name:        "retryIntervalMs",
			Type:        "number",
			Default:     float64(1000),
			Description: "Initial wait time between retries in milliseconds (backoff multiplier is 2x)",
			Group:       "setting",
		},
		{
			DisplayName: "Cleaned Output",
			Name:        "cleanedOutput",
			Type:        "boolean",
			Default:     true,
			Description: "Simplify output visualization by stripping internal system keys and unpacking responses. Turn off for debugging.",
			Group:       "setting",
		},
	},
}

// ─── FLOW NODES (Data Transformation) ────────────────────────

var IfNodeDescriptor = NodeDescriptor{
	Type:           "IF",
	DisplayName:    "If / Else",
	Description:    "Branches the workflow based on a condition.",
	Icon:           "git-branch",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        2, // Incrementado
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "true", Type: "main"}, {Name: "false", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Mode",
			Name:        "mode",
			Type:        "options",
			Default:     "expression",
			Options: []OptionValue{
				{Name: "Expression (Go Template / Expr)", Value: "expression"},
				{Name: "Rules", Value: "rules"},
			},
		},
		{
			DisplayName: "Condition Expression",
			Name:        "condition",
			Type:        "string",
			Description: "Example: `items[0].age > 18 and items[0].active == true`",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"mode": {"expression"}},
			},
		},
		{
			DisplayName: "Rules",
			Name:        "rules",
			Type:        "collection",
			Description: "Define rules to evaluate. All rules must pass (AND logic).",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"mode": {"rules"}},
			},
			TypeOptions: map[string]any{
				"multipleValues": true,
			},
			// AQUI ESTÁ A ESTRUTURA INTERNA DE CADA REGRA:
			Properties: []NodeProperty{
				{
					DisplayName: "Field Path",
					Name:        "field",
					Type:        "string",
					Placeholder: "e.g. items.0.age",
					Required:    true,
				},
				{
					DisplayName: "Operator",
					Name:        "operator",
					Type:        "options",
					Default:     "eq",
					Options: []OptionValue{
						{Name: "Equal", Value: "eq"},
						{Name: "Not Equal", Value: "ne"},
						{Name: "Greater Than", Value: "gt"},
						{Name: "Less Than", Value: "lt"},
						{Name: "Greater or Equal", Value: "gte"},
						{Name: "Less or Equal", Value: "lte"},
						{Name: "Contains", Value: "contains"},
						{Name: "Starts With", Value: "startsWith"},
						{Name: "Is Empty", Value: "isEmpty"},
						{Name: "Is Not Empty", Value: "isNotEmpty"},
					},
				},
				{
					DisplayName: "Value",
					Name:        "value",
					Type:        "string",
					Placeholder: "e.g. 100 or active",
				},
			},
		},
	},
}

var SwitchNodeDescriptor = NodeDescriptor{
	Type:           "SWITCH",
	DisplayName:    "Switch",
	Description:    "Routes the workflow into one of many branches based on a value.",
	Icon:           "git-commit",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        3, // Incrementado
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	// O frontend deve ignorar este array estático se a flag "hasDynamicOutputs" estiver ativa
	Outputs: []PortDef{
		{Name: "default", Type: "main"},
	},
	// Nova flag mágica para o frontend
	Defaults: map[string]any{
		"hasDynamicOutputs": true,
	},
	Properties: []NodeProperty{
		{
			DisplayName: "Switch Value",
			Name:        "switchValue",
			Type:        "string",
			Description: "The value to evaluate (e.g. items.0.status or {{ myApi.data.type }})",
		},
		{
			DisplayName: "Cases",
			Name:        "cases",
			Type:        "collection",
			Default:     []any{map[string]any{"value": "option1"}},
			Description: "Add as many cases as you need. Each case generates a new output port.",
			TypeOptions: map[string]any{
				"multipleValues": true,
			},
			Properties: []NodeProperty{
				{
					DisplayName: "Value to Match",
					Name:        "value",
					Type:        "string",
					Placeholder: "e.g. pending",
					Required:    true,
				},
			},
		},
	},
}

var LoopNodeDescriptor = NodeDescriptor{
	Type:           "LOOP",
	DisplayName:    "Loop Over Items",
	Description:    "Executes a branch for each item in an array.",
	Icon:           "repeat",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "loop", Type: "main"}, {Name: "done", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "inputPath",
			Type:        "string",
			Placeholder: "$.myApi.httpResponse.data.items",
			Description: "JSONPath to the array in the context",
		},
		{
			DisplayName: "Max Iterations",
			Name:        "maxIterations",
			Type:        "number",
			Default:     float64(1000),
			Description: "Maximum number of items to process. Protects against excessively large arrays.",
		},
	},
}

var LoopOverItemsNodeDescriptor = NodeDescriptor{
	Type:           "LOOP_OVER_ITEMS",
	DisplayName:    "Loop / Chunk Over Items (Batches)",
	Description:    "Slices massive arrays into chunks or batches with delay and batch control to prevent memory spikes and rate limits.",
	Icon:           "boxes",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "loop", Type: "main"}, {Name: "done", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "inputPath",
			Type:        "string",
			Default:     "items",
			Placeholder: "items ou $.myApi.data.records",
			Description: "Context path to the array to split into batches.",
		},
		{
			DisplayName: "Chunk Size (Batch)",
			Name:        "chunkSize",
			Type:        "number",
			Default:     float64(50),
			Description: "Number of items per batch/chunk (default: 50).",
		},
		{
			DisplayName: "Delay Between Batches (ms)",
			Name:        "delayBetweenBatchesMs",
			Type:        "number",
			Default:     float64(0),
			Description: "Delay in milliseconds to pause between batch executions (e.g. 500ms to respect API rate limits).",
		},
		{
			DisplayName: "Max Batches",
			Name:        "maxBatches",
			Type:        "number",
			Default:     float64(1000),
			Description: "Maximum number of batches allowed to prevent runaway loops.",
		},
	},
}

var MergeNodeDescriptor = NodeDescriptor{
	Type:           "MERGE",
	DisplayName:    "Merge",
	Description:    "Waits for multiple branches to complete and merges their outputs.",
	Icon:           "git-pull-request",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_combine",
	GroupID:        "combine_actions",
	Version:        1,
	Inputs: []PortDef{
		{Name: "input_0", Type: "main"},
		{Name: "input_1", Type: "main"},
	},
	Outputs: []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Combination Strategy",
			Name:        "combinationStrategy",
			Type:        "options",
			Default:     "append",
			Options: []OptionValue{
				{Name: "Append (Array)", Value: "append"},
				{Name: "Merge (Object)", Value: "merge"},
				{Name: "Keep First", Value: "first"},
			},
		},
	},
}

var EditFieldsNodeDescriptor = NodeDescriptor{
	Type:           "EDIT_FIELDS",
	DisplayName:    "Edit Fields (Set)",
	Description:    "Modify, add, or set property fields on an array of items in the context.",
	Icon:           "edit-3",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_items",
	GroupID:        "items_actions",
	Version:        3, // Incrementado
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
			Placeholder: "e.g. items or users.list",
			Description: "JSONPath to the array of items you want to edit.",
		},
		{
			DisplayName: "Fields to Set",
			Name:        "fields",
			Type:        "collection",
			Default:     []any{}, // Diz ao frontend para iniciar vazio
			Description: "Fields to add or modify in each item of the array.",
			// TypeOptions avisa o frontend que pode adicionar múltiplas linhas
			TypeOptions: map[string]any{
				"multipleValues": true,
			},
			Properties: []NodeProperty{
				{
					DisplayName: "Name",
					Name:        "name",
					Type:        "string",
					Placeholder: "e.g. status",
					Required:    true,
				},
				{
					DisplayName: "Value",
					Name:        "value",
					Type:        "string",
					Placeholder: "e.g. active or {{ $json.name }}",
					Description: "The value to assign.",
				},
			},
		},
	},
}

var FilterNodeDescriptor = NodeDescriptor{
	Type:           "FILTER",
	DisplayName:    "Filter",
	Description:    "Splits the items at a path in two arrays: the ones that pass the condition stay at the path, the ones that don't go to a sibling '_discarded' array.",
	Icon:           "filter",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_items",
	GroupID:        "items_actions",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	// Uma porta só: os dois conjuntos viajam no mesmo contexto (ver FilterExecutor). As portas
	// "kept"/"discarded" anteriores não eram exprimíveis — o motor tem um contexto por execução,
	// partilhado por todas as portas ativas, e não um payload por porta.
	Outputs: []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array to Filter",
			Name:        "arrayPath",
			Type:        "string",
			Default:     "items",
			Description: "Path to the array in the context to filter (e.g. 'items' or 'myApi.httpResponse.data.users'). Defaults to 'items'.",
			Placeholder: "items",
		},
		{
			DisplayName: "Mode",
			Name:        "mode",
			Type:        "options",
			Default:     "expression",
			Options: []OptionValue{
				{Name: "Expression (Go Template / Expr)", Value: "expression"},
				{Name: "Rules", Value: "rules"},
			},
		},
		{
			DisplayName: "Condition",
			Name:        "condition",
			Type:        "string",
			Description: "Expression evaluating to boolean. Use 'item' for the current element (e.g. `item.active == true`). An element the expression cannot evaluate counts as not passing.",
			// "hide" e não "show": um nó gravado sem o campo "mode" não pode perder o campo
			// da condição — só o modo "rules", escrito de propósito, é que o esconde.
			DisplayOptions: &DisplayRule{
				Hide: map[string][]any{"mode": {"rules"}},
			},
		},
		{
			DisplayName: "Rules",
			Name:        "rules",
			Type:        "collection",
			Description: "Rules evaluated against each element. All rules must pass (AND logic).",
			DisplayOptions: &DisplayRule{
				Hide: map[string][]any{"mode": {"expression"}},
			},
			TypeOptions: map[string]any{
				"multipleValues": true,
			},
			Properties: []NodeProperty{
				{
					DisplayName: "Field Path",
					Name:        "field",
					Type:        "string",
					Description: "Path to the field inside each element (e.g. 'age' or 'address.city').",
					Placeholder: "e.g. age",
					Required:    true,
				},
				{
					DisplayName: "Operator",
					Name:        "operator",
					Type:        "options",
					Default:     "eq",
					Options: []OptionValue{
						{Name: "Equal", Value: "eq"},
						{Name: "Not Equal", Value: "ne"},
						{Name: "Greater Than", Value: "gt"},
						{Name: "Less Than", Value: "lt"},
						{Name: "Greater or Equal", Value: "gte"},
						{Name: "Less or Equal", Value: "lte"},
						{Name: "Contains", Value: "contains"},
						{Name: "Starts With", Value: "startsWith"},
						{Name: "Is Empty", Value: "isEmpty"},
						{Name: "Is Not Empty", Value: "isNotEmpty"},
					},
				},
				{
					DisplayName: "Value",
					Name:        "value",
					Type:        "string",
					Placeholder: "e.g. 100 or active",
				},
			},
		},
		{
			DisplayName: "Rejected Items Path",
			Name:        "discardedPath",
			Type:        "string",
			Description: "Where to put the elements that did not pass. Defaults to the filtered path with a '_discarded' suffix (e.g. 'items' becomes 'items_discarded').",
			Placeholder: "items_discarded",
		},
	},
}
var AggregateNodeDescriptor = NodeDescriptor{
	Type:           "AGGREGATE",
	DisplayName:    "Aggregate",
	Description:    "Combines items from a context array into a list or computes math operations.",
	Icon:           "layers",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_combine",
	GroupID:        "combine_actions",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
		},
		{
			DisplayName: "Variable Name (Output)",
			Name:        "variableName",
			Type:        "string",
			Default:     "aggregateResult",
			Description: "Name to save the result in the context (e.g. {{aggregateResult.value}})",
		},
		{
			DisplayName: "Operation",
			Name:        "operation",
			Type:        "options",
			Default:     "aggregateAllItemData",
			Options: []OptionValue{
				{Name: "Aggregate All Items to List", Value: "aggregateAllItemData"},
				{Name: "Count", Value: "count"},
				{Name: "Sum", Value: "sum"},
				{Name: "Average", Value: "average"},
				{Name: "Min", Value: "min"},
				{Name: "Max", Value: "max"},
			},
		},
		{
			DisplayName: "Field to Aggregate",
			Name:        "fieldToAggregate",
			Type:        "string",
			Placeholder: "e.g. amount (used for sum, average, etc.)",
		},
	},
}

var SortNodeDescriptor = NodeDescriptor{
	Type:           "SORT",
	DisplayName:    "Sort",
	Description:    "Sorts an array of items in the context based on a target property.",
	Icon:           "arrow-down-up",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_ops",
	GroupID:        "ops_actions",
	Version:        2, // Incrementado
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
			Placeholder: "e.g. items or myApi.httpResponse.data.users",
			Description: "JSONPath to the array in the context to be sorted.",
		},
		{
			DisplayName: "Sort Field",
			Name:        "sortField",
			Type:        "string",
			Required:    true,
			Placeholder: "e.g. createdAt",
		},
		{
			DisplayName: "Order",
			Name:        "order",
			Type:        "options",
			Default:     "ascending",
			Options: []OptionValue{
				{Name: "Ascending (A-Z, 0-9)", Value: "ascending"},
				{Name: "Descending (Z-A, 9-0)", Value: "descending"},
			},
		},
	},
}

var LimitNodeDescriptor = NodeDescriptor{
	Type:           "LIMIT",
	DisplayName:    "Limit",
	Description:    "Restricts the number of items in a specific context array.",
	Icon:           "minimize-2",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_items",
	GroupID:        "items_actions",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
			Placeholder: "e.g. items or users.list",
		},
		{
			DisplayName: "Max Items",
			Name:        "maxItems",
			Type:        "number",
			Default:     float64(10),
		},
		{
			DisplayName: "Keep Items",
			Name:        "keep",
			Type:        "options",
			Default:     "first",
			Options: []OptionValue{
				{Name: "First N Items", Value: "first"},
				{Name: "Last N Items", Value: "last"},
			},
		},
	},
}

var RemoveDuplicatesNodeDescriptor = NodeDescriptor{
	Type:           "REMOVE_DUPLICATES",
	DisplayName:    "Remove Duplicates",
	Description:    "Removes duplicate items from a specific context array.",
	Icon:           "copy-slash",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_items",
	GroupID:        "items_actions",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
		},
		{
			DisplayName: "Key Field to Compare",
			Name:        "field",
			Type:        "string",
			Placeholder: "e.g. email (leave empty for full object comparison)",
		},
	},
}

var DateTimeNodeDescriptor = NodeDescriptor{
	Type:           "DATE_TIME",
	DisplayName:    "Date & Time",
	Description:    "Formats, adds/subtracts durations, or calculates date values.",
	Icon:           "calendar",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_ops",
	GroupID:        "ops_actions",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "dateTime",
			Description: "Name to store the result in the context (e.g. use {{dateTime.formattedDate}} in next nodes).",
		},
		{
			DisplayName: "Action",
			Name:        "action",
			Type:        "options",
			Default:     "getCurrentDate",
			Options: []OptionValue{
				{Name: "Get Current Date", Value: "getCurrentDate"},
				{Name: "Format Date", Value: "formatDate"},
				{Name: "Add Duration to Date", Value: "addToDate"},
				{Name: "Subtract Duration from Date", Value: "subtractFromDate"},
			},
		},
		{
			DisplayName: "Date String / Expression",
			Name:        "date",
			Type:        "string",
			Placeholder: "e.g. {{ .prev.createdAt }}",
			Description: "The date to operate on. If empty, uses the current date.",
		},
		{
			DisplayName: "Format",
			Name:        "format",
			Type:        "string",
			Default:     "2006-01-02 15:04:05",
			Description: "Go time format layout (e.g. 2006-01-02 15:04:05).",
		},
		{
			DisplayName: "Magnitude",
			Name:        "magnitude",
			Type:        "number",
			Default:     float64(1),
			Description: "The amount to add or subtract.",
		},
		{
			DisplayName: "Time Unit",
			Name:        "timeUnit",
			Type:        "options",
			Default:     "hours",
			Options: []OptionValue{
				{Name: "Seconds", Value: "seconds"},
				{Name: "Minutes", Value: "minutes"},
				{Name: "Hours", Value: "hours"},
				{Name: "Days", Value: "days"},
				{Name: "Months", Value: "months"},
				{Name: "Years", Value: "years"},
			},
		},
	},
}

// ─── HUMAN REVIEW NODE ───────────────────────────────────────

var WaitApprovalDescriptor = NodeDescriptor{
	Type:           "WAIT_APPROVAL",
	DisplayName:    "Wait for Approval",
	Description:    "Pauses the workflow until manually approved via API.",
	Icon:           "pause-circle",
	Category:       "flow",
	RootCategoryID: "human_review",
	IntegrationID:  "approvals",
	GroupID:        "approval_actions",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Wait for Approval",
			Placeholder: "e.g. Aprovar Pagamento",
			Description: "Pauses the workflow. Use POST /api/executions/:id/resume to continue.",
		},
	},
}

// ─── CORE SUBROUTINES ────────────────────────────────────────

var CallWorkflowDescriptor = NodeDescriptor{
	Type:           "CALL_WORKFLOW",
	DisplayName:    "Call Workflow",
	Description:    "Executes another workflow asynchronously and returns its output.",
	Icon:           "workflow",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_subroutines",
	GroupID:        "subroutines",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}, {Name: "error", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Call Workflow",
			Placeholder: "e.g. Validar User",
			Description: "Pauses this workflow and executes the target workflow. Resumes automatically when the child finishes.",
		},
		{
			DisplayName: "Target Workflow ID",
			Name:        "workflowId",
			Type:        "string",
			Required:    true,
			Placeholder: "UUID do workflow a chamar",
			Description: "The ID of the workflow to execute.",
		},
	},
}

// ─── WAIT DELAY NODE ─────────────────────────────────────────

var WaitNodeDescriptor = NodeDescriptor{
	Type:           "WAIT",
	DisplayName:    "Wait / Delay",
	Description:    "Pauses the workflow execution for a specified duration or until a target date/time.",
	Icon:           "clock",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_delays",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Wait",
			Description: "Custom name for this wait node",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "wait",
			Description: "Reference in context: {{wait.waited_seconds}}",
		},
		{
			DisplayName: "Wait Mode",
			Name:        "mode",
			Type:        "options",
			Default:     "duration",
			Required:    true,
			Options: []OptionValue{
				{Name: "Delay for a Duration (Relative)", Value: "duration"},
				{Name: "Wait Until Specific Date/Time (Absolute)", Value: "untilDate"},
			},
			Description: "Choose whether to wait for a fixed duration or until a specific date",
		},
		{
			DisplayName: "Amount",
			Name:        "amount",
			Type:        "number",
			Default:     float64(5),
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{
					"mode": {"duration"},
				},
			},
			Description: "Number of units to wait (e.g. 5, 10, or template {{input.delay}})",
		},
		{
			DisplayName: "Unit",
			Name:        "unit",
			Type:        "options",
			Default:     "seconds",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{
					"mode": {"duration"},
				},
			},
			Options: []OptionValue{
				{Name: "Seconds", Value: "seconds"},
				{Name: "Minutes", Value: "minutes"},
				{Name: "Hours", Value: "hours"},
				{Name: "Days", Value: "days"},
			},
			Description: "Time unit for duration delay",
		},
		{
			DisplayName: "Target Date / Time",
			Name:        "targetDate",
			Type:        "string",
			Placeholder: "2026-08-01T09:00:00Z or {{input.targetDate}}",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{
					"mode": {"untilDate"},
				},
			},
			Description: "ISO 8601 Timestamp or template variable until which to wait",
		},
	},
}

// ─── COMING SOON NODES ────────────────────────────────────────

var GoogleFormTriggerDescriptor = NodeDescriptor{
	Type:           "GOOGLE_FORM_TRIGGER",
	DisplayName:    "Form Submitted",
	Description:    "Runs the flow when a Google Form is submitted",
	Icon:           "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-forms/default.svg",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "google_forms",

	GroupID:    "google_forms_triggers",
	Version:    1,
	Inputs:     []PortDef{},
	Outputs:    []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{},
	ComingSoon: true,
}
