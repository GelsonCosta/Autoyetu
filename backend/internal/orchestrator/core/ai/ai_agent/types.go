package ai_agent

// ToolDefinition defines the metadata and execution spec of an agent tool
type ToolDefinition struct {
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
	NodeData    map[string]any `json:"nodeData,omitempty"`
}

// IntermediateStep represents a single step in the reasoning chain
type IntermediateStep struct {
	Iteration int    `json:"iteration"`
	Tool      string `json:"tool"`
	Input     any    `json:"input"`
	Output    any    `json:"output"`
	Timestamp string `json:"timestamp"`
}

// ChatTurn represents a single conversational turn in history
type ChatTurn struct {
	Role    string `json:"role"` // "user" or "assistant"
	Content string `json:"content"`
}
