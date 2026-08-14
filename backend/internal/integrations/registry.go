package integrations

import (
	"github.com/gelsoncosta/autoyetu/internal/integrations/core"
	"github.com/gelsoncosta/autoyetu/internal/integrations/google_gmail"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterAll registers all built-in native integration packages into the registry
func RegisterAll(r *node_definition.NodeRegistry) {
	// 1. Core platform nodes (Triggers, Logic, Sandbox, Data Transform)
	core.Register(r)

	// 2. App Integrations
	google_gmail.Register(r)
}
