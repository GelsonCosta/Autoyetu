package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ExecuteHandler struct {
    db     *gorm.DB
    engine *orchestrator.Engine
    pool   *orchestrator.WorkerPool
    sseHub *realtime.Hub
}

func NewExecuteHandler(
    db *gorm.DB,
    engine *orchestrator.Engine,
    pool *orchestrator.WorkerPool,
    sseHub *realtime.Hub,
) *ExecuteHandler {
    return &ExecuteHandler{
        db:     db,
        engine: engine,
        pool:   pool,
        sseHub: sseHub,
    }
}

func (h *ExecuteHandler) Execute(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID") // NOVO
    workflowID := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND workspace_id = ?", workflowID, workspaceID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    version := workflow.DraftVersion
    if c.Query("version") == "active" && workflow.ActiveVersion > 0 {
        version = workflow.ActiveVersion
    }

     // NOVA LÓGICA: Ler a versão e desserializar o Snapshot
    var wv model.WorkflowVersion
    if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "versão do workflow não encontrada"})
        return
    }

    var snapshot model.WorkflowSnapshot
    json.Unmarshal(wv.Snapshot, &snapshot)

    nodes := snapshot.Nodes
    connections := snapshot.Connections

    var hasTrigger bool
    for _, node := range nodes {
        if isTriggerNode(node.Type) {
            hasTrigger = true
            hasConnection := false
            for _, conn := range connections {
                if conn.FromNodeID == node.ID {
                    hasConnection = true
                    break
                }
            }
            if !hasConnection {
                c.JSON(http.StatusBadRequest, gin.H{"error": "o trigger não está conectado a nenhum node"})
                return
            }
        }
    }
    if !hasTrigger {
        c.JSON(http.StatusBadRequest, gin.H{"error": "workflow não tem um trigger configurado"})
        return
    }

    execution := model.Execution{
        ID:         uuid.New().String(),
        WorkflowID: workflowID,
        UserID:     userID,
        Version:    version,
        Status:     "QUEUED",
        StartedAt:  time.Now(),
    }
    if err := h.db.Create(&execution).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução"})
        return
    }

    isTest := c.Query("test") == "true"
    initialCtx := map[string]any{"$isTest": isTest}

    job := orchestrator.Job{
        ExecutionID:    execution.ID,
        WorkflowID:     workflowID,
        UserID:         userID,
        WorkspaceID:    workspaceID, // NOVO
        Version:        version,
        InitialContext: initialCtx,
    }

    if h.pool != nil {
        submitted := h.pool.Submit(job)
        if !submitted {
            errMsg := "sistema ocupado, fila Redis cheia ou indisponível"
            now := time.Now()
            h.db.Model(&execution).Updates(map[string]any{
                "status":       "FAILED",
                "error":        errMsg,
                "completed_at": now,
            })
            c.JSON(http.StatusServiceUnavailable, gin.H{"error": errMsg})
            return
        }
    } else {
        var engineNodes []orchestrator.NodeData
        for _, n := range nodes {
            engineNodes = append(engineNodes, orchestrator.NodeData{ID: n.ID, Type: n.Type, Data: map[string]any(n.Data)})
        }
        var engineConns []orchestrator.ConnectionData
        for _, conn := range connections {
            fromPort := conn.FromOutput
            if fromPort == "" {
                fromPort = "main"
            }
            toPort := conn.ToInput
            if toPort == "" {
                toPort = "main"
            }
            engineConns = append(engineConns, orchestrator.ConnectionData{
                FromNodeID: conn.FromNodeID, FromPort: fromPort,
                ToNodeID: conn.ToNodeID, ToPort: toPort,
            })
        }

        go func() {
            _, err := h.engine.ExecuteWithInitialContext(context.Background(), workflowID, execution.ID, engineNodes, engineConns, userID, workspaceID, h.sseHub, initialCtx)
            if err != nil && h.sseHub != nil {
                h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "failed"})
            } else if h.sseHub != nil {
                h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "success"})
            }
        }()
    }

    c.JSON(http.StatusAccepted, gin.H{
        "execution_id": execution.ID,
        "status":       "QUEUED",
    })
}

func isTriggerNode(nodeType string) bool {
    return nodeType == "MANUAL_TRIGGER" ||
        nodeType == "WEBHOOK_TRIGGER" ||
        nodeType == "POLLING_TRIGGER" ||
        nodeType == "CRON_TRIGGER" ||
        strings.HasSuffix(nodeType, "_TRIGGER") ||
        strings.Contains(nodeType, "TRIGGER")
}