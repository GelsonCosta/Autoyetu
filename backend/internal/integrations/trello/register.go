package trello

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Trello triggers, actions, and dynamic resource fetchers in the NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = trelloIconDefault
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Triggers (2)
	r.Register(GetOnCardCreatedDescriptor(icon), ExecuteOnCardCreated)
	r.Register(GetOnCardMovedDescriptor(icon), ExecuteOnCardMoved)

	// Card Actions (6)
	r.Register(GetCreateCardDescriptor(icon), ExecuteCreateCard)
	r.Register(GetUpdateCardDescriptor(icon), ExecuteUpdateCard)
	r.Register(GetMoveCardDescriptor(icon), ExecuteMoveCard)
	r.Register(GetGetCardDescriptor(icon), ExecuteGetCard)
	r.Register(GetDeleteCardDescriptor(icon), ExecuteDeleteCard)
	r.Register(GetAddCommentDescriptor(icon), ExecuteAddComment)

	// List Actions (2)
	r.Register(GetCreateListDescriptor(icon), ExecuteCreateList)
	r.Register(GetArchiveListDescriptor(icon), ExecuteArchiveList)
}
