package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Workspace struct {
    ID        string             `json:"id" gorm:"type:uuid;primaryKey"`
    Name      string             `json:"name" gorm:"size:255;not null"`
    Type      string             `json:"type" gorm:"size:20;not null;default:personal"` // 'personal' ou 'team'
    OwnerID   uint               `json:"owner_id" gorm:"not null"`
    Owner     User               `json:"owner,omitempty" gorm:"foreignKey:OwnerID;constraint:OnDelete:CASCADE"`
    Members   []WorkspaceMember  `json:"members,omitempty" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    Folders   []Folder           `json:"folders,omitempty" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    CreatedAt time.Time          `json:"created_at"`
    UpdatedAt time.Time          `json:"updated_at"`
}

type WorkspaceMember struct {
    ID          string    `json:"id" gorm:"type:uuid;primaryKey"`
    WorkspaceID string    `json:"workspace_id" gorm:"type:uuid;not null;uniqueIndex:idx_workspace_user_unique"`
    Workspace   Workspace `json:"-" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    UserID      uint      `json:"user_id" gorm:"not null;uniqueIndex:idx_workspace_user_unique"`
    User        User      `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
    Role        string    `json:"role" gorm:"size:20;not null;default:editor"` // 'admin', 'editor', 'viewer'
    JoinedAt    time.Time `json:"joined_at"`
}

// Hook para gerar UUID automaticamente antes de criar
func (w *Workspace) BeforeCreate(tx *gorm.DB) (err error) {
    if w.ID == "" {
        w.ID = uuid.New().String()
    }
    return
}

func (wm *WorkspaceMember) BeforeCreate(tx *gorm.DB) (err error) {
    if wm.ID == "" {
        wm.ID = uuid.New().String()
    }
    return
}