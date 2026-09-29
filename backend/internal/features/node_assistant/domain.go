package node_assistant

import json "github.com/goccy/go-json"

// Request is one authoring turn: what the user asked for, and whatever draft it applies to.
type Request struct {
	ConversationID string `json:"conversationId,omitempty"`
	Prompt         string `json:"prompt" binding:"required"`
	WorkspaceID    string `json:"workspaceId,omitempty"`
	// CustomNodeID is the node being authored, when it has already been saved. A node that has never
	// been saved has no id yet, and its thread is simply not attached to anything.
	CustomNodeID    string         `json:"customNodeId,omitempty"`
	NodeType        string         `json:"nodeType,omitempty"`
	Descriptor      map[string]any `json:"descriptor,omitempty"`
	ExecutionConfig map[string]any `json:"executionConfig,omitempty"`
	// SampleInput is what the user typed into the editor's test tab, when they typed anything.
	SampleInput any    `json:"sampleInput,omitempty"`
	Model       string `json:"model,omitempty"`

	// RunCode is the user's explicit opt-in for the copilot being allowed to execute the node while
	// writing it. Off by default and never inferred: running a half-written node is a real call with
	// a real credential, and a node that sends an invoice sends one.
	RunCode bool `json:"runCode,omitempty"`
	// CredentialID is the credential those runs use. Chosen by the user, never resolved for them —
	// otherwise generating an invoicing node could fire real invoices nobody asked for.
	CredentialID string `json:"credentialId,omitempty"`

	// AllowWebSearch is the user's opt-in, per conversation, for the copilot looking up
	// documentation on its own. Reading a link the user pasted does not need it.
	AllowWebSearch bool `json:"allowWebSearch,omitempty"`

	// FetchedPages is filled by the service, not sent by the client: the pages the copilot read
	// while answering, so the turn records what it based itself on.
	FetchedPages []FetchedPage `json:"-"`
}

// FetchedPage is documentation the user pasted a link to, already fenced by the caller.
type FetchedPage struct {
	URL  string `json:"url"`
	Text string `json:"text"`
}

// NodeDraftState is what a conversation turn stores as its "canvas": the node definition as it stood.
// Restoring to a message means putting this back into the editor.
type NodeDraftState struct {
	Descriptor      map[string]any `json:"descriptor,omitempty"`
	ExecutionConfig map[string]any `json:"executionConfig,omitempty"`
}

// Draft is what the copilot produces: the two artefacts, together, because they only work together.
type Draft struct {
	Thinking        string         `json:"thinking"`
	Explanation     string         `json:"explanation"`
	Descriptor      map[string]any `json:"descriptor"`
	ExecutionConfig map[string]any `json:"executionConfig"`
}

func marshalCompact(value any) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}
