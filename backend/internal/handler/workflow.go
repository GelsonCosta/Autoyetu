package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkflowHandler struct {
    db *gorm.DB
}

func NewWorkflowHandler(db *gorm.DB) *WorkflowHandler {
    return &WorkflowHandler{db: db}
}

func (h *WorkflowHandler) Create(c *gin.Context) {
    userID := c.GetUint("userID")

    var req struct {
        Name string `json:"name" binding:"required,min=2,max=255"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    workflow := model.Workflow{
        ID:            uuid.New().String(),
        Name:          req.Name,
        UserID:        userID,
        WebhookSecret: uuid.New().String(), // Gera um segredo automático para o webhook
    }

    if err := h.db.Create(&workflow).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar workflow"})
        return
    }

    c.JSON(http.StatusCreated, workflow)
}

func (h *WorkflowHandler) List(c *gin.Context) {
    userID := c.GetUint("userID")

    var workflows []model.Workflow
    h.db.Preload("Nodes").Preload("Connections").Where("user_id = ?", userID).Order("created_at DESC").Find(&workflows)

    c.JSON(http.StatusOK, gin.H{"workflows": workflows})
}

func (h *WorkflowHandler) Get(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    var workflow model.Workflow
    result := h.db.
        Preload("Nodes").
        Preload("Connections").
        Where("id = ? AND user_id = ?", id, userID).
        First(&workflow)

    if result.Error != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    c.JSON(http.StatusOK, workflow)
}

func (h *WorkflowHandler) Update(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    var req struct {
        Name          *string            `json:"name"`
        WebhookSecret *string            `json:"webhook_secret"`
        Nodes         []model.Node       `json:"nodes"`
        Connections   []model.Connection `json:"connections"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if req.Name != nil {
        workflow.Name = *req.Name
    }
    if req.WebhookSecret != nil && *req.WebhookSecret != "" {
        workflow.WebhookSecret = *req.WebhookSecret
    }

    tx := h.db.Begin()

    if err := tx.Save(&workflow).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao actualizar workflow"})
        return
    }

    if req.Nodes != nil {
        tx.Where("workflow_id = ?", id).Delete(&model.Connection{})
        tx.Where("workflow_id = ?", id).Delete(&model.Node{})

        for i := range req.Nodes {
            req.Nodes[i].WorkflowID = id
            if req.Nodes[i].ID == "" {
                req.Nodes[i].ID = uuid.New().String()
            }
        }
        if len(req.Nodes) > 0 {
            if err := tx.Create(&req.Nodes).Error; err != nil {
                tx.Rollback()
                c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao salvar nodes"})
                return
            }
        }

        for i := range req.Connections {
            req.Connections[i].WorkflowID = id
            if req.Connections[i].ID == "" {
                req.Connections[i].ID = uuid.New().String()
            }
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

    h.db.Preload("Nodes").Preload("Connections").First(&workflow, "id = ?", id)
    c.JSON(http.StatusOK, workflow)
}

func (h *WorkflowHandler) Delete(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    // Apagar logs das execuções
    h.db.Where("execution_id IN (SELECT id FROM executions WHERE workflow_id = ?)", id).Delete(&model.ExecutionLog{})
    // Apagar execuções
    h.db.Where("workflow_id = ?", id).Delete(&model.Execution{})
    // Apagar schedules
    h.db.Where("workflow_id = ?", id).Delete(&model.ScheduledWorkflow{})
    // Apagar workflow (nodes e connections são apagados via CASCADE)
    h.db.Delete(&workflow)

    c.JSON(http.StatusOK, gin.H{"message": "workflow eliminado"})
}