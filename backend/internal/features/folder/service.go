package folder

import (
	"errors"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List(workspaceID, userRole, parentID, folderType string, all bool) (*ListFoldersResult, error) {
	if folderType == "" {
		folderType = "WORKFLOW"
	}

	var folders []model.Folder
	var query *gorm.DB
	if userRole == "admin" && folderType == "CUSTOM_NODE" {
		query = s.db.Model(&model.Folder{})
	} else {
		query = s.db.Where("workspace_id = ?", workspaceID)
	}

	if folderType != "all" {
		query = query.Where("type = ?", folderType)
	}

	if !all {
		if parentID != "" {
			query = query.Where("parent_folder_id = ?", parentID)
		} else {
			query = query.Where("parent_folder_id IS NULL")
		}
	}

	if err := query.Order("name ASC").Find(&folders).Error; err != nil {
		return nil, err
	}

	var ancestors []model.Folder
	if parentID != "" {
		currentID := parentID
		for i := 0; i < 20; i++ {
			if currentID == "" {
				break
			}
			var folder model.Folder
			if err := s.db.Where("id = ? AND workspace_id = ?", currentID, workspaceID).First(&folder).Error; err != nil {
				break
			}
			ancestors = append([]model.Folder{folder}, ancestors...)
			if folder.ParentFolderID != nil {
				currentID = *folder.ParentFolderID
			} else {
				currentID = ""
			}
		}
	} else {
		ancestors = []model.Folder{}
	}

	return &ListFoldersResult{
		Folders:   folders,
		Ancestors: ancestors,
	}, nil
}

func (s *Service) Create(workspaceID string, req CreateFolderRequest) (*model.Folder, error) {
	folderType := req.Type
	if folderType == "" {
		folderType = "WORKFLOW"
	}

	if req.ParentFolderID != nil {
		var parent model.Folder
		if err := s.db.Where("id = ? AND workspace_id = ?", *req.ParentFolderID, workspaceID).First(&parent).Error; err != nil {
			return nil, errors.New("pasta pai inválida")
		}
	}

	var count int64
	if req.ParentFolderID != nil {
		s.db.Model(&model.Folder{}).Where("workspace_id = ? AND type = ? AND parent_folder_id = ? AND LOWER(name) = LOWER(?)", workspaceID, folderType, *req.ParentFolderID, req.Name).Count(&count)
	} else {
		s.db.Model(&model.Folder{}).Where("workspace_id = ? AND type = ? AND parent_folder_id IS NULL AND LOWER(name) = LOWER(?)", workspaceID, folderType, req.Name).Count(&count)
	}
	if count > 0 {
		return nil, errors.New("já existe uma pasta com esse nome neste diretório")
	}

	folder := model.Folder{
		ID:             uuid.New().String(),
		WorkspaceID:    workspaceID,
		ParentFolderID: req.ParentFolderID,
		Name:           req.Name,
		Type:           folderType,
	}

	if err := s.db.Create(&folder).Error; err != nil {
		return nil, err
	}

	return &folder, nil
}

func (s *Service) Update(id, workspaceID string, req UpdateFolderRequest) (*model.Folder, error) {
	var folder model.Folder
	if err := s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&folder).Error; err != nil {
		return nil, errors.New("pasta não encontrada")
	}

	if req.Name != nil {
		folder.Name = *req.Name
	}
	if req.ParentFolderID != nil {
		if *req.ParentFolderID == id {
			return nil, errors.New("uma pasta não pode ser movida para dentro dela mesma")
		}
		folder.ParentFolderID = req.ParentFolderID
	}

	var count int64
	if folder.ParentFolderID != nil {
		s.db.Model(&model.Folder{}).Where("workspace_id = ? AND parent_folder_id = ? AND LOWER(name) = LOWER(?) AND id != ?", workspaceID, *folder.ParentFolderID, folder.Name, id).Count(&count)
	} else {
		s.db.Model(&model.Folder{}).Where("workspace_id = ? AND parent_folder_id IS NULL AND LOWER(name) = LOWER(?) AND id != ?", workspaceID, folder.Name, id).Count(&count)
	}
	if count > 0 {
		return nil, errors.New("já existe uma pasta com esse nome no diretório de destino")
	}

	if err := s.db.Save(&folder).Error; err != nil {
		return nil, err
	}

	return &folder, nil
}

// ErrFolderNotFound: a pasta não existe no workspace de quem pede.
var ErrFolderNotFound = errors.New("pasta não encontrada")

func (s *Service) Delete(id, workspaceID string) error {
	var n int64
	s.db.Model(&model.Folder{}).Where("id = ? AND workspace_id = ?", id, workspaceID).Count(&n)
	if n == 0 {
		return ErrFolderNotFound
	}
	s.db.Model(&model.Workflow{}).Where("folder_id = ? AND workspace_id = ?", id, workspaceID).Update("folder_id", nil)
	s.db.Model(&model.CustomNode{}).Where("folder_id = ? AND workspace_id = ?", id, workspaceID).Update("folder_id", nil)
	s.db.Model(&model.Folder{}).Where("parent_folder_id = ? AND workspace_id = ?", id, workspaceID).Update("parent_folder_id", nil)

	return s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).Delete(&model.Folder{}).Error
}
