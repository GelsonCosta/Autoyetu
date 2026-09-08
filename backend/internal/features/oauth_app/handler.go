package oauth_app

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterApp - Cadastra uma nova aplicação OAuth2 (Client ID, Secret, etc)
func (h *Handler) RegisterApp(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")

	var req RegisterOAuthAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	app, err := h.service.RegisterApp(workspaceID, userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao cadastrar app"})
		return
	}

	c.JSON(http.StatusCreated, app)
}

// ListApps - Lista as apps OAuth2 do Workspace
func (h *Handler) ListApps(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")

	apps, err := h.service.ListApps(workspaceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao listar apps"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"apps": apps})
}

// Connect - Inicia o fluxo OAuth2 retornando a URL de autorização
func (h *Handler) Connect(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	appID := c.Param("appId")

	authURL, err := h.service.GetConnectURL(workspaceID, appID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

// Callback - Rota pública chamada pelo provedor (Google, GitHub, etc) após a autorização
func (h *Handler) Callback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")

	err := h.service.HandleCallback(code, state)
	if err != nil {
		if err.Error() == "Parâmetros inválidos" || err.Error() == "State inválido" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else if err.Error() == "App não encontrada" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`
        <script>
            if (window.opener) {
                window.opener.postMessage("oauth_success", "*");
            }
            window.close();
        </script>
    `))
}

// UpdateApp - Atualiza uma aplicação OAuth2 existente
func (h *Handler) UpdateApp(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	appID := c.Param("appId")

	var req UpdateOAuthAppRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	app, err := h.service.UpdateApp(workspaceID, appID, req)
	if err != nil {
		if err.Error() == "App não encontrada" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao atualizar app"})
		}
		return
	}

	c.JSON(http.StatusOK, app)
}

// DeleteApp - Exclui uma aplicação OAuth2
func (h *Handler) DeleteApp(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	appID := c.Param("appId")

	err := h.service.DeleteApp(workspaceID, appID)
	if err != nil {
		if err.Error() == "App não encontrada" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao eliminar app"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Aplicação OAuth2 removida com sucesso"})
}
