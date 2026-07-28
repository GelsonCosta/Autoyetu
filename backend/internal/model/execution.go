package model

import (
	"time"

	"gorm.io/datatypes"
)

type Execution struct {
    ID             string         `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID     string         `json:"workflow_id" gorm:"type:uuid;not null"`
    Workflow       Workflow       `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
    UserID         uint           `json:"user_id" gorm:"not null"`
    Status         string         `json:"status" gorm:"size:20;default:QUEUED"` // QUEUED, RUNNING, PAUSED, RETRYING, SUCCESS, FAILED, CANCELLED
    Error          *string        `json:"error,omitempty" gorm:"type:text"`
    Output         datatypes.JSON `json:"output,omitempty" gorm:"type:jsonb"`
    StartedAt      time.Time      `json:"started_at"`
    CompletedAt    *time.Time     `json:"completed_at,omitempty"`
    
    // Human-in-the-loop
    PausedNodeID   string         `json:"paused_node_id,omitempty" gorm:"size:255"`
    ResumeApproved bool           `json:"resume_approved" gorm:"default:false"`

    InngestEventID string         `json:"event_id,omitempty" gorm:"size:255"`
    CreatedAt      time.Time      `json:"created_at"`
    UpdatedAt      time.Time      `json:"updated_at"`
}

type ExecutionLog struct {
    ID           string     `json:"id" gorm:"primaryKey"`
    ExecutionID  string     `json:"execution_id" gorm:"index;not null"`
    Execution    Execution  `json:"execution,omitempty" gorm:"foreignKey:ExecutionID;constraint:OnDelete:CASCADE"`
    NodeID       string     `json:"node_id" gorm:"index"`
    RunIndex     int        `json:"run_index" gorm:"default:0"`
    NodeType     string     `json:"node_type,omitempty"`
    NodeName     string     `json:"node_name" gorm:"size:255"`
    StepOrder    int        `json:"step_order"`
    Status       string     `json:"status" gorm:"size:20"` // pending, running, success, error, skipped, paused
    Level        string     `json:"level" gorm:"size:10"`  // info, warn, error, success
    Message      string     `json:"message" gorm:"type:text"`
    DurationMs   int64      `json:"duration_ms"`
    Details      JSON       `json:"details,omitempty" gorm:"type:jsonb"`
    RetryCount   int        `json:"retry_count"`
    ErrorMessage string     `json:"error_message" gorm:"type:text"`
    StartedAt    time.Time  `json:"started_at"`
    CompletedAt  *time.Time `json:"completed_at,omitempty"`
    CreatedAt    time.Time  `json:"created_at"`
}

// NodeIOData persists the input and output data for each node in an execution.
type NodeIOData struct {
    ID          string         `json:"id" gorm:"type:uuid;primaryKey"`
    ExecutionID string         `json:"execution_id" gorm:"index;not null"`
    Execution   Execution      `json:"-" gorm:"foreignKey:ExecutionID;constraint:OnDelete:CASCADE"`
    NodeID      string         `json:"node_id" gorm:"index;not null"`
    RunIndex    int            `json:"run_index" gorm:"default:0"`
    InputData   JSON           `json:"input_data,omitempty" gorm:"type:jsonb"`
    OutputData  JSON           `json:"output_data,omitempty" gorm:"type:jsonb"`
    CreatedAt   time.Time      `json:"created_at"`
}