package model

import "time"

type ScheduledWorkflow struct {
	ID         string     `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID string     `json:"workflow_id" gorm:"type:uuid;not null"`
	CronExpr   string     `json:"cron_expr" gorm:"size:100;not null"`
	Enabled    bool       `json:"enabled" gorm:"default:true"`
	LastRun    *time.Time `json:"last_run,omitempty"`
	NextRun    *time.Time `json:"next_run,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`

	// Associação para preload do workflow
	Workflow *Workflow `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
}


