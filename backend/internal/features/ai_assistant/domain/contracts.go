package domain

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// ILLMClient abstracts the streaming interaction with the underlying LLM (Gemini, OpenAI, Claude, DeepSeek)
type ILLMClient interface {
	// StreamCompletion streams LLM text tokens and returns the complete accumulated string
	StreamCompletion(
		ctx context.Context,
		systemPrompt string,
		messages []ChatMessage,
		onChunk func(chunk string) error,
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

// ISubWorkflowManager handles transactional creation of child workflows for multi-agent sub-workflows
type ISubWorkflowManager interface {
	// CreateSubWorkflow creates a child workflow in DB initiated with CALLED_BY_AGENT_TRIGGER
	CreateSubWorkflow(ctx context.Context, workspaceID string, userID uint, spec SubWorkflowSpec) (*SubWorkflowResult, error)
}

// IGraphValidator verifies topological consistency, handle compatibility, and repairs minor hallucinations
type IGraphValidator interface {
	// ValidateAndHeal validates handles and fixes common LLM discrepancies (e.g. normalizing handle names)
	ValidateAndHeal(graph *GeneratedWorkflowGraph, workspaceID string) error
	// EnsureTrigger guarantees that the generated workflow has a starting trigger node connected to the entry step
	EnsureTrigger(graph *GeneratedWorkflowGraph)
}

// ILayoutEngine computes balanced, non-overlapping hierarchical coordinates for generated graphs
type ILayoutEngine interface {
	// ApplyLayout assigns harmonious (X, Y) positions preserving DAG flow and sub-node fan-outs
	ApplyLayout(nodes []GeneratedNode, edges []GeneratedEdge) ([]GeneratedNode, error)
}

// EnrichedContext aggregates all ambient intelligence about the workspace, nodes, credentials and canvas
type EnrichedContext struct {
	CatalogSummary       string
	CredentialsSummary   string
	AvailableCredentials []WorkspaceCredentialSummary
	NodePropertySchemas  string
	CurrentCanvasState   string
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

// IConversationRepository manages persistence of copilot chats in PostgreSQL
type IConversationRepository interface {
	GetOrCreateConversation(ctx context.Context, id string, workflowID string, workspaceID string, title string) (*AIConversationDTO, error)
	SaveMessage(ctx context.Context, msg AIMessageDTO) error
	GetConversationHistory(ctx context.Context, conversationID string) ([]AIMessageDTO, error)
	ListConversations(ctx context.Context, workflowID string) ([]AIConversationDTO, error)
}

// IAssistantService is the high-level application boundary for AI Assistant interactions
type IAssistantService interface {
	// ProcessChatStream orchestrates context enrichment, LLM planning, validation, layout, auto-bind, and SSE emission
	ProcessChatStream(ctx context.Context, userID uint, req AssistantChatRequest, eventChan chan<- StreamEvent) error
}

