package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
    ID           uint           `json:"id" gorm:"primaryKey"`
    Name         string         `json:"name" gorm:"size:100;not null"`
    Email        string         `json:"email" gorm:"size:255;uniqueIndex;not null"`
    PasswordHash string         `json:"-" gorm:"size:255;not null"`
    Role         string         `json:"role" gorm:"size:20;default:user"`
    CreatedAt    time.Time      `json:"created_at"`
    UpdatedAt    time.Time      `json:"updated_at"`
    DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// AfterCreate hook: Cria automaticamente o "Personal Space" para o utilizador
func (u *User) AfterCreate(tx *gorm.DB) (err error) {
    workspace := Workspace{
        Name:    "Personal Space",
        Type:    "personal",
        OwnerID: u.ID,
    }
    if err = tx.Create(&workspace).Error; err != nil {
        return err
    }

    member := WorkspaceMember{
        WorkspaceID: workspace.ID,
        UserID:      u.ID,
        Role:        "admin",
    }
    if err = tx.Create(&member).Error; err != nil {
        return err
    }
    return nil
}