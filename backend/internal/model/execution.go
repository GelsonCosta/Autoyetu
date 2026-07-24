package model

import (
	"time"

	"gorm.io/datatypes"
)

type Execution struct {
	ID             string         `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID     string         `json:"workflow_id" gorm:"type:uuid;not null"`
	Workflow       Workflow       `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID"`
	UserID         uint           `json:"user_id" gorm:"not null"`
	Status         string         `json:"status" gorm:"size:20;default:QUEUED"` // QUEUED, RUNNING, PAUSED, RETRYING, SUCCESS, FAILED, CANCELLED
	Error          *string        `json:"error,omitempty" gorm:"type:text"`
	Output         datatypes.JSON `json:"output,omitempty" gorm:"type:jsonb"`
	StartedAt      time.Time      `json:"started_at"`
	CompletedAt    *time.Time     `json:"completed_at,omitempty"`
	InngestEventID string         `json:"event_id,omitempty" gorm:"size:255"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type ExecutionLog struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	ExecutionID string    `json:"execution_id" gorm:"index"`
	NodeID      string    `json:"node_id,omitempty"`
	NodeType    string    `json:"node_type,omitempty"`
	Level       string    `json:"level"` // info, warn, error, success
	Message     string    `json:"message" gorm:"type:text"`
	Details     JSON      `json:"details,omitempty" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at"`
}
