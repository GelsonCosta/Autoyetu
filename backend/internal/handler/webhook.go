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

	// Carrega o snapshot para ler as configurações do node de Trigger
	var wv model.WorkflowVersion
	if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, workflow.ActiveVersion).Order("created_at DESC").First(&wv).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "versão do workflow não encontrada"})
		return
	}

	var snapshot model.WorkflowSnapshot
	if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
		log.Printf("[WEBHOOK] ERRO ao desserializar snapshot: %v", err)
	}

	// Verifica se o trigger exige assinatura (default: true se não especificado)
	// E se o workflow tem um node RESPOND_TO_WEBHOOK para modo síncrono
	requireSig := true
	hasRespondNode := false
	log.Printf("[WEBHOOK] Snapshot tem %d nodes", len(snapshot.Nodes))
	for _, n := range snapshot.Nodes {
		log.Printf("[WEBHOOK]   node id=%s type=%q", n.ID, n.Type)
		if n.Type == "WEBHOOK_TRIGGER" {
			if val, ok := n.Data["requireSignature"].(bool); ok {
				requireSig = val
			}
		}
		if n.Type == "RESPOND_TO_WEBHOOK" {
			hasRespondNode = true
		}
	}
	log.Printf("[WEBHOOK] hasRespondNode=%v redis.Client=%v requireSig=%v", hasRespondNode, redis.Client != nil, requireSig)

	// Só valida a assinatura se o toggle estiver ativo E houver um segredo definido
	if requireSig && workflow.WebhookSecret != "" {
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

	// === MODO SÍNCRONO (Respond to Webhook) ===
	log.Printf("[WEBHOOK] Entrando modo: hasRespondNode=%v redis=%v", hasRespondNode, redis.Client != nil)
	if hasRespondNode && redis.Client != nil {
		syncCtx, syncCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer syncCancel()

		channel := fmt.Sprintf("webhook:response:%s", execution.ID)

		// 1. Criar a subscrição
		pubsub := redis.Client.Subscribe(syncCtx, channel)
		defer pubsub.Close()

		// 2. Aguardar confirmação da subscrição pelo Redis (evita race condition)
		//    Receive() bloqueia até receber o "subscribe" acknowledgement do servidor Redis
		if _, err := pubsub.Receive(syncCtx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar subscrição Redis"})
			return
		}

		// 3. Só AGORA submeter o job (a subscrição está garantidamente activa)
		if !h.pool.Submit(orchestrator.Job{
			ExecutionID:    execution.ID,
			WorkflowID:     workflowID,
			UserID:         workflow.CreatedByUserID,
			WorkspaceID:    workflow.WorkspaceID,
			Version:        workflow.ActiveVersion,
			InitialContext: webhookData,
		}) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
			return
		}

		// 4. Ficar à espera da resposta do Node RESPOND_TO_WEBHOOK
		select {
		case msg := <-pubsub.Channel():
			var respData map[string]any
			if err := json.Unmarshal([]byte(msg.Payload), &respData); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "resposta malformada do workflow"})
				return
			}

			statusCode, _ := respData["statusCode"].(float64)
			status := int(statusCode)
			// Rejeitar 1xx (informational) e out-of-range: não têm body em HTTP
			if status < 200 || status > 599 {
				status = 200
			}
			bodyStr, _ := respData["body"].(string)

			// Determinar Content-Type: começa com application/json por omissão
			contentType := "application/json; charset=utf-8"

			// Aplicar Headers customizados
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

			// Usar c.Data() em vez de c.String() para não ser sobrescrito pelo Gin
			c.Data(status, contentType, []byte(bodyStr))
			return

		case <-syncCtx.Done():
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "workflow execution timed out waiting for response"})
			return
		}
	}
	// === MODO ASSÍNCRONO (Padrão) ===
	if !h.pool.Submit(orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         workflow.CreatedByUserID,
		WorkspaceID:    workflow.WorkspaceID,
		Version:        workflow.ActiveVersion,
		InitialContext: webhookData,
	}) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
		return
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
			WorkspaceID:    workspaceID,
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
			// CORRIGIDO: Usar ExecuteWithOptions com ExecutionOptions vazia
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
