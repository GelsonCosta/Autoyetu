package model

import (
	"time"

	"gorm.io/gorm"
)

type CustomNodeType string

const (
	CustomNodeHTTP    CustomNodeType = "HTTP"
	CustomNodeExpr    CustomNodeType = "EXPR"
	CustomNodeCode    CustomNodeType = "CODE"
	CustomNodeWebhook CustomNodeType = "WEBHOOK"
	CustomNodePolling CustomNodeType = "POLLING"
)

type CustomNode struct {
	ID              string         `json:"id" gorm:"type:uuid;primaryKey"`
	UserID          uint           `json:"user_id" gorm:"not null"`
	WorkspaceID     string         `json:"workspace_id" gorm:"type:uuid;not null;index"`
	Name            string         `json:"name" gorm:"type:varchar(255);not null"`
	Type            CustomNodeType `json:"type" gorm:"type:varchar(50);not null"`
	Descriptor      JSON           `json:"descriptor" gorm:"type:jsonb;not null"`
	ExecutionConfig JSON           `json:"execution_config" gorm:"type:jsonb;not null"`

	// === CAMPOS DE VERSIONAMENTO ===
	ActiveVersion int `json:"active_version" gorm:"default:0"`
	DraftVersion  int `json:"draft_version" gorm:"default:1"`

	// === NOVOS CAMPOS HIERÁRQUICOS ===
	IntegrationID string  `json:"integration_id" gorm:"type:varchar(100);index"` // ex: "custom_http_my_api"
	GroupID       string  `json:"group_id" gorm:"type:varchar(100)"`             // ex: "custom_actions"
	FolderID      *string `json:"folder_id,omitempty" gorm:"type:uuid;index"`
	IsNative      bool    `json:"is_native" gorm:"default:false"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
	User      *User          `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Folder    *Folder        `json:"folder,omitempty" gorm:"foreignKey:FolderID"`
}
