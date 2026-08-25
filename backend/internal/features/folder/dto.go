package folder

import "github.com/gelsoncosta/autoyetu/internal/model"

type CreateFolderRequest struct {
	Name           string  `json:"name" binding:"required,min=1,max=255"`
	ParentFolderID *string `json:"parent_folder_id"`
	Type           string  `json:"type"`
}

type UpdateFolderRequest struct {
	Name           *string `json:"name"`
	ParentFolderID *string `json:"parent_folder_id"`
}

type ListFoldersResult struct {
	Folders   []model.Folder `json:"folders"`
	Ancestors []model.Folder `json:"ancestors"`
}
