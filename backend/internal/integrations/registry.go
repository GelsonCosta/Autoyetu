package integrations

import (
	"github.com/gelsoncosta/autoyetu/internal/integrations/core"
	"github.com/gelsoncosta/autoyetu/internal/integrations/google_gmail"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterAll registers all built-in native integration packages into the central NodeRegistry.
// All integration icons are synchronized from the centralized Icons struct.
func RegisterAll(r *node_definition.NodeRegistry) {
	// 1. Sync global integration catalog icons from the central Icons struct
	node_definition.SetIntegrationIcon("google_gmail", Icons.GoogleGmail)
	node_definition.SetIntegrationIcon("google_gmail_trigger", Icons.GoogleGmail)
	node_definition.SetIntegrationIcon("openai", Icons.OpenAI)

	// 2. Core platform nodes (Triggers, Logic, Sandbox, Data Transform)
	core.Register(r)

	// 3. App Integrations (propagating centralized icon from Icons)
	google_gmail.RegisterWithIcon(r, Icons.GoogleGmail)
}
