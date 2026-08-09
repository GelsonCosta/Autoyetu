package model

import (
	"time"

	"gorm.io/datatypes"
)

type Execution struct {
	ID          string         `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID  string         `json:"workflow_id" gorm:"type:uuid;not null"`
	Workflow    Workflow       `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
	UserID      uint           `json:"user_id" gorm:"not null"`
	Version     int            `json:"version" gorm:"default:0"`
	Status      string         `json:"status" gorm:"size:20;default:QUEUED;index:idx_exec_waiting"`
	Error       *string        `json:"error,omitempty" gorm:"type:text"`
	Output      datatypes.JSON `json:"output,omitempty" gorm:"type:jsonb"`
	StartedAt   time.Time      `json:"started_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	DurationMs  int64          `json:"duration_ms" gorm:"default:0"`

	// Human-in-the-loop & Stateful Wait
	PausedNodeID   string     `json:"paused_node_id,omitempty" gorm:"size:255"`
	ResumeApproved bool       `json:"resume_approved" gorm:"default:false"`
	ResumeAt       *time.Time `json:"resume_at,omitempty" gorm:"index:idx_exec_waiting"`

	// Sub-workflows (Call Workflow) - Usamos ponteiros (*string) para que possam ser NULL na base de dados
	ParentExecutionID *string `json:"parent_execution_id,omitempty" gorm:"type:uuid;index"`
	ParentWorkflowID  *string `json:"parent_workflow_id,omitempty" gorm:"type:uuid"`
	ParentNodeID      string  `json:"parent_node_id,omitempty" gorm:"size:255"`
	ChildExecutionID  *string `json:"child_execution_id,omitempty" gorm:"type:uuid"`

	// NOVO: Identifica o modo de execução para o frontend ("", "single", "upto", "from")
	TestMode string `json:"test_mode,omitempty" gorm:"size:20"`

	InngestEventID string    `json:"event_id,omitempty" gorm:"size:255"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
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
	Status       string     `json:"status" gorm:"size:20"`
	Level        string     `json:"level" gorm:"size:10"`
	Message      string     `json:"message" gorm:"type:text"`
	DurationMs   int64      `json:"duration_ms"`
	Details      JSON       `json:"details,omitempty" gorm:"type:jsonb"`
	RetryCount   int        `json:"retry_count"`
	ErrorMessage string     `json:"error_message" gorm:"type:text"`
	StartedAt    time.Time  `json:"started_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at" gorm:"index"`
}

type NodeIOData struct {
	ID          string    `json:"id" gorm:"type:uuid;primaryKey"`
	ExecutionID string    `json:"execution_id" gorm:"index;not null"`
	Execution   Execution `json:"-" gorm:"foreignKey:ExecutionID;constraint:OnDelete:CASCADE"`
	NodeID      string    `json:"node_id" gorm:"index;not null"`
	RunIndex    int       `json:"run_index" gorm:"default:0"`
	InputData   JSON      `json:"input_data,omitempty" gorm:"type:jsonb"`
	OutputData  JSON      `json:"output_data,omitempty" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at" gorm:"index"`
}
