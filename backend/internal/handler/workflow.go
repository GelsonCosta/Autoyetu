package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkflowHandler struct {
    db        *gorm.DB
    scheduler *scheduler.Scheduler
}

func NewWorkflowHandler(db *gorm.DB, sched *scheduler.Scheduler) *WorkflowHandler {
    return &WorkflowHandler{db: db, scheduler: sched}
}

func (h *WorkflowHandler) Create(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")

    var req struct {
        Name     string  `json:"name" binding:"required,min=2,max=255"`
        FolderID *string `json:"folder_id"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    workflow := model.Workflow{
        ID:              uuid.New().String(),
        Name:            req.Name,
        WorkspaceID:     workspaceID,
        CreatedByUserID: userID,
        FolderID:        req.FolderID,
        WebhookSecret:   uuid.New().String(),
        ActiveVersion:   0,
        DraftVersion:    1,
    }

    if err := h.db.Create(&workflow).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar workflow"})
        return
    }

    c.JSON(http.StatusCreated, workflow)
}

func (h *WorkflowHandler) List(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")

    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    search := strings.TrimSpace(c.Query("search"))
    folderID := c.Query("folder_id")

    if page < 1 {
        page = 1
    }
    if limit < 1 || limit > 100 {
        limit = 10
    }
    offset := (page - 1) * limit

    query := h.db.Model(&model.Workflow{}).Where("workspace_id = ?", workspaceID)

    if search != "" {
        searchTerm := "%" + strings.ToLower(search) + "%"
        query = query.Where("LOWER(name) LIKE ?", searchTerm)

        if folderID != "" {
            // Get all folders to build hierarchy and find descendants
            var allFolders []model.Folder
            h.db.Where("workspace_id = ?", workspaceID).Find(&allFolders)

            childrenMap := make(map[string][]string)
            for _, f := range allFolders {
                if f.ParentFolderID != nil {
                    childrenMap[*f.ParentFolderID] = append(childrenMap[*f.ParentFolderID], f.ID)
                }
            }

            var descendantIDs []string
            descendantIDs = append(descendantIDs, folderID)
            
            queue := []string{folderID}
            for len(queue) > 0 {
                curr := queue[0]
                queue = queue[1:]
                for _, childID := range childrenMap[curr] {
                    descendantIDs = append(descendantIDs, childID)
                    queue = append(queue, childID)
                }
            }

            query = query.Where("folder_id IN ?", descendantIDs)
        }
        // Se folderID for "", pesquisa em todo o workspace (não filtra por folder_id)
    } else {
        if folderID != "" {
            query = query.Where("folder_id = ?", folderID)
        } else {
            query = query.Where("folder_id IS NULL")
        }
    }

    var total int64
    query.Count(&total)

    var workflows []model.Workflow
    query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&workflows)

    for i := range workflows {
        h.db.Where("workflow_id = ? AND version = ?", workflows[i].ID, workflows[i].DraftVersion).Find(&workflows[i].Nodes)
        h.db.Where("workflow_id = ? AND version = ?", workflows[i].ID, workflows[i].DraftVersion).Find(&workflows[i].Connections)
    }

    // Construir caminhos das pastas para a pesquisa
    folderPaths := make(map[string]string)
    if search != "" {
        var allFolders []model.Folder
        h.db.Where("workspace_id = ?", workspaceID).Find(&allFolders)
        
        folderMap := make(map[string]model.Folder)
        for _, f := range allFolders {
            folderMap[f.ID] = f
        }

        for _, wf := range workflows {
            if wf.FolderID != nil && folderPaths[*wf.FolderID] == "" {
                path := ""
                currID := *wf.FolderID
                // Limitar profundidade
                for depth := 0; depth < 20 && currID != ""; depth++ {
                    if f, ok := folderMap[currID]; ok {
                        if path == "" {
                            path = f.Name
                        } else {
                            path = f.Name + " / " + path
                        }
                        if f.ParentFolderID != nil {
                            currID = *f.ParentFolderID
                        } else {
                            currID = ""
                        }
                    } else {
                        break
                    }
                }
                folderPaths[*wf.FolderID] = path
            }
        }
    }

    c.JSON(http.StatusOK, gin.H{
        "workflows":  workflows,
        "page":       page,
        "limit":      limit,
        "total":      total,
        "totalPages": (total + int64(limit) - 1) / int64(limit),
        "folder_paths": folderPaths,
    })
}

func (h *WorkflowHandler) Get(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    version := workflow.DraftVersion
    if c.Query("version") == "active" && workflow.ActiveVersion > 0 {
        version = workflow.ActiveVersion
    }

    h.db.Where("workflow_id = ? AND version = ?", id, version).Find(&workflow.Nodes)
    h.db.Where("workflow_id = ? AND version = ?", id, version).Find(&workflow.Connections)

    c.JSON(http.StatusOK, workflow)
}

func (h *WorkflowHandler) Update(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    var req struct {
        Name          *string            `json:"name"`
        WebhookSecret *string            `json:"webhook_secret"`
        Nodes         []model.Node       `json:"nodes"`
        Connections   []model.Connection `json:"connections"`
        FolderID      *string            `json:"folder_id"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    tx := h.db.Begin()

    nodeIDMap := make(map[string]string)

    if workflow.ActiveVersion > 0 && workflow.ActiveVersion == workflow.DraftVersion {
        newDraft := workflow.DraftVersion + 1

        var existingNodes []model.Node
        tx.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Find(&existingNodes)
        
        var newNodes []model.Node
        for _, n := range existingNodes {
            oldID := n.ID
            newID := uuid.New().String()
            nodeIDMap[oldID] = newID
            
            n.ID = newID
            n.Version = newDraft
            n.CreatedAt = time.Now()
            n.UpdatedAt = time.Now()
            newNodes = append(newNodes, n)
        }
        if len(newNodes) > 0 {
            if err := tx.Create(&newNodes).Error; err != nil {
                tx.Rollback()
                c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao clonar nodes para novo rascunho"})
                return
            }
        }

        var existingConns []model.Connection
        tx.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Find(&existingConns)
        
        var newConns []model.Connection
        for _, conn := range existingConns {
            conn.ID = uuid.New().String()
            conn.Version = newDraft
            if newFromID, ok := nodeIDMap[conn.FromNodeID]; ok {
                conn.FromNodeID = newFromID
            }
            if newToID, ok := nodeIDMap[conn.ToNodeID]; ok {
                conn.ToNodeID = newToID
            }
            newConns = append(newConns, conn)
        }
        if len(newConns) > 0 {
            if err := tx.Create(&newConns).Error; err != nil {
                tx.Rollback()
                c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao clonar conexões para novo rascunho"})
                return
            }
        }

        workflow.DraftVersion = newDraft
    }

    if req.Name != nil {
        workflow.Name = *req.Name
    }
    if req.WebhookSecret != nil && *req.WebhookSecret != "" {
        workflow.WebhookSecret = *req.WebhookSecret
    }
    if req.FolderID != nil {
        workflow.FolderID = req.FolderID
    }

    if err := tx.Save(&workflow).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao actualizar workflow"})
        return
    }

    if req.Nodes != nil {
        tx.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Delete(&model.Connection{})
        tx.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Delete(&model.Node{})

        var activeNodeIDs []string
        tx.Model(&model.Node{}).Where("workflow_id = ? AND version != ?", id, workflow.DraftVersion).Pluck("id", &activeNodeIDs)
        activeIDMap := make(map[string]bool)
        for _, activeID := range activeNodeIDs {
            activeIDMap[activeID] = true
        }

        for i := range req.Nodes {
            oldID := req.Nodes[i].ID
            newID := oldID
            if newID == "" || activeIDMap[newID] {
                newID = uuid.New().String()
            }
            if oldID != "" && oldID != newID {
                nodeIDMap[oldID] = newID
            }
            
            req.Nodes[i].ID = newID
            req.Nodes[i].WorkflowID = id
            req.Nodes[i].Version = workflow.DraftVersion
        }
        if len(req.Nodes) > 0 {
            if err := tx.Create(&req.Nodes).Error; err != nil {
                tx.Rollback()
                c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao salvar nodes"})
                return
            }
        }

        for i := range req.Connections {
            if newFromID, ok := nodeIDMap[req.Connections[i].FromNodeID]; ok {
                req.Connections[i].FromNodeID = newFromID
            }
            if newToID, ok := nodeIDMap[req.Connections[i].ToNodeID]; ok {
                req.Connections[i].ToNodeID = newToID
            }

            req.Connections[i].ID = uuid.New().String()
            req.Connections[i].WorkflowID = id
            req.Connections[i].Version = workflow.DraftVersion
        }
        if len(req.Connections) > 0 {
            if err := tx.Create(&req.Connections).Error; err != nil {
                tx.Rollback()
                c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao salvar conexões"})
                return
            }
        }
    }

    tx.Commit()

    _ = userID // Mantido para auditoria futura

    h.db.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Find(&workflow.Nodes)
    h.db.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Find(&workflow.Connections)
    c.JSON(http.StatusOK, workflow)
}

func (h *WorkflowHandler) Publish(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    workflow.ActiveVersion = workflow.DraftVersion
    if err := h.db.Save(&workflow).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao publicar workflow"})
        return
    }

    h.syncWorkflowSchedules(&workflow)

    c.JSON(http.StatusOK, gin.H{"message": "workflow publicado com sucesso", "active_version": workflow.ActiveVersion})
}

func (h *WorkflowHandler) syncWorkflowSchedules(workflow *model.Workflow) {
    if workflow.ActiveVersion == 0 {
        return
    }

    var nodes []model.Node
    if err := h.db.Where("workflow_id = ? AND version = ?", workflow.ID, workflow.ActiveVersion).Find(&nodes).Error; err != nil {
        return
    }

    var cronExpr string
    for _, node := range nodes {
        if node.Type == "POLLING_TRIGGER" || node.Type == "CRON_TRIGGER" {
            nodeData := map[string]any(node.Data)
            if nodeData == nil {
                continue
            }

            interval := ""
            if v, ok := nodeData["pollInterval"].(string); ok && v != "" {
                interval = v
            } else if v, ok := nodeData["interval"].(string); ok && v != "" {
                interval = v
            }

            customCron := ""
            if v, ok := nodeData["cronExpression"].(string); ok {
                customCron = v
            }

            switch interval {
            case "1m":
                cronExpr = "*/1 * * * *"
            case "5m":
                cronExpr = "*/5 * * * *"
            case "15m":
                cronExpr = "*/15 * * * *"
            case "1h":
                cronExpr = "0 * * * *"
            case "cron":
                if customCron != "" {
                    cronExpr = customCron
                }
            default:
                if interval != "" && strings.Contains(interval, "*") {
                    cronExpr = interval
                } else if customCron != "" {
                    cronExpr = customCron
                }
            }

            if cronExpr != "" {
                break
            }
        }
    }

    if h.scheduler != nil {
        h.scheduler.SyncWorkflowSchedule(workflow.ID, cronExpr, cronExpr != "")
    }
}

func (h *WorkflowHandler) Delete(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    h.db.Where("execution_id IN (SELECT id FROM executions WHERE workflow_id = ?)", id).Delete(&model.ExecutionLog{})
    h.db.Where("workflow_id = ?", id).Delete(&model.Execution{})
    h.db.Where("workflow_id = ?", id).Delete(&model.ScheduledWorkflow{})
    h.db.Delete(&workflow)

    c.JSON(http.StatusOK, gin.H{"message": "workflow eliminado"})
}