package oauthmanager

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

// BuildConfig cria a configuração oauth2 a partir dos dados salvos pelo usuário
func BuildConfig(app *model.OAuthApp, redirectURL string) *oauth2.Config {
    secret, _ := encryption.Decrypt(app.ClientSecret)

    var scopes []string
    if app.Scopes != "" {
        // Divide os escopos por espaço ou vírgula em fatias separadas
        scopes = strings.Fields(strings.ReplaceAll(app.Scopes, ",", " "))
    }

    return &oauth2.Config{
        ClientID:     app.ClientID,
        ClientSecret: secret,
        Scopes:       scopes,
        Endpoint: oauth2.Endpoint{
            AuthURL:  app.AuthURL,
            TokenURL: app.TokenURL,
        },
        RedirectURL: redirectURL,
    }
}

// GetAuthURL gera a URL para o usuário autorizar o aplicativo
func GetAuthURL(app *model.OAuthApp, redirectURL, state string) string {
    config := BuildConfig(app, redirectURL)
    var opts []oauth2.AuthCodeOption

    // Se for o Google, solicita access_type=offline e prompt=consent para obter refresh_token
    if strings.Contains(strings.ToLower(app.AuthURL), "google") {
        opts = append(opts, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
    }

    return config.AuthCodeURL(state, opts...)
}

// ExchangeCodeForToken troca o código de autorização pelo Access Token
func ExchangeCodeForToken(app *model.OAuthApp, code, redirectURL string) (*oauth2.Token, error) {
    config := BuildConfig(app, redirectURL)
    token, err := config.Exchange(context.Background(), code)
    if err != nil {
        return nil, fmt.Errorf("falha ao trocar código por token: %w", err)
    }
    return token, nil
}

// GetValidToken garante que o token esteja fresco, renovando se necessário
func GetValidToken(db *gorm.DB, userID uint, credentialID string) (string, error) {
    var cred model.Credential
    if err := db.Where("id = ? AND user_id = ?", credentialID, userID).First(&cred).Error; err != nil {
        return "", fmt.Errorf("credencial não encontrada")
    }

    // Se não for OAuth2, retorna o valor padrão (API Key/Bearer)
    if cred.Type != "oauth2" || cred.OAuthAppID == nil {
        return encryption.Decrypt(cred.Value)
    }

    // Busca a app OAuth que o usuário cadastrou
    var app model.OAuthApp
    if err := db.Where("id = ?", *cred.OAuthAppID).First(&app).Error; err != nil {
        return "", fmt.Errorf("configuração do app oauth2 não encontrada")
    }

    decryptedAccess, _ := encryption.Decrypt(*cred.AccessToken)

    // Verifica se expirou (com margem de 1 minuto)
    if cred.TokenExpiry != nil && cred.TokenExpiry.Before(time.Now().Add(1*time.Minute)) {
        decryptedRefresh, _ := encryption.Decrypt(*cred.RefreshToken)

        config := BuildConfig(&app, "")
        tokenSource := config.TokenSource(context.Background(), &oauth2.Token{
            AccessToken:  decryptedAccess,
            RefreshToken: decryptedRefresh,
            Expiry:       *cred.TokenExpiry,
        })

        newToken, err := tokenSource.Token()
        if err != nil {
            return "", fmt.Errorf("falha ao renovar token: %w", err)
        }

        // Atualiza no banco os novos tokens
        encNewAccess, _ := encryption.Encrypt(newToken.AccessToken)
        cred.AccessToken = &encNewAccess
        if newToken.RefreshToken != "" {
            encNewRefresh, _ := encryption.Encrypt(newToken.RefreshToken)
            cred.RefreshToken = &encNewRefresh
        }
        cred.TokenExpiry = &newToken.Expiry
        db.Save(&cred)

        return newToken.AccessToken, nil
    }

    return decryptedAccess, nil
}