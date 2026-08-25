package execution

import (
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

type ListExecutionsResult struct {
	Executions []model.Execution `json:"executions"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	Limit      int               `json:"limit"`
	TotalPages int64             `json:"totalPages"`
}

type ExecuteRequestBody struct {
	PinnedData map[string]any `json:"pinnedData"`
	InputData  map[string]any `json:"inputData"`
}

type UpdateNodeNameRequest struct {
	NodeName string `json:"node_name" binding:"required"`
}

type ExecuteOptionsInput struct {
	WorkflowID  string
	WorkspaceID string
	UserID      uint
	Role        string
	Version     string
	NodeID      string
	Mode        string
	IsEditor    bool
	PinnedData  map[string]orchestrator.WorkflowContext
	InputData   map[string]any
}
