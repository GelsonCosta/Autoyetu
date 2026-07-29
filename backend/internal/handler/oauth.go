package handler

import (
	"fmt"
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OAuthHandler struct {
    db     *gorm.DB
    wsHub  *realtime.Hub
}

func NewOAuthHandler(db *gorm.DB, wsHub *realtime.Hub) *OAuthHandler {
    return &OAuthHandler{db: db, wsHub: wsHub}
}

// Connect inicia o fluxo OAuth2 redirecionando o usuário para o provedor
func (h *OAuthHandler) Connect(c *gin.Context) {
    userID := c.GetUint("userID")
    provider := c.Param("provider")

    // URL do backend que o provedor vai chamar de volta
    redirectURL := fmt.Sprintf("http://localhost:8080/api/oauth/%s/callback", provider)
    config := oauthmanager.GetOAuthConfig(provider, redirectURL)
    if config == nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Provedor inválido"})
        return
    }

    // Geramos um estado único para proteger contra CSRF e saber qual usuário iniciou
    state := fmt.Sprintf("%d_%s", userID, uuid.New().String())
    url := config.AuthCodeURL(state)

    c.JSON(http.StatusOK, gin.H{"auth_url": url, "state": state})
}

// Callback é chamado pelo Google/GitHub após o usuário autorizar
func (h *OAuthHandler) Callback(c *gin.Context) {
    provider := c.Param("provider")
    code := c.Query("code")
    state := c.Query("state")

    // Em uma aplicação real, você validaria o 'state' (via Redis ou JWT) para garantir segurança.
    // Aqui vamos apenas extrair o userID que colocamos no início do state.
    var userID uint
    _, err := fmt.Sscanf(state, "%d_", &userID)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Estado inválido"})
        return
    }

    redirectURL := fmt.Sprintf("http://localhost:8080/api/oauth/%s/callback", provider)
    token, err := oauthmanager.ExchangeCodeForToken(provider, code, redirectURL)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao obter token"})
        return
    }

    // Salvar a credencial no banco
    encAccess, _ := encryption.Encrypt(token.AccessToken)
    encRefresh, _ := encryption.Encrypt(token.RefreshToken)
    expiry := token.Expiry

    cred := model.Credential{
        ID:           uuid.New().String(),
        Name:         fmt.Sprintf("%s OAuth Connection", provider),
        UserID:       userID,
        Type:         "oauth2",
        Provider:     provider,
        AccessToken:  &encAccess,
        RefreshToken: &encRefresh,
        TokenExpiry:  &expiry,
    }

    if err := h.db.Create(&cred).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao salvar credencial"})
        return
    }

    // Avisa o frontend via WebSocket que a conexão foi um sucesso
    // (O frontend estaria ouvindo isso no popup que abriu)
    if h.wsHub != nil {
        h.wsHub.BroadcastToUser(userID, realtime.Event{
            Type:    "oauth-success",
            Message: fmt.Sprintf("Conectado a %s com sucesso!", provider),
            Data:    cred.ID,
        })
    }

    // Fecha o popup no frontend
    c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`
        <script>window.close();</script>
    `))
}