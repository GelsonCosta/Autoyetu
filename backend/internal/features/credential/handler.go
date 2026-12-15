package credential

import (
	"fmt"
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

func (h *Handler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")

	var req CreateCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cred, err := h.service.Create(CreateCredentialInput{
		Name:        req.Name,
		Type:        req.Type,
		Value:       req.Value,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, cred)
}

func (h *Handler) Get(c *gin.Context) {
	userID := c.GetUint("userID")
	role, _ := c.Get("userRole")
	roleStr, _ := role.(string)
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	cred, err := h.service.Get(id, workspaceID, userID, roleStr)
	if err != nil {
		if err.Error() == "credencial não encontrada" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, cred)
}

func (h *Handler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)
	showArchived := c.Query("archived") == "true"

	creds, err := h.service.List(workspaceID, roleStr, showArchived)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao listar credenciais"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"credentials": creds})
}

func (h *Handler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	workspaceRole := c.GetString("workspaceRole")
	id := c.Param("id")

	var req UpdateCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cred, err := h.service.Update(id, workspaceID, userID, workspaceRole, UpdateCredentialInput{
		Name:  req.Name,
		Value: req.Value,
		Type:  req.Type,
	})
	if err != nil {
		c.JSON(estadoDoErro(err, http.StatusInternalServerError), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cred)
}

func (h *Handler) Delete(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	res, err := h.service.Delete(id, workspaceID)
	if err != nil {
		c.JSON(estadoDoErro(err, http.StatusForbidden), gin.H{"error": err.Error()})
		return
	}

	if res.Archived {
		c.JSON(http.StatusOK, gin.H{
			"message":  fmt.Sprintf("Credencial arquivada com sucesso. Está em uso por %d versão(ões) de workflows e não pode ser eliminada permanentemente.", res.UsageCount),
			"archived": true,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Credencial eliminada permanentemente"})
}

func (h *Handler) Restore(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	if err := h.service.Restore(id, workspaceID); err != nil {
		c.JSON(estadoDoErro(err, http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Credencial restaurada com sucesso"})
}

func (h *Handler) Reconnect(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	authURL, err := h.service.GetReconnectURL(workspaceID, id)
	if err != nil {
		c.JSON(estadoDoErro(err, http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *Handler) Test(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	valid, msg, err := h.service.Test(workspaceID, id)
	if err != nil {
		c.JSON(estadoDoErro(err, http.StatusBadRequest), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"valid":   valid,
		"message": msg,
	})
}

// estadoDoErro devolve 404 para uma credencial que não existe no workspace de quem
// pede (o serviço filtra por workspace e responde "credencial não encontrada"), e
// o código indicado para os restantes erros.
func estadoDoErro(err error, padrao int) int {
	if strings.Contains(err.Error(), "não encontrada") {
		return http.StatusNotFound
	}
	return padrao
}
