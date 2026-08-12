package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Folder struct {
    ID            string    `json:"id" gorm:"type:uuid;primaryKey"`
    WorkspaceID   string    `json:"workspace_id" gorm:"type:uuid;not null;index"`
    Workspace     Workspace `json:"-" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    ParentFolderID *string  `json:"parent_folder_id,omitempty" gorm:"type:uuid;index"`
    ParentFolder  *Folder   `json:"-" gorm:"foreignKey:ParentFolderID;constraint:OnDelete:CASCADE"`
    Name          string    `json:"name" gorm:"size:255;not null"`
    Type          string    `json:"type" gorm:"size:50;default:'WORKFLOW';index"`
    CreatedAt     time.Time `json:"created_at"`
    UpdatedAt     time.Time `json:"updated_at"`
}

func (f *Folder) BeforeCreate(tx *gorm.DB) (err error) {
    if f.ID == "" {
        f.ID = uuid.New().String()
    }
    return
}