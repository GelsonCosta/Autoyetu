package handler

import (
	"context"
	"net/http"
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
    workflowID := c.Param("id")

    var workflow model.Workflow
    if err := h.db.
        Preload("Nodes").
        Preload("Connections").
        Where("id = ? AND user_id = ?", workflowID, userID).
        First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    // Validar se o trigger está conectado a pelo menos um node
    var hasTrigger bool
    for _, node := range workflow.Nodes {
        if node.Type == "MANUAL_TRIGGER" || node.Type == "WEBHOOK_TRIGGER" {
            hasTrigger = true
            hasConnection := false
            for _, conn := range workflow.Connections {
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
        Status:     "QUEUED",
        StartedAt:  time.Now(),
    }
    if err := h.db.Create(&execution).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução"})
        return
    }

    // O job agora só precisa dos IDs. O WorkerPool vai carregar o workflow do DB.
    // Isto garante que o worker usa a versão mais recente do workflow e separa
    // a submissão da execução.
    job := orchestrator.Job{
        ExecutionID: execution.ID,
        WorkflowID:  workflowID,
        UserID:      userID,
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
        // Fallback: se o pool não existir (não deverá acontecer em prod), corremos em goroutine.
        // Para isto funcionar, carregamos os nodes/conns aqui.
        var nodes []orchestrator.NodeData
        for _, n := range workflow.Nodes {
            nodes = append(nodes, orchestrator.NodeData{ID: n.ID, Type: n.Type, Data: map[string]any(n.Data)})
        }
        var connections []orchestrator.ConnectionData
        for _, conn := range workflow.Connections {
            fromPort := conn.FromOutput
            if fromPort == "" {
                fromPort = "main"
            }
            toPort := conn.ToInput
            if toPort == "" {
                toPort = "main"
            }
            connections = append(connections, orchestrator.ConnectionData{
                FromNodeID: conn.FromNodeID, FromPort: fromPort,
                ToNodeID: conn.ToNodeID, ToPort: toPort,
            })
        }

        go func() {
            _, err := h.engine.Execute(context.Background(), workflowID, execution.ID, nodes, connections, userID, h.sseHub)
            if err != nil && h.sseHub != nil {
                h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", Status: "failed"})
            } else if h.sseHub != nil {
                h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", Status: "success"})
            }
        }()
    }

    c.JSON(http.StatusAccepted, gin.H{
        "execution_id": execution.ID,
        "status":       "QUEUED",
    })
}