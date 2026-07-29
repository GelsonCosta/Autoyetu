package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

// RegisterBuiltinNodes registers all built-in node types into the given registry.
func RegisterBuiltinNodes(reg *NodeRegistry) {
    // ── Triggers ──────────────────────────────────────────────
    reg.Register(ManualTriggerDescriptor, executors.ManualTrigger)
    reg.Register(WebhookTriggerDescriptor, executors.WebhookTrigger)
    reg.Register(PollingTriggerDescriptor, executors.PollingTrigger)
    reg.Register(CronTriggerDescriptor, executors.CronTrigger)

    // ── Actions ───────────────────────────────────────────────
    reg.Register(HTTPRequestDescriptor, executors.HTTPRequest)

    // ── Flow ──────────────────────────────────────────────────
    reg.Register(IfNodeDescriptor, executors.IfExecutor)
    reg.Register(SwitchNodeDescriptor, executors.SwitchExecutor)
    reg.Register(LoopNodeDescriptor, executors.LoopExecutor)
    reg.Register(SplitNodeDescriptor, executors.SplitExecutor)
    reg.Register(MergeNodeDescriptor, executors.MergeExecutor)
    reg.Register(WaitApprovalDescriptor, executors.WaitApprovalExecutor)
    reg.Register(CallWorkflowDescriptor, executors.CallWorkflowExecutor)
    reg.Register(WaitNodeDescriptor, executors.WaitExecutor)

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

// ─── POLLING TRIGGER ──────────────────────────────────────────

var PollingTriggerDescriptor = NodeDescriptor{
    Type:        "POLLING_TRIGGER",
    DisplayName: "Polling Trigger",
    Description: "Checks an API for new items on a schedule and triggers the workflow only for new data using Redis deduplication.",
    Icon:        "refresh-cw",
    Category:    "trigger",
    Version:     1,
    Inputs:      []PortDef{},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
    Credentials: []CredentialRef{{Name: "httpAuth", Required: false}},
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
    Type:        "CRON_TRIGGER",
    DisplayName: "Schedule Trigger (Cron)",
    Description: "Triggers the workflow automatically on a specified time interval or cron schedule.",
    Icon:        "clock",
    Category:    "trigger",
    Version:     1,
    Inputs:      []PortDef{},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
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
    Type:        "HTTP_REQUEST",
    DisplayName: "HTTP Request",
    Description: "Makes an HTTP request to any URL. Supports headers, query parameters, body, auth, and advanced options.",
    Icon:        "globe",
    Category:    "action",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}, {Name: "error", Type: "main"}},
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
        // ── Settings (execution behavior) ────────────────────────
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
            },
            Description: "How to parse the response body",
            Group:       "setting",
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
    },
}

// ─── FLOW NODES ───────────────────────────────────────────────

var IfNodeDescriptor = NodeDescriptor{
    Type:        "IF",
    DisplayName: "If / Else",
    Description: "Branches the workflow based on a condition.",
    Icon:        "git-branch",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "true", Type: "main"}, {Name: "false", Type: "main"}},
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
            Description: "Example: `{{ .myApi.httpResponse.status }} == 200`",
            DisplayOptions: &DisplayRule{
                Show: map[string][]any{"mode": {"expression"}},
            },
        },
        {
            DisplayName: "Rules",
            Name:        "rules",
            Type:        "collection",
            Description: "Define rules in JSON array format for now: [{\"field\": \".x\", \"operator\": \"eq\", \"value\": \"10\"}]",
            DisplayOptions: &DisplayRule{
                Show: map[string][]any{"mode": {"rules"}},
            },
        },
    },
}

var SwitchNodeDescriptor = NodeDescriptor{
    Type:        "SWITCH",
    DisplayName: "Switch",
    Description: "Routes the workflow into one of many branches based on a value.",
    Icon:        "git-commit",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "case_0", Type: "main"}, {Name: "case_1", Type: "main"}, {Name: "default", Type: "main"}},
    Properties: []NodeProperty{
        {
            DisplayName: "Switch Value",
            Name:        "switchValue",
            Type:        "string",
            Description: "The value to evaluate (e.g. `{{ .myApi.httpResponse.data.status }}`)",
        },
        {
            DisplayName: "Cases",
            Name:        "cases",
            Type:        "json",
            Default:     []map[string]string{{"value": "success"}, {"value": "error"}},
            Description: "Array of cases: `[{\"value\": \"success\"}, {\"value\": \"error\"}]`",
        },
    },
}

var LoopNodeDescriptor = NodeDescriptor{
    Type:        "LOOP",
    DisplayName: "Loop Over Items",
    Description: "Executes a branch for each item in an array.",
    Icon:        "repeat",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "loop", Type: "main"}, {Name: "done", Type: "main"}},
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

var SplitNodeDescriptor = NodeDescriptor{
    Type:        "SPLIT",
    DisplayName: "Parallel Split",
    Description: "Executes all connected outgoing branches in parallel.",
    Icon:        "git-merge",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "branch_0", Type: "main"}, {Name: "branch_1", Type: "main"}, {Name: "branch_2", Type: "main"}},
    Properties:  []NodeProperty{},
}

var MergeNodeDescriptor = NodeDescriptor{
    Type:        "MERGE",
    DisplayName: "Merge",
    Description: "Waits for multiple branches to complete and merges their outputs.",
    Icon:        "git-pull-request",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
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

var WaitApprovalDescriptor = NodeDescriptor{
    Type:        "WAIT_APPROVAL",
    DisplayName: "Wait for Approval",
    Description: "Pauses the workflow until manually approved via API.",
    Icon:        "pause-circle",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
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

var CallWorkflowDescriptor = NodeDescriptor{
    Type:        "CALL_WORKFLOW",
    DisplayName: "Call Workflow",
    Description: "Executes another workflow asynchronously and returns its output.",
    Icon:        "workflow",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}, {Name: "error", Type: "main"}},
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

// ─── WAIT NODE ────────────────────────────────────────────────

var WaitNodeDescriptor = NodeDescriptor{
    Type:        "WAIT",
    DisplayName: "Wait / Delay",
    Description: "Pauses the workflow execution for a specified duration or until a target date/time.",
    Icon:        "clock",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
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