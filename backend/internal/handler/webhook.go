package handler

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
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

type WebhookConfig struct {
	ActiveVersion    int               `json:"active_version"`
	WebhookSecret    string            `json:"webhook_secret"`
	RequireSignature bool              `json:"require_signature"`
	HasRespondNode   bool              `json:"has_respond_node"`
	UserID           uint              `json:"created_by_user_id"`
	WorkspaceID      string            `json:"workspace_id"`
	WebhookPaths     map[string]string `json:"webhook_paths,omitempty"`   // Mapeia webhookPath -> NodeID
	WebhookMethods   map[string]string `json:"webhook_methods,omitempty"` // Mapeia NodeID -> HttpMethod
}

func (h *WebhookHandler) Trigger(c *gin.Context) {
	workflowID := c.Param("workflowId")
	webhookPath := c.Param("webhookPath") // Vazio se for a rota sem path

	// OTIMIZAÇÃO: Tentar ler a config do webhook direto do Redis (0 idas ao Postgres)
	var wfCfg WebhookConfig
	redisKey := fmt.Sprintf("wf:webhookcfg:%s", workflowID)

	if redis.Client != nil {
		raw, err := redis.Client.Get(c.Request.Context(), redisKey).Bytes()
		if err == nil && len(raw) > 0 {
			if err := json.Unmarshal(raw, &wfCfg); err != nil {
				log.Printf("Erro ao fazer unmarshal das configurações do workflow: %v", err)
			}
		}
	}

	// Fallback: Se não estiver no Redis, lê do Postgres e aquece o cache
	if wfCfg.ActiveVersion == 0 {
		var workflow model.Workflow
		if err := h.db.Where("id = ?", workflowID).First(&workflow).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
			return
		}
		if workflow.ActiveVersion == 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "workflow não está publicado"})
			return
		}

		var wv model.WorkflowVersion
		if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, workflow.ActiveVersion).Order("created_at DESC").First(&wv).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "versão do workflow não encontrada"})
			return
		}

		var snapshot model.WorkflowSnapshot
		if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
			log.Printf("Erro ao fazer unmarshal de snapshot do Webhook: %v", err)
			return
		}

		requireSig, hasRespondNode := extractWebhookFlags(snapshot.Nodes)
		paths, methods := extractWebhookPathsAndMethods(snapshot.Nodes)
		wfCfg = WebhookConfig{
			ActiveVersion:    workflow.ActiveVersion,
			WebhookSecret:    workflow.WebhookSecret,
			RequireSignature: requireSig,
			HasRespondNode:   hasRespondNode,
			UserID:           workflow.CreatedByUserID,
			WorkspaceID:      workflow.WorkspaceID,
			WebhookPaths:     paths,
			WebhookMethods:   methods,
		}

		if redis.Client != nil {
			b, _ := json.Marshal(wfCfg)
			redis.Client.Set(c.Request.Context(), redisKey, b, 0)
		}
	}

	// NOVO: Determinar o StartNodeID se webhookPath estiver definido
	startNodeID := ""
	if webhookPath != "" {
		if len(wfCfg.WebhookPaths) == 0 {
			// Se os paths não foram carregados (ex: cache antigo sem WebhookPaths), recarrega do DB
			var wv model.WorkflowVersion
			if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, wfCfg.ActiveVersion).Order("created_at DESC").First(&wv).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "versão do workflow não encontrada"})
				return
			}
			var snapshot model.WorkflowSnapshot
			if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
				log.Printf("Erro ao fazer unmarshal de snapshot no check webhook: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "snapshot inválido"})
				return
			}
			paths, methods := extractWebhookPathsAndMethods(snapshot.Nodes)
			wfCfg.WebhookPaths = paths
			wfCfg.WebhookMethods = methods
		}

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

	// Validação de Método HTTP
	var expectedMethod string
	if startNodeID != "" {
		expectedMethod = wfCfg.WebhookMethods[startNodeID]
	} else {
		for _, m := range wfCfg.WebhookMethods {
			expectedMethod = m
			break
		}
	}

	if expectedMethod != "ALL" && expectedMethod != "ANY" {
		if strings.ToUpper(expectedMethod) != c.Request.Method {
			c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "método HTTP não suportado por este webhook"})
			return
		}
	}
	// Validação de Assinatura
	if wfCfg.RequireSignature && wfCfg.WebhookSecret != "" {
		sig := c.GetHeader("X-Autoyetu-Signature")
		if sig == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "header X-Autoyetu-Signature em falta"})
			return
		}

		mac := hmac.New(sha256.New, []byte(wfCfg.WebhookSecret))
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
		UserID:     wfCfg.UserID,
		Version:    wfCfg.ActiveVersion,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
	}

	// Removido db.Create síncrono para evitar estrangulamento da DB em burst (2000+ RPS).
	// O worker irá criar o registo quando começar a processar o job.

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
		StartNodeID:     startNodeID, // Vazio se não veio path, ou o NodeID exato se veio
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

	// === MODO SÍNCRONO (Respond to Webhook) ===
	if wfCfg.HasRespondNode && redis.Client != nil {
		syncCtx, syncCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer syncCancel()

		channel := fmt.Sprintf("webhook:response:%s", execution.ID)
		pubsub := redis.Client.Subscribe(syncCtx, channel)
		defer pubsub.Close()

		if _, err := pubsub.Receive(syncCtx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar subscrição Redis"})
			return
		}

		submitted := h.pool.Submit(job)
		if !submitted {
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

			statusCode, _ := respData["statusCode"].(float64)
			status := int(statusCode)
			if status < 200 || status > 599 {
				status = 200
			}
			bodyStr, _ := respData["body"].(string)

			contentType := "application/json; charset=utf-8"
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

			c.Data(status, contentType, []byte(bodyStr))
			return

		case <-syncCtx.Done():
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "workflow execution timed out waiting for response"})
			return
		}
	}

	// === MODO ASSÍNCRONO (Padrão) ===
	submitted := h.pool.Submit(job)
	if !submitted {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "webhook recebido, execução iniciada",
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

	// Lemos o Snapshot Draft (não publicado)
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

	// Encontra o NodeID a partir do path
	startNodeID := ""
	if webhookPath != "" {
		paths, _ := extractWebhookPathsAndMethods(snapshot.Nodes)
		nodeID, found := paths[webhookPath]
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Nenhum node de Webhook Trigger com o path '" + webhookPath + "' encontrado neste draft."})
			return
		}
		startNodeID = nodeID
	}

	// Validação de Método HTTP
	var nodeConfig map[string]any
	if startNodeID != "" {
		for _, n := range snapshot.Nodes {
			if n.ID == startNodeID {
				nodeConfig = n.Data
				break
			}
		}
	} else {
		for _, n := range snapshot.Nodes {
			if n.Type == "WEBHOOK_TRIGGER" {
				nodeConfig = n.Data
				startNodeID = n.ID
				break
			}
		}
	}

	if nodeConfig != nil {
		configuredMethod, _ := nodeConfig["httpMethod"].(string)
		if configuredMethod == "" {
			configuredMethod = "POST"
		}
		if configuredMethod != "ALL" && configuredMethod != "ANY" && !strings.EqualFold(configuredMethod, c.Request.Method) {
			c.JSON(http.StatusMethodNotAllowed, gin.H{"error": fmt.Sprintf("Método HTTP não permitido. Esperado: %s", configuredMethod)})
			return
		}
	}

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     workflow.CreatedByUserID,
		Version:    version,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
	}

	// Removido db.Create síncrono para evitar estrangulamento da DB em burst.
	// O worker irá criar o registo de teste.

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
			PersistenceMode: "redis_only", // Modo teste
			IsTest:          true,         // NECESSÁRIO para SSE/WebSockets no frontend!
		},
	}

	submitted := h.pool.Submit(job)
	if !submitted {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "webhook de teste recebido, execução do rascunho iniciada",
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
	if h.pool != nil {
		submitted := h.pool.Submit(orchestrator.Job{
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
		})
		if !submitted {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
			return
		}
	} else {
		var nodes []orchestrator.NodeData
		var connections []orchestrator.ConnectionData
		go func() {
			_, err := h.engine.ExecuteWithOptions(context.Background(), workflowID, execution.ID, nodes, connections, userID, workspaceID, h.wsHub, webhookData, orchestrator.ExecutionOptions{})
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

// extractWebhookPathsAndMethods lê o snapshot e mapeia custom paths para Node IDs e Node IDs para HttpMethods
func extractWebhookPathsAndMethods(nodes []model.Node) (map[string]string, map[string]string) {
	paths := make(map[string]string)
	methods := make(map[string]string)
	for _, n := range nodes {
		if n.Type == "WEBHOOK_TRIGGER" {
			if pathStr, ok := n.Data["webhookPath"].(string); ok && pathStr != "" {
				paths[pathStr] = n.ID
			}
			if methodStr, ok := n.Data["httpMethod"].(string); ok && methodStr != "" {
				methods[n.ID] = methodStr
			} else {
				methods[n.ID] = "POST" // Default para coincidir com o Frontend
			}
		}
	}
	return paths, methods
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
