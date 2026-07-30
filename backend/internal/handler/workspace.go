package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkspaceHandler struct {
    db *gorm.DB
}

func NewWorkspaceHandler(db *gorm.DB) *WorkspaceHandler {
    return &WorkspaceHandler{db: db}
}

// List - Retorna todos os workspaces (Pessoal e Equipas) do utilizador autenticado
func (h *WorkspaceHandler) List(c *gin.Context) {
    userID := c.GetUint("userID")

    var workspaces []model.Workspace
    if err := h.db.
        Joins("JOIN workspace_members ON workspace_members.workspace_id = workspaces.id").
        Where("workspace_members.user_id = ?", userID).
        Find(&workspaces).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar workspaces"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"workspaces": workspaces})
}

// Create - Cria um novo Workspace do tipo "team"
func (h *WorkspaceHandler) Create(c *gin.Context) {
    userID := c.GetUint("userID")

    var req struct {
        Name string `json:"name" binding:"required,min=2,max=100"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    tx := h.db.Begin()

    ws := model.Workspace{
        ID:      uuid.New().String(),
        Name:    req.Name,
        Type:    "team",
        OwnerID: userID,
    }

    if err := tx.Create(&ws).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao criar workspace"})
        return
    }

    // Adiciona o criador como Admin do workspace
    member := model.WorkspaceMember{
        ID:          uuid.New().String(),
        WorkspaceID: ws.ID,
        UserID:      userID,
        Role:        "admin",
    }
    if err := tx.Create(&member).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao atribuir admin ao workspace"})
        return
    }

    tx.Commit()
    c.JSON(http.StatusCreated, ws)
}

// Invite - Convida um utilizador (por email) para um Workspace
func (h *WorkspaceHandler) Invite(c *gin.Context) {
    workspaceID := c.Param("id")
    inviterRole := c.GetString("workspaceRole")

    // Apenas admins do workspace podem convidar
    if inviterRole != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Apenas admins podem convidar utilizadores"})
        return
    }

    var req struct {
        Email string `json:"email" binding:"required,email"`
        Role  string `json:"role" binding:"required,oneof=editor viewer"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Procurar utilizador pelo email
    var user model.User
    if err := h.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Utilizador não encontrado no sistema"})
        return
    }

    // Verificar se já é membro
    var existing model.WorkspaceMember
    if err := h.db.Where("workspace_id = ? AND user_id = ?", workspaceID, user.ID).First(&existing).Error; err == nil {
        c.JSON(http.StatusConflict, gin.H{"error": "Utilizador já é membro deste workspace"})
        return
    }

    member := model.WorkspaceMember{
        ID:          uuid.New().String(),
        WorkspaceID: workspaceID,
        UserID:      user.ID,
        Role:        req.Role,
    }
    if err := h.db.Create(&member).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao adicionar membro"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"message": "Utilizador convidado com sucesso", "member": member})
}

// ListMembers - Lista os membros de um workspace
func (h *WorkspaceHandler) ListMembers(c *gin.Context) {
    workspaceID := c.Param("id")

    var members []model.WorkspaceMember
    if err := h.db.Preload("User").Where("workspace_id = ?", workspaceID).Find(&members).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar membros"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"members": members})
}

// UpdateMemberRole - Atualiza a role de um membro
func (h *WorkspaceHandler) UpdateMemberRole(c *gin.Context) {
    workspaceID := c.Param("id")
    userIDStr := c.Param("userId")
    inviterRole := c.GetString("workspaceRole")

    if inviterRole != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Apenas admins podem alterar roles"})
        return
    }

    var req struct {
        Role string `json:"role" binding:"required,oneof=admin editor viewer"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    var member model.WorkspaceMember
    if err := h.db.Where("workspace_id = ? AND user_id = ?", workspaceID, userIDStr).First(&member).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Membro não encontrado"})
        return
    }

    member.Role = req.Role
    h.db.Save(&member)

    c.JSON(http.StatusOK, gin.H{"message": "Role atualizada com sucesso"})
}