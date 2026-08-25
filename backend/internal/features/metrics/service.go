package metrics

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"gorm.io/gorm"
)

type Service struct {
	db   *gorm.DB
	pool *orchestrator.WorkerPool
}

func NewService(db *gorm.DB, pool *orchestrator.WorkerPool) *Service {
	return &Service{
		db:   db,
		pool: pool,
	}
}

func (s *Service) GetAdminMetrics(ctx context.Context) AdminMetricsResponse {
	stats := map[string]int{
		"workers":    0,
		"queue_size": 0,
		"queue_used": 0,
	}
	if s.pool != nil {
		stats = s.pool.Stats()
	}

	load := 0.0
	if stats["workers"] > 0 {
		load = float64(stats["queue_used"]) / float64(stats["workers"])
	}

	var totalUsers int64
	var totalWorkflows int64
	var totalExecutions int64

	if s.db != nil {
		s.db.Model(&model.User{}).Count(&totalUsers)
		s.db.Model(&model.Workflow{}).Count(&totalWorkflows)
		s.db.Model(&model.Execution{}).Count(&totalExecutions)
	}

	nodesExecuted := redis.GetMetric(ctx, "nodes:executed")
	workflowsExecuted := redis.GetMetric(ctx, "workflows:executed")

	return AdminMetricsResponse{
		Role:              "admin",
		Workers:           stats["workers"],
		QueueUsed:         stats["queue_used"],
		QueueSize:         stats["queue_size"],
		LoadPerWorker:     load,
		TotalUsers:        totalUsers,
		TotalWorkflows:    totalWorkflows,
		TotalExecutions:   totalExecutions,
		NodesExecuted:     nodesExecuted,
		WorkflowsExecuted: workflowsExecuted,
	}
}

func (s *Service) GetUserMetrics(workspaceID string) UserMetricsResponse {
	var userWorkflows int64
	var userExecutions int64
	var userSuccessExecutions int64
	var userFailedExecutions int64

	if s.db != nil {
		s.db.Model(&model.Workflow{}).Where("workspace_id = ?", workspaceID).Count(&userWorkflows)

		s.db.Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID).
			Count(&userExecutions)

		s.db.Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ? AND executions.status = ?", workspaceID, "SUCCESS").
			Count(&userSuccessExecutions)

		s.db.Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ? AND executions.status = ?", workspaceID, "FAILED").
			Count(&userFailedExecutions)
	}

	return UserMetricsResponse{
		Role:              "user",
		UserWorkflows:     userWorkflows,
		UserExecutions:    userExecutions,
		SuccessExecutions: userSuccessExecutions,
		FailedExecutions:  userFailedExecutions,
	}
}
