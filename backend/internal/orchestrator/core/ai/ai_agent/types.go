package ai_agent

// ToolDefinition defines the metadata and execution spec of an agent tool
type ToolDefinition struct {
	NodeID      string         `json:"nodeId,omitempty"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Type        string         `json:"type"` // "custom", "code", "http", "workflow", "retriever", "action"
	TargetNode  string         `json:"targetNodeType,omitempty"`
	Code        string         `json:"code,omitempty"`
	URL         string         `json:"url,omitempty"`
	Method      string         `json:"method,omitempty"`
	Headers     string         `json:"headers,omitempty"`
	QueryParams string         `json:"queryParams,omitempty"`
	Body        string         `json:"body,omitempty"`
	WorkflowID  string         `json:"workflowId,omitempty"`
	MCPProvider string         `json:"mcpProvider,omitempty"`
	MCPToolName string         `json:"mcpToolName,omitempty"`
	InputSchema map[string]any `json:"inputSchema,omitempty"`
	NodeData    map[string]any `json:"nodeData,omitempty"`
}

// IntermediateStep represents a single step in the reasoning chain
type IntermediateStep struct {
	Iteration  int    `json:"iteration"`
	Tool       string `json:"tool"`
	Input      any    `json:"input"`
	Output     any    `json:"output"`
	Timestamp  string `json:"timestamp"`
	DurationMs int64  `json:"durationMs"`
	Duration   string `json:"duration,omitempty"` // Formatted duration: e.g. "3.6s", "850ms"
	Success    bool   `json:"success"`
	Error      string `json:"error,omitempty"`
}

// ChatTurn represents a single conversational turn in history
type ChatTurn struct {
	Role    string `json:"role"` // "user" or "assistant"
	Content string `json:"content"`
}

// OpenAIToolCall describes a function/tool call requested by the model
type OpenAIToolCall struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Function OpenAIFunctionCallDesc `json:"function"`
}

type OpenAIFunctionCallDesc struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type OpenAIMsg struct {
	Role             string           `json:"role"`
	Content          string           `json:"content"`
	ReasoningContent string           `json:"reasoning_content,omitempty"`
	ToolCalls        []OpenAIToolCall `json:"tool_calls,omitempty"`
}
