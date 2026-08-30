package tally

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Tally triggers, actions, and dynamic resource fetchers in the NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = tallyIconDefault
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Triggers (1)
	r.Register(GetOnSubmissionDescriptor(icon), ExecuteOnSubmission)

	// Actions (2)
	r.Register(GetGetFormDescriptor(icon), ExecuteGetForm)
	r.Register(GetListSubmissionsDescriptor(icon), ExecuteListSubmissions)
}
