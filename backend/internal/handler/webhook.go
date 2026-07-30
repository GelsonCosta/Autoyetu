package handler

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WebhookHandler struct {
    db     *gorm.DB
    engine *orchestrator.Engine
    pool   *orchestrator.WorkerPool
    wsHub  *realtime.Hub
}

func NewWebhookHandler(db *gorm.DB, engine *orchestrator.Engine, pool *orchestrator.WorkerPool, wsHub *realtime.Hub) *WebhookHandler {
    return &WebhookHandler{
        db:     db,
        engine: engine,
        pool:   pool,
        wsHub:  wsHub,
    }
}

func (h *WebhookHandler) Trigger(c *gin.Context) {
    workflowID := c.Param("workflowId")

    var workflow model.Workflow
    if err := h.db.Where("id = ?", workflowID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    if workflow.ActiveVersion == 0 {
        c.JSON(http.StatusForbidden, gin.H{"error": "workflow não está publicado"})
        return
    }

    c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)
    
    body, err := io.ReadAll(c.Request.Body)
    if err != nil {
        c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload excede o limite máximo de 10MB"})
        return
    }
    defer c.Request.Body.Close()

    if workflow.WebhookSecret != "" {
        sig := c.GetHeader("X-Autoyetu-Signature")
        if sig == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "header X-Autoyetu-Signature em falta"})
            return
        }

        mac := hmac.New(sha256.New, []byte(workflow.WebhookSecret))
        mac.Write(body)
        expectedSig := hex.EncodeToString(mac.Sum(nil))

        if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "assinatura HMAC inválida"})
            return
        }
    }

    execution := model.Execution{
        ID:         uuid.New().String(),
        WorkflowID: workflowID,
        UserID:     workflow.CreatedByUserID,
        Version:    workflow.ActiveVersion,
        Status:     "QUEUED",
        StartedAt:  time.Now(),
    }
    if err := h.db.Create(&execution).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução"})
        return
    }

    webhookData := map[string]any{
        "webhook": map[string]any{
            "method":  c.Request.Method,
            "headers": c.Request.Header,
            "body":    parseBody(body, c.GetHeader("Content-Type")),
            "path":    c.Request.URL.Path,
        },
    }

    if h.pool != nil {
        submitted := h.pool.Submit(orchestrator.Job{
            ExecutionID:    execution.ID,
            WorkflowID:     workflowID,
            UserID:         workflow.CreatedByUserID,
            WorkspaceID:    workflow.WorkspaceID, // NOVO
            Version:        workflow.ActiveVersion,
            InitialContext: webhookData,
        })
        if !submitted {
            c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
            return
        }
    } else {
        var nodes []orchestrator.NodeData
        var connections []orchestrator.ConnectionData
        go func() {
            _, err := h.engine.ExecuteWithInitialContext(context.Background(), workflowID, execution.ID, nodes, connections, workflow.CreatedByUserID, workflow.WorkspaceID, h.wsHub, webhookData)
            if err != nil {
                h.wsHub.BroadcastToUser(workflow.CreatedByUserID, realtime.Event{Type: "execution-completed", Status: "failed"})
                return
            }
            h.wsHub.BroadcastToUser(workflow.CreatedByUserID, realtime.Event{Type: "execution-completed", Status: "success"})
        }()
    }

    c.JSON(http.StatusOK, gin.H{
        "message":      "webhook recebido, execução iniciada",
        "execution_id": execution.ID,
    })
}

func (h *WebhookHandler) TestTrigger(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")
    workflowID := c.Param("workflowId")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND workspace_id = ?", workflowID, workspaceID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)
    body, err := io.ReadAll(c.Request.Body)
    if err != nil {
        c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload excede o limite máximo de 10MB"})
        return
    }
    defer c.Request.Body.Close()

    version := workflow.DraftVersion
    var wv model.WorkflowVersion
    if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "versão do workflow não encontrada"})
        return
    }

    var snapshot model.WorkflowSnapshot
    json.Unmarshal(wv.Snapshot, &snapshot)
    execution := model.Execution{
        ID:         uuid.New().String(),
        WorkflowID: workflowID,
        UserID:     userID,
        Version:    version,
        Status:     "QUEUED",
        StartedAt:  time.Now(),
    }
    if err := h.db.Create(&execution).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução de teste"})
        return
    }

    webhookData := map[string]any{
        "$isTest": true,
        "webhook": map[string]any{
            "method":  c.Request.Method,
            "headers": c.Request.Header,
            "body":    parseBody(body, c.GetHeader("Content-Type")),
            "path":    c.Request.URL.Path,
        },
    }

    if h.pool != nil {
        submitted := h.pool.Submit(orchestrator.Job{
            ExecutionID:    execution.ID,
            WorkflowID:     workflowID,
            UserID:         userID,
            WorkspaceID:    workspaceID, // NOVO
            Version:        version,
            InitialContext: webhookData,
        })
        if !submitted {
            c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
            return
        }
    } else {
        var nodes []orchestrator.NodeData
        var connections []orchestrator.ConnectionData
        go func() {
            _, err := h.engine.ExecuteWithInitialContext(context.Background(), workflowID, execution.ID, nodes, connections, userID, workspaceID, h.wsHub, webhookData)
            if err != nil {
                h.wsHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "failed"})
                return
            }
            h.wsHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "success"})
        }()
    }

    c.JSON(http.StatusOK, gin.H{
        "message":      "webhook de teste recebido, execução do rascunho iniciada",
        "execution_id": execution.ID,
    })
}

func parseBody(body []byte, contentType string) any {
    if len(body) == 0 {
        return nil
    }

    if len(contentType) > 0 && (contentType == "application/json" || contentType == "text/json") {
        var jsonBody any
        if err := json.Unmarshal(body, &jsonBody); err == nil {
            return jsonBody
        }
    }

    return string(body)
}