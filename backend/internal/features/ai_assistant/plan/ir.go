// Package plan defines the intermediate representation (IR) of an AI-generated workflow and the
// deterministic compiler that turns it into a materialized Autoyetu graph.
//
// The LLM is responsible for the semantic part: which capabilities are needed, in what order and
// with which parameters. Everything mechanical — node types, defaults, unique variable names, ports
// and identifiers — is derived from the registry by the Builder.
package plan

import "github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"

// Draft is the structured plan returned by the LLM.
//
// Steps/Connections is the IR contract. Nodes/Edges is the legacy contract (a fully materialized
// graph); it is still accepted so older prompts, cached conversations and third-party clients keep
// working.
type Draft struct {
	Thinking         string                  `json:"thinking"`
	Explanation      string                  `json:"explanation"`
	ArchitectureType domain.ArchitectureType `json:"architectureType"`

	// IR form
	Steps       []Step       `json:"steps"`
	Connections []Connection `json:"connections"`

	// Legacy form
	Nodes []Node                 `json:"nodes"`
	Edges []domain.GeneratedEdge `json:"edges"`
}

// Step is a single semantic building block of the workflow.
type Step struct {
	// ID is the local identifier used by Connections (e.g. "s1").
	ID string `json:"id"`
	// Capability is the intent identifier resolved against the registry
	// (e.g. "http.request", "notify.slack") or a literal node type.
	Capability string `json:"capability"`
	// Type is accepted as an alias of Capability for robustness.
	Type string `json:"type,omitempty"`
	// Purpose is a short human description of what the step does (used as node label).
	Purpose string `json:"purpose,omitempty"`
	// Label overrides the display name of the node.
	Label string `json:"label,omitempty"`
	// VariableName is the optional context key published by the node. When empty the Builder
	// generates a deterministic unique one.
	VariableName string `json:"variableName,omitempty"`
	// Params holds the real execution parameters (the only free-form part of the IR).
	Params map[string]any `json:"params,omitempty"`
}

// EffectiveCapability returns the declared capability, falling back to the "type" alias.
func (s Step) EffectiveCapability() string {
	if s.Capability != "" {
		return s.Capability
	}
	return s.Type
}

// Connection links two steps through an optional branch handle and optional target port.
type Connection struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Branch is the source handle: main (default), true/false for IF, item/done for LOOP, etc.
	Branch string `json:"branch,omitempty"`
	// TargetPort is the target handle (e.g. "input_0", "input_1" for MERGE, or satellite sockets).
	TargetPort string `json:"targetPort,omitempty"`
	// TargetHandle is accepted as an alias of TargetPort for flexibility with LLM responses.
	TargetHandle string `json:"targetHandle,omitempty"`
}

// EffectiveTargetPort returns the explicitly declared target port/handle, if any.
func (c Connection) EffectiveTargetPort() string {
	if c.TargetPort != "" {
		return c.TargetPort
	}
	return c.TargetHandle
}

// Node is a fully materialized node as produced by the legacy contract.
type Node struct {
	ID   string         `json:"id"`
	Type string         `json:"type"`
	Name string         `json:"name"`
	Data map[string]any `json:"data"`
}
