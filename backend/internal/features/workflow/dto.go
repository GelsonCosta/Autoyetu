package workflow

import "github.com/gelsoncosta/autoyetu/internal/model"

type CreateWorkflowRequest struct {
	Name     string  `json:"name" binding:"required,min=2,max=255"`
	FolderID *string `json:"folder_id"`
}

type CreateWorkflowInput struct {
	Name        string
	FolderID    *string
	WorkspaceID string
	UserID      uint
}

type UpdateWorkflowRequest struct {
	Name          *string            `json:"name"`
	WebhookSecret *string            `json:"webhook_secret"`
	Nodes         []model.Node       `json:"nodes"`
	Connections   []model.Connection `json:"connections"`
	FolderID      *string            `json:"folder_id"`
}

type PublishWorkflowRequest struct {
	Version int `json:"version"`
}

type EvalExpressionRequest struct {
	Expression string         `json:"expression"`
	Context    map[string]any `json:"context"`
}

type EvalExpressionResponse struct {
	Success bool   `json:"success"`
	Result  any    `json:"result"`
	Type    string `json:"type"`
	Error   string `json:"error,omitempty"`
}
