package metrics

import (
	"context"
	"fmt"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	json "github.com/goccy/go-json"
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
	waiting, processing, total := redis.QueueStats(ctx)
	execPerSec := redis.GetExecutionsPerSecond(ctx)

	workersCount := 0
	if s.pool != nil {
		stats := s.pool.Stats()
		workersCount = stats["workers"]
	}

	load := 0.0
	loadPerc := 0.0
	if workersCount > 0 {
		load = float64(total) / float64(workersCount)
		loadPerc = (float64(processing) / float64(workersCount)) * 100.0
		if loadPerc > 100.0 {
			loadPerc = 100.0
		}
	}

	// Try reading cached admin counts from Redis (2s TTL)
	cacheKey := "metrics:cache:admin"
	if redis.Client != nil {
		if cached, err := redis.Client.Get(ctx, cacheKey).Result(); err == nil && cached != "" {
			var resp AdminMetricsResponse
			if err := json.Unmarshal([]byte(cached), &resp); err == nil {
				// Inject live real-time queue numbers and execution rate
				resp.Workers = workersCount
				resp.QueueWaiting = waiting
				resp.QueueProcessing = processing
				resp.QueueTotal = total
				resp.QueueUsed = int(total)
				resp.ExecutionsPerSecond = execPerSec
				resp.LoadPerWorker = load
				resp.LoadPercentage = loadPerc
				return resp
			}
		}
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

	resp := AdminMetricsResponse{
		Role:                "admin",
		Workers:             workersCount,
		QueueUsed:           int(total),
		QueueSize:           -1,
		QueueWaiting:        waiting,
		QueueProcessing:     processing,
		QueueTotal:          total,
		ExecutionsPerSecond: execPerSec,
		LoadPercentage:      loadPerc,
		LoadPerWorker:       load,
		TotalUsers:          totalUsers,
		TotalWorkflows:      totalWorkflows,
		TotalExecutions:     totalExecutions,
		NodesExecuted:       nodesExecuted,
		WorkflowsExecuted:   workflowsExecuted,
	}

	if redis.Client != nil {
		if data, err := json.Marshal(resp); err == nil {
			redis.Client.Set(ctx, cacheKey, string(data), 2*time.Second)
		}
	}

	return resp
}

func (s *Service) GetUserMetrics(ctx context.Context, workspaceID string) UserMetricsResponse {
	waiting, processing, total := redis.QueueStats(ctx)
	execPerSec := redis.GetExecutionsPerSecond(ctx)

	workersCount := 0
	if s.pool != nil {
		stats := s.pool.Stats()
		workersCount = stats["workers"]
	}

	loadPerc := 0.0
	if workersCount > 0 {
		loadPerc = (float64(processing) / float64(workersCount)) * 100.0
		if loadPerc > 100.0 {
			loadPerc = 100.0
		}
	}

	// Try reading cached user metrics from Redis (2s TTL)
	cacheKey := fmt.Sprintf("metrics:cache:ws:%s", workspaceID)
	if redis.Client != nil && workspaceID != "" {
		if cached, err := redis.Client.Get(ctx, cacheKey).Result(); err == nil && cached != "" {
			var resp UserMetricsResponse
			if err := json.Unmarshal([]byte(cached), &resp); err == nil {
				// Inject live real-time queue numbers and execution rate
				resp.QueueWaiting = waiting
				resp.QueueProcessing = processing
				resp.QueueTotal = total
				resp.Workers = workersCount
				resp.ExecutionsPerSecond = execPerSec
				resp.LoadPercentage = loadPerc
				return resp
			}
		}
	}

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

	resp := UserMetricsResponse{
		Role:                "user",
		UserWorkflows:       userWorkflows,
		UserExecutions:      userExecutions,
		SuccessExecutions:   userSuccessExecutions,
		FailedExecutions:    userFailedExecutions,
		QueueWaiting:        waiting,
		QueueProcessing:     processing,
		QueueTotal:          total,
		ExecutionsPerSecond: execPerSec,
		Workers:             workersCount,
		LoadPercentage:      loadPerc,
	}

	if redis.Client != nil && workspaceID != "" {
		if data, err := json.Marshal(resp); err == nil {
			redis.Client.Set(ctx, cacheKey, string(data), 2*time.Second)
		}
	}

	return resp
}
