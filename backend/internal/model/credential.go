package model

import "time"

type Credential struct {
    ID        string    `json:"id" gorm:"type:uuid;primaryKey"`
    Name      string    `json:"name" gorm:"size:255;not null"`
    UserID    uint      `json:"user_id" gorm:"not null"`
    User      User      `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
    
    // Tipo da credencial: 'api_key', 'bearer', 'oauth2'
    Type      string    `json:"type" gorm:"size:50;not null"` 
    
    // Para api_key/bearer: guarda o valor direto encriptado
    // Para oauth2: não usamos este campo (usamos os tokens abaixo)
    Value     string    `json:"value,omitempty" gorm:"type:text"` 

    // Campos OAuth2 (encriptados no momento de salvar via hook BeforeCreate/BeforeUpdate)
    AccessToken  *string `json:"-" gorm:"type:text"`
    RefreshToken *string `json:"-" gorm:"type:text"`
    TokenExpiry  *time.Time `json:"token_expiry,omitempty"`
    
    // Identifica qual provedor (ex: 'google', 'github', 'slack')
    Provider  string    `json:"provider,omitempty" gorm:"size:50"`

    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type CreateCredentialRequest struct {
    Name  string `json:"name" binding:"required,min=2,max=255"`
    Value string `json:"value" binding:"required"`
    Type  string `json:"type" binding:"required"`
}