package ai_tools

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	customToolIconDefault = "wrench"
	jsIconDefault         = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/javascript/default.svg"
	httpIconDefault       = "globe"
	workflowIconDefault   = "workflow"
	retrieverIconDefault  = "search"
)

// RegisterWithIcon registers all AI Tool nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = customToolIconDefault
	}

	r.Register(GetCustomToolDescriptor(icon), ExecuteCustomTool)
	r.Register(GetCodeToolDescriptor(jsIconDefault), ExecuteCodeTool)
	r.Register(GetHTTPToolDescriptor(httpIconDefault), ExecuteHTTPTool)
	r.Register(GetWorkflowToolDescriptor(workflowIconDefault), ExecuteWorkflowTool)
	r.Register(GetVectorRetrieverToolDescriptor(retrieverIconDefault), ExecuteVectorRetrieverTool)
	r.Register(GetAgentToolDescriptor("bot"), ExecuteAgentTool)
}
