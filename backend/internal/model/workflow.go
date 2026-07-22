package model

import "time"

type Workflow struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	UserID      int          `json:"user_id"`
	Nodes       []Node       `json:"nodes,omitempty"`
	Connections []Connection `json:"connections,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type WorkflowListResponse struct {
	Workflows  []Workflow `json:"workflows"`
	Pagination Pagination `json:"pagination"`
}

type CreateWorkflowRequest struct {
	Name string `json:"name" validate:"required,min=2,max=255"`
}

type UpdateWorkflowRequest struct {
	Name        *string      `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Nodes       *[]Node      `json:"nodes,omitempty"`
	Connections *[]Connection `json:"connections,omitempty"`
}
