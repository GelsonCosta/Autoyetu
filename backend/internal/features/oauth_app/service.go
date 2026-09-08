package oauth_app

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	db    *gorm.DB
	wsHub *realtime.Hub
}

func NewService(db *gorm.DB, wsHub *realtime.Hub) *Service {
	return &Service{db: db, wsHub: wsHub}
}

func (s *Service) RegisterApp(workspaceID string, userID uint, req RegisterOAuthAppRequest) (*model.OAuthApp, error) {
	app := model.OAuthApp{
		ID:           uuid.New().String(),
		UserID:       userID,
		WorkspaceID:  workspaceID,
		Name:         req.Name,
		ClientID:     req.ClientID,
		ClientSecret: req.ClientSecret,
		AuthURL:      req.AuthURL,
		TokenURL:     req.TokenURL,
		Scopes:       req.Scopes,
	}

	if err := s.db.Create(&app).Error; err != nil {
		return nil, err
	}

	app.ClientSecret = ""
	return &app, nil
}

func (s *Service) ListApps(workspaceID string) ([]model.OAuthApp, error) {
	var apps []model.OAuthApp
	if err := s.db.Where("workspace_id = ?", workspaceID).Find(&apps).Error; err != nil {
		return nil, err
	}

	for i := range apps {
		apps[i].ClientSecret = ""
	}
	return apps, nil
}

func (s *Service) GetConnectURL(workspaceID, appID string) (string, error) {
	var app model.OAuthApp
	if err := s.db.Where("id = ? AND workspace_id = ?", appID, workspaceID).First(&app).Error; err != nil {
		return "", errors.New("App não encontrada")
	}

	redirectURL := "http://localhost:8080/api/oauth/callback"
	state := fmt.Sprintf("%s_%s", appID, uuid.New().String())
	return oauthmanager.GetAuthURL(&app, redirectURL, state), nil
}

func (s *Service) HandleCallback(code, state string) error {
	if code == "" || state == "" {
		return errors.New("Parâmetros inválidos")
	}

	parts := strings.Split(state, "_")
	var isReconnect bool
	var appID string
	var credID string

	if len(parts) >= 3 && parts[0] == "reconnect" {
		isReconnect = true
		appID = parts[1]
		credID = parts[2]
	} else if len(parts) >= 2 {
		appID = parts[0]
	} else {
		return errors.New("State inválido")
	}

	var app model.OAuthApp
	if err := s.db.Where("id = ?", appID).First(&app).Error; err != nil {
		return errors.New("App não encontrada")
	}

	redirectURL := "http://localhost:8080/api/oauth/callback"
	token, err := oauthmanager.ExchangeCodeForToken(&app, code, redirectURL)
	if err != nil {
		return fmt.Errorf("Falha ao obter token: %w", err)
	}

	encAccess, _ := encryption.Encrypt(token.AccessToken)
	expiry := token.Expiry

	if isReconnect {
		var cred model.Credential
		if err := s.db.Where("id = ?", credID).First(&cred).Error; err != nil {
			return errors.New("Credencial para reconexão não encontrada")
		}

		cred.AccessToken = &encAccess
		if token.RefreshToken != "" {
			encRefresh, _ := encryption.Encrypt(token.RefreshToken)
			cred.RefreshToken = &encRefresh
		}
		cred.TokenExpiry = &expiry
		cred.UpdatedAt = time.Now()

		if err := s.db.Save(&cred).Error; err != nil {
			return fmt.Errorf("Falha ao atualizar credencial: %w", err)
		}

		if s.wsHub != nil {
			s.wsHub.BroadcastToUser(app.UserID, realtime.Event{
				Type:    "oauth-success",
				Message: fmt.Sprintf("Credencial %s reconectada com sucesso!", cred.Name),
				Data:    cred.ID,
			})
		}

		return nil
	}

	encRefresh, _ := encryption.Encrypt(token.RefreshToken)
	cred := model.Credential{
		ID:              uuid.New().String(),
		Name:            fmt.Sprintf("%s OAuth Connection", app.Name),
		WorkspaceID:     app.WorkspaceID,
		CreatedByUserID: app.UserID,
		Type:            "oauth2",
		Provider:        app.Name,
		OAuthAppID:      &app.ID,
		AccessToken:     &encAccess,
		RefreshToken:    &encRefresh,
		TokenExpiry:     &expiry,
	}

	if err := s.db.Create(&cred).Error; err != nil {
		return fmt.Errorf("Falha ao salvar credencial: %w", err)
	}

	if s.wsHub != nil {
		s.wsHub.BroadcastToUser(app.UserID, realtime.Event{
			Type:    "oauth-success",
			Message: fmt.Sprintf("Conectado a %s com sucesso!", app.Name),
			Data:    cred.ID,
		})
	}

	return nil
}

func (s *Service) UpdateApp(workspaceID, appID string, req UpdateOAuthAppRequest) (*model.OAuthApp, error) {
	var app model.OAuthApp
	if err := s.db.Where("id = ? AND workspace_id = ?", appID, workspaceID).First(&app).Error; err != nil {
		return nil, errors.New("App não encontrada")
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

	if err := s.db.Save(&app).Error; err != nil {
		return nil, err
	}

	app.ClientSecret = ""
	return &app, nil
}

func (s *Service) DeleteApp(workspaceID, appID string) error {
	var app model.OAuthApp
	if err := s.db.Where("id = ? AND workspace_id = ?", appID, workspaceID).First(&app).Error; err != nil {
		return errors.New("App não encontrada")
	}

	return s.db.Delete(&app).Error
}
