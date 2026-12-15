package webhook

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Handler struct {
	service *Service
	db      *gorm.DB
}

func NewHandler(service *Service, db *gorm.DB) *Handler {
	return &Handler{
		service: service,
		db:      db,
	}
}

func (h *Handler) Trigger(c *gin.Context) {
	workflowID := c.Param("workflowId")
	webhookPath := c.Param("webhookPath")

	wfCfg, err := h.service.GetWebhookConfig(c.Request.Context(), workflowID)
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

	activeSettings, err := resolveWebhookNode(wfCfg.NodesSettings, wfCfg.WebhookPaths, webhookPath)
	if err != nil {
		var routing *webhookRoutingError
		if errors.As(err, &routing) {
			c.JSON(routing.status, gin.H{"error": routing.Error(), "available_paths": routing.paths})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	startNodeID := activeSettings.NodeID

	// Handshake de verificação da Meta (WhatsApp Cloud API / Facebook Webhooks)
	// A Meta envia um GET com hub.mode=subscribe e hub.challenge que precisa ser ecoado com status 200
	if c.Request.Method == http.MethodGet && c.Query("hub.mode") == "subscribe" {
		challenge := c.Query("hub.challenge")
		if challenge != "" {
			verifyTokenQuery := c.Query("hub.verify_token")

			// Busca o VerifyToken específico configurado no nó trigger
			expectedToken := ""
			if startNodeID != "" {
				if s, ok := wfCfg.NodesSettings[startNodeID]; ok && s.VerifyToken != "" {
					expectedToken = s.VerifyToken
				}
			}
			if expectedToken == "" {
				for _, s := range wfCfg.NodesSettings {
					if s.VerifyToken != "" {
						expectedToken = s.VerifyToken
						break
					}
				}
			}

			// Se um Verify Token foi configurado no nó, valida estritamente
			if expectedToken != "" && verifyTokenQuery != expectedToken {
				c.JSON(http.StatusForbidden, gin.H{"error": "hub.verify_token inválido"})
				return
			}

			c.String(http.StatusOK, challenge)
			return
		}
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload excede o limite máximo de 10MB"})
		return
	}
	defer c.Request.Body.Close()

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
	if err := h.service.VerifyAuthentication(c.Request.Header, c.Request.Method, authUser, authPass, activeSettings, body, wfCfg.WebhookSecret); err != nil {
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

	parsedBody := parseBody(body, c.GetHeader("Content-Type"))
	recordIncomingWebhook(c.Request.Context(), c, workflowID, startNodeID, parsedBody)

	// Filtra recibos de status do WhatsApp (sent, delivered, read) para não disparar o workflow desnecessariamente
	if isWhatsAppStatusUpdate(parsedBody) {
		c.JSON(http.StatusOK, gin.H{"status": "acknowledged", "event": "status_update_ignored"})
		return
	}

	webhookData := map[string]any{
		"webhook": map[string]any{
			"method":  c.Request.Method,
			"headers": c.Request.Header,
			"body":    parsedBody,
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

		if !h.service.SubmitWebhookJob(job) {
			h.QuarantineDeadLetter(c.Request.Context(), workflowID, wfCfg.WorkspaceID, c.Request.Method, c.Request.Header, c.Request.URL.Query(), string(body), "sistema ocupado, fila Redis cheia ou indisponível", &execution.ID)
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
			h.QuarantineDeadLetter(c.Request.Context(), workflowID, wfCfg.WorkspaceID, c.Request.Method, c.Request.Header, c.Request.URL.Query(), string(body), "tempo limite esgotado a aguardar resposta do workflow", &execution.ID)
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "workflow execution timed out waiting for response"})
			return
		}
	}

	if !h.service.SubmitWebhookJob(job) {
		h.QuarantineDeadLetter(c.Request.Context(), workflowID, wfCfg.WorkspaceID, c.Request.Method, c.Request.Header, c.Request.URL.Query(), string(body), "sistema ocupado, fila Redis cheia ou indisponível", &execution.ID)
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

func (h *Handler) TriggerTest(c *gin.Context) {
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

	paths, _, settings, _, hasRespondNode := h.service.ExtractWebhookConfig(snapshot.Nodes)

	activeSettings, err := resolveWebhookNode(settings, paths, webhookPath)
	if err != nil {
		var routing *webhookRoutingError
		if errors.As(err, &routing) {
			c.JSON(routing.status, gin.H{"error": routing.Error(), "available_paths": routing.paths})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	startNodeID := activeSettings.NodeID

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
	if err := h.service.VerifyAuthentication(c.Request.Header, c.Request.Method, authUser, authPass, activeSettings, body, workflow.WebhookSecret); err != nil {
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

	parsedBody := parseBody(body, c.GetHeader("Content-Type"))
	recordIncomingWebhook(c.Request.Context(), c, workflowID, startNodeID, parsedBody)

	// Filtra recibos de status do WhatsApp (sent, delivered, read) para não disparar o workflow desnecessariamente
	if isWhatsAppStatusUpdate(parsedBody) {
		c.JSON(http.StatusOK, gin.H{"status": "acknowledged", "event": "status_update_ignored"})
		return
	}

	webhookData := map[string]any{
		"__isTest": true,
		"webhook": map[string]any{
			"method":  c.Request.Method,
			"headers": c.Request.Header,
			"body":    parsedBody,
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

		if !h.service.SubmitWebhookJob(job) {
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

	if !h.service.SubmitWebhookJob(job) {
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

func (h *Handler) TestTrigger(c *gin.Context) {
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
	if !h.service.SubmitWebhookJob(orchestrator.Job{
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

func (h *Handler) TriggerChat(c *gin.Context) {
	workflowID := c.Param("workflowId")
	wfCfg, err := h.service.GetWebhookConfig(c.Request.Context(), workflowID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 5<<20)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload de chat excede o limite máximo de 5MB"})
		return
	}
	defer c.Request.Body.Close()

	// O nó de chat carrega a mesma configuração de autenticação que os nós de webhook, mas nunca
	// passava por verificação nenhuma: quem tivesse o UUID do workflow disparava conversas e
	// queimava orçamento de modelo. Com a configuração por omissão nada muda — um widget de chat
	// numa página pública não pode guardar um segredo —, mas quem configurar autenticação no nó
	// passa a tê-la exigida, que era o que o nó prometia.
	if settings := wfCfg.ChatSettings; settings != nil {
		authUser, authPass, _ := c.Request.BasicAuth()
		if err := h.service.VerifyAuthentication(c.Request.Header, c.Request.Method, authUser, authPass, *settings, body, wfCfg.WebhookSecret); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
	}

	var chatReq struct {
		Message   string         `json:"message"`
		Text      string         `json:"text"`
		SessionID string         `json:"sessionId"`
		Streaming *bool          `json:"streaming"`
		Metadata  map[string]any `json:"metadata"`
	}
	_ = json.Unmarshal(body, &chatReq)

	msg := chatReq.Message
	if msg == "" {
		msg = chatReq.Text
	}
	sessID := chatReq.SessionID
	if sessID == "" {
		sessID = uuid.New().String()
	}

	streaming := true
	if chatReq.Streaming != nil {
		streaming = *chatReq.Streaming
	}
	if c.GetHeader("Accept") == "text/event-stream" {
		streaming = true
	}

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     wfCfg.UserID,
		Version:    wfCfg.ActiveVersion,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
	}

	chatData := map[string]any{
		"chat": map[string]any{
			"message":   msg,
			"text":      msg,
			"sessionId": sessID,
			"timestamp": time.Now().UnixMilli(),
			"metadata":  chatReq.Metadata,
		},
	}

	execOpts := orchestrator.ExecutionOptions{
		PersistenceMode: "redis_only",
		IsFreshJob:      true,
		Streaming:       streaming,
	}

	job := orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         wfCfg.UserID,
		WorkspaceID:    wfCfg.WorkspaceID,
		Version:        wfCfg.ActiveVersion,
		InitialContext: chatData,
		ExecOptions:    execOpts,
		IsFreshJob:     true,
	}

	if streaming && redis.Client != nil {
		h.streamSSEResponse(c, execution.ID, job)
		return
	}

	if !h.service.SubmitWebhookJob(job) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Mensagem recebida com sucesso",
		"execution_id": execution.ID,
		"sessionId":    sessID,
	})
}

func (h *Handler) TriggerChatTest(c *gin.Context) {
	workflowID := c.Param("workflowId")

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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao carregar rascunho do workflow"})
		return
	}

	startNodeID := ""
	for _, n := range snapshot.Nodes {
		if n.Type == "CHAT_TRIGGER" {
			startNodeID = n.ID
			break
		}
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 5<<20)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload de chat excede o limite"})
		return
	}
	defer c.Request.Body.Close()

	// Mesma verificação do chat público: o nó de teste usa o rascunho, não a versão publicada.
	if settings := h.service.ExtractChatSettings(snapshot.Nodes); settings != nil {
		authUser, authPass, _ := c.Request.BasicAuth()
		if err := h.service.VerifyAuthentication(c.Request.Header, c.Request.Method, authUser, authPass, *settings, body, workflow.WebhookSecret); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
	}

	var chatReq struct {
		Message   string         `json:"message"`
		Text      string         `json:"text"`
		SessionID string         `json:"sessionId"`
		Streaming *bool          `json:"streaming"`
		Metadata  map[string]any `json:"metadata"`
	}
	_ = json.Unmarshal(body, &chatReq)

	msg := chatReq.Message
	if msg == "" {
		msg = chatReq.Text
	}
	sessID := chatReq.SessionID
	if sessID == "" {
		sessID = uuid.New().String()
	}

	streaming := true
	if chatReq.Streaming != nil {
		streaming = *chatReq.Streaming
	}
	if c.GetHeader("Accept") == "text/event-stream" {
		streaming = true
	}

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     workflow.CreatedByUserID,
		Version:    version,
		Status:     "RUNNING",
		StartedAt:  time.Now(),
	}

	chatData := map[string]any{
		"__isTest": true,
		"chat": map[string]any{
			"message":   msg,
			"text":      msg,
			"sessionId": sessID,
			"timestamp": time.Now().UnixMilli(),
			"metadata":  chatReq.Metadata,
		},
	}

	job := orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         workflow.CreatedByUserID,
		WorkspaceID:    workflow.WorkspaceID,
		Version:        version,
		InitialContext: chatData,
		IsFreshJob:     true,
		ExecOptions: orchestrator.ExecutionOptions{
			StartNodeID:     startNodeID,
			PersistenceMode: "redis_only",
			IsTest:          true,
			Streaming:       streaming,
		},
	}

	if streaming && redis.Client != nil {
		h.streamSSEResponse(c, execution.ID, job)
		return
	}

	if !h.service.SubmitWebhookJob(job) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "mensagem de teste recebida, execução iniciada",
		"execution_id": execution.ID,
		"sessionId":    sessID,
	})
}

func parseBody(body []byte, contentType string) any {
	if len(body) == 0 {
		return nil
	}

	ctLower := strings.ToLower(contentType)
	if strings.Contains(ctLower, "json") || json.Valid(body) {
		var jsonBody any
		if err := json.Unmarshal(body, &jsonBody); err == nil {
			return jsonBody
		}
	}

	return string(body)
}

func (h *Handler) streamSSEResponse(c *gin.Context, executionID string, job orchestrator.Job) {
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
	if !h.service.SubmitWebhookJob(job) {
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
			return
		}
	}
}

func (h *Handler) dispatchWebhookResponse(c *gin.Context, respData map[string]any, defaultStatusCode int) {
	statusCode := defaultStatusCode
	if sc, ok := respData["statusCode"].(float64); ok && sc > 0 {
		statusCode = int(sc)
	}
	if statusCode < 200 || statusCode > 599 {
		statusCode = 200
	}

	respType, _ := respData["responseType"].(string)

	if respType == "stream" {
		bodyStr, _ := respData["body"].(string)
		c.Header("Content-Type", "text/event-stream; charset=utf-8")
		c.Header("Cache-Control", "no-cache, no-transform")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no")
		c.Status(statusCode)
		if bodyStr != "" {
			fmt.Fprintf(c.Writer, "event: message\ndata: %s\n\n", bodyStr)
		}
		fmt.Fprintf(c.Writer, "event: done\ndata: {\"finishReason\": \"stop\"}\n\n")
		if flusher, ok := c.Writer.(http.Flusher); ok {
			flusher.Flush()
		}
		return
	}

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

	if respType == "redirect" {
		redirectUrl, _ := respData["redirectUrl"].(string)
		if redirectUrl != "" {
			c.Redirect(statusCode, redirectUrl)
			return
		}
	}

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

// isWhatsAppStatusUpdate verifica se o payload recebido é apenas uma confirmação de entrega/leitura (sent, delivered, read) da Meta
func isWhatsAppStatusUpdate(body any) bool {
	bodyMap, ok := body.(map[string]any)
	if !ok {
		return false
	}
	entries, ok := bodyMap["entry"].([]any)
	if !ok || len(entries) == 0 {
		return false
	}
	entryMap, ok := entries[0].(map[string]any)
	if !ok {
		return false
	}
	changes, ok := entryMap["changes"].([]any)
	if !ok || len(changes) == 0 {
		return false
	}
	changeMap, ok := changes[0].(map[string]any)
	if !ok {
		return false
	}
	val, ok := changeMap["value"].(map[string]any)
	if !ok {
		return false
	}

	// Se tem messages com pelo menos 1 mensagem, NÃO é apenas status
	if msgs, ok := val["messages"].([]any); ok && len(msgs) > 0 {
		return false
	}

	// Se tem statuses e NÃO tem messages, é um recibo de entrega/leitura
	if statuses, ok := val["statuses"].([]any); ok && len(statuses) > 0 {
		return true
	}

	return false
}

func recordIncomingWebhook(ctx context.Context, c *gin.Context, workflowID, nodeID string, parsedBody any) {
	if nodeID == "" || workflowID == "" {
		return
	}
	headersMap := make(map[string]string)
	for k, v := range c.Request.Header {
		if len(v) > 0 {
			headersMap[k] = v[0]
		}
	}
	queryMap := make(map[string]string)
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			queryMap[k] = v[0]
		}
	}
	_ = RecordWebhookEvent(ctx, workflowID, nodeID, CapturedWebhookEvent{
		ID:        uuid.New().String(),
		Timestamp: time.Now(),
		Method:    c.Request.Method,
		Headers:   headersMap,
		Query:     queryMap,
		Body:      parsedBody,
		ClientIP:  c.ClientIP(),
	})
}

func (h *Handler) GetRecentEvents(c *gin.Context) {
	workflowID := c.Param("workflowId")
	nodeID := c.Param("nodeId")

	events, err := GetRecentWebhookEvents(c.Request.Context(), workflowID, nodeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"events": events,
	})
}

func (h *Handler) ClearEvents(c *gin.Context) {
	workflowID := c.Param("workflowId")
	nodeID := c.Param("nodeId")

	if err := ClearWebhookEvents(c.Request.Context(), workflowID, nodeID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "cleared",
	})
}

// webhookRoutingError diz que o pedido não identificou um nó de webhook, e lista os endereços que
// existem. Traz o código HTTP consigo para os handlers não terem de repetir a mesma classificação.
type webhookRoutingError struct {
	status int
	reason string
	paths  []string
}

func (e *webhookRoutingError) Error() string {
	if len(e.paths) == 0 {
		return e.reason
	}
	return e.reason + " Endereços disponíveis: " + strings.Join(e.paths, ", ")
}

// resolveWebhookNode decide que nó de webhook atende um pedido.
//
// Com caminho, procura-o. Sem caminho, só aceita quando há exactamente um nó de webhook: aí o URL
// nu do workflow é inequívoco e continua a funcionar, o que preserva os endereços já configurados
// por aí. Com dois ou mais nós e sem caminho, devolve erro em vez de escolher.
//
// Essa recusa é o ponto. A versão anterior escolhia — ficava com a primeira entrada de
// `settings`, um map Go — e a ordem de iteração de um map é aleatorizada de propósito. O mesmo
// POST para o mesmo URL podia validar o método contra um nó, autenticar contra outro e arrancar
// um terceiro. Não era um desempate: era um sorteio por pedido, e o sintoma aparecia longe daqui,
// como um "método não suportado" intermitente.
func resolveWebhookNode(settings map[string]WebhookNodeSettings, paths map[string]string, requestedPath string) (WebhookNodeSettings, error) {
	if requestedPath != "" {
		// Atalho do Telegram e do WhatsApp: o caminho é "tg-{nodeId}" ou "wa-{nodeId}", ou seja o
		// ID do nó está lá dentro e não é preciso consultar o mapa. É o URL que fica registado no
		// bot, por isso não pode depender de a cache de configuração estar fresca.
		for _, prefix := range []string{"tg-", "wa-"} {
			if id, ok := strings.CutPrefix(requestedPath, prefix); ok {
				if st, found := settings[id]; found {
					return st, nil
				}
			}
		}

		id, found := paths[requestedPath]
		if !found {
			return WebhookNodeSettings{}, &webhookRoutingError{
				status: http.StatusNotFound,
				reason: fmt.Sprintf("nenhum nó de Webhook Trigger com o caminho %q neste workflow.", requestedPath),
				paths:  sortedWebhookPaths(paths),
			}
		}
		st, found := settings[id]
		if !found {
			return WebhookNodeSettings{}, &webhookRoutingError{
				status: http.StatusNotFound,
				reason: fmt.Sprintf("o caminho %q aponta para um nó que já não existe.", requestedPath),
				paths:  sortedWebhookPaths(paths),
			}
		}
		return st, nil
	}

	switch len(settings) {
	case 0:
		return WebhookNodeSettings{}, &webhookRoutingError{
			status: http.StatusNotFound,
			reason: "este workflow não tem nenhum nó de Webhook Trigger.",
		}
	case 1:
		for _, st := range settings {
			return st, nil
		}
	}

	return WebhookNodeSettings{}, &webhookRoutingError{
		status: http.StatusBadRequest,
		reason: fmt.Sprintf(
			"este workflow tem %d nós de Webhook Trigger e o pedido não indicou qual.", len(settings)),
		paths: sortedWebhookPaths(paths),
	}
}

// sortedWebhookPaths devolve os caminhos por ordem alfabética.
//
// A ordem não é estética: `paths` é um map, e sem ordenar a mensagem de erro sairia diferente em
// cada pedido — o que, num erro cuja finalidade é dizer ao utilizador o que escrever, é pior do
// que inútil.
func sortedWebhookPaths(paths map[string]string) []string {
	out := make([]string, 0, len(paths))
	for p := range paths {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
