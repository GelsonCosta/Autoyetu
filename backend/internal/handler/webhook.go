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
	"github.com/golang-jwt/jwt/v5"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WebhookHandler struct {
	db       *gorm.DB
	engine   *orchestrator.Engine
	pool     *orchestrator.WorkerPool
	wsHub    *realtime.Hub
	registry *node_definition.NodeRegistry
}

func NewWebhookHandler(db *gorm.DB, engine *orchestrator.Engine, pool *orchestrator.WorkerPool, wsHub *realtime.Hub, registry *node_definition.NodeRegistry) *WebhookHandler {
	return &WebhookHandler{
		db:       db,
		engine:   engine,
		pool:     pool,
		wsHub:    wsHub,
		registry: registry,
	}
}

type WebhookNodeSettings struct {
	NodeID            string `json:"node_id"`
	HTTPMethod        string `json:"http_method"`
	WebhookPath       string `json:"webhook_path"`
	Authentication    string `json:"authentication"` // "none", "basicAuth", "headerAuth", "jwtAuth"
	BasicAuthUser     string `json:"basic_auth_user"`
	BasicAuthPassword string `json:"basic_auth_password"`
	HeaderAuthName    string `json:"header_auth_name"`
	HeaderAuthValue   string `json:"header_auth_value"`
	JWTSecret         string `json:"jwt_secret"`
	RespondMode       string `json:"respond_mode"` // "immediately", "lastNode", "respondNode"
	ResponseCode      int    `json:"response_code"`
	ResponseMessage   string `json:"response_message"`
	RequireSignature  bool   `json:"require_signature"`
}

type WebhookConfig struct {
	ActiveVersion    int                            `json:"active_version"`
	WebhookSecret    string                         `json:"webhook_secret"`
	RequireSignature bool                           `json:"require_signature"`
	HasRespondNode   bool                           `json:"has_respond_node"`
	UserID           uint                           `json:"created_by_user_id"`
	WorkspaceID      string                         `json:"workspace_id"`
	WebhookPaths     map[string]string              `json:"webhook_paths,omitempty"`
	WebhookMethods   map[string]string              `json:"webhook_methods,omitempty"`
	NodesSettings    map[string]WebhookNodeSettings `json:"nodes_settings,omitempty"`
}

func (h *WebhookHandler) verifyAuthentication(c *gin.Context, s WebhookNodeSettings, body []byte, wfSecret string) error {
	// 1. HMAC Signature check if required
	if s.RequireSignature && wfSecret != "" {
		sig := c.GetHeader("X-Autoyetu-Signature")
		if sig == "" {
			return fmt.Errorf("header X-Autoyetu-Signature em falta")
		}
		mac := hmac.New(sha256.New, []byte(wfSecret))
		mac.Write(body)
		expectedSig := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
			return fmt.Errorf("assinatura HMAC inválida")
		}
	}

	// 2. Authentication methods
	switch s.Authentication {
	case "basicAuth":
		user, pass, ok := c.Request.BasicAuth()
		if !ok {
			return fmt.Errorf("autenticação HTTP Basic Auth requerida")
		}
		if user != s.BasicAuthUser || pass != s.BasicAuthPassword {
			return fmt.Errorf("credenciais Basic Auth inválidas")
		}

	case "headerAuth":
		hdrName := s.HeaderAuthName
		if hdrName == "" {
			hdrName = "X-API-Key"
		}
		val := c.GetHeader(hdrName)
		if val == "" {
			return fmt.Errorf("header de autenticação '%s' em falta", hdrName)
		}
		if val != s.HeaderAuthValue {
			return fmt.Errorf("valor de autenticação para '%s' inválido", hdrName)
		}

	case "jwtAuth":
		authHeader := c.GetHeader("Authorization")
		tokenStr := ""
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		} else if strings.HasPrefix(authHeader, "bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "bearer ")
		} else {
			tokenStr = authHeader
		}
		if tokenStr == "" {
			return fmt.Errorf("token JWT em falta no header Authorization")
		}
		if s.JWTSecret == "" {
			return fmt.Errorf("chave secreta JWT não configurada no nó")
		}
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("método de assinatura inesperado: %v", token.Header["alg"])
			}
			return []byte(s.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			return fmt.Errorf("token JWT inválido ou expirado: %v", err)
		}
	}

	return nil
}

func (h *WebhookHandler) Trigger(c *gin.Context) {
	workflowID := c.Param("workflowId")
	webhookPath := c.Param("webhookPath")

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
			c.JSON(http.StatusInternalServerError, gin.H{"error": "snapshot inválido"})
			return
		}

		paths, methods, settings, requireSig, hasRespondNode := h.extractWebhookConfig(snapshot.Nodes)
		wfCfg = WebhookConfig{
			ActiveVersion:    workflow.ActiveVersion,
			WebhookSecret:    workflow.WebhookSecret,
			RequireSignature: requireSig,
			HasRespondNode:   hasRespondNode,
			UserID:           workflow.CreatedByUserID,
			WorkspaceID:      workflow.WorkspaceID,
			WebhookPaths:     paths,
			WebhookMethods:   methods,
			NodesSettings:    settings,
		}

		if redis.Client != nil {
			b, _ := json.Marshal(wfCfg)
			redis.Client.Set(c.Request.Context(), redisKey, b, 0)
		}
	}

	startNodeID := ""
	if webhookPath != "" {
		if len(wfCfg.WebhookPaths) == 0 {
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
			paths, methods, settings, requireSig, hasRespondNode := h.extractWebhookConfig(snapshot.Nodes)
			wfCfg.WebhookPaths = paths
			wfCfg.WebhookMethods = methods
			wfCfg.NodesSettings = settings
			wfCfg.RequireSignature = requireSig
			wfCfg.HasRespondNode = hasRespondNode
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

	// Locate active node settings
	var activeSettings WebhookNodeSettings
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

	// Verify HTTP Method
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

	// Verify Authentication
	if err := h.verifyAuthentication(c, activeSettings, body, wfCfg.WebhookSecret); err != nil {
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

	// Determine response mode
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

			statusCode := activeSettings.ResponseCode
			if sc, ok := respData["statusCode"].(float64); ok && sc > 0 {
				statusCode = int(sc)
			}
			if statusCode < 200 || statusCode > 599 {
				statusCode = 200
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

			c.Data(statusCode, contentType, []byte(bodyStr))
			return

		case <-syncCtx.Done():
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "workflow execution timed out waiting for response"})
			return
		}
	}

	submitted := h.pool.Submit(job)
	if !submitted {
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

	paths, _, settings, _, hasRespondNode := h.extractWebhookConfig(snapshot.Nodes)

	startNodeID := ""
	if webhookPath != "" {
		nodeID, found := paths[webhookPath]
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Nenhum node de Webhook Trigger com o path '" + webhookPath + "' encontrado neste draft."})
			return
		}
		startNodeID = nodeID
	}

	var activeSettings WebhookNodeSettings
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

	// Verify HTTP Method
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

	// Verify Authentication
	if err := h.verifyAuthentication(c, activeSettings, body, workflow.WebhookSecret); err != nil {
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

	waitForResponse := (activeSettings.RespondMode == "respondNode" && hasRespondNode) || activeSettings.RespondMode == "lastNode"

	if waitForResponse && redis.Client != nil && h.pool != nil {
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

			statusCode := activeSettings.ResponseCode
			if sc, ok := respData["statusCode"].(float64); ok && sc > 0 {
				statusCode = int(sc)
			}
			if statusCode < 200 || statusCode > 599 {
				statusCode = 200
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

			c.Data(statusCode, contentType, []byte(bodyStr))
			return

		case <-syncCtx.Done():
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "workflow execution timed out waiting for response"})
			return
		}
	}

	if h.pool != nil {
		submitted := h.pool.Submit(job)
		if !submitted {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
			return
		}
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

// Helper functions

func (h *WebhookHandler) isWebhookTriggerNode(n model.Node) bool {
	if n.Type == "WEBHOOK_TRIGGER" {
		return true
	}
	if h.registry != nil {
		if desc, ok := h.registry.GetDescriptor(n.Type); ok {
			return desc.IsTrigger && desc.TriggerType == "webhook"
		}
	}
	return false
}

func (h *WebhookHandler) isRespondToWebhookNode(n model.Node) bool {
	return n.Type == "RESPOND_TO_WEBHOOK"
}

func (h *WebhookHandler) extractWebhookConfig(nodes []model.Node) (map[string]string, map[string]string, map[string]WebhookNodeSettings, bool, bool) {
	paths := make(map[string]string)
	methods := make(map[string]string)
	settings := make(map[string]WebhookNodeSettings)
	requireSig := false
	hasRespondNode := false

	for _, n := range nodes {
		if h.isWebhookTriggerNode(n) {
			s := WebhookNodeSettings{
				NodeID:          n.ID,
				HTTPMethod:      "POST",
				Authentication:  "none",
				RespondMode:     "immediately",
				ResponseCode:    200,
				ResponseMessage: "Workflow got started",
			}
			if method, ok := n.Data["httpMethod"].(string); ok && method != "" {
				s.HTTPMethod = strings.ToUpper(method)
			}
			if path, ok := n.Data["webhookPath"].(string); ok && path != "" {
				s.WebhookPath = path
				paths[path] = n.ID
			}
			if auth, ok := n.Data["authentication"].(string); ok && auth != "" {
				s.Authentication = auth
			}
			if u, ok := n.Data["basicAuthUser"].(string); ok {
				s.BasicAuthUser = u
			}
			if p, ok := n.Data["basicAuthPassword"].(string); ok {
				s.BasicAuthPassword = p
			}
			if hn, ok := n.Data["headerAuthName"].(string); ok && hn != "" {
				s.HeaderAuthName = hn
			} else {
				s.HeaderAuthName = "X-API-Key"
			}
			if hv, ok := n.Data["headerAuthValue"].(string); ok {
				s.HeaderAuthValue = hv
			}
			if jwtSec, ok := n.Data["jwtSecret"].(string); ok {
				s.JWTSecret = jwtSec
			}
			if rm, ok := n.Data["respondMode"].(string); ok && rm != "" {
				s.RespondMode = rm
			}
			if code, ok := n.Data["responseCode"].(float64); ok && code > 0 {
				s.ResponseCode = int(code)
			}
			if msg, ok := n.Data["responseData"].(string); ok && msg != "" {
				s.ResponseMessage = msg
			} else if msg, ok := n.Data["responseMessage"].(string); ok && msg != "" {
				s.ResponseMessage = msg
			}
			if reqSig, ok := n.Data["requireSignature"].(bool); ok {
				s.RequireSignature = reqSig
				if reqSig {
					requireSig = true
				}
			}
			methods[n.ID] = s.HTTPMethod
			settings[n.ID] = s
		}
		if h.isRespondToWebhookNode(n) {
			hasRespondNode = true
		}
	}
	return paths, methods, settings, requireSig, hasRespondNode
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

