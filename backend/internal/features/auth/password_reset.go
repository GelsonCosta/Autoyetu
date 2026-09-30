package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/password"
	"gorm.io/gorm"
)

// resetTokenTTL é mais curto do que o da confirmação de conta. Um link que muda a senha vale mais
// do que um que confirma um endereço, e a pessoa que o pediu está à espera dele agora — uma hora
// chega para o abrir.
const resetTokenTTL = time.Hour

// RequestPasswordReset emite um link de recuperação, se o email existir.
//
// Devolve nil mesmo quando não há conta nenhuma com aquele endereço. É deliberado, e é a diferença
// entre este fluxo e o registo: aqui a resposta não precisa de ser útil a quem pergunta — quem
// pediu recebe tudo por email — e revelar "não existe conta com este email" transformava o
// formulário num oráculo para descobrir quem tem conta.
//
// Devolve o utilizador e o token quando existe conta, para o handler enviar o email. Não existindo,
// devolve nil sem erro.
func (s *Service) RequestPasswordReset(email string) (*model.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	var user model.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", nil
		}
		return nil, "", fmt.Errorf("falha ao procurar a conta: %w", err)
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, "", fmt.Errorf("falha ao gerar o token de recuperação: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	hash := resetHash(token)
	expires := time.Now().Add(resetTokenTTL)

	if err := s.db.Model(&user).Updates(map[string]any{
		"reset_token_hash": hash,
		"reset_expires_at": expires,
	}).Error; err != nil {
		return nil, "", fmt.Errorf("falha ao guardar o token de recuperação: %w", err)
	}

	return &user, token, nil
}

// ResetPassword consome o token e define a senha nova.
//
// Termina também todas as sessões: quem repõe a senha está muitas vezes a recuperar uma conta
// comprometida, e deixar as sessões do intruso abertas tornaria o exercício decorativo.
func (s *Service) ResetPassword(token, newPassword string) (*model.User, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("link de recuperação inválido")
	}
	if len(newPassword) < 6 {
		return nil, errors.New("a nova senha deve ter pelo menos 6 caracteres")
	}

	var user model.User
	if err := s.db.Where("reset_token_hash = ?", resetHash(token)).First(&user).Error; err != nil {
		return nil, errors.New("link de recuperação inválido ou já usado")
	}

	if user.ResetExpiresAt == nil || time.Now().After(*user.ResetExpiresAt) {
		return nil, errors.New("este link de recuperação expirou — peça um novo")
	}

	hashed, err := password.Hash(newPassword)
	if err != nil {
		return nil, fmt.Errorf("erro ao processar a senha: %w", err)
	}

	now := time.Now()
	updates := map[string]any{
		"password_hash":     hashed,
		"token_valid_after": now,
		"reset_token_hash":  nil,
		"reset_expires_at":  nil,
	}

	// Quem clica num link enviado para o endereço prova que o controla — é a mesma prova que o
	// link de confirmação. Sem isto, uma conta criada e nunca confirmada ficava sem saída: a senha
	// era reposta e o painel continuava fechado.
	if !user.EmailVerified {
		updates["email_verified"] = true
		updates["verify_token_hash"] = nil
		updates["verify_expires_at"] = nil
	}

	if err := s.db.Model(&user).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("falha ao guardar a nova senha: %w", err)
	}

	user.PasswordHash = hashed
	user.TokenValidAfter = &now
	user.ResetTokenHash = nil
	user.ResetExpiresAt = nil
	if _, ok := updates["email_verified"]; ok {
		user.EmailVerified = true
		user.VerifyTokenHash = nil
		user.VerifyExpiresAt = nil
	}

	return &user, nil
}

// resetHash devolve o SHA-256 do token de recuperação. Separado do da verificação para que os dois
// não possam ser trocados entre si.
func resetHash(token string) string {
	sum := sha256.Sum256([]byte("reset:" + token))
	return hex.EncodeToString(sum[:])
}
