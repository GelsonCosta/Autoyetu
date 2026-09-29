package execution

import (
	"errors"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

type Service struct {
	db     *gorm.DB
	pool   *orchestrator.WorkerPool
	engine *orchestrator.Engine
}

func NewService(db *gorm.DB, pool *orchestrator.WorkerPool, engine *orchestrator.Engine) *Service {
	return &Service{
		db:     db,
		pool:   pool,
		engine: engine,
	}
}

func (s *Service) List(workspaceID, userRole string, page, limit int, status string) (*ListExecutionsResult, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var query *gorm.DB
	var countQuery *gorm.DB

	if userRole == "admin" && (workspaceID == "system" || workspaceID == "") {
		query = s.db.
			Preload("Workflow").
			Joins("JOIN workflows ON workflows.id = executions.workflow_id")
		countQuery = s.db.
			Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id")
	} else {
		query = s.db.
			Preload("Workflow").
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID)
		countQuery = s.db.
			Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID)
	}

	if status != "" && status != "all" {
		query = query.Where("executions.status = ?", status)
		countQuery = countQuery.Where("executions.status = ?", status)
	}

	var executions []model.Execution
	if err := query.
		Order("started_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&executions).Error; err != nil {
		return nil, err
	}

	var total int64
	countQuery.Count(&total)

	totalPages := (total + int64(limit) - 1) / int64(limit)

	return &ListExecutionsResult{
		Executions: executions,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) Get(id, workspaceID string, userID uint, role string) (*model.Execution, error) {
	var execution model.Execution
	if err := s.db.
		Preload("Workflow").
		Where("id = ?", id).
		First(&execution).Error; err != nil {
		return nil, errors.New("execução não encontrada")
	}

	if execution.Workflow.WorkspaceID != workspaceID {
		return nil, errors.New("execução não encontrada")
	}

	if execution.UserID != userID {
		if role == "admin" {
			return nil, errors.New("forbidden: Administradores não têm acesso aos inputs e outputs confidenciais das execuções dos utilizadores.")
		}
		return nil, errors.New("execução não encontrada")
	}

	return &execution, nil
}

func (s *Service) Resume(id, workspaceID string, userID uint, role string) error {
	var execution model.Execution
	if err := s.db.Where("id = ?", id).First(&execution).Error; err != nil {
		return errors.New("execução não encontrada")
	}

	var wf model.Workflow
	if err := s.db.First(&wf, "id = ?", execution.WorkflowID).Error; err != nil || wf.WorkspaceID != workspaceID {
		return errors.New("execução não encontrada")
	}

	if execution.UserID != userID {
		if role == "admin" {
			return errors.New("forbidden: Administradores não podem retomar execuções de utilizadores.")
		}
		return errors.New("execução não encontrada")
	}

	if execution.Status != "PAUSED" {
		return errors.New("execução não está pausada")
	}

	if err := s.db.Model(&execution).Updates(map[string]any{
		"resume_approved": true,
		"status":          "QUEUED",
	}).Error; err != nil {
		return fmt.Errorf("falha ao aprovar execução: %w", err)
	}

	if s.pool == nil {
		return errors.New("worker pool indisponível")
	}

	submitted := s.pool.Submit(orchestrator.Job{
		ExecutionID: execution.ID,
		WorkflowID:  execution.WorkflowID,
		UserID:      execution.UserID,
		WorkspaceID: workspaceID,
	})
	if !submitted {
		return errors.New("fila Redis cheia ou indisponível")
	}

	return nil
}

func (s *Service) GetLogs(executionID, workspaceID string, userID uint, role string) ([]model.ExecutionLog, error) {
	var execution model.Execution
	if err := s.db.Where("id = ?", executionID).First(&execution).Error; err != nil {
		return nil, errors.New("execução não encontrada")
	}

	var wf model.Workflow
	if err := s.db.First(&wf, "id = ?", execution.WorkflowID).Error; err != nil || wf.WorkspaceID != workspaceID {
		return nil, errors.New("execução não encontrada")
	}

	if execution.UserID != userID {
		if role == "admin" {
			return nil, errors.New("forbidden: Administradores não têm acesso aos logs confidenciais de execuções dos utilizadores.")
		}
		return nil, errors.New("execução não encontrada")
	}

	var logs []model.ExecutionLog
	if err := s.db.Where("execution_id = ?", executionID).
		Order("created_at ASC").
		Find(&logs).Error; err != nil {
		return nil, err
	}

	return logs, nil
}

func (s *Service) UpdateNodeName(executionID, nodeID, workspaceID string, userID uint, nodeName string) error {
	var execution model.Execution
	if err := s.db.Where("id = ?", executionID).First(&execution).Error; err != nil {
		return errors.New("execução não encontrada")
	}

	var wf model.Workflow
	if err := s.db.First(&wf, "id = ?", execution.WorkflowID).Error; err != nil || wf.WorkspaceID != workspaceID {
		return errors.New("execução não encontrada")
	}

	if execution.UserID != userID {
		return errors.New("execução não encontrada")
	}

	result := s.db.Model(&model.ExecutionLog{}).
		Where("execution_id = ? AND node_id = ?", executionID, nodeID).
		Update("node_name", nodeName)

	if result.RowsAffected == 0 {
		return errors.New("node não encontrado nos logs")
	}

	return nil
}

func (s *Service) VerifyBinaryAccess(executionID, workspaceID, userRole string) (*model.Execution, error) {
	var execution model.Execution
	query := s.db.Joins("JOIN workflows ON workflows.id = executions.workflow_id").Where("executions.id = ?", executionID)
	if userRole != "admin" || (workspaceID != "system" && workspaceID != "") {
		query = query.Where("workflows.workspace_id = ?", workspaceID)
	}

	if err := query.First(&execution).Error; err != nil {
		return nil, errors.New("Execution not found or access denied")
	}

	return &execution, nil
}

func (s *Service) PrepareExecution(input ExecuteOptionsInput) (*model.Workflow, model.WorkflowSnapshot, orchestrator.ExecutionOptions, error) {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", input.WorkflowID, input.WorkspaceID).First(&workflow).Error; err != nil {
		return nil, model.WorkflowSnapshot{}, orchestrator.ExecutionOptions{}, errors.New("workflow não encontrado")
	}

	version := workflow.DraftVersion
	if input.Version == "active" && workflow.ActiveVersion > 0 {
		version = workflow.ActiveVersion
	}

	var wv model.WorkflowVersion
	if err := s.db.Where("workflow_id = ? AND version = ?", input.WorkflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
		return nil, model.WorkflowSnapshot{}, orchestrator.ExecutionOptions{}, errors.New("versão do workflow não encontrada")
	}

	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(wv.Snapshot, &snapshot)

	var execOptions orchestrator.ExecutionOptions
	execOptions.IsTest = input.IsEditor

	if execOptions.IsTest {
		execOptions.PersistenceMode = "in_memory"
	} else {
		execOptions.PersistenceMode = "redis_only"
	}

	if input.NodeID != "" && input.Mode != "full" {
		execOptions.Mode = input.Mode
		execOptions.TargetNodeID = input.NodeID
		execOptions.SkipTriggerCheck = (input.Mode == "single")
	}

	execOptions.PinnedData = input.PinnedData
	if execOptions.PinnedData == nil {
		execOptions.PinnedData = make(map[string]orchestrator.WorkflowContext)
	}

	return &workflow, snapshot, execOptions, nil
}
