package domain

import "time"

// ChatRole defines who sent the message in the assistant conversation
type ChatRole string

const (
	RoleUser      ChatRole = "user"
	RoleAssistant ChatRole = "assistant"
	RoleSystem    ChatRole = "system"
	// RoleTool carries the result of a tool invocation back to the model.
	RoleTool ChatRole = "tool"
)

// ChatMessage represents a conversational turn in the AI Assistant
type ChatMessage struct {
	Role      ChatRole  `json:"role"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp,omitempty"`

	// ToolCalls is set on assistant messages that request tool invocations.
	ToolCalls []ToolCall `json:"toolCalls,omitempty"`
	// ToolCallID links a tool result message to the invocation it answers.
	ToolCallID string `json:"toolCallId,omitempty"`
	// ToolName is the invoked function name, required by providers (e.g. Gemini) that identify
	// function responses by name instead of by call id.
	ToolName string `json:"toolName,omitempty"`
}

// Position coordinates on the ReactFlow canvas
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// CanvasNodeInput mirrors a node in the current editor canvas
type CanvasNodeInput struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Name     string         `json:"name,omitempty"`
	Data     map[string]any `json:"data,omitempty"`
	Position Position       `json:"position"`
}

// CanvasEdgeInput mirrors an edge connection in the current editor canvas
type CanvasEdgeInput struct {
	ID           string `json:"id"`
	Source       string `json:"source"`
	Target       string `json:"target"`
	SourceHandle string `json:"sourceHandle,omitempty"`
	TargetHandle string `json:"targetHandle,omitempty"`
}

// AssistantChatRequest is the request payload received by the AI Assistant
type AssistantChatRequest struct {
	ConversationID string            `json:"conversationId,omitempty"`
	Prompt         string            `json:"prompt" binding:"required"`
	WorkflowID     string            `json:"workflowId"`
	WorkspaceID    string            `json:"workspaceId"`
	CurrentNodes   []CanvasNodeInput `json:"currentNodes"`
	CurrentEdges   []CanvasEdgeInput `json:"currentEdges"`
	History        []ChatMessage     `json:"history"`
	PreferredMode  string            `json:"preferredMode,omitempty"` // "auto", "deterministic", "agentic", "multi_agent_subworkflow"
	Model          string            `json:"model,omitempty"`         // e.g. "deepseek-flash", "deepseek-v4-pro"
	AutoApply      bool              `json:"autoApply,omitempty"`
}

// SubWorkflowSpec defines a child workflow generated for multi-agent sub-workflow mode
type SubWorkflowSpec struct {
	Name           string            `json:"name"`
	Description    string            `json:"description"`
	SpecialistGoal string            `json:"specialistGoal"`
	Nodes          []CanvasNodeInput `json:"nodes"`
	Connections    []CanvasEdgeInput `json:"connections"`
}

// SubWorkflowResult returns details of an automatically created child workflow
type SubWorkflowResult struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// GeneratedNode represents a node planned by the AI Assistant
type GeneratedNode struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Name       string         `json:"name"`
	Data       map[string]any `json:"data"`
	Position   Position       `json:"position"`
	IsSubAgent bool           `json:"isSubAgent,omitempty"`
	WorkflowID string         `json:"workflowId,omitempty"` // For AI_TOOL_AGENT pointing to a child sub-workflow
	// SubWorkflowIndex links this node to GeneratedWorkflowGraph.SubWorkflowSpecs. The child
	// workflow is only persisted when the user applies the plan, so discarding it leaves no orphan.
	SubWorkflowIndex *int `json:"subWorkflowIndex,omitempty"`
}

// GeneratedEdge represents a connecting edge planned by the AI Assistant
type GeneratedEdge struct {
	ID           string `json:"id"`
	Source       string `json:"source"`
	Target       string `json:"target"`
	SourceHandle string `json:"sourceHandle"`
	TargetHandle string `json:"targetHandle"`
}

// ArchitectureType designates the automation style detected/chosen by the AI
type ArchitectureType string

const (
	ArchDeterministic         ArchitectureType = "deterministic"
	ArchAgentic               ArchitectureType = "agentic"
	ArchMultiAgentSubWorkflow ArchitectureType = "multi_agent_subworkflow"
)

// GeneratedWorkflowGraph is the fully planned and validated graph
type GeneratedWorkflowGraph struct {
	Thinking         string              `json:"thinking,omitempty"`
	Explanation      string              `json:"explanation"`
	ArchitectureType ArchitectureType    `json:"architectureType"`
	SubWorkflows     []SubWorkflowResult `json:"subWorkflows,omitempty"`
	// SubWorkflowSpecs are the specialists proposed by the plan. They are materialized into real
	// child workflows only when the plan is applied.
	SubWorkflowSpecs []SubWorkflowSpec `json:"subWorkflowSpecs,omitempty"`
	Nodes            []GeneratedNode   `json:"nodes"`
	Edges            []GeneratedEdge   `json:"edges"`
	Warnings         []string          `json:"warnings,omitempty"`
}

// StreamEventType defines the step in the progressive assembly
type StreamEventType string

const (
	EventThinking           StreamEventType = "thinking"
	EventThinkingChunk      StreamEventType = "thinking_chunk"
	EventToken              StreamEventType = "token"
	EventToolActivity       StreamEventType = "tool_activity"
	EventConversation       StreamEventType = "conversation"
	EventPlanReady          StreamEventType = "plan_ready"
	EventApplyStart         StreamEventType = "apply_start"
	EventSubWorkflowCreated StreamEventType = "subworkflow_created"
	EventNodeAdded          StreamEventType = "node_added"
	EventEdgeAdded          StreamEventType = "edge_added"
	EventLayoutApplied      StreamEventType = "layout_applied"
	EventWarning            StreamEventType = "warning"
	EventCompleted          StreamEventType = "completed"
	EventError              StreamEventType = "error"
)

// StreamEvent represents a single event pushed down the SSE stream to animate the UI
type StreamEvent struct {
	Type    StreamEventType `json:"type"`
	Payload any             `json:"payload"`
}

// ValidationSeverity classifies a validation finding as blocking or informational.
type ValidationSeverity string

const (
	// SeverityError marks a problem that prevents the workflow from executing correctly.
	SeverityError ValidationSeverity = "error"
	// SeverityWarning marks something the user should fix manually but that does not block execution.
	SeverityWarning ValidationSeverity = "warning"
)

// Validation issue codes emitted by the deterministic graph compiler.
const (
	CodeInvalidJSON       = "INVALID_JSON"
	CodeNodeTypeUnknown   = "NODE_TYPE_UNKNOWN"
	CodeMissingRequired   = "MISSING_REQUIRED_PROPERTY"
	CodeDuplicateVariable = "DUPLICATE_VARIABLE"
	CodeExprSyntax        = "EXPR_SYNTAX_INVALID"
	CodeUnknownVariable   = "UNKNOWN_VARIABLE"
	CodeCycleDetected     = "CYCLE_DETECTED"
	CodeBranchMissing     = "BRANCH_MISSING"
	CodeNodeUnreachable   = "NODE_UNREACHABLE"
	CodeEdgeInvalid       = "EDGE_INVALID"
	CodeTriggerMissing    = "TRIGGER_MISSING"
	CodeCredentialMissing = "CREDENTIAL_MISSING"
)

// ValidationError is a machine-actionable finding produced by the deterministic validator.
// The same structure feeds the review panel and the LLM self-repair prompt.
type ValidationError struct {
	Code     string             `json:"code"`
	Severity ValidationSeverity `json:"severity"`
	NodeID   string             `json:"nodeId,omitempty"`
	NodeType string             `json:"nodeType,omitempty"`
	Field    string             `json:"field,omitempty"`
	Message  string             `json:"message"`
	Hint     string             `json:"hint,omitempty"`
	Allowed  []string           `json:"allowed,omitempty"`
}

// IsBlocking reports whether the issue must prevent the graph from being applied as-is.
func (v ValidationError) IsBlocking() bool {
	return v.Severity != SeverityWarning
}

// BlockingIssues filters the blocking findings of a validation pass.
func BlockingIssues(issues []ValidationError) []ValidationError {
	blocking := make([]ValidationError, 0, len(issues))
	for _, issue := range issues {
		if issue.IsBlocking() {
			blocking = append(blocking, issue)
		}
	}
	return blocking
}

// IssueMessages renders validation findings as human-readable strings for canvas warnings.
func IssueMessages(issues []ValidationError) []string {
	messages := make([]string, 0, len(issues))
	for _, issue := range issues {
		prefix := ""
		if issue.NodeType != "" {
			prefix = issue.NodeType + ": "
		}
		msg := prefix + issue.Message
		if issue.Hint != "" {
			msg += " " + issue.Hint
		}
		messages = append(messages, msg)
	}
	return messages
}

// WorkspaceCredentialSummary provides safe descriptor metadata of a user's credential
type WorkspaceCredentialSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Provider  string `json:"provider,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
}

// SuggestedPrompt defines dynamic contextual suggested prompts
type SuggestedPrompt struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Prompt      string `json:"prompt"`
	Category    string `json:"category,omitempty"`
}

// WorkspaceContextResponse is returned to the frontend editor to enrich UI capabilities
type WorkspaceContextResponse struct {
	Credentials      []WorkspaceCredentialSummary `json:"credentials"`
	AvailableNodes   []string                     `json:"availableNodes"`
	SuggestedPrompts []SuggestedPrompt            `json:"suggestedPrompts"`
}

// AIConversationDTO represents a conversation session for API responses
type AIConversationDTO struct {
	ID          string         `json:"id"`
	WorkflowID  string         `json:"workflowId"`
	WorkspaceID string         `json:"workspaceId"`
	Title       string         `json:"title"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	Messages    []AIMessageDTO `json:"messages,omitempty"`
}

// AIMessageDTO represents a single message in a conversation session
type AIMessageDTO struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	Role           string `json:"role"`
	Content        string `json:"content"`
	Thinking       string `json:"thinking,omitempty"`
	Plan           any    `json:"plan,omitempty"`
	// Canvas is the editor state associated with this turn, used to restore the workspace
	// ("voltar até esta mensagem").
	Canvas    any       `json:"canvas,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// CanvasSnapshot is the editor state stored with a message.
type CanvasSnapshot struct {
	Nodes []CanvasNodeInput `json:"nodes"`
	Edges []CanvasEdgeInput `json:"edges"`
}
