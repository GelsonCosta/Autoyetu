package user

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/password"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List(page, limit int, search, roleFilter string) (*ListUsersResult, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	query := s.db.Model(&model.User{})

	if search != "" {
		searchTerm := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ?", searchTerm, searchTerm)
	}

	if roleFilter != "" {
		query = query.Where("role = ?", roleFilter)
	}

	var total int64
	query.Count(&total)

	var users []model.User
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return nil, err
	}

	totalPages := (total + int64(limit) - 1) / int64(limit)

	return &ListUsersResult{
		Users:      users,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) Get(id string) (*model.User, error) {
	var user model.User
	if err := s.db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, errors.New("utilizador não encontrado")
	}
	return &user, nil
}

func (s *Service) Create(req CreateUserRequest) (*model.User, error) {
	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		return nil, fmt.Errorf("erro ao processar password: %w", err)
	}

	role := req.Role
	if role == "" {
		role = "user"
	}

	user := model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Role:         role,
		// Uma conta criada por um administrador nasce confirmada.
		//
		// A verificação existe para travar quem se regista sozinho. Aqui foi o administrador que a
		// criou — ele é a confiança desta via — e este caminho não envia email nenhum: deixá-la por
		// confirmar dava uma conta que ninguém consegue desbloquear, porque não há link para
		// clicar. Numa instalação autohospedada, onde as contas nascem todas assim, era o sistema
		// inteiro fechado por fora.
		EmailVerified: true,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, errors.New("email já existe")
	}

	return &user, nil
}

func (s *Service) Update(id string, req UpdateUserRequest) (*model.User, error) {
	var user model.User
	if err := s.db.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, errors.New("utilizador não encontrado")
	}

	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.Password != nil && *req.Password != "" {
		hashedPassword, err := password.Hash(*req.Password)
		if err != nil {
			return nil, fmt.Errorf("erro ao processar password: %w", err)
		}
		user.PasswordHash = hashedPassword
	}

	if err := s.db.Save(&user).Error; err != nil {
		return nil, errors.New("falha ao atualizar utilizador (email pode já existir)")
	}

	return &user, nil
}

func (s *Service) Delete(id string) error {
	result := s.db.Where("id = ?", id).Delete(&model.User{})
	if result.RowsAffected == 0 {
		return errors.New("utilizador não encontrado")
	}
	return result.Error
}
