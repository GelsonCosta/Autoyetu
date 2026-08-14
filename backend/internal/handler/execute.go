package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	json "github.com/goccy/go-json"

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
	workspaceID := c.GetString("workspaceID")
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

	var wv model.WorkflowVersion
	if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "versão do workflow não encontrada"})
		return
	}

	var snapshot model.WorkflowSnapshot
	json.Unmarshal(wv.Snapshot, &snapshot)

	nodes := snapshot.Nodes
	connections := snapshot.Connections

	// === NOVO: Parsear opções de execução ===
	var execOptions orchestrator.ExecutionOptions
	nodeID := c.Query("nodeId")
	mode := c.DefaultQuery("mode", "full")

	execOptions.IsTest = c.Query("editor") == "true"

	// ====================================================================
	// LÓGICA DE PERSISTÊNCIA (Onde resolvemos o seu erro)
	// ====================================================================
	if execOptions.IsTest {
		// Testes no editor rodam 100% na RAM para não liar o banco e serem instantâneos
		execOptions.PersistenceMode = "in_memory"
	} else {
		// Execuções reais usam apenas o Redis para idempotência (aliviando o Postgres)
		// Se preferires máxima segurança para produção, mude para "postgres"
		execOptions.PersistenceMode = "redis_only"
	}
	// ====================================================================

	if nodeID != "" && mode != "full" {
		execOptions.Mode = mode
		execOptions.TargetNodeID = nodeID
		execOptions.SkipTriggerCheck = (mode == "single")
	}

	// Permitir receber pinnedData e inputData do body
	var body struct {
		PinnedData map[string]any `json:"pinnedData"`
		InputData  map[string]any `json:"inputData"`
	}
	execOptions.PinnedData = make(map[string]orchestrator.WorkflowContext)
	if err := c.ShouldBindJSON(&body); err == nil {
		if body.PinnedData != nil {
			for k, v := range body.PinnedData {
				if parsed, ok := orchestrator.ParsePinnedData(v); ok {
					execOptions.PinnedData[k] = parsed
				}
			}
		}
	}

	// Adicionar pinnedData dos próprios nós do snapshot
	for _, node := range nodes {
		if pinned, ok := node.Data["pinnedData"]; ok && pinned != nil {
			if _, exists := execOptions.PinnedData[node.ID]; !exists {
				if parsed, ok := orchestrator.ParsePinnedData(pinned); ok {
					execOptions.PinnedData[node.ID] = parsed
				}
			}
		}
	}
	// ========================================

	// === MODIFICADO: validação de trigger condicional ===
	if !execOptions.SkipTriggerCheck {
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
	}
	// ====================================================

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     userID,
		Version:    version,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
		TestMode:   execOptions.Mode, // NOVO
	}
	if err := h.db.Create(&execution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução"})
		return
	}

	isTest := c.Query("test") == "true"
	initialCtx := map[string]any{"__isTest": isTest}
	if body.InputData != nil {
		for k, v := range body.InputData {
			initialCtx[k] = v
		}
	}

	job := orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         userID,
		WorkspaceID:    workspaceID,
		Version:        version,
		InitialContext: initialCtx,
		ExecOptions:    execOptions,
		IsFreshJob:     true,
	}

	// NOVO: Se for um teste do editor, corre em memória para latência zero e bypass do Redis.
	if execOptions.IsTest && h.engine != nil {
		go func() {
			// Prepara os nodes e connections no formato do motor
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

			_, err := h.engine.ExecuteWithOptions(
				context.Background(),
				workflowID,
				execution.ID,
				engineNodes,
				engineConns,
				userID,
				workspaceID,
				h.sseHub, // Passa o Hub local para atualização WebSocket direta e instantânea
				initialCtx,
				execOptions,
			)

			if err != nil && h.sseHub != nil {
				h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "failed"})
			} else if h.sseHub != nil {
				h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "success"})
			}
		}()

		c.JSON(http.StatusAccepted, gin.H{
			"execution_id": execution.ID,
			"status":       "RUNNING",
			"mode":         execOptions.Mode,
			"target_node":  execOptions.TargetNodeID,
		})
		return
	}

	// MODO PRODUÇÃO (Vai para a fila do Redis)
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
	}

	c.JSON(http.StatusAccepted, gin.H{
		"execution_id": execution.ID,
		"status":       "QUEUED",
		"mode":         execOptions.Mode,
		"target_node":  execOptions.TargetNodeID,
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
