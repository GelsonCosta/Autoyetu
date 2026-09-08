package credential

import (
	"errors"
	"fmt"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Create(input CreateCredentialInput) (*model.Credential, error) {
	encryptedValue, err := encryption.Encrypt(input.Value)
	if err != nil {
		return nil, fmt.Errorf("falha ao encriptar credencial: %w", err)
	}

	cred := model.Credential{
		ID:              uuid.New().String(),
		Name:            input.Name,
		Value:           encryptedValue,
		Type:            input.Type,
		WorkspaceID:     input.WorkspaceID,
		CreatedByUserID: input.UserID,
	}

	if err := s.db.Create(&cred).Error; err != nil {
		return nil, fmt.Errorf("falha ao criar credencial: %w", err)
	}

	cred.Value = "***"
	return &cred, nil
}

func (s *Service) Get(id, workspaceID string, userID uint, role string) (*model.Credential, error) {
	var cred model.Credential
	if err := s.db.Unscoped().Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
		return nil, errors.New("credencial não encontrada")
	}

	if cred.CreatedByUserID != userID && role != "admin" {
		return nil, errors.New("permissão negada: apenas o criador ou admins podem ver o valor")
	}

	decryptedValue, err := encryption.Decrypt(cred.Value)
	if err != nil {
		return nil, fmt.Errorf("falha ao desencriptar credencial: %w", err)
	}
	cred.Value = decryptedValue
	return &cred, nil
}

func (s *Service) List(workspaceID, userRole string, showArchived bool) ([]model.Credential, error) {
	var creds []model.Credential
	var query *gorm.DB

	if userRole == "admin" && (workspaceID == "system" || workspaceID == "") {
		query = s.db.Model(&model.Credential{})
	} else {
		query = s.db.Where("workspace_id = ?", workspaceID)
	}

	if showArchived {
		query = query.Unscoped().Where("deleted_at IS NOT NULL")
	} else {
		query = query.Where("deleted_at IS NULL")
	}

	query = query.Preload("OAuthApp")

	if err := query.Order("created_at DESC").Find(&creds).Error; err != nil {
		return nil, err
	}

	for i := range creds {
		creds[i].Value = "***"
		searchPattern := fmt.Sprintf(`%%%s%%`, creds[i].ID)
		var count int64
		s.db.Model(&model.WorkflowVersion{}).
			Joins("JOIN workflows ON workflows.id = workflow_versions.workflow_id").
			Where("workflow_versions.snapshot::text ILIKE ?", searchPattern).
			Count(&count)
		creds[i].UsageCount = count

		if creds[i].Type == "oauth2" {
			// Calcular expiração para ambiente de teste OAuth (Google Drive / OAuth apps expiram refresh token em 7 dias)
			daysSinceUpdate := time.Since(creds[i].UpdatedAt).Hours() / 24.0
			remainingDays := 7 - int(daysSinceUpdate)
			if remainingDays < 0 {
				remainingDays = 0
			}
			creds[i].ExpiresInDays = &remainingDays

			if daysSinceUpdate >= 7 {
				creds[i].Status = "expired"
			} else if daysSinceUpdate >= 5 {
				creds[i].Status = "expiring_soon"
			} else {
				creds[i].Status = "active"
			}
		} else {
			creds[i].Status = "active"
		}
	}

	return creds, nil
}

func (s *Service) Update(id, workspaceID string, userID uint, workspaceRole string, input UpdateCredentialInput) (*model.Credential, error) {
	var cred model.Credential
	if err := s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
		return nil, errors.New("credencial não encontrada")
	}

	if cred.CreatedByUserID != userID && workspaceRole != "admin" {
		return nil, errors.New("sem permissão para alterar esta credencial")
	}

	if input.Name != nil {
		cred.Name = *input.Name
	}
	if input.Value != nil {
		encryptedValue, err := encryption.Encrypt(*input.Value)
		if err != nil {
			return nil, fmt.Errorf("falha ao encriptar: %w", err)
		}
		cred.Value = encryptedValue
	}
	if input.Type != nil {
		cred.Type = *input.Type
	}

	if err := s.db.Save(&cred).Error; err != nil {
		return nil, err
	}

	cred.Value = "***"
	return &cred, nil
}

func (s *Service) Delete(id, workspaceID string) (*DeleteResult, error) {
	var cred model.Credential
	if err := s.db.Unscoped().Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
		return nil, errors.New("credencial não encontrada")
	}

	searchPattern := fmt.Sprintf(`%%%s%%`, id)
	var usageCount int64
	if err := s.db.Model(&model.WorkflowVersion{}).
		Joins("JOIN workflows ON workflows.id = workflow_versions.workflow_id").
		Where("workflows.workspace_id = ? AND workflow_versions.snapshot::text ILIKE ?", workspaceID, searchPattern).
		Count(&usageCount).Error; err != nil {
		return nil, fmt.Errorf("erro ao verificar utilização: %w", err)
	}

	if usageCount > 0 {
		if cred.DeletedAt.Time.IsZero() {
			if err := s.db.Delete(&cred).Error; err != nil {
				return nil, fmt.Errorf("falha ao arquivar: %w", err)
			}
			return &DeleteResult{Archived: true, UsageCount: usageCount}, nil
		}
		return nil, fmt.Errorf("não é possível eliminar permanentemente: em uso em %d versão(ões) de workflows", usageCount)
	}

	if err := s.db.Unscoped().Delete(&cred).Error; err != nil {
		return nil, fmt.Errorf("falha ao eliminar: %w", err)
	}

	return &DeleteResult{Archived: false, UsageCount: 0}, nil
}

func (s *Service) Restore(id, workspaceID string) error {
	var cred model.Credential
	if err := s.db.Unscoped().Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
		return errors.New("credencial não encontrada")
	}

	if cred.DeletedAt.Time.IsZero() {
		return errors.New("credencial não está arquivada")
	}

	return s.db.Unscoped().Model(&cred).Update("deleted_at", nil).Error
}

func (s *Service) GetReconnectURL(workspaceID, credID string) (string, error) {
	var cred model.Credential
	if err := s.db.Where("id = ? AND workspace_id = ?", credID, workspaceID).First(&cred).Error; err != nil {
		return "", errors.New("credencial não encontrada")
	}

	if cred.Type != "oauth2" || cred.OAuthAppID == nil {
		return "", errors.New("apenas credenciais OAuth2 vinculadas a uma aplicação podem ser reconectadas")
	}

	var app model.OAuthApp
	if err := s.db.Where("id = ? AND workspace_id = ?", *cred.OAuthAppID, workspaceID).First(&app).Error; err != nil {
		return "", errors.New("aplicação OAuth2 vinculada não encontrada")
	}

	redirectURL := "http://localhost:8080/api/oauth/callback"
	state := fmt.Sprintf("reconnect_%s_%s_%s", app.ID, cred.ID, uuid.New().String())
	return oauthmanager.GetAuthURL(&app, redirectURL, state), nil
}

func (s *Service) Test(workspaceID, credID string) (bool, string, error) {
	var cred model.Credential
	if err := s.db.Where("id = ? AND workspace_id = ?", credID, workspaceID).First(&cred).Error; err != nil {
		return false, "", errors.New("credencial não encontrada")
	}

	token, err := oauthmanager.GetValidToken(s.db, &cred)
	if err != nil {
		return false, err.Error(), nil
	}

	if token == "" {
		return false, "token vazio", nil
	}

	return true, "Token válido e ativo", nil
}
