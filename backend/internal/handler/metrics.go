package handler

import (
	"context"
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MetricsHandler struct {
    db   *gorm.DB
    pool *orchestrator.WorkerPool
}

func NewMetricsHandler(db *gorm.DB, pool *orchestrator.WorkerPool) *MetricsHandler {
    return &MetricsHandler{
        db:   db,
        pool: pool,
    }
}

func (h *MetricsHandler) GetMetrics(c *gin.Context) {
    userID := c.GetUint("userID")
    role, _ := c.Get("userRole")
    workspaceID := c.GetString("workspaceID")
    ctx := context.Background()

    if role == "admin" {
        stats := map[string]int{
            "workers":    0,
            "queue_size": 0,
            "queue_used": 0,
        }
        if h.pool != nil {
            stats = h.pool.Stats()
        }

        load := 0.0
        if stats["queue_size"] > 0 {
            load = float64(stats["queue_used"]) / float64(stats["queue_size"]) * 100.0
        }

        var totalUsers int64
        var totalWorkflows int64
        var totalExecutions int64

        if h.db != nil {
            h.db.Model(&model.User{}).Count(&totalUsers)
            h.db.Model(&model.Workflow{}).Count(&totalWorkflows)
            h.db.Model(&model.Execution{}).Count(&totalExecutions)
        }

        nodesExecuted := redis.GetMetric(ctx, "nodes:executed")
        workflowsExecuted := redis.GetMetric(ctx, "workflows:executed")

        c.JSON(http.StatusOK, gin.H{
            "role":               "admin",
            "workers":            stats["workers"],
            "queue_used":         stats["queue_used"],
            "queue_size":         stats["queue_size"],
            "load_percentage":    load,
            "total_users":        totalUsers,
            "total_workflows":    totalWorkflows,
            "total_executions":   totalExecutions,
            "nodes_executed":     nodesExecuted,
            "workflows_executed": workflowsExecuted,
        })
        return
    }

    var userWorkflows int64
    var userExecutions int64
    var userSuccessExecutions int64
    var userFailedExecutions int64

    if h.db != nil {
        // Filtra por WorkspaceID em vez de UserID
        h.db.Model(&model.Workflow{}).Where("workspace_id = ?", workspaceID).Count(&userWorkflows)
        
        h.db.Model(&model.Execution{}).
            Joins("JOIN workflows ON workflows.id = executions.workflow_id").
            Where("workflows.workspace_id = ?", workspaceID).
            Count(&userExecutions)
            
        h.db.Model(&model.Execution{}).
            Joins("JOIN workflows ON workflows.id = executions.workflow_id").
            Where("workflows.workspace_id = ? AND executions.status = ?", workspaceID, "SUCCESS").
            Count(&userSuccessExecutions)
            
        h.db.Model(&model.Execution{}).
            Joins("JOIN workflows ON workflows.id = executions.workflow_id").
            Where("workflows.workspace_id = ? AND executions.status = ?", workspaceID, "FAILED").
            Count(&userFailedExecutions)
    }

    _ = userID // Mantido para o caso de precisar de lógica personalizada no futuro

    c.JSON(http.StatusOK, gin.H{
        "role":               "user",
        "user_workflows":     userWorkflows,
        "user_executions":    userExecutions,
        "success_executions": userSuccessExecutions,
        "failed_executions":  userFailedExecutions,
    })
}