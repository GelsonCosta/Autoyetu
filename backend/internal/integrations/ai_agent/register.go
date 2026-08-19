package ai_agent

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers the AI Agent node into the central registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = agentIconDefault
	}

	r.Register(GetAIAgentDescriptor(icon), ExecuteAIAgent)
}
