package model

import (
	"time"
)

type CustomNodeType string

const (
	CustomNodeHTTP CustomNodeType = "HTTP"
	CustomNodeExpr CustomNodeType = "EXPR"
)

type CustomNode struct {
	ID              string         `json:"id" gorm:"type:uuid;primaryKey"`
	UserID          uint           `json:"user_id" gorm:"not null"`
	WorkspaceID     string         `json:"workspace_id" gorm:"type:uuid;not null;index"`
	Name            string         `json:"name" gorm:"type:varchar(255);not null"`
	Type            CustomNodeType `json:"type" gorm:"type:varchar(50);not null"`
	Descriptor      JSON           `json:"descriptor" gorm:"type:jsonb;not null"`
	ExecutionConfig JSON           `json:"execution_config" gorm:"type:jsonb;not null"`
	IsPublic        bool           `json:"is_public" gorm:"default:false"`

	// === CAMPOS DE VERSIONAMENTO ===
	ActiveVersion int `json:"active_version" gorm:"default:0"`
	DraftVersion  int `json:"draft_version" gorm:"default:1"`

	// === NOVOS CAMPOS HIERÁRQUICOS ===
	IntegrationID string `json:"integration_id" gorm:"type:varchar(100);index"` // ex: "custom_http_my_api"
	GroupID       string `json:"group_id" gorm:"type:varchar(100)"`             // ex: "custom_actions"

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	User      *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
}
