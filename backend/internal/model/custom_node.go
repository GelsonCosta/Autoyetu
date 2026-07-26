package model

import (
	"time"
)

// CustomNodeType defines whether a custom node is based on HTTP integration or an expression script.
type CustomNodeType string

const (
	CustomNodeHTTP CustomNodeType = "HTTP"
	CustomNodeExpr CustomNodeType = "EXPR"
)

// CustomNode represents a user-created, no-code node definition.
type CustomNode struct {
	ID              string         `json:"id" gorm:"type:uuid;primaryKey"`
	UserID          uint           `json:"user_id" gorm:"not null"`
	Name            string         `json:"name" gorm:"type:varchar(255);not null"`
	Type            CustomNodeType `json:"type" gorm:"type:varchar(50);not null"`
	Descriptor      JSON           `json:"descriptor" gorm:"type:jsonb;not null"`
	ExecutionConfig JSON           `json:"execution_config" gorm:"type:jsonb;not null"`
	IsPublic        bool           `json:"is_public" gorm:"default:false"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`

	// Optional relations
	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}
