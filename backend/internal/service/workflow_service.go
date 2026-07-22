package service

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/repository"
)

type WorkflowService interface {
	CreateWorkflow(ctx context.Context, userID int, req *model.CreateWorkflowRequest) (*model.Workflow, error)
	GetWorkflow(ctx context.Context, id string, userID int) (*model.Workflow, error)
	GetWorkflows(ctx context.Context, userID int, search string, page, limit int) (*model.WorkflowListResponse, error)
	UpdateWorkflow(ctx context.Context, id string, userID int, req *model.UpdateWorkflowRequest) (*model.Workflow, error)
	DeleteWorkflow(ctx context.Context, id string, userID int) error
}

type workflowService struct {
	repo repository.WorkflowRepository
}

func NewWorkflowService(repo repository.WorkflowRepository) WorkflowService {
	return &workflowService{repo: repo}
}

func (s *workflowService) CreateWorkflow(ctx context.Context, userID int, req *model.CreateWorkflowRequest) (*model.Workflow, error) {
	w := &model.Workflow{
		Name:   req.Name,
		UserID: userID,
	}
	if err := s.repo.Create(ctx, w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *workflowService) GetWorkflow(ctx context.Context, id string, userID int) (*model.Workflow, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *workflowService) GetWorkflows(ctx context.Context, userID int, search string, page, limit int) (*model.WorkflowListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit
	workflows, total, err := s.repo.FindAllByUser(ctx, userID, search, offset, limit)
	if err != nil {
		return nil, err
	}

	totalPages := total / limit
	if total%limit > 0 {
		totalPages++
	}

	return &model.WorkflowListResponse{
		Workflows: workflows,
		Pagination: model.Pagination{
			CurrentPage: page,
			TotalPages:  totalPages,
			TotalItems:  total,
			Limit:       limit,
		},
	}, nil
}

func (s *workflowService) UpdateWorkflow(ctx context.Context, id string, userID int, req *model.UpdateWorkflowRequest) (*model.Workflow, error) {
	w, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		w.Name = *req.Name
	}
	if req.Nodes != nil {
		w.Nodes = *req.Nodes
	}
	if req.Connections != nil {
		w.Connections = *req.Connections
	}

	if err := s.repo.Update(ctx, w); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, id, userID)
}

func (s *workflowService) DeleteWorkflow(ctx context.Context, id string, userID int) error {
	return s.repo.Delete(ctx, id, userID)
}
