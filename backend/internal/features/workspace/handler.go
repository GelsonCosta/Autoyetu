package workspace

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// List - Retorna todos os workspaces (Pessoal e Equipas) do utilizador autenticado
func (h *Handler) List(c *gin.Context) {
	userID := c.GetUint("userID")

	workspaces, err := h.service.ListUserWorkspaces(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar workspaces"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"workspaces": workspaces})
}

// Create - Cria um novo Workspace do tipo "team"
func (h *Handler) Create(c *gin.Context) {
	userID := c.GetUint("userID")

	var req CreateWorkspaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ws, err := h.service.Create(userID, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao criar workspace"})
		return
	}

	c.JSON(http.StatusCreated, ws)
}

// Invite - Convida um utilizador (por email) para um Workspace
// papelNoWorkspace lê o papel de quem pede no workspace do URL. Responde 404, e
// devolve false, se não for membro: o mesmo que para um workspace inexistente.
func (h *Handler) papelNoWorkspace(c *gin.Context, workspaceID string) (string, bool) {
	platformRole, _ := c.Get("userRole")
	roleStr, _ := platformRole.(string)
	role, err := h.service.RoleIn(workspaceID, c.GetUint("userID"), roleStr)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workspace não encontrado"})
		return "", false
	}
	return role, true
}

func (h *Handler) Invite(c *gin.Context) {
	workspaceID := c.Param("id")
	inviterRole, ok := h.papelNoWorkspace(c, workspaceID)
	if !ok {
		return
	}

	var req InviteMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	member, err := h.service.Invite(workspaceID, inviterRole, req)
	if err != nil {
		if strings.HasPrefix(err.Error(), "forbidden:") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Apenas admins podem convidar utilizadores"})
		} else if strings.HasPrefix(err.Error(), "conflict:") {
			c.JSON(http.StatusConflict, gin.H{"error": "Utilizador já é membro deste workspace"})
		} else if err.Error() == "utilizador não encontrado no sistema" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Utilizador não encontrado no sistema"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao adicionar membro"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Utilizador convidado com sucesso", "member": member})
}

// ListMembers - Lista os membros de um workspace
func (h *Handler) ListMembers(c *gin.Context) {
	workspaceID := c.Param("id")
	if _, ok := h.papelNoWorkspace(c, workspaceID); !ok {
		return
	}

	members, err := h.service.ListMembers(workspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar membros"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"members": members})
}

// UpdateMemberRole - Atualiza a role de um membro
func (h *Handler) UpdateMemberRole(c *gin.Context) {
	workspaceID := c.Param("id")
	userIDStr := c.Param("userId")
	inviterRole, ok := h.papelNoWorkspace(c, workspaceID)
	if !ok {
		return
	}

	var req UpdateMemberRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.UpdateMemberRole(workspaceID, userIDStr, inviterRole, req.Role)
	if err != nil {
		if strings.HasPrefix(err.Error(), "forbidden:") {
			c.JSON(http.StatusForbidden, gin.H{"error": "Apenas admins podem alterar roles"})
		} else if err.Error() == "membro não encontrado" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Membro não encontrado"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar role"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role atualizada com sucesso"})
}
