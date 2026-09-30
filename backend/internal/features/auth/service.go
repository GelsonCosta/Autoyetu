package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gelsoncosta/autoyetu/pkg/mailer"
	"github.com/gelsoncosta/autoyetu/pkg/password"
	"gorm.io/gorm"
)

// verifyTokenTTL é quanto tempo dura um link de verificação. Curto o suficiente para um link
// antigo não valer, longo o suficiente para não obrigar a pedir outro por ter ido ver o email
// depois do almoço.
const verifyTokenTTL = 24 * time.Hour

// Erros que o handler distingue para dar mensagens úteis em vez de um "credenciais inválidas"
// genérico. São sentinelas porque a comparação por string de erro é frágil.
var (
	ErrGoogleOnlyAccount     = errors.New("esta conta entra pelo Google — use o botão 'Continuar com Google'")
	ErrGoogleEmailUnverified = errors.New(
		"já existe uma conta com este email que ainda não foi confirmada — entre com a sua senha e confirme o email primeiro")

	// ErrRegistrationDisabled é o que um pedido de registo recebe numa instalação onde as contas
	// são criadas por um administrador.
	ErrRegistrationDisabled = errors.New("o registo está desligado nesta instalação — peça a um administrador que lhe crie a conta")

	// ErrGoogleWouldCreateAccount é o que o login com Google recebe quando o email não tem conta e
	// a instalação não aceita contas novas.
	//
	// É o par do ErrRegistrationDisabled, e sem ele o interruptor teria um buraco: desligar o
	// registo e deixar o Google ligado continuava a permitir criar contas, só por outro caminho.
	ErrGoogleWouldCreateAccount = errors.New("não existe conta com este email nesta instalação — peça a um administrador que lhe crie a conta")
)

// Policy são as decisões de instalação que mudam o comportamento da autenticação. Vêm da
// configuração e são passadas juntas para não se perder nenhuma pelo caminho.
type Policy struct {
	// AllowPublicRegistration expõe o registo a quem não está autenticado. A falso, as contas são
	// criadas por um administrador — e o login com Google deixa de poder criar contas novas.
	AllowPublicRegistration bool

	// RequireEmailVerification exige o email confirmado para entrar no painel. A falso, as contas
	// nascem confirmadas e o portão não se aplica.
	RequireEmailVerification bool
}

type Service struct {
	db        *gorm.DB
	jwtSecret string

	// appPublicURL é a base dos links que vão por email: tem de ser o endereço que o destinatário
	// consegue abrir, não o interno.
	appPublicURL string
	mailer       mailer.Config
	policy       Policy
}

func NewService(db *gorm.DB, jwtSecret, appPublicURL string, mailCfg mailer.Config, policy Policy) *Service {
	return &Service{
		db:           db,
		jwtSecret:    jwtSecret,
		appPublicURL: appPublicURL,
		mailer:       mailCfg,
		policy:       policy,
	}
}

// Registration é o resultado de um registo. O VerifyToken vai em claro e só existe aqui — o que
// fica guardado é o hash dele, para que uma fuga da base de dados não entregue links prontos.
type Registration struct {
	User         *model.User
	SessionToken string
	VerifyToken  string

	// EmailError é o motivo pelo qual o email de confirmação não saiu, quando não saiu. A conta
	// existe na mesma: é melhor deixar entrar e mostrar o problema do que recusar o registo por
	// causa de um servidor de email que ainda não está configurado.
	EmailError string
}

func (s *Service) Register(input RegisterInput) (*Registration, error) {
	if !s.policy.AllowPublicRegistration {
		return nil, ErrRegistrationDisabled
	}

	hashedPassword, err := password.Hash(input.Password)
	if err != nil {
		return nil, fmt.Errorf("erro ao processar senha: %w", err)
	}

	// Com a verificação desligada, a conta nasce confirmada. É o outro lado do interruptor: se o
	// portão não se aplica, deixar a conta por confirmar produzia um estado impossível de resolver
	// — ninguém receberia o email que a desbloqueava.
	verified := !s.policy.RequireEmailVerification

	user := model.User{
		Name:          input.Name,
		Email:         strings.ToLower(strings.TrimSpace(input.Email)),
		PasswordHash:  hashedPassword,
		Role:          "user",
		EmailVerified: verified,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, errors.New("email já existe")
	}

	sessionToken, err := jwt.GenerateToken(user.ID, user.Role, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar token JWT: %w", err)
	}

	result := &Registration{User: &user, SessionToken: sessionToken}

	if !s.policy.RequireEmailVerification {
		return result, nil
	}

	verifyToken, err := s.issueVerificationToken(&user)
	if err != nil {
		return nil, err
	}
	result.VerifyToken = verifyToken

	if err := s.sendVerificationEmail(&user, verifyToken); err != nil {
		result.EmailError = err.Error()
	}

	return result, nil
}

func (s *Service) Login(email, rawPassword string) (*model.User, string, error) {
	var user model.User
	if err := s.db.Where("email = ?", strings.ToLower(strings.TrimSpace(email))).First(&user).Error; err != nil {
		return nil, "", errors.New("credenciais inválidas")
	}

	// Conta só-Google: não há hash contra o que comparar. Sem esta guarda, o Compare falharia na
	// mesma e a pessoa ficava a achar que se enganou na senha que nunca teve.
	if user.PasswordHash == "" {
		return nil, "", ErrGoogleOnlyAccount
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

func (s *Service) GetUserByID(userID uint) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, errors.New("utilizador não encontrado")
	}
	return &user, nil
}

// ── Verificação de email ──────────────────────────────────────────────────────

// issueVerificationToken gera um token novo, guarda o hash e devolve o token em claro.
func (s *Service) issueVerificationToken(user *model.User) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("falha ao gerar o token de verificação: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	hash := hashToken(token)
	expires := time.Now().Add(verifyTokenTTL)

	if err := s.db.Model(user).Updates(map[string]any{
		"verify_token_hash": hash,
		"verify_expires_at": expires,
	}).Error; err != nil {
		return "", fmt.Errorf("falha ao guardar o token de verificação: %w", err)
	}

	return token, nil
}

// ResendVerification emite um token novo para um utilizador que ainda não confirmou.
func (s *Service) ResendVerification(userID uint) (*model.User, string, error) {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return nil, "", err
	}
	if user.EmailVerified {
		return nil, "", errors.New("este email já está confirmado")
	}

	// Emitir um token novo invalida o anterior — é o que se espera de "reenviar", e impede que
	// fiquem vários links válidos a circular.
	token, err := s.issueVerificationToken(user)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

// VerifyEmail consome um token de verificação e marca a conta como confirmada.
func (s *Service) VerifyEmail(token string) (*model.User, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("link de confirmação inválido")
	}

	var user model.User
	if err := s.db.Where("verify_token_hash = ?", hashToken(token)).First(&user).Error; err != nil {
		return nil, errors.New("link de confirmação inválido ou já usado")
	}

	// A comparação por igualdade já foi feita pela consulta; o que falta é a validade.
	if user.VerifyExpiresAt == nil || time.Now().After(*user.VerifyExpiresAt) {
		return nil, errors.New("este link de confirmação expirou — peça um novo")
	}

	if err := s.db.Model(&user).Updates(map[string]any{
		"email_verified":    true,
		"verify_token_hash": nil,
		"verify_expires_at": nil,
	}).Error; err != nil {
		return nil, fmt.Errorf("falha ao confirmar o email: %w", err)
	}

	user.EmailVerified = true
	user.VerifyTokenHash = nil
	user.VerifyExpiresAt = nil

	return &user, nil
}

// ── Senha ─────────────────────────────────────────────────────────────────────

// ChangePassword troca a senha e revoga as sessões anteriores.
//
// A senha actual é exigida — excepto em contas sem senha nenhuma (só-Google), onde não há nada a
// confirmar e o utilizador já está autenticado. Sem essa excepção, quem entrou pelo Google ficava
// para sempre sem poder definir uma senha.
func (s *Service) ChangePassword(userID uint, currentPassword, newPassword string) (*model.User, error) {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	if user.PasswordHash != "" {
		if currentPassword == "" {
			return nil, errors.New("indique a senha actual")
		}
		if !password.Compare(currentPassword, user.PasswordHash) {
			return nil, errors.New("a senha actual não está correcta")
		}
	}

	if len(newPassword) < 6 {
		return nil, errors.New("a nova senha deve ter pelo menos 6 caracteres")
	}
	if user.PasswordHash != "" && password.Compare(newPassword, user.PasswordHash) {
		return nil, errors.New("a nova senha é igual à actual")
	}

	hashed, err := password.Hash(newPassword)
	if err != nil {
		return nil, fmt.Errorf("erro ao processar a nova senha: %w", err)
	}

	now := time.Now()
	if err := s.db.Model(user).Updates(map[string]any{
		"password_hash":     hashed,
		"token_valid_after": now,
	}).Error; err != nil {
		return nil, fmt.Errorf("falha ao guardar a nova senha: %w", err)
	}

	user.PasswordHash = hashed
	user.TokenValidAfter = &now

	return user, nil
}

// LogoutAll revoga todas as sessões do utilizador, incluindo a actual.
func (s *Service) LogoutAll(userID uint) error {
	now := time.Now()
	return s.db.Model(&model.User{}).Where("id = ?", userID).
		Update("token_valid_after", now).Error
}

// ── Perfil ────────────────────────────────────────────────────────────────────

func (s *Service) UpdateProfile(userID uint, name string) (*model.User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("o nome não pode ficar vazio")
	}
	if len([]rune(name)) > 100 {
		return nil, errors.New("o nome é demasiado longo")
	}

	user, err := s.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	if err := s.db.Model(user).Update("name", name).Error; err != nil {
		return nil, fmt.Errorf("falha ao guardar o nome: %w", err)
	}
	user.Name = name
	return user, nil
}

// SetAvatar guarda a foto carregada pelo utilizador. O redimensionamento é feito no browser; aqui
// só se confirma que é uma imagem e que cabe.
func (s *Service) SetAvatar(userID uint, data []byte, mimeType string) (*model.User, error) {
	if len(data) == 0 {
		return nil, errors.New("nenhuma imagem recebida")
	}
	if len(data) > maxAvatarBytes {
		return nil, fmt.Errorf("a imagem excede o limite de %d KB", maxAvatarBytes/1024)
	}
	if !allowedAvatarMimeType(mimeType) {
		return nil, errors.New("formato de imagem não suportado")
	}

	user, err := s.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	if err := s.db.Model(user).Updates(map[string]any{
		"avatar_data": data,
		"avatar_mime": mimeType,
	}).Error; err != nil {
		return nil, fmt.Errorf("falha ao guardar a foto: %w", err)
	}

	user.AvatarData = data
	user.AvatarMime = mimeType
	return user, nil
}

// ClearAvatar volta à foto do Google (ou a nenhuma).
func (s *Service) ClearAvatar(userID uint) (*model.User, error) {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	if err := s.db.Model(user).Updates(map[string]any{
		"avatar_data": nil,
		"avatar_mime": "",
	}).Error; err != nil {
		return nil, fmt.Errorf("falha ao remover a foto: %w", err)
	}

	user.AvatarData = nil
	user.AvatarMime = ""
	return user, nil
}

// Avatar devolve a imagem carregada, para o endpoint que a serve.
func (s *Service) Avatar(userID uint) ([]byte, string, error) {
	var user model.User
	if err := s.db.Select("avatar_data", "avatar_mime").First(&user, userID).Error; err != nil {
		return nil, "", errors.New("utilizador não encontrado")
	}
	if len(user.AvatarData) == 0 {
		return nil, "", errors.New("sem foto carregada")
	}
	return user.AvatarData, user.AvatarMime, nil
}

// ── Auxiliares ────────────────────────────────────────────────────────────────

// hashToken devolve o SHA-256 do token em hexadecimal. É isto que fica na base de dados.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// constantTimeEquals compara duas strings sem deixar o tempo de resposta revelar quantos caracteres
// iniciais estão certos.
func constantTimeEquals(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
