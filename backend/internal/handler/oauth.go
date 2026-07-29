package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OAuthHandler struct {
    db    *gorm.DB
    wsHub *realtime.Hub
}

func NewOAuthHandler(db *gorm.DB, wsHub *realtime.Hub) *OAuthHandler {
    return &OAuthHandler{db: db, wsHub: wsHub}
}

// RegisterApp - Cadastra uma nova aplicação OAuth2 (Client ID, Secret, etc)
func (h *OAuthHandler) RegisterApp(c *gin.Context) {
    userID := c.GetUint("userID")

    var req struct {
        Name         string `json:"name" binding:"required"`
        ClientID     string `json:"client_id" binding:"required"`
        ClientSecret string `json:"client_secret" binding:"required"`
        AuthURL      string `json:"auth_url" binding:"required"`
        TokenURL     string `json:"token_url" binding:"required"`
        Scopes       string `json:"scopes"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    app := model.OAuthApp{
        ID:           uuid.New().String(),
        UserID:       userID,
        Name:         req.Name,
        ClientID:     req.ClientID,
        ClientSecret: req.ClientSecret, // Será encriptado pelo hook BeforeCreate
        AuthURL:      req.AuthURL,
        TokenURL:     req.TokenURL,
        Scopes:       req.Scopes,
    }

    if err := h.db.Create(&app).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao cadastrar app"})
        return
    }

    app.ClientSecret = "" // Não retornar o secret
    c.JSON(http.StatusCreated, app)
}

// ListApps - Lista as apps OAuth2 do usuário
func (h *OAuthHandler) ListApps(c *gin.Context) {
    userID := c.GetUint("userID")
    var apps []model.OAuthApp
    h.db.Where("user_id = ?", userID).Find(&apps)

    for i := range apps {
        apps[i].ClientSecret = ""
    }
    c.JSON(http.StatusOK, gin.H{"apps": apps})
}

// Connect - Inicia o fluxo OAuth2 retornando a URL de autorização
func (h *OAuthHandler) Connect(c *gin.Context) {
    userID := c.GetUint("userID")
    appID := c.Param("appId")

    var app model.OAuthApp
    if err := h.db.Where("id = ? AND user_id = ?", appID, userID).First(&app).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "App não encontrada"})
        return
    }

    // A URL de callback deve apontar para o nosso backend
    // Em produção, isso viria do config (ex: cfg.BaseURL)
    redirectURL := fmt.Sprintf("http://localhost:8080/api/oauth/callback")
    
    // O state protege contra CSRF e carrega quem iniciou o fluxo
    state := fmt.Sprintf("%s_%s", appID, uuid.New().String())
    
    authURL := oauthmanager.GetAuthURL(&app, redirectURL, state)

    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

// Callback - Rota pública chamada pelo provedor (Google, GitHub, etc) após a autorização
func (h *OAuthHandler) Callback(c *gin.Context) {
    code := c.Query("code")
    state := c.Query("state")

    if code == "" || state == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Parâmetros inválidos"})
        return
    }

    // Extrai o App ID do state
    parts := strings.SplitN(state, "_", 2)
    if len(parts) != 2 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "State inválido"})
        return
    }
    appID := parts[0]

    var app model.OAuthApp
    if err := h.db.Where("id = ?", appID).First(&app).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "App não encontrada"})
        return
    }

    redirectURL := fmt.Sprintf("http://localhost:8080/api/oauth/callback")
    token, err := oauthmanager.ExchangeCodeForToken(&app, code, redirectURL)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao obter token: " + err.Error()})
        return
    }

    // Salva a credencial OAuth2 no banco
    encAccess, _ := encryption.Encrypt(token.AccessToken)
    encRefresh, _ := encryption.Encrypt(token.RefreshToken)
    expiry := token.Expiry

    cred := model.Credential{
        ID:           uuid.New().String(),
        Name:         fmt.Sprintf("%s OAuth Connection", app.Name),
        UserID:       app.UserID,
        Type:         "oauth2",
        Provider:     app.Name,
        OAuthAppID:   &app.ID,
        AccessToken:  &encAccess,
        RefreshToken: &encRefresh,
        TokenExpiry:  &expiry,
    }

    if err := h.db.Create(&cred).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao salvar credencial"})
        return
    }

    // Avisa o frontend via WebSocket que a conexão foi um sucesso
    if h.wsHub != nil {
        h.wsHub.BroadcastToUser(app.UserID, realtime.Event{
            Type:    "oauth-success",
            Message: fmt.Sprintf("Conectado a %s com sucesso!", app.Name),
            Data:    cred.ID,
        })
    }

    // Fecha o popup no frontend
    c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`
        <script>window.close();</script>
    `))
}

// UpdateApp - Atualiza uma aplicação OAuth2 existente
func (h *OAuthHandler) UpdateApp(c *gin.Context) {
    userID := c.GetUint("userID")
    appID := c.Param("appId")

    var app model.OAuthApp
    if err := h.db.Where("id = ? AND user_id = ?", appID, userID).First(&app).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "App não encontrada"})
        return
    }

    var req struct {
        Name         string `json:"name"`
        ClientID     string `json:"client_id"`
        ClientSecret string `json:"client_secret"`
        AuthURL      string `json:"auth_url"`
        TokenURL     string `json:"token_url"`
        Scopes       string `json:"scopes"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if req.Name != "" {
        app.Name = req.Name
    }
    if req.ClientID != "" {
        app.ClientID = req.ClientID
    }
    if req.ClientSecret != "" {
        app.ClientSecret = req.ClientSecret
    }
    if req.AuthURL != "" {
        app.AuthURL = req.AuthURL
    }
    if req.TokenURL != "" {
        app.TokenURL = req.TokenURL
    }
    app.Scopes = req.Scopes

    if err := h.db.Save(&app).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao atualizar app"})
        return
    }

    app.ClientSecret = ""
    c.JSON(http.StatusOK, app)
}

// DeleteApp - Exclui uma aplicação OAuth2
func (h *OAuthHandler) DeleteApp(c *gin.Context) {
    userID := c.GetUint("userID")
    appID := c.Param("appId")

    var app model.OAuthApp
    if err := h.db.Where("id = ? AND user_id = ?", appID, userID).First(&app).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "App não encontrada"})
        return
    }

    if err := h.db.Delete(&app).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao eliminar app"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Aplicação OAuth2 removida com sucesso"})
}