package handler

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/service"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WebhookHandler struct {
	webhookService *service.WebhookService
	db             *gorm.DB
}

func NewWebhookHandler(webhookService *service.WebhookService, db *gorm.DB) *WebhookHandler {
	return &WebhookHandler{
		webhookService: webhookService,
		db:             db,
	}
}

func (h *WebhookHandler) Trigger(c *gin.Context) {
	workflowID := c.Param("workflowId")
	webhookPath := c.Param("webhookPath")

	wfCfg, err := h.webhookService.GetWebhookConfig(c.Request.Context(), workflowID)
	if err != nil {
		if strings.Contains(err.Error(), "não encontrado") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "não está publicado") {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	startNodeID := ""
	if webhookPath != "" {
		nodeID, found := wfCfg.WebhookPaths[webhookPath]
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Nenhum node de Webhook Trigger com o path '" + webhookPath + "' encontrado neste workflow."})
			return
		}
		startNodeID = nodeID
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload excede o limite máximo de 10MB"})
		return
	}
	defer c.Request.Body.Close()

	var activeSettings service.WebhookNodeSettings
	if startNodeID != "" {
		if s, ok := wfCfg.NodesSettings[startNodeID]; ok {
			activeSettings = s
		}
	} else {
		for _, s := range wfCfg.NodesSettings {
			activeSettings = s
			startNodeID = s.NodeID
			break
		}
	}

	expectedMethod := activeSettings.HTTPMethod
	if expectedMethod == "" {
		expectedMethod = "POST"
	}
	if expectedMethod != "ALL" && expectedMethod != "ANY" {
		if !strings.EqualFold(expectedMethod, c.Request.Method) {
			c.JSON(http.StatusMethodNotAllowed, gin.H{"error": fmt.Sprintf("método HTTP '%s' não suportado por este webhook (esperado: %s)", c.Request.Method, expectedMethod)})
			return
		}
	}

	authUser, authPass, _ := c.Request.BasicAuth()
	if err := h.webhookService.VerifyAuthentication(c.Request.Header, c.Request.Method, authUser, authPass, activeSettings, body, wfCfg.WebhookSecret); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     wfCfg.UserID,
		Version:    wfCfg.ActiveVersion,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
	}

	webhookData := map[string]any{
		"webhook": map[string]any{
			"method":  c.Request.Method,
			"headers": c.Request.Header,
			"body":    parseBody(body, c.GetHeader("Content-Type")),
			"path":    c.Request.URL.Path,
		},
	}

	execOpts := orchestrator.ExecutionOptions{
		PersistenceMode: "redis_only",
		IsFreshJob:      true,
		StartNodeID:     startNodeID,
	}

	job := orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         wfCfg.UserID,
		WorkspaceID:    wfCfg.WorkspaceID,
		Version:        wfCfg.ActiveVersion,
		InitialContext: webhookData,
		ExecOptions:    execOpts,
		IsFreshJob:     true,
	}

	isStreaming := activeSettings.RespondMode == "streaming"
	if isStreaming && redis.Client != nil {
		h.streamSSEResponse(c, execution.ID, job)
		return
	}

	waitForResponse := (activeSettings.RespondMode == "respondNode" && wfCfg.HasRespondNode) || activeSettings.RespondMode == "lastNode"

	if waitForResponse && redis.Client != nil {
		syncCtx, syncCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer syncCancel()

		channel := fmt.Sprintf("webhook:response:%s", execution.ID)
		pubsub := redis.Client.Subscribe(syncCtx, channel)
		defer pubsub.Close()

		if _, err := pubsub.Receive(syncCtx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar subscrição Redis"})
			return
		}

		if !h.webhookService.SubmitWebhookJob(job) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
			return
		}

		select {
		case msg := <-pubsub.Channel():
			var respData map[string]any
			if err := json.Unmarshal([]byte(msg.Payload), &respData); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "resposta malformada do workflow"})
				return
			}

			h.dispatchWebhookResponse(c, respData, activeSettings.ResponseCode)
			return

		case <-syncCtx.Done():
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "workflow execution timed out waiting for response"})
			return
		}
	}

	if !h.webhookService.SubmitWebhookJob(job) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
		return
	}

	respCode := activeSettings.ResponseCode
	if respCode <= 0 {
		respCode = http.StatusOK
	}
	respMsg := activeSettings.ResponseMessage
	if respMsg == "" {
		respMsg = "Workflow got started"
	}

	c.JSON(respCode, gin.H{
		"message":      respMsg,
		"execution_id": execution.ID,
	})
}

func (h *WebhookHandler) TriggerTest(c *gin.Context) {
	workflowID := c.Param("workflowId")
	webhookPath := c.Param("webhookPath")

	var workflow model.Workflow
	if err := h.db.Where("id = ?", workflowID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	version := workflow.DraftVersion
	var wv model.WorkflowVersion
	if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "versão draft do workflow não encontrada"})
		return
	}

	var snapshot model.WorkflowSnapshot
	if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
		log.Printf("Erro ao decodificar snapshot no TriggerTest: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar o workflow"})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload excede o limite máximo de 10MB"})
		return
	}
	defer c.Request.Body.Close()

	paths, _, settings, _, hasRespondNode := h.webhookService.ExtractWebhookConfig(snapshot.Nodes)

	startNodeID := ""
	if webhookPath != "" {
		nodeID, found := paths[webhookPath]
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Nenhum node de Webhook Trigger com o path '" + webhookPath + "' encontrado neste draft."})
			return
		}
		startNodeID = nodeID
	}

	var activeSettings service.WebhookNodeSettings
	if startNodeID != "" {
		if s, ok := settings[startNodeID]; ok {
			activeSettings = s
		}
	} else {
		for _, s := range settings {
			activeSettings = s
			startNodeID = s.NodeID
			break
		}
	}

	expectedMethod := activeSettings.HTTPMethod
	if expectedMethod == "" {
		expectedMethod = "POST"
	}
	if expectedMethod != "ALL" && expectedMethod != "ANY" {
		if !strings.EqualFold(expectedMethod, c.Request.Method) {
			c.JSON(http.StatusMethodNotAllowed, gin.H{"error": fmt.Sprintf("Método HTTP '%s' não permitido. Esperado: %s", c.Request.Method, expectedMethod)})
			return
		}
	}

	authUser, authPass, _ := c.Request.BasicAuth()
	if err := h.webhookService.VerifyAuthentication(c.Request.Header, c.Request.Method, authUser, authPass, activeSettings, body, workflow.WebhookSecret); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     workflow.CreatedByUserID,
		Version:    version,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
	}

	webhookData := map[string]any{
		"__isTest": true,
		"webhook": map[string]any{
			"method":  c.Request.Method,
			"headers": c.Request.Header,
			"body":    parseBody(body, c.GetHeader("Content-Type")),
			"path":    c.Request.URL.Path,
		},
	}

	job := orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         workflow.CreatedByUserID,
		WorkspaceID:    workflow.WorkspaceID,
		Version:        version,
		InitialContext: webhookData,
		IsFreshJob:     true,
		ExecOptions: orchestrator.ExecutionOptions{
			StartNodeID:     startNodeID,
			PersistenceMode: "redis_only",
			IsTest:          true,
		},
	}

	isStreaming := activeSettings.RespondMode == "streaming"
	if isStreaming && redis.Client != nil {
		h.streamSSEResponse(c, execution.ID, job)
		return
	}

	waitForResponse := (activeSettings.RespondMode == "respondNode" && hasRespondNode) || activeSettings.RespondMode == "lastNode"

	if waitForResponse && redis.Client != nil {
		syncCtx, syncCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer syncCancel()

		channel := fmt.Sprintf("webhook:response:%s", execution.ID)
		pubsub := redis.Client.Subscribe(syncCtx, channel)
		defer pubsub.Close()

		if _, err := pubsub.Receive(syncCtx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar subscrição Redis"})
			return
		}

		if !h.webhookService.SubmitWebhookJob(job) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
			return
		}

		select {
		case msg := <-pubsub.Channel():
			var respData map[string]any
			if err := json.Unmarshal([]byte(msg.Payload), &respData); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "resposta malformada do workflow"})
				return
			}

			h.dispatchWebhookResponse(c, respData, activeSettings.ResponseCode)
			return

		case <-syncCtx.Done():
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "workflow execution timed out waiting for response"})
			return
		}
	}

	if !h.webhookService.SubmitWebhookJob(job) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
		return
	}

	respCode := activeSettings.ResponseCode
	if respCode <= 0 {
		respCode = http.StatusOK
	}
	respMsg := activeSettings.ResponseMessage
	if respMsg == "" {
		respMsg = "Workflow got started (test mode)"
	}

	c.JSON(respCode, gin.H{
		"message":      respMsg,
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
	if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
		log.Printf("Erro ao decodificar snapshot no handleTestWebhook: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar o workflow"})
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução de teste"})
		return
	}

	webhookData := map[string]any{
		"__isTest": true,
		"webhook": map[string]any{
			"method":  c.Request.Method,
			"headers": c.Request.Header,
			"body":    parseBody(body, c.GetHeader("Content-Type")),
			"path":    c.Request.URL.Path,
		},
	}
	if !h.webhookService.SubmitWebhookJob(orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         userID,
		WorkspaceID:    workspaceID,
		Version:        version,
		InitialContext: webhookData,
		IsFreshJob:     true,
		ExecOptions: orchestrator.ExecutionOptions{
			PersistenceMode: "redis_only",
			IsTest:          true,
		},
	}) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
		return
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

func (h *WebhookHandler) streamSSEResponse(c *gin.Context, executionID string, job orchestrator.Job) {
	c.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache, no-transform")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Flush()

	streamCtx, streamCancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer streamCancel()

	channel := fmt.Sprintf("execution:stream:%s", executionID)
	pubsub := redis.Client.Subscribe(streamCtx, channel)
	defer pubsub.Close()

	if _, err := pubsub.Receive(streamCtx); err != nil {
		fmt.Fprintf(c.Writer, "event: error\ndata: {\"error\": \"falha ao subscrever stream de eventos\"}\n\n")
		c.Writer.Flush()
		return
	}

	job.ExecOptions.Streaming = true
	if !h.webhookService.SubmitWebhookJob(job) {
		fmt.Fprintf(c.Writer, "event: error\ndata: {\"error\": \"sistema ocupado, fila Redis cheia ou indisponível\"}\n\n")
		c.Writer.Flush()
		return
	}

	flusher, _ := c.Writer.(http.Flusher)

	for {
		select {
		case msg, ok := <-pubsub.Channel():
			if !ok {
				return
			}
			var chunk orchestrator.StreamChunk
			if err := json.Unmarshal([]byte(msg.Payload), &chunk); err == nil {
				fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", chunk.Type, msg.Payload)
				if flusher != nil {
					flusher.Flush()
				}
				if chunk.Type == orchestrator.ChunkTypeDone {
					return
				}
			} else {
				fmt.Fprintf(c.Writer, "event: message\ndata: %s\n\n", msg.Payload)
				if flusher != nil {
					flusher.Flush()
				}
			}
		case <-streamCtx.Done():
			fmt.Fprintf(c.Writer, "event: error\ndata: {\"error\": \"stream execution timed out\"}\n\n")
			if flusher != nil {
				flusher.Flush()
			}
			return
		case <-c.Request.Context().Done():
			// Client disconnected early
			return
		}
	}
}

func (h *WebhookHandler) dispatchWebhookResponse(c *gin.Context, respData map[string]any, defaultStatusCode int) {
	statusCode := defaultStatusCode
	if sc, ok := respData["statusCode"].(float64); ok && sc > 0 {
		statusCode = int(sc)
	}
	if statusCode < 200 || statusCode > 599 {
		statusCode = 200
	}

	respType, _ := respData["responseType"].(string)

	// 1. Binary Stream Response
	if respType == "binary" {
		storagePath, _ := respData["storagePath"].(string)
		mimeType, _ := respData["mimeType"].(string)
		fileName, _ := respData["fileName"].(string)
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}

		c.Header("Content-Type", mimeType)
		if fileName != "" {
			c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, fileName))
		}

		// Apply custom headers
		if hdrs, ok := respData["headers"].([]any); ok {
			for _, hVal := range hdrs {
				if hm, ok := hVal.(map[string]any); ok {
					k, _ := hm["name"].(string)
					v, _ := hm["value"].(string)
					if k != "" {
						c.Header(k, v)
					}
				}
			}
		}

		adapter := storage.GetDefaultAdapter()
		if adapter != nil {
			if localPath, ok := adapter.GetFilePath(storagePath); ok {
				c.Status(statusCode)
				http.ServeFile(c.Writer, c.Request, localPath)
				return
			}
			stream, err := adapter.Read(c.Request.Context(), storagePath)
			if err == nil {
				defer stream.Close()
				buf := make([]byte, 64*1024)
				c.Status(statusCode)
				_, _ = io.CopyBuffer(c.Writer, stream, buf)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "binary file not found in storage"})
		return
	}

	// 2. Redirect Response
	if respType == "redirect" {
		redirectUrl, _ := respData["redirectUrl"].(string)
		if redirectUrl != "" {
			c.Redirect(statusCode, redirectUrl)
			return
		}
	}

	// 3. Standard Text / JSON Response
	bodyStr, _ := respData["body"].(string)
	contentType := "application/json; charset=utf-8"
	if ct, ok := respData["contentType"].(string); ok && ct != "" {
		contentType = ct
	}

	if hdrs, ok := respData["headers"].([]any); ok {
		for _, hVal := range hdrs {
			if hm, ok := hVal.(map[string]any); ok {
				k, _ := hm["name"].(string)
				v, _ := hm["value"].(string)
				if k != "" {
					c.Header(k, v)
					if strings.EqualFold(k, "Content-Type") {
						contentType = v
					}
				}
			}
		}
	}

	c.Data(statusCode, contentType, []byte(bodyStr))
}
