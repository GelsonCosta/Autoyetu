package handler

import (
	"context"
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

// Trigger é chamado pelo endpoint público POST /api/webhooks/:workflowId
func (h *WebhookHandler) Trigger(c *gin.Context) {
	workflowID := c.Param("workflowId")

	// Buscar workflow (não verifica user - é endpoint público)
	var workflow model.Workflow
	if err := h.db.
		Preload("Nodes").
		Preload("Connections").
		Where("id = ?", workflowID).
		First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	// Verificar se tem um WEBHOOK_TRIGGER e se está conectado
	hasWebhookTrigger := false
	for _, node := range workflow.Nodes {
		if node.Type == "WEBHOOK_TRIGGER" {
			hasWebhookTrigger = true
			// Verificar se tem alguma conexão de saída
			hasConnection := false
			for _, conn := range workflow.Connections {
				if conn.FromNodeID == node.ID {
					hasConnection = true
					break
				}
			}
			if !hasConnection {
				c.JSON(http.StatusBadRequest, gin.H{"error": "o webhook trigger não está conectado a nenhum node"})
				return
			}
			break
		}
	}
	if !hasWebhookTrigger {
		c.JSON(http.StatusBadRequest, gin.H{"error": "workflow não tem webhook trigger configurado"})
		return
	}

	// Ler body da requisição
	body, _ := io.ReadAll(c.Request.Body)
	defer c.Request.Body.Close()

	// Criar execução
	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     workflow.UserID,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
	}
	if err := h.db.Create(&execution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução"})
		return
	}

	// Converter nodes e connections
	var nodes []orchestrator.NodeData
	for _, n := range workflow.Nodes {
		nodes = append(nodes, orchestrator.NodeData{
			ID:   n.ID,
			Type: n.Type,
			Data: map[string]any(n.Data),
		})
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
			FromNodeID: conn.FromNodeID,
			FromPort:   fromPort,
			ToNodeID:   conn.ToNodeID,
			ToPort:     toPort,
		})
	}

	// Adicionar dados do webhook ao contexto inicial
	webhookData := map[string]any{
		"webhook": map[string]any{
			"method":  c.Request.Method,
			"headers": c.Request.Header,
			"body":    parseBody(body, c.GetHeader("Content-Type")),
			"path":    c.Request.URL.Path,
		},
	}

	// Submeter job
	job := orchestrator.Job{
		ExecutionID: execution.ID,
		WorkflowID:  workflowID,
		UserID:      workflow.UserID,
		Callback: func(ctx context.Context) {
			_, err := h.engine.ExecuteWithInitialContext(ctx, workflowID, execution.ID, nodes, connections, workflow.UserID, h.wsHub, webhookData)
			if err != nil {
				h.wsHub.BroadcastToUser(workflow.UserID, realtime.Event{
					Type:   "execution-completed",
					Status: "failed",
				})
				return
			}
			h.wsHub.BroadcastToUser(workflow.UserID, realtime.Event{
				Type:   "execution-completed",
				Status: "success",
			})
		},
	}

	submitted := h.pool.Submit(job)
	if !submitted {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, tente novamente"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "webhook recebido, execução iniciada",
		"execution_id": execution.ID,
	})
}

func parseBody(body []byte, contentType string) any {
	if len(body) == 0 {
		return nil
	}

	// Tentar parsear como JSON
	if len(contentType) > 0 && (contentType == "application/json" || contentType == "text/json") {
		var jsonBody any
		if err := json.Unmarshal(body, &jsonBody); err == nil {
			return jsonBody
		}
	}

	// Retornar como string
	return string(body)
}
