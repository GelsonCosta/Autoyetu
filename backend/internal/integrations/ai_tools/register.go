package ai_tools

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	toolIconDefault = "wrench"
	jsIconDefault   = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/javascript/default.svg"
)

// RegisterWithIcon registers all AI Tool nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = toolIconDefault
	}

	r.Register(GetCustomToolDescriptor(icon), ExecuteCustomTool)
	r.Register(GetCodeToolDescriptor(jsIconDefault), ExecuteCodeTool)
	r.Register(GetHTTPToolDescriptor(icon), ExecuteHTTPTool)
	r.Register(GetWorkflowToolDescriptor(icon), ExecuteWorkflowTool)
	r.Register(GetVectorRetrieverToolDescriptor(icon), ExecuteVectorRetrieverTool)
}
