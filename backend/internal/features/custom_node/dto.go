package custom_node

import (
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

type CreateCustomNodeInput struct {
	Name            string               `json:"name" binding:"required"`
	Type            model.CustomNodeType `json:"type" binding:"required"`
	Descriptor      model.JSON           `json:"descriptor" binding:"required"`
	ExecutionConfig model.JSON           `json:"execution_config" binding:"required"`
	IntegrationID   string               `json:"integration_id"`
	GroupID         string               `json:"group_id"`
	FolderID        *string              `json:"folder_id"`
}

type UpdateCustomNodeInput struct {
	Name            string               `json:"name"`
	Type            model.CustomNodeType `json:"type"`
	Descriptor      model.JSON           `json:"descriptor"`
	ExecutionConfig model.JSON           `json:"execution_config"`
	FolderID        *string              `json:"folder_id"`
	IntegrationID   string               `json:"integration_id"`
	GroupID         string               `json:"group_id"`
}

type ExportCustomNodesPackage struct {
	Version         string             `json:"version"`
	ExportedAt      time.Time          `json:"exported_at"`
	SourceWorkspace string             `json:"source_workspace_id"`
	Folders         []model.Folder     `json:"folders"`
	CustomNodes     []model.CustomNode `json:"custom_nodes"`
}

type ImportCustomNodesInput struct {
	ConflictStrategy string                   `json:"conflict_strategy"` // "KEEP_BOTH" | "OVERWRITE" | "SKIP"
	TargetFolderID   *string                  `json:"target_folder_id"`
	Package          ExportCustomNodesPackage `json:"package"`
}

type ImportCustomNodesResult struct {
	ImportedCount    int `json:"imported_count"`
	OverwrittenCount int `json:"overwritten_count"`
	SkippedCount     int `json:"skipped_count"`
	CopiesCreated    int `json:"copies_created"`
}

type PublishedVerDesc struct {
	Version    int                            `json:"version"`
	IsActive   bool                           `json:"is_active"`
	Status     string                         `json:"status"`
	Descriptor node_definition.NodeDescriptor `json:"descriptor"`
}
