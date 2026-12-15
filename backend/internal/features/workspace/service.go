package workspace

import (
	"errors"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) ListUserWorkspaces(userID uint) ([]model.Workspace, error) {
	var workspaces []model.Workspace
	err := s.db.
		Joins("JOIN workspace_members ON workspace_members.workspace_id = workspaces.id").
		Where("workspace_members.user_id = ?", userID).
		Find(&workspaces).Error
	return workspaces, err
}

func (s *Service) Create(userID uint, name string) (*model.Workspace, error) {
	tx := s.db.Begin()

	ws := model.Workspace{
		ID:      uuid.New().String(),
		Name:    name,
		Type:    "team",
		OwnerID: userID,
	}

	if err := tx.Create(&ws).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	member := model.WorkspaceMember{
		ID:          uuid.New().String(),
		WorkspaceID: ws.ID,
		UserID:      userID,
		Role:        "admin",
	}
	if err := tx.Create(&member).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	tx.Commit()
	return &ws, nil
}

func (s *Service) Invite(workspaceID, inviterRole string, req InviteMemberRequest) (*model.WorkspaceMember, error) {
	if inviterRole != "admin" {
		return nil, errors.New("forbidden: apenas admins podem convidar utilizadores")
	}

	var user model.User
	if err := s.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		return nil, errors.New("utilizador não encontrado no sistema")
	}

	var existing model.WorkspaceMember
	if err := s.db.Where("workspace_id = ? AND user_id = ?", workspaceID, user.ID).First(&existing).Error; err == nil {
		return nil, errors.New("conflict: utilizador já é membro deste workspace")
	}

	member := model.WorkspaceMember{
		ID:          uuid.New().String(),
		WorkspaceID: workspaceID,
		UserID:      user.ID,
		Role:        req.Role,
	}
	if err := s.db.Create(&member).Error; err != nil {
		return nil, err
	}

	return &member, nil
}

// RoleIn devolve o papel do utilizador no workspace indicado. As rotas
// /workspaces/:id/... recebem o workspace no URL, que pode não ser o que o
// middleware resolveu para o pedido; por isso o papel tem de ser lido aqui, da
// pertença a esse workspace, e não do contexto. Um administrador de plataforma
// é tratado como admin em qualquer workspace, como no WorkspaceResolver.
func (s *Service) RoleIn(workspaceID string, userID uint, platformRole string) (string, error) {
	if platformRole == "admin" {
		var n int64
		s.db.Model(&model.Workspace{}).Where("id = ?", workspaceID).Count(&n)
		if n == 0 {
			return "", errors.New("workspace não encontrado")
		}
		return "admin", nil
	}
	var member model.WorkspaceMember
	if err := s.db.Where("workspace_id = ? AND user_id = ?", workspaceID, userID).First(&member).Error; err != nil {
		return "", errors.New("workspace não encontrado")
	}
	return member.Role, nil
}

func (s *Service) ListMembers(workspaceID string) ([]model.WorkspaceMember, error) {
	var members []model.WorkspaceMember
	err := s.db.Preload("User").Where("workspace_id = ?", workspaceID).Find(&members).Error
	return members, err
}

func (s *Service) UpdateMemberRole(workspaceID, userIDStr, inviterRole, newRole string) error {
	if inviterRole != "admin" {
		return errors.New("forbidden: apenas admins podem alterar roles")
	}

	var member model.WorkspaceMember
	if err := s.db.Where("workspace_id = ? AND user_id = ?", workspaceID, userIDStr).First(&member).Error; err != nil {
		return errors.New("membro não encontrado")
	}

	member.Role = newRole
	return s.db.Save(&member).Error
}
