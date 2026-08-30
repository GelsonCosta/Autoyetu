package jira

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Jira Cloud triggers, actions, and dynamic resource fetchers in the NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = jiraIconDefault
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Triggers (2)
	r.Register(GetOnIssueCreatedDescriptor(icon), ExecuteOnIssueCreated)
	r.Register(GetOnIssueUpdatedDescriptor(icon), ExecuteOnIssueUpdated)

	// Issue Actions (4)
	r.Register(GetCreateIssueDescriptor(icon), ExecuteCreateIssue)
	r.Register(GetUpdateIssueDescriptor(icon), ExecuteUpdateIssue)
	r.Register(GetGetIssueDescriptor(icon), ExecuteGetIssue)
	r.Register(GetDeleteIssueDescriptor(icon), ExecuteDeleteIssue)

	// Workflow Transition Action (1)
	r.Register(GetTransitionIssueDescriptor(icon), ExecuteTransitionIssue)

	// Comments Actions (2)
	r.Register(GetAddCommentDescriptor(icon), ExecuteAddComment)
	r.Register(GetGetCommentsDescriptor(icon), ExecuteGetComments)

	// Search Actions (1)
	r.Register(GetSearchIssuesJQLDescriptor(icon), ExecuteSearchIssuesJQL)
}
