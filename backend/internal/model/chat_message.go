package model

import (
	"time"

	"gorm.io/datatypes"
)

// ChatMessage represents a single message in an AI conversation thread or session.
type ChatMessage struct {
	ID         string         `json:"id" gorm:"type:uuid;primaryKey"`
	SessionID  string         `json:"session_id" gorm:"size:255;index:idx_chat_session_created;not null"`
	UserID     uint           `json:"user_id" gorm:"index"`
	WorkflowID string         `json:"workflow_id" gorm:"size:255;index"`
	Role       string         `json:"role" gorm:"size:50;not null"` // "user", "assistant", "system"
	Content    string         `json:"content" gorm:"type:text;not null"`
	Metadata   datatypes.JSON `json:"metadata,omitempty" gorm:"type:jsonb"`
	CreatedAt  time.Time      `json:"created_at" gorm:"index:idx_chat_session_created"`
}
