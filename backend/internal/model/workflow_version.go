package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// WorkflowVersion guarda o snapshot completo de um workflow numa dada altura
type WorkflowVersion struct {
    ID          string         `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID  string         `json:"workflow_id" gorm:"type:uuid;not null;index"`
    Workflow    Workflow       `json:"-" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
    Version     int            `json:"version" gorm:"not null"`
    AuthorID    uint           `json:"author_id"`
    Message     string         `json:"message"` // "Corrigido bug do webhook"
    Snapshot    datatypes.JSON `json:"snapshot" gorm:"type:jsonb"`
    CreatedAt   time.Time      `json:"created_at"`
}

// WorkflowSnapshot é a estrutura dos dados guardados no JSON
type WorkflowSnapshot struct {
    Nodes       []Node       `json:"nodes"`
    Connections []Connection `json:"connections"`
}

func (wv *WorkflowVersion) BeforeCreate(tx *gorm.DB) (err error) {
    if wv.ID == "" {
        wv.ID = uuid.New().String()
    }
    return
}