package model

import (
	"time"
)

// WebhookDeadLetter armazena payloads de webhooks que falharam na entrega,
// no enfileiramento ou na execução inicial, garantindo que requisições críticas
// externas (ex: Stripe, GitHub, CRMs) nunca sejam perdidas silenciosamente.
type WebhookDeadLetter struct {
	ID           string    `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID   string    `json:"workflow_id" gorm:"type:uuid;not null;index"`
	Workflow     Workflow  `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
	WorkspaceID  string    `json:"workspace_id" gorm:"type:uuid;not null;index"`
	Method       string    `json:"method" gorm:"size:10;not null"`
	Headers      JSON      `json:"headers,omitempty" gorm:"type:jsonb"`
	QueryParams  JSON      `json:"query_params,omitempty" gorm:"type:jsonb"`
	Body         string    `json:"body,omitempty" gorm:"type:text"`
	ErrorMessage string    `json:"error_message" gorm:"type:text"`
	ExecutionID  *string   `json:"execution_id,omitempty" gorm:"type:uuid;index"`
	Status       string    `json:"status" gorm:"size:20;default:PENDING;index"` // PENDING, REPROCESSED, DISCARDED
	RetryCount   int       `json:"retry_count" gorm:"default:0"`
	CreatedAt    time.Time `json:"created_at" gorm:"index"`
	UpdatedAt    time.Time `json:"updated_at"`
}
