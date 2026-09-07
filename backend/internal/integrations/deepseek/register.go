package deepseek

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// Register registers the native DeepSeek Action node into the central NodeRegistry
func Register(r *node_definition.NodeRegistry, icon string) {
	descriptor := GetDeepSeekDescriptor(icon)
	r.Register(descriptor, ExecuteDeepSeek)
}
