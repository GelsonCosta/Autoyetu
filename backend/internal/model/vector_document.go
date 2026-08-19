package model

import (
	"time"

	"gorm.io/datatypes"
)

// VectorDocument stores chunked text content along with its dense vector embedding for semantic search.
type VectorDocument struct {
	ID         string         `json:"id" gorm:"type:uuid;primaryKey"`
	Collection string         `json:"collection" gorm:"size:255;index:idx_vector_coll_user;not null"`
	UserID     uint           `json:"user_id" gorm:"index:idx_vector_coll_user"`
	WorkflowID string         `json:"workflow_id" gorm:"size:255;index"`
	Content    string         `json:"content" gorm:"type:text;not null"`
	Embedding  datatypes.JSON `json:"embedding" gorm:"type:jsonb;not null"` // Array of float64
	Metadata   datatypes.JSON `json:"metadata,omitempty" gorm:"type:jsonb"`
	CreatedAt  time.Time      `json:"created_at"`
}
