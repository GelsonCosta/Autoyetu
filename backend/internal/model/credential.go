package model

import "time"

type Credential struct {
    ID        string    `json:"id" gorm:"type:uuid;primaryKey"`
    Name      string    `json:"name" gorm:"size:255;not null"`
    Value     string    `json:"value,omitempty" gorm:"type:text"` // Usado para api_key/bearer
    Type      string    `json:"type" gorm:"size:50;not null"`    // 'api_key', 'bearer', 'oauth2'
    UserID    uint      `json:"user_id" gorm:"not null"`
    User      User      `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`

    // Relacionamento OAuth2
    OAuthAppID *string  `json:"oauth_app_id,omitempty" gorm:"type:uuid"`
    OAuthApp   *OAuthApp `json:"oauth_app,omitempty" gorm:"foreignKey:OAuthAppID;constraint:OnDelete:SET NULL"`

    // Tokens OAuth2 (Encriptados via handler/service)
    AccessToken  *string    `json:"-" gorm:"type:text"`
    RefreshToken *string    `json:"-" gorm:"type:text"`
    TokenExpiry  *time.Time `json:"token_expiry,omitempty"`
    Provider     string     `json:"provider,omitempty" gorm:"size:50"`

    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type CreateCredentialRequest struct {
    Name  string `json:"name" binding:"required,min=2,max=255"`
    Value string `json:"value"`
    Type  string `json:"type" binding:"required"`
}