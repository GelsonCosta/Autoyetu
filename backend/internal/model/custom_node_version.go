package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CustomNodeVersionStatus string

const (
	CustomNodeVersionDraft     CustomNodeVersionStatus = "DRAFT"
	CustomNodeVersionPublished CustomNodeVersionStatus = "PUBLISHED"
)

// CustomNodeVersion guarda o snapshot completo de um custom node numa dada versão
type CustomNodeVersion struct {
	ID              string                  `json:"id" gorm:"type:uuid;primaryKey"`
	CustomNodeID    string                  `json:"custom_node_id" gorm:"type:uuid;not null;index"`
	CustomNode      CustomNode              `json:"-" gorm:"foreignKey:CustomNodeID;constraint:OnDelete:CASCADE"`
	Version         int                     `json:"version" gorm:"not null"`
	Status          CustomNodeVersionStatus `json:"status" gorm:"type:varchar(20);not null;default:'DRAFT'"`
	Name            string                  `json:"name" gorm:"type:varchar(255);not null"`
	Description     string                  `json:"description" gorm:"type:text"`
	Descriptor      JSON                    `json:"descriptor" gorm:"type:jsonb;not null"`
	ExecutionConfig JSON                    `json:"execution_config" gorm:"type:jsonb;not null"`
	AuthorID        uint                    `json:"author_id"`
	CreatedAt       time.Time               `json:"created_at"`
}

func (cnv *CustomNodeVersion) BeforeCreate(tx *gorm.DB) (err error) {
	if cnv.ID == "" {
		cnv.ID = uuid.New().String()
	}
	return
}
