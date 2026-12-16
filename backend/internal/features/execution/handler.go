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

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"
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
			// Measured here rather than read back from the execution row: the row is written
			// asynchronously, and the editor's run summary should not wait on that write.
			runStarted := time.Now()
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[ExecutionHandler] Panic recuperado na execução de teste: %v", r)
					if h.sseHub != nil {
						h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "failed", DurationMs: time.Since(runStarted).Milliseconds()})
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
				h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "failed", DurationMs: time.Since(runStarted).Milliseconds()})
			} else if h.sseHub != nil {
				h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "success", DurationMs: time.Since(runStarted).Milliseconds()})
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
	// Acções cujo nome termina em _WEBHOOK não são gatilhos. Sem esta exclusão, o
	// RESPOND_TO_WEBHOOK era tratado como nó de arranque, corria no primeiro passo e
	// respondia ao cliente com os dados do pedido, antes de o resto do fluxo correr.
	switch u {
	case "RESPOND_TO_WEBHOOK", "RESPOND_WEBHOOK", "TELEGRAM_SET_WEBHOOK", "TELEGRAM_DELETE_WEBHOOK":
		return false
	}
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

type TestNodeRequestBody struct {
	MockInput map[string]any `json:"mockInput,omitempty"`
	MockData  map[string]any `json:"mockData,omitempty"`
	NodeData  map[string]any `json:"nodeData,omitempty"`
}

func (h *Handler) TestSingleNode(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	workflowID := c.Param("id")
	nodeID := c.Param("nodeId")

	var workflow model.Workflow
	if err := h.db.Where("id = ? AND workspace_id = ?", workflowID, workspaceID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	version := workflow.DraftVersion
	var wv model.WorkflowVersion
	if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "versão de rascunho do workflow não encontrada"})
		return
	}

	var snapshot model.WorkflowSnapshot
	if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao ler snapshot do workflow"})
		return
	}

	nodes := snapshot.Nodes
	connections := snapshot.Connections

	var targetNode *model.Node
	for i := range nodes {
		if nodes[i].ID == nodeID {
			targetNode = &nodes[i]
			break
		}
	}
	if targetNode == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "node não encontrado no workflow"})
		return
	}

	var body TestNodeRequestBody
	_ = c.ShouldBindJSON(&body)
	if body.MockInput == nil && body.MockData != nil {
		body.MockInput = body.MockData
	}
	if body.NodeData != nil {
		targetNode.Data = body.NodeData
	}

	// 1. Resolve context from parent nodes or mockInput
	resolvedInput := make(map[string]any)
	if body.MockInput != nil && len(body.MockInput) > 0 {
		for k, v := range body.MockInput {
			resolvedInput[k] = v
		}
	} else {
		var incomingNodeIDs []string
		for _, conn := range connections {
			if conn.ToNodeID == nodeID {
				incomingNodeIDs = append(incomingNodeIDs, conn.FromNodeID)
			}
		}

		for _, pID := range incomingNodeIDs {
			// Check if parent node has pinnedData
			for _, n := range nodes {
				if n.ID == pID {
					if pinned, ok := n.Data["pinnedData"]; ok && pinned != nil {
						if parsed, ok := orchestrator.ParsePinnedData(pinned); ok {
							for k, v := range parsed {
								resolvedInput[k] = v
							}
						}
					}
					break
				}
			}
			// If not resolved from pinnedData, check latest node_io_data from DB
			if len(resolvedInput) == 0 {
				var lastIO model.NodeIOData
				if err := h.db.Where("node_id = ?", pID).Order("created_at DESC").First(&lastIO).Error; err == nil && len(lastIO.OutputData) > 0 {
					for k, v := range lastIO.OutputData {
						resolvedInput[k] = v
					}
				}
			}
		}
	}

	// 2. Prepare orchestrator data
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

	// 3. Execution options
	execID := uuid.New().String()
	execOptions := orchestrator.ExecutionOptions{
		Mode:             "single",
		TargetNodeID:     nodeID,
		SkipTriggerCheck: true,
		IsTest:           true,
		PersistenceMode:  orchestrator.PersistenceInMemory,
		PinnedData:       make(map[string]orchestrator.WorkflowContext),
	}
	if len(resolvedInput) > 0 {
		execOptions.PinnedData[nodeID] = resolvedInput
	}
	for _, n := range nodes {
		if pinned, ok := n.Data["pinnedData"]; ok && pinned != nil {
			if parsed, ok := orchestrator.ParsePinnedData(pinned); ok {
				execOptions.PinnedData[n.ID] = parsed
			}
		}
	}

	// 4. Run isolated execution
	start := time.Now()
	outCtx, execErr := h.engine.ExecuteWithOptions(
		c.Request.Context(),
		workflowID,
		execID,
		engineNodes,
		engineConns,
		userID,
		workspaceID,
		h.sseHub,
		resolvedInput,
		execOptions,
	)
	durationMs := time.Since(start).Milliseconds()

	// 5. Extract output of target node
	var nodeOutput any
	if outCtx != nil {
		if byNode, ok := outCtx["__byNode"].(map[string]any); ok {
			if nodeVal, ok := byNode[nodeID]; ok {
				nodeOutput = nodeVal
			}
		}
		if nodeOutput == nil {
			nodeOutput = outCtx
		}
	}

	// 6. Save lightweight node_io_data record so canvas/editor immediately sees it
	var outMap model.JSON
	if m, ok := nodeOutput.(map[string]any); ok {
		outMap = model.JSON(m)
	} else if nodeOutput != nil {
		outMap = model.JSON{"output": nodeOutput}
	} else {
		outMap = make(model.JSON)
	}

	ioRecord := model.NodeIOData{
		ID:          uuid.New().String(),
		ExecutionID: execID,
		NodeID:      nodeID,
		RunIndex:    0,
		InputData:   model.JSON(resolvedInput),
		OutputData:  outMap,
		CreatedAt:   time.Now(),
	}
	_ = h.db.Create(&ioRecord)

	if execErr != nil {
		c.JSON(http.StatusOK, gin.H{
			"success":    false,
			"error":      execErr.Error(),
			"nodeId":     nodeID,
			"durationMs": durationMs,
			"input":      resolvedInput,
			"output":     nodeOutput,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"nodeId":     nodeID,
		"durationMs": durationMs,
		"input":      resolvedInput,
		"output":     nodeOutput,
	})
}

// RetryFromNode creates a new child execution that resumes from the specified node
// without re-executing successfully executed predecessor steps.
func (h *Handler) RetryFromNode(c *gin.Context) {
	executionID := c.Param("id")
	targetNodeID := c.Param("nodeId")
	// O middleware de autenticação guarda o utilizador em "userID". Esta função lia
	// "user_id", que nunca existe, e respondia 401 a toda a gente.
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
		return
	}

	// 1. Carrega a execução original
	var originalExec model.Execution
	if err := h.db.Where("id = ?", executionID).First(&originalExec).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução original não encontrada"})
		return
	}

	// 2. Carrega o workflow
	// A execução só é visível se o seu workflow pertencer ao workspace de quem pede;
	// a mesma resposta para "não existe" e "é de outro workspace".
	var workflow model.Workflow
	if err := h.db.Where("id = ? AND workspace_id = ?", originalExec.WorkflowID, c.GetString("workspaceID")).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução original não encontrada"})
		return
	}

	// 3. Carrega o snapshot da versão correspondente
	var wv model.WorkflowVersion
	if err := h.db.Where("workflow_id = ? AND version = ?", originalExec.WorkflowID, originalExec.Version).First(&wv).Error; err != nil {
		// Fallback para draft_version se não encontrar a versão específica
		if err := h.db.Where("workflow_id = ? AND version = ?", originalExec.WorkflowID, workflow.DraftVersion).First(&wv).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "versão do workflow não encontrada"})
			return
		}
	}

	var snapshot model.WorkflowSnapshot
	if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao decodificar snapshot do workflow"})
		return
	}

	// Valida se o targetNodeID existe no workflow
	nodeExists := false
	for _, n := range snapshot.Nodes {
		if n.ID == targetNodeID {
			nodeExists = true
			break
		}
	}
	if !nodeExists {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("nó alvo '%s' não existe no workflow", targetNodeID)})
		return
	}

	// 4. Reconstrói o contexto acumulado dos nós antecessores
	accumulatedContext := make(orchestrator.WorkflowContext)

	// 4.1. Carrega todos os registros de node_io_data da execução original
	var ioRecords []model.NodeIOData
	h.db.Where("execution_id = ?", originalExec.ID).Order("created_at ASC").Find(&ioRecords)

	for _, ioRec := range ioRecords {
		if ioRec.NodeID == targetNodeID {
			// Não inclui o nó alvo, pois ele será re-executado agora
			continue
		}
		for k, v := range ioRec.OutputData {
			accumulatedContext[k] = v
		}
	}

	// 4.2. Também busca logs anteriores para complementar saídas de nós
	var prevLogs []model.ExecutionLog
	h.db.Where("execution_id = ? AND status = ?", originalExec.ID, "success").Order("step_order ASC").Find(&prevLogs)
	for _, l := range prevLogs {
		if l.NodeID == targetNodeID {
			continue
		}
		for k, v := range l.Details {
			if _, exists := accumulatedContext[k]; !exists {
				accumulatedContext[k] = v
			}
		}
	}

	// 5. Cria a nova execução filha vinculada à execução original
	childExec := model.Execution{
		ID:                uuid.New().String(),
		WorkflowID:        originalExec.WorkflowID,
		UserID:            userID,
		Version:           originalExec.Version,
		Status:            "RUNNING",
		TestMode:          "from",
		ParentExecutionID: &originalExec.ID,
		StartedAt:         time.Now(),
	}

	if err := h.db.Create(&childExec).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar nova execução"})
		return
	}

	// 6. Submete o job ao orquestrador
	job := orchestrator.Job{
		ExecutionID:    childExec.ID,
		WorkflowID:     originalExec.WorkflowID,
		UserID:         userID,
		WorkspaceID:    workflow.WorkspaceID,
		Version:        originalExec.Version,
		InitialContext: accumulatedContext,
		IsFreshJob:     true,
		ExecOptions: orchestrator.ExecutionOptions{
			Mode:            "from",
			TargetNodeID:    targetNodeID,
			StartNodeID:     targetNodeID,
			PersistenceMode: orchestrator.PersistencePostgres,
		},
	}

	if h.pool == nil || !h.pool.Submit(job) {
		go func() {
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
			_, _ = h.engine.ExecuteWithOptions(
				context.Background(),
				childExec.WorkflowID,
				childExec.ID,
				engineNodes,
				engineConns,
				userID,
				workflow.WorkspaceID,
				h.sseHub,
				accumulatedContext,
				job.ExecOptions,
			)
		}()
	}

	c.JSON(http.StatusOK, gin.H{
		"success":           true,
		"executionId":       childExec.ID,
		"parentExecutionId": originalExec.ID,
		"targetNodeId":      targetNodeID,
		"message":           "Execução retomada com sucesso a partir do nó especificado",
	})
}
