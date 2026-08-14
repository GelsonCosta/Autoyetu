package google_gmail

import "github.com/gelsoncosta/autoyetu/internal/node_definition"

// Register registers all Google Gmail nodes in the registry
func Register(r *node_definition.NodeRegistry) {
	r.Register(SendEmailDescriptor, SendEmailExecutor)
}
