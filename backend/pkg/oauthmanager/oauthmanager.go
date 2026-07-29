package oauthmanager

import (
	"context"

	"fmt"

	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
	"gorm.io/gorm"
)

// Configurações dos provedores. Em produção, ClientID e ClientSecret viriam do .env
func GetOAuthConfig(provider string, redirectURL string) *oauth2.Config {
    switch provider {
    case "google":
        return &oauth2.Config{
            ClientID:     "SEU_GOOGLE_CLIENT_ID.apps.googleusercontent.com",
            ClientSecret: "SEU_GOOGLE_CLIENT_SECRET",
            Scopes:       []string{"https://www.googleapis.com/auth/drive.readonly"},
            Endpoint:     google.Endpoint,
            RedirectURL:  redirectURL,
        }
    case "github":
        return &oauth2.Config{
            ClientID:     "SEU_GITHUB_CLIENT_ID",
            ClientSecret: "SEU_GITHUB_CLIENT_SECRET",
            Scopes:       []string{"repo", "user"},
            Endpoint:     github.Endpoint,
            RedirectURL:  redirectURL,
        }
    default:
        return nil
    }
}

// ExchangeCodeForToken troca o código de autorização (retornado no callback) por um Access Token
func ExchangeCodeForToken(provider, code, redirectURL string) (*oauth2.Token, error) {
    config := GetOAuthConfig(provider, redirectURL)
    if config == nil {
        return nil, fmt.Errorf("provedor %s não suportado", provider)
    }

    token, err := config.Exchange(context.Background(), code)
    if err != nil {
        return nil, fmt.Errorf("falha ao trocar código por token: %w", err)
    }
    return token, nil
}

// GetValidToken garante que o token esteja fresco. Se estiver expirado, usa o refresh_token.
// Atualiza o banco de dados se renovar o token.
func GetValidToken(db *gorm.DB, userID uint, credentialID string) (string, error) {
    var cred model.Credential
    if err := db.Where("id = ? AND user_id = ?", credentialID, userID).First(&cred).Error; err != nil {
        return "", fmt.Errorf("credencial não encontrada")
    }

    if cred.Type != "oauth2" {
        // Se não for oauth2, apenas desencripta o Value normal (Bearer/API Key)
        return encryption.Decrypt(cred.Value)
    }

    // Desencripta o Access Token atual
    decryptedAccess, _ := encryption.Decrypt(*cred.AccessToken)
    
    // Verifica se expirou (com uma margem de 1 minuto)
    if cred.TokenExpiry != nil && cred.TokenExpiry.Before(time.Now().Add(1*time.Minute)) {
        // Precisa renovar!
        decryptedRefresh, _ := encryption.Decrypt(*cred.RefreshToken)
        
        config := GetOAuthConfig(cred.Provider, "") // RedirectURL não é necessário para refresh
        tokenSource := config.TokenSource(context.Background(), &oauth2.Token{
            AccessToken:  decryptedAccess,
            RefreshToken: decryptedRefresh,
            Expiry:       *cred.TokenExpiry,
        })

        newToken, err := tokenSource.Token()
        if err != nil {
            return "", fmt.Errorf("falha ao renovar token oauth2: %w", err)
        }

        // Atualiza no banco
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