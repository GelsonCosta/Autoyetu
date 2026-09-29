package domain

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// CompletionOptions carries provider-agnostic generation constraints.
type CompletionOptions struct {
	// JSONSchema, when set, requests schema-constrained decoding (OpenAI json_schema /
	// Gemini responseSchema). Providers that cannot honour it fall back to plain JSON mode.
	JSONSchema map[string]any
	// Tools, when set, exposes callable functions to the model instead of (or in addition to)
	// a fixed JSON contract.
	Tools []ToolDefinition
}

// ToolDefinition describes a function the model may call (JSON Schema parameters).
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// ToolCall is a function invocation requested by the model.
type ToolCall struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
	// RawArguments keeps the original JSON text, useful for diagnostics and retries.
	RawArguments string `json:"-"`
}

// IJSONSchemaCapable is implemented by clients that can enforce a JSON Schema while decoding.
// Callers should type-assert for it instead of assuming every provider supports the feature.
type IJSONSchemaCapable interface {
	SupportsJSONSchema() bool
}

// IFallbackNotifier is implemented by clients that can switch credential sources transparently.
//
// When a configured credential is rejected by the provider, the request continues with the next
// source instead of failing; the notice tells the user which credential was refused.
type IFallbackNotifier interface {
	FallbackNotice() string
}

// IToolCallingClient is implemented by clients able to expose callable tools to the model.
//
// It is an optional capability (asserted at runtime) so providers without tool support keep using
// the plain JSON path.
type IToolCallingClient interface {
	SupportsToolCalling() bool
	// StreamCompletionWithTools streams assistant text and returns the tool calls it requested.
	StreamCompletionWithTools(
		ctx context.Context,
		systemPrompt string,
		messages []ChatMessage,
		tools []ToolDefinition,
		onChunk func(chunk string) error,
	) (string, []ToolCall, error)
}

// ILLMClient abstracts the streaming interaction with the underlying LLM (Gemini, OpenAI, Claude, DeepSeek)
type ILLMClient interface {
	// StreamCompletion streams LLM text tokens and returns the complete accumulated string
	StreamCompletion(
		ctx context.Context,
		systemPrompt string,
		messages []ChatMessage,
		onChunk func(chunk string) error,
		opts ...CompletionOptions,
	) (string, error)
}

// ICatalogProvider prepares and provides token-optimized node descriptors for the AI context
type ICatalogProvider interface {
	// GetSummarizedCatalog returns a compact, high-density schema of available nodes and connection rules
	GetSummarizedCatalog(workspaceID string) (string, error)
	// GetRelevantCatalog dynamically retrieves token-optimized nodes matching the user query
	GetRelevantCatalog(workspaceID string, query string) (string, []node_definition.NodeDescriptor, error)
	// IsValidNodeType verifies if a node type is registered
	IsValidNodeType(nodeType string, workspaceID string) bool
}

// IGraphValidator verifies topological consistency, handle compatibility, and repairs minor hallucinations
type IGraphValidator interface {
	// ValidateAndHeal validates handles and fixes common LLM discrepancies (e.g. normalizing handle names)
	ValidateAndHeal(graph *GeneratedWorkflowGraph, workspaceID string) error
	// EnsureTrigger guarantees that the generated workflow has a starting trigger node connected to the entry step
	EnsureTrigger(graph *GeneratedWorkflowGraph)
	// Validate inspects the graph without mutating it and returns machine-actionable findings
	Validate(graph *GeneratedWorkflowGraph, workspaceID string) []ValidationError
}

// ILayoutEngine computes balanced, non-overlapping hierarchical coordinates for generated graphs
type ILayoutEngine interface {
	// ApplyLayout assigns harmonious (X, Y) positions preserving DAG flow and sub-node fan-outs
	ApplyLayout(nodes []GeneratedNode, edges []GeneratedEdge) ([]GeneratedNode, error)
}

// EnrichedContext aggregates all ambient intelligence about the workspace, nodes, credentials and canvas
type EnrichedContext struct {
	WorkspaceID          string
	CatalogSummary       string
	CredentialsSummary   string
	AvailableCredentials []WorkspaceCredentialSummary
	NodePropertySchemas  string
	CurrentCanvasState   string
	// ObservedOutputs shows the real input/output each node produced in the last execution, so the
	// model wires paths that exist instead of guessing them.
	ObservedOutputs string
}

// IContextEnricher prepares comprehensive contextual intelligence for prompt generation
type IContextEnricher interface {
	BuildEnrichedContext(ctx context.Context, req AssistantChatRequest) (*EnrichedContext, error)
	GetWorkspaceCredentials(ctx context.Context, workspaceID string) ([]WorkspaceCredentialSummary, error)
}

// ICredentialResolver binds real credentials to generated nodes and identifies missing configurations
type ICredentialResolver interface {
	ResolveAndBindCredentials(ctx context.Context, workspaceID string, graph *GeneratedWorkflowGraph) ([]string, error)
}

// ConversationScope identifies what a copilot thread is about.
//
// Exactly one of the ids is set. It is a struct rather than a bare workflow id so the node copilot
// can use the same repository: history, rewind and listing are identical problems, and a second
// copy of them is the one that would rot.
type ConversationScope struct {
	Kind       string // model.ConversationScopeWorkflow or model.ConversationScopeNode
	WorkflowID string
	NodeID     string
}

// IConversationRepository manages persistence of copilot chats in PostgreSQL
type IConversationRepository interface {
	GetOrCreateConversation(ctx context.Context, id string, scope ConversationScope, workspaceID string, title string) (*AIConversationDTO, error)
	SaveMessage(ctx context.Context, msg AIMessageDTO) error
	GetConversationHistory(ctx context.Context, conversationID string) ([]AIMessageDTO, error)
	ListConversations(ctx context.Context, scope ConversationScope) ([]AIConversationDTO, error)
	// RewindConversation removes every message after the target one and returns it, so the editor
	// can be restored to that point in the conversation.
	RewindConversation(ctx context.Context, conversationID string, messageID string) (*AIMessageDTO, error)
	// RewindConversationByIndex is the positional variant, for clients that track the thread locally.
	RewindConversationByIndex(ctx context.Context, conversationID string, index int) (*AIMessageDTO, error)
}

// IAssistantService is the high-level application boundary for AI Assistant interactions
type IAssistantService interface {
	// ProcessChatStream orchestrates context enrichment, LLM planning, validation, layout, auto-bind, and SSE emission
	ProcessChatStream(ctx context.Context, userID uint, req AssistantChatRequest, eventChan chan<- StreamEvent) error
}
