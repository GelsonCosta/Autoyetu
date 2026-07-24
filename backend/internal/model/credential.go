package model

import "time"

type Credential struct {
	ID        string    `json:"id" gorm:"type:uuid;primaryKey"`
	Name      string    `json:"name" gorm:"size:255;not null"`
	Value     string    `json:"value" gorm:"type:text;not null"` // Encriptado
	Type      string    `json:"type" gorm:"size:50;not null"`    // OPENAI, ANTHROPIC, GEMINI, BEARER, etc
	UserID    uint      `json:"user_id" gorm:"not null"`
	User      User      `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateCredentialRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=255"`
	Value string `json:"value" binding:"required"`
	Type  string `json:"type" binding:"required"`
}
