package model

import (
	"time"

	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// OAuthApp armazena as configurações de um provedor OAuth2 cadastrado pelo usuário
type OAuthApp struct {
    ID           string    `json:"id" gorm:"type:uuid;primaryKey"`
    UserID       uint      `json:"user_id" gorm:"not null"`
    User         User      `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:SET NULL"` // Se o user for apagado, a app fica no workspace
    
    WorkspaceID  string    `json:"workspace_id" gorm:"type:uuid;not null;index"`
    Workspace    Workspace `json:"-" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    
    Name         string    `json:"name" gorm:"size:255;not null"` // Ex: "Minha App do Notion"
    
    ClientID     string    `json:"client_id" gorm:"type:text;not null"`
    ClientSecret string    `json:"client_secret,omitempty" gorm:"type:text;not null"` // Encriptado no hook BeforeCreate/BeforeUpdate
    
    AuthURL      string    `json:"auth_url" gorm:"type:text;not null"`
    TokenURL     string    `json:"token_url" gorm:"type:text;not null"`
    Scopes       string    `json:"scopes" gorm:"type:text"` // Ex: "read:posts write:posts"
    
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

// BeforeCreate hook para gerar UUID e encriptar o ClientSecret antes de salvar no banco
func (oa *OAuthApp) BeforeCreate(tx *gorm.DB) error {
    if oa.ID == "" {
        oa.ID = uuid.New().String()
    }
    if oa.ClientSecret != "" {
        encrypted, err := encryption.Encrypt(oa.ClientSecret)
        if err != nil {
            return err
        }
        oa.ClientSecret = encrypted
    }
    return nil
}

// BeforeUpdate hook para encriptar o ClientSecret se ele foi alterado
func (oa *OAuthApp) BeforeUpdate(tx *gorm.DB) error {
    if oa.ClientSecret != "" && len(oa.ClientSecret) < 100 { // Validação simples para não encriptar 2x
        encrypted, err := encryption.Encrypt(oa.ClientSecret)
        if err != nil {
            return err
        }
        oa.ClientSecret = encrypted
    }
    return nil
}