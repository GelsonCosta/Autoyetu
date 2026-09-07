package execution

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Handler struct {
	service *Service
	db      *gorm.DB
	engine  *orchestrator.Engine
	pool    *orchestrator.WorkerPool
	sseHub  *realtime.Hub
}

func NewHandler(
	service *Service,
	db *gorm.DB,
	engine *orchestrator.Engine,
	pool *orchestrator.WorkerPool,
	sseHub *realtime.Hub,
) *Handler {
	return &Handler{
		service: service,
		db:      db,
		engine:  engine,
		pool:    pool,
		sseHub:  sseHub,
	}
}

func (h *Handler) Execute(c *gin.Context) {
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

	var execOptions orchestrator.ExecutionOptions
	nodeID := c.Query("nodeId")
	mode := c.DefaultQuery("mode", "full")

	execOptions.IsTest = c.Query("editor") == "true"

	if execOptions.IsTest {
		execOptions.PersistenceMode = "in_memory"
	} else {
		execOptions.PersistenceMode = "redis_only"
	}

	if nodeID != "" && mode != "full" {
		execOptions.Mode = mode
		execOptions.TargetNodeID = nodeID
		execOptions.SkipTriggerCheck = (mode == "single")
	}

	var body ExecuteRequestBody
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

	for _, node := range nodes {
		if pinned, ok := node.Data["pinnedData"]; ok && pinned != nil {
			if _, exists := execOptions.PinnedData[node.ID]; !exists {
				if parsed, ok := orchestrator.ParsePinnedData(pinned); ok {
					execOptions.PinnedData[node.ID] = parsed
				}
			}
		}
	}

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

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     userID,
		Version:    version,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
		TestMode:   execOptions.Mode,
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

	if execOptions.IsTest && h.engine != nil {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[ExecutionHandler] Panic recuperado na execução de teste: %v", r)
					if h.sseHub != nil {
						h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "failed"})
					}
				}
			}()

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
				h.sseHub,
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

func (h *Handler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := strings.ToUpper(c.Query("status"))

	result, err := h.service.List(workspaceID, roleStr, page, limit, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao buscar execuções"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"executions": result.Executions,
		"total":      result.Total,
		"page":       result.Page,
		"limit":      result.Limit,
		"totalPages": result.TotalPages,
	})
}

func (h *Handler) Get(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")
	userID := c.GetUint("userID")
	role, _ := c.Get("userRole")
	roleStr, _ := role.(string)

	execution, err := h.service.Get(id, workspaceID, userID, roleStr)
	if err != nil {
		if strings.HasPrefix(err.Error(), "forbidden:") {
			c.JSON(http.StatusForbidden, gin.H{"error": strings.TrimPrefix(err.Error(), "forbidden: ")})
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, execution)
}

func (h *Handler) Resume(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")
	userID := c.GetUint("userID")
	role, _ := c.Get("userRole")
	roleStr, _ := role.(string)

	err := h.service.Resume(id, workspaceID, userID, roleStr)
	if err != nil {
		if strings.HasPrefix(err.Error(), "forbidden:") {
			c.JSON(http.StatusForbidden, gin.H{"error": strings.TrimPrefix(err.Error(), "forbidden: ")})
		} else if err.Error() == "execução não encontrada" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else if err.Error() == "execução não está pausada" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "execução retomada"})
}

func (h *Handler) GetExecutionLogs(c *gin.Context) {
	userID := c.GetUint("userID")
	role, _ := c.Get("userRole")
	roleStr, _ := role.(string)
	workspaceID := c.GetString("workspaceID")
	executionID := c.Param("id")

	logs, err := h.service.GetLogs(executionID, workspaceID, userID, roleStr)
	if err != nil {
		if strings.HasPrefix(err.Error(), "forbidden:") {
			c.JSON(http.StatusForbidden, gin.H{"error": strings.TrimPrefix(err.Error(), "forbidden: ")})
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

func (h *Handler) UpdateNodeName(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	executionID := c.Param("id")
	nodeID := c.Param("nodeId")

	var req UpdateNodeNameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "node_name é obrigatório"})
		return
	}

	err := h.service.UpdateNodeName(executionID, nodeID, workspaceID, userID, req.NodeName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "nome atualizado com sucesso"})
}

func (h *Handler) DownloadBinary(c *gin.Context) {
	executionID := c.Param("id")
	fileID := c.Param("fileId")
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)

	if executionID == "" || fileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Execution ID and File ID are required"})
		return
	}

	_, err := h.service.VerifyBinaryAccess(executionID, workspaceID, roleStr)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Execution not found or access denied"})
		return
	}

	storagePath := filepath.ToSlash(filepath.Join(executionID, fileID+".bin"))
	adapter := storage.GetDefaultAdapter()
	if adapter == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Storage adapter not configured"})
		return
	}

	if localPath, ok := adapter.GetFilePath(storagePath); ok {
		if _, err := os.Stat(localPath); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Binary file not found on disk"})
			return
		}

		fileName := c.DefaultQuery("filename", fileID)
		if !strings.Contains(fileName, ".") {
			fileName += ".bin"
		}

		mimeType := c.DefaultQuery("mime", "application/octet-stream")
		isDownload := c.DefaultQuery("download", "false") == "true"

		c.Header("Content-Type", mimeType)
		if isDownload {
			c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
		} else {
			c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, fileName))
		}

		http.ServeFile(c.Writer, c.Request, localPath)
		return
	}

	stream, err := adapter.Read(c.Request.Context(), storagePath)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Binary blob not found"})
		return
	}
	defer stream.Close()

	fileName := c.DefaultQuery("filename", fileID)
	mimeType := c.DefaultQuery("mime", "application/octet-stream")
	isDownload := c.DefaultQuery("download", "false") == "true"

	c.Header("Content-Type", mimeType)
	if isDownload {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	} else {
		c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, fileName))
	}

	c.DataFromReader(http.StatusOK, -1, mimeType, stream, nil)
}

func isTriggerNode(nodeType string) bool {
	u := strings.ToUpper(nodeType)
	if strings.Contains(u, "TRIGGER") ||
		strings.Contains(u, "_ON_") ||
		strings.HasPrefix(u, "ON_") ||
		strings.HasSuffix(u, "_WEBHOOK") ||
		strings.HasSuffix(u, "_POLLING") {
		return true
	}
	switch u {
	case "MANUAL_TRIGGER", "GOOGLE_FORM_TRIGGER", "STRIPE_TRIGGER",
		"SCHEDULE_TRIGGER", "WEBHOOK_TRIGGER", "EMAIL_TRIGGER",
		"POLLING_TRIGGER", "CRON_TRIGGER":
		return true
	}
	return false
}
