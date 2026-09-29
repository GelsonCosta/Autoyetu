package webhook

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// QuarantineDeadLetter armazena requisições de webhook rejeitadas ou que falharam no processamento.
func (h *Handler) QuarantineDeadLetter(
	ctx context.Context,
	workflowID string,
	workspaceID string,
	method string,
	headers http.Header,
	queryParams url.Values,
	body string,
	errorMessage string,
	execID *string,
) {
	headersMap := make(model.JSON)
	for k, v := range headers {
		if len(v) == 1 {
			headersMap[k] = v[0]
		} else {
			headersMap[k] = v
		}
	}

	queryMap := make(model.JSON)
	for k, v := range queryParams {
		if len(v) == 1 {
			queryMap[k] = v[0]
		} else {
			queryMap[k] = v
		}
	}

	dl := model.WebhookDeadLetter{
		ID:           uuid.New().String(),
		WorkflowID:   workflowID,
		WorkspaceID:  workspaceID,
		Method:       method,
		Headers:      headersMap,
		QueryParams:  queryMap,
		Body:         body,
		ErrorMessage: errorMessage,
		ExecutionID:  execID,
		Status:       "PENDING",
		RetryCount:   0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_ = h.db.WithContext(ctx).Create(&dl)
}

// GetDeadLetters lista os webhooks retidos na DLQ para um workflow específico.
func (h *Handler) GetDeadLetters(c *gin.Context) {
	workflowID := c.Param("workflowId")
	workspaceID := c.GetString("workspaceID")

	query := h.db.Where("workflow_id = ?", workflowID)
	if workspaceID != "" {
		query = query.Where("workspace_id = ?", workspaceID)
	}

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	var list []model.WebhookDeadLetter
	if err := query.Order("created_at DESC").Limit(100).Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao buscar registros da DLQ"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"deadLetters": list,
		"count":       len(list),
	})
}

// ReprocessDeadLetter reinjeta a requisição retida na DLQ no pipeline de execução do workflow.
func (h *Handler) ReprocessDeadLetter(c *gin.Context) {
	dlID := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var dl model.WebhookDeadLetter
	query := h.db.Where("id = ?", dlID)
	if workspaceID != "" {
		query = query.Where("workspace_id = ?", workspaceID)
	}
	if err := query.First(&dl).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "registro de webhook na DLQ não encontrado"})
		return
	}

	var workflow model.Workflow
	if err := h.db.Where("id = ?", dl.WorkflowID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow associado não encontrado"})
		return
	}

	version := workflow.ActiveVersion
	if version == 0 {
		version = workflow.DraftVersion
	}

	// Reconstrói o payload de webhook
	contentType := ""
	if ct, ok := dl.Headers["Content-Type"].(string); ok {
		contentType = ct
	} else if ct, ok := dl.Headers["content-type"].(string); ok {
		contentType = ct
	}

	parsedBody := parseBody([]byte(dl.Body), contentType)

	webhookData := map[string]any{
		"webhook": map[string]any{
			"method":  dl.Method,
			"headers": dl.Headers,
			"query":   dl.QueryParams,
			"body":    parsedBody,
		},
	}

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: dl.WorkflowID,
		UserID:     workflow.CreatedByUserID,
		Version:    version,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
	}

	if err := h.db.Create(&execution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução para reprocessamento"})
		return
	}

	job := orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     dl.WorkflowID,
		UserID:         workflow.CreatedByUserID,
		WorkspaceID:    workflow.WorkspaceID,
		Version:        version,
		InitialContext: webhookData,
		IsFreshJob:     true,
		ExecOptions: orchestrator.ExecutionOptions{
			PersistenceMode: "redis_only",
			IsFreshJob:      true,
		},
	}

	submitted := h.service.SubmitWebhookJob(job)
	if !submitted {
		// Se o pool Redis estiver indisponível, executa de forma assíncrona local
		go func() {
			var wv model.WorkflowVersion
			if err := h.db.Where("workflow_id = ? AND version = ?", dl.WorkflowID, version).First(&wv).Error; err == nil {
				var snapshot model.WorkflowSnapshot
				if err := json.Unmarshal(wv.Snapshot, &snapshot); err == nil {
					var engineNodes []orchestrator.NodeData
					for _, n := range snapshot.Nodes {
						engineNodes = append(engineNodes, orchestrator.NodeData{ID: n.ID, Type: n.Type, Data: map[string]any(n.Data)})
					}
					var engineConns []orchestrator.ConnectionData
					for _, conn := range snapshot.Connections {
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
					if h.service.engine != nil {
						_, _ = h.service.engine.ExecuteWithOptions(
							context.Background(),
							execution.WorkflowID,
							execution.ID,
							engineNodes,
							engineConns,
							execution.UserID,
							workflow.WorkspaceID,
							h.service.wsHub,
							webhookData,
							job.ExecOptions,
						)
					}
				}
			}
		}()
	}

	// Atualiza o registro na DLQ como REPROCESSED
	now := time.Now()
	dl.Status = "REPROCESSED"
	dl.RetryCount++
	dl.ExecutionID = &execution.ID
	dl.UpdatedAt = now
	_ = h.db.Save(&dl)

	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"executionId": execution.ID,
		"message":     "Webhook re-enviado para execução com sucesso",
		"deadLetter":  dl,
	})
}

// DiscardDeadLetter marca um webhook retido como descartado para tirá-lo da fila de pendentes.
func (h *Handler) DiscardDeadLetter(c *gin.Context) {
	dlID := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	query := h.db.Model(&model.WebhookDeadLetter{}).Where("id = ?", dlID)
	if workspaceID != "" {
		query = query.Where("workspace_id = ?", workspaceID)
	}

	res := query.Updates(map[string]any{
		"status":     "DISCARDED",
		"updated_at": time.Now(),
	})

	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao descartar registro"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "registro de webhook não encontrado"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Webhook descartado com sucesso",
	})
}
