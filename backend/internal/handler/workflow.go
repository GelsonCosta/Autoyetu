package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/datatypes"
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

    tx := h.db.Begin()
    if err := tx.Create(&workflow).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar workflow"})
        return
    }

    // Criar a versão 1 (rascunho vazia)
    snapshot := model.WorkflowSnapshot{
        Nodes:       []model.Node{},
        Connections: []model.Connection{},
    }
    snapshotBytes, _ := json.Marshal(snapshot)

    wv := model.WorkflowVersion{
        WorkflowID: workflow.ID,
        Version:    1,
        AuthorID:   userID,
        Message:    "Workflow criado",
        Snapshot:   datatypes.JSON(snapshotBytes),
    }
    if err := tx.Create(&wv).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar versão inicial"})
        return
    }

    tx.Commit()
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
            // Obter todas as pastas para construir a hierarquia e encontrar descendentes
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
        "workflows":    workflows,
        "page":         page,
        "limit":        limit,
        "total":        total,
        "totalPages":   (total + int64(limit) - 1) / int64(limit),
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

    var wv model.WorkflowVersion
    if err := h.db.Where("workflow_id = ? AND version = ?", id, version).Order("created_at DESC").First(&wv).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "versão do workflow não encontrada"})
        return
    }

    var snapshot model.WorkflowSnapshot
    json.Unmarshal(wv.Snapshot, &snapshot)

    workflow.Nodes = snapshot.Nodes
    workflow.Connections = snapshot.Connections

    c.JSON(http.StatusOK, workflow)
}

// Substitua o início da função Update por este bloco:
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

    // ──────────────────────────────────────────────────────────────────────────
    // FASE 0: Validação de chaves reservadas em variableName
    // ──────────────────────────────────────────────────────────────────────────
    for _, node := range req.Nodes {
        if varName, ok := node.Data["variableName"].(string); ok && strings.HasPrefix(varName, "__") {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": fmt.Sprintf("O nome da variável '%s' no node '%s' não pode começar com '__' (prefixo reservado do sistema).", varName, node.Name),
            })
            return
        }
    }

    tx := h.db.Begin()

    if req.Name != nil {
        workflow.Name = *req.Name
    }
    if req.WebhookSecret != nil && *req.WebhookSecret != "" {
        workflow.WebhookSecret = *req.WebhookSecret
    }
    if req.FolderID != nil {
        workflow.FolderID = req.FolderID
    }

    // Se o rascunho for igual à versão publicada, criamos uma nova versão de rascunho
    if workflow.ActiveVersion > 0 && workflow.ActiveVersion == workflow.DraftVersion {
        workflow.DraftVersion = workflow.DraftVersion + 1
    }

    // Criar a nova versão do rascunho
    snapshot := model.WorkflowSnapshot{
        Nodes:       req.Nodes,
        Connections: req.Connections,
    }
    snapshotBytes, _ := json.Marshal(snapshot)

    var existingWv model.WorkflowVersion
    if err := tx.Where("workflow_id = ? AND version = ?", workflow.ID, workflow.DraftVersion).Order("created_at DESC").First(&existingWv).Error; err == nil {
        existingWv.Snapshot = datatypes.JSON(snapshotBytes)
        existingWv.Message = "Rascunho atualizado"
        if err := tx.Save(&existingWv).Error; err != nil {
            tx.Rollback()
            c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao atualizar rascunho"})
            return
        }
    } else {
        wv := model.WorkflowVersion{
            WorkflowID: workflow.ID,
            Version:    workflow.DraftVersion,
            AuthorID:   userID,
            Message:    "Rascunho atualizado",
            Snapshot:   datatypes.JSON(snapshotBytes),
        }
        if err := tx.Create(&wv).Error; err != nil {
            tx.Rollback()
            c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao salvar nova versão do rascunho"})
            return
        }
    }

    // Limpeza: Manter apenas as últimas 50 versões
    var versionsToDelete []string
    tx.Model(&model.WorkflowVersion{}).
        Where("workflow_id = ?", workflow.ID).
        Order("version DESC").
        Offset(50).
        Pluck("id", &versionsToDelete)
    if len(versionsToDelete) > 0 {
        tx.Where("id IN ?", versionsToDelete).Delete(&model.WorkflowVersion{})
    }


    if err := tx.Save(&workflow).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao actualizar workflow"})
        return
    }

  tx.Commit()

    // ──────────────────────────────────────────────────────────────────────────
    // FASE 3: Validação estática de conflitos (Avisos não bloqueantes)
    // ──────────────────────────────────────────────────────────────────────────
    warnings := detectNamingConflicts(req.Nodes, req.Connections)

    // Retornar o workflow com os dados recebidos para o frontend não precisar de fazer refresh
    workflow.Nodes = req.Nodes
    workflow.Connections = req.Connections
    
    // Se houver warnings, retornamos HTTP 200 com a chave "warnings". 
    // O frontend deve exibi-los como um toast amarelo de alerta.
    c.JSON(http.StatusOK, gin.H{
        "workflow": workflow,
        "warnings": warnings,
    })
}

func (h *WorkflowHandler) Publish(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var req struct {
        Version int `json:"version"`
    }
    _ = c.ShouldBindJSON(&req)

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    if req.Version > 0 {
        var wv model.WorkflowVersion
        if err := h.db.Where("workflow_id = ? AND version = ?", id, req.Version).Order("created_at DESC").First(&wv).Error; err != nil {
            c.JSON(http.StatusNotFound, gin.H{"error": "versão especificada não encontrada"})
            return
        }
        workflow.ActiveVersion = req.Version
    } else {
        workflow.ActiveVersion = workflow.DraftVersion
    }

    tx := h.db.Begin()
    if err := tx.Save(&workflow).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao publicar workflow"})
        return
    }

    // Atualizar a mensagem da versão publicada
    tx.Model(&model.WorkflowVersion{}).
        Where("workflow_id = ? AND version = ?", workflow.ID, workflow.ActiveVersion).
        Update("message", "Versão publicada")
    tx.Commit()

    h.syncWorkflowSchedules(&workflow)

    c.JSON(http.StatusOK, gin.H{"message": "workflow publicado com sucesso", "active_version": workflow.ActiveVersion})
}

// ListVersions - Retorna o histórico de versões de um workflow
func (h *WorkflowHandler) ListVersions(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    var versions []model.WorkflowVersion
    h.db.Where("workflow_id = ?", id).Order("version DESC").Find(&versions)

    c.JSON(http.StatusOK, gin.H{"versions": versions})
}

// RestoreVersion - Restaura uma versão antiga, criando um novo rascunho a partir dela
func (h *WorkflowHandler) RestoreVersion(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")
    versionID := c.Param("versionId")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    var oldVersion model.WorkflowVersion
    if err := h.db.Where("id = ? AND workflow_id = ?", versionID, id).First(&oldVersion).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "versão não encontrada"})
        return
    }

    workflow.DraftVersion = workflow.DraftVersion + 1

    newVersion := model.WorkflowVersion{
        WorkflowID: workflow.ID,
        Version:    workflow.DraftVersion,
        AuthorID:   userID,
        Message:    fmt.Sprintf("Restaurado da versão %d", oldVersion.Version),
        Snapshot:   oldVersion.Snapshot, // Copiar o JSON diretamente
    }

    tx := h.db.Begin()
    if err := tx.Create(&newVersion).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao restaurar versão"})
        return
    }
    if err := tx.Save(&workflow).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao atualizar rascunho do workflow"})
        return
    }
    tx.Commit()

    c.JSON(http.StatusOK, gin.H{"message": "versão restaurada com sucesso", "new_draft_version": workflow.DraftVersion})
}

func (h *WorkflowHandler) syncWorkflowSchedules(workflow *model.Workflow) {
    if workflow.ActiveVersion == 0 {
        return
    }

    var wv model.WorkflowVersion
    if err := h.db.Where("workflow_id = ? AND version = ?", workflow.ID, workflow.ActiveVersion).Order("created_at DESC").First(&wv).Error; err != nil {
        return
    }

    var snapshot model.WorkflowSnapshot
    json.Unmarshal(wv.Snapshot, &snapshot)

    var cronExpr string
    for _, node := range snapshot.Nodes {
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
    h.db.Where("workflow_id = ?", id).Delete(&model.WorkflowVersion{}) // Apagar versões
    h.db.Delete(&workflow)

    c.JSON(http.StatusOK, gin.H{"message": "workflow eliminado"})
}

// hasPath verifica se existe um caminho de A para B no grafo do workflow
func hasPath(nodes []model.Node, conns []model.Connection, from, to string) bool {
    adj := make(map[string][]string)
    for _, c := range conns {
        adj[c.FromNodeID] = append(adj[c.FromNodeID], c.ToNodeID)
    }

    visited := make(map[string]bool)
    queue := []string{from}

    for len(queue) > 0 {
        curr := queue[0]
        queue = queue[1:]

        if curr == to {
            return true
        }
        if visited[curr] {
            continue
        }
        visited[curr] = true

        queue = append(queue, adj[curr]...)
    }
    return false
}

// detectNamingConflicts analisa o grafo e retorna avisos de colisão de variableName
func detectNamingConflicts(nodes []model.Node, conns []model.Connection) []string {
    var conflicts []string
    byName := make(map[string][]model.Node)

    for _, n := range nodes {
        if varName, ok := n.Data["variableName"].(string); ok && varName != "" {
            byName[varName] = append(byName[varName], n)
        }
    }

    for name, group := range byName {
        if len(group) < 2 {
            continue
        }

        // Verifica todas as combinações no mesmo nome
        for i := 0; i < len(group); i++ {
            for j := i + 1; j < len(group); j++ {
                nodeA := group[i]
                nodeB := group[j]

                // Se não há caminho entre A -> B nem B -> A, eles são concorrentes/paralelos
                if !hasPath(nodes, conns, nodeA.ID, nodeB.ID) && !hasPath(nodes, conns, nodeB.ID, nodeA.ID) {
                    conflicts = append(conflicts, fmt.Sprintf(
                        "Os nodes '%s' e '%s' rodam em paralelo e usam o mesmo VariableName '%s'. Isso pode causar sobrescrita não-determinística. Considere renomear ou usar {{node.UUID.campo}}.",
                        nodeA.Name, nodeB.Name, name,
                    ))
                } else {
                    // Aviso mais leve para nomes duplicados em sequência (sobrescrita garantida, mas determinística)
                    conflicts = append(conflicts, fmt.Sprintf(
                        "Os nodes '%s' e '%s' compartilham o VariableName '%s'. O segundo irá sobrescrever os dados do primeiro.",
                        nodeA.Name, nodeB.Name, name,
                    ))
                }
            }
        }
    }

    return conflicts
}
