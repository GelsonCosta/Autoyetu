package model

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// AIConversation represents a chat thread between the user and the AI Copilot for a workflow
type AIConversation struct {
	ID          string         `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID  string         `json:"workflow_id" gorm:"type:uuid;index;not null"`
	WorkspaceID string         `json:"workspace_id" gorm:"type:uuid;index;not null"`
	UserID      uint           `json:"user_id" gorm:"index;not null"`
	Title       string         `json:"title" gorm:"size:255;not null"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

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
	CanvasJSON     datatypes.JSON `json:"canvas,omitempty" gorm:"type:jsonb"`
	CreatedAt      time.Time      `json:"created_at" gorm:"index"`
}
