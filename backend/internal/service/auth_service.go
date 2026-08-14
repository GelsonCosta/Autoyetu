package service

import (
	"errors"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gelsoncosta/autoyetu/pkg/password"
	"gorm.io/gorm"
)

type AuthService struct {
	db        *gorm.DB
	jwtSecret string
}

func NewAuthService(db *gorm.DB, jwtSecret string) *AuthService {
	return &AuthService{
		db:        db,
		jwtSecret: jwtSecret,
	}
}

type RegisterInput struct {
	Name     string
	Email    string
	Password string
}

func (s *AuthService) Register(input RegisterInput) (*model.User, string, error) {
	hashedPassword, err := password.Hash(input.Password)
	if err != nil {
		return nil, "", fmt.Errorf("erro ao processar senha: %w", err)
	}

	user := model.User{
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: hashedPassword,
		Role:         "user",
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, "", errors.New("email já existe")
	}

	token, err := jwt.GenerateToken(user.ID, user.Role, s.jwtSecret)
	if err != nil {
		return nil, "", fmt.Errorf("erro ao gerar token JWT: %w", err)
	}

	return &user, token, nil
}

func (s *AuthService) Login(email, rawPassword string) (*model.User, string, error) {
	var user model.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, "", errors.New("credenciais inválidas")
	}

	if !password.Compare(rawPassword, user.PasswordHash) {
		return nil, "", errors.New("credenciais inválidas")
	}

	token, err := jwt.GenerateToken(user.ID, user.Role, s.jwtSecret)
	if err != nil {
		return nil, "", fmt.Errorf("erro ao gerar token JWT: %w", err)
	}

	return &user, token, nil
}

func (s *AuthService) GetUserByID(userID uint) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, errors.New("utilizador não encontrado")
	}
	return &user, nil
}

func (s *AuthService) GenerateWsToken(userID uint, role string) (string, error) {
	return jwt.GenerateToken(userID, role, s.jwtSecret)
}
