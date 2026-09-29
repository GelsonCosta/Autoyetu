package model

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Conversation scopes. A thread is about one thing — a workflow being built, or a custom node being
// authored — and everything else in this table is common to both.
const (
	ConversationScopeWorkflow = "workflow"
	ConversationScopeNode     = "node"
)

// AIConversation represents a chat thread between the user and a copilot.
//
// The two copilots share this table rather than each keeping their own: the history, the rewind and
// the listing are the same problem twice, and the second copy is the one that rots. Which copilot a
// thread belongs to is `Scope`, and the two id columns are nullable because a thread only ever has
// one of them.
type AIConversation struct {
	ID           string         `json:"id" gorm:"type:uuid;primaryKey"`
	Scope        string         `json:"scope" gorm:"size:20;not null;default:workflow;index"`
	WorkflowID   *string        `json:"workflow_id,omitempty" gorm:"type:uuid;index"`
	CustomNodeID *string        `json:"custom_node_id,omitempty" gorm:"type:uuid;index"`
	WorkspaceID  string         `json:"workspace_id" gorm:"type:uuid;index;not null"`
	UserID       uint           `json:"user_id" gorm:"index;not null"`
	Title        string         `json:"title" gorm:"size:255;not null"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	Messages []AIMessage `json:"messages,omitempty" gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}

// AIMessage represents a turn in an AI Copilot conversation
type AIMessage struct {
	ID             string         `json:"id" gorm:"type:uuid;primaryKey"`
	ConversationID string         `json:"conversation_id" gorm:"type:uuid;index;not null"`
	Role           string         `json:"role" gorm:"size:50;not null"` // "user", "assistant", "system"
	Content        string         `json:"content" gorm:"type:text;not null"`
	Thinking       string         `json:"thinking,omitempty" gorm:"type:text"`
	PlanJSON       datatypes.JSON `json:"plan,omitempty" gorm:"type:jsonb"`
	// CanvasJSON snapshots the editor state associated with this turn, enabling "restore to this
	// message". On a user message it holds the canvas as it was before the prompt; on an assistant
	// message it holds the canvas produced by the plan.
	CanvasJSON datatypes.JSON `json:"canvas,omitempty" gorm:"type:jsonb"`
	CreatedAt  time.Time      `json:"created_at" gorm:"index"`
}
