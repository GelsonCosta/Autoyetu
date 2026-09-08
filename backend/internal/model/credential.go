package model

import (
	"time"

	"gorm.io/gorm"
)

type Credential struct {
    ID        string         `json:"id" gorm:"type:uuid;primaryKey"`
    Name      string         `json:"name" gorm:"size:255;not null"`
    Value     string         `json:"value,omitempty" gorm:"type:text"`
    Type      string         `json:"type" gorm:"size:50;not null"`
    
    WorkspaceID     string         `json:"workspace_id" gorm:"type:uuid;not null;index"`
    Workspace       Workspace      `json:"-" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    CreatedByUserID uint           `json:"created_by_user_id" gorm:"not null"`
    User            User           `json:"user,omitempty" gorm:"foreignKey:CreatedByUserID;constraint:OnDelete:SET NULL"`

    OAuthAppID   *string    `json:"oauth_app_id,omitempty" gorm:"type:uuid"`
    OAuthApp     *OAuthApp  `json:"oauth_app,omitempty" gorm:"foreignKey:OAuthAppID;constraint:OnDelete:SET NULL"`

    AccessToken  *string    `json:"-" gorm:"type:text"`
    RefreshToken *string    `json:"-" gorm:"type:text"`
    TokenExpiry  *time.Time `json:"token_expiry,omitempty"`
    Provider     string     `json:"provider,omitempty" gorm:"size:50"`

    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
    UsageCount int64         `json:"usage_count" gorm:"-"`
    Status     string        `json:"status,omitempty" gorm:"-"`
    ExpiresInDays *int       `json:"expires_in_days,omitempty" gorm:"-"`
}

type CreateCredentialRequest struct {
    Name  string `json:"name" binding:"required,min=2,max=255"`
    Value string `json:"value"`
    Type  string `json:"type" binding:"required"`
}