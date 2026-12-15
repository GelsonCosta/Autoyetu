package auth

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"
)

type Handler struct {
	service *Service
	google  *GoogleAuth

	// secureCookies liga o atributo Secure ao cookie de sessão. Fica a falso em desenvolvimento
	// (que corre em HTTP simples) e a verdadeiro em produção, onde um cookie sem Secure viaja em
	// claro em qualquer salto de rede.
	secureCookies bool

	// appPublicURL é para onde se volta depois do Google, e a base dos links de email.
	appPublicURL string
}

func NewHandler(service *Service, google *GoogleAuth, secureCookies bool, appPublicURL string) *Handler {
	return &Handler{
		service:       service,
		google:        google,
		secureCookies: secureCookies,
		appPublicURL:  strings.TrimRight(appPublicURL, "/"),
	}
}

// setSessionCookie escreve o cookie de sessão com os atributos que o protegem.
//
// O HttpOnly já lá estava; faltavam os outros dois. Sem SameSite, o browser decide por conta
// própria e pode acabar por enviar o cookie em pedidos vindos de outros sites (CSRF). Com Lax, o
// cookie acompanha a navegação normal mas não um pedido disparado por um site terceiro.
func (h *Handler) shouldUseSecureCookie(c *gin.Context) bool {
	if !h.secureCookies {
		return false
	}
	if c.Request != nil && (c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")) {
		return true
	}
	return strings.HasPrefix(strings.ToLower(h.appPublicURL), "https://")
}

func (h *Handler) setSessionCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("token", token, 3600*24, "/", "", h.shouldUseSecureCookie(c), true)
}

// clearSessionCookie apaga o cookie com os mesmos atributos com que foi escrito — um cookie
// removido com atributos diferentes pode não corresponder ao que está guardado.
func (h *Handler) clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("token", "", -1, "/", "", h.shouldUseSecureCookie(c), true)
}

// userPayload é o que sai para o cliente. O modelo tem campos que não interessam (o hash da senha
// já é `json:"-"`, e o estado do token de verificação é assunto do servidor).
func userPayload(user *model.User) gin.H {
	return gin.H{
		"id":             user.ID,
		"name":           user.Name,
		"email":          user.Email,
		"role":           user.Role,
		"email_verified": user.EmailVerified,
		"avatar_url":     avatarURLFor(user),
		"has_password":   user.PasswordHash != "",
		"google_linked":  user.GoogleID != nil && *user.GoogleID != "",
		"created_at":     user.CreatedAt,
	}
}

// avatarURLFor devolve o endereço da foto. A carregada ganha à do Google, e leva um `v` com o
// instante da última alteração — sem ele o browser continuaria a mostrar a anterior, porque o
// caminho não muda.
func avatarURLFor(user *model.User) string {
	if user.HasUploadedAvatar() {
		id := strconv.FormatUint(uint64(user.ID), 10)
		v := strconv.FormatInt(user.UpdatedAt.Unix(), 10)
		return "/api/users/" + id + "/avatar?v=" + v
	}
	return user.AvatarURL
}

// ── Registo e sessão ──────────────────────────────────────────────────────────

// Config diz ao cliente o que esta instalação oferece.
//
// É público e não revela nada de ninguém: são as regras da casa, iguais para todos. Sem isto, o
// ecrã de entrada mostrava um botão "Continuar com Google" que responde 503 quando não está
// configurado, e um link para um registo que responde 403 quando está desligado — dois controlos a
// prometer o que não existe.
func (h *Handler) Config(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"registration_enabled":        h.service.policy.AllowPublicRegistration,
		"google_enabled":              h.google.Enabled(),
		"email_verification_required": h.service.policy.RequireEmailVerification,
	})
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.Register(RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrRegistrationDisabled):
			// 403 e não 404: o endpoint existe, é a instalação que não aceita contas novas. A
			// mensagem diz o que fazer a seguir, que é pedir a um administrador.
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error(), "registration_disabled": true})
		case err.Error() == "email já existe":
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	h.setSessionCookie(c, result.SessionToken)

	body := gin.H{"user": userPayload(result.User)}
	// A conta existe mesmo que o email não tenha saído. Dizer que falhou é diferente de esconder:
	// o frontend mostra o aviso e oferece o reenviar, em vez de deixar a pessoa à espera de um
	// email que nunca vem.
	if result.EmailError != "" {
		body["email_error"] = result.EmailError
	}

	c.JSON(http.StatusCreated, body)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, token, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		// A conta só-Google merece uma mensagem própria: "credenciais inválidas" mandaria a pessoa
		// procurar uma senha que nunca existiu.
		if errors.Is(err, ErrGoogleOnlyAccount) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error(), "use_google": true})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	h.setSessionCookie(c, token)
	c.JSON(http.StatusOK, gin.H{"user": userPayload(user)})
}

func (h *Handler) Logout(c *gin.Context) {
	h.clearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{"message": "sessão terminada"})
}

func (h *Handler) Me(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
		return
	}

	user, err := h.service.GetUserByID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": userPayload(user)})
}

// ── Verificação de email ──────────────────────────────────────────────────────

func (h *Handler) VerifyEmail(c *gin.Context) {
	var req struct {
		Token string `json:"token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pedido inválido"})
		return
	}

	user, err := h.service.VerifyEmail(req.Token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// A sessão é reemitida: o cookie que a pessoa tem em mãos foi emitido antes da confirmação, e
	// sem isto ficava confirmada e sem acesso na mesma.
	if token, err := h.sessionFor(user); err == nil {
		h.setSessionCookie(c, token)
	}

	c.JSON(http.StatusOK, gin.H{"user": userPayload(user)})
}

func (h *Handler) ResendVerification(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
		return
	}

	// Numa instalação sem verificação exigida não há nada para reenviar, e emitir um link que não
	// desbloqueia nada seria só confusão.
	if !h.service.policy.RequireEmailVerification {
		c.JSON(http.StatusBadRequest, gin.H{"error": "esta instalação não exige confirmação de email"})
		return
	}

	user, token, err := h.service.ResendVerification(userID.(uint))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.sendVerificationEmail(user, token); err != nil {
		// É este o caminho em que a interface mostra "não foi possível enviar" em vez de um 500.
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "email de confirmação reenviado"})
}

// ── Recuperação de senha ──────────────────────────────────────────────────────

// forgotPasswordResponse é a mesma resposta para todos os casos. Existe como constante para não
// haver duas frases parecidas que alguém, mais tarde, corrija numa delas só.
const forgotPasswordResponse = "Se existir uma conta com esse email, enviámos um link para repor a senha."

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req struct {
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pedido inválido"})
		return
	}

	// Esta verificação vem ANTES de se olhar para a conta, e é por isso que pode ser dita em voz
	// alta: "o servidor de email não está configurado" é uma condição da instalação inteira, igual
	// para todos os endereços, e não revela se aquele em particular tem conta.
	if !h.service.mailer.Configured() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "o envio de email ainda não está configurado nesta instalação",
		})
		return
	}

	user, token, err := h.service.RequestPasswordReset(req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "não foi possível processar o pedido"})
		return
	}

	// Não há conta com este email. A resposta é a mesma de sempre — é aqui que se evita que o
	// formulário sirva para descobrir quem tem conta.
	if user == nil {
		c.JSON(http.StatusOK, gin.H{"message": forgotPasswordResponse})
		return
	}

	if err := h.service.sendResetEmail(user, token); err != nil {
		// A partir daqui já sabemos que a conta existe, portanto um erro específico revelaria o
		// que acabámos de recusar dizer. Fica no log do servidor e o cliente recebe a resposta
		// genérica; a alternativa era escolher entre a fuga e uma resposta que mente.
		log.Printf("Falha ao enviar o email de recuperação para o utilizador %d: %v", user.ID, err)
	}

	c.JSON(http.StatusOK, gin.H{"message": forgotPasswordResponse})
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req struct {
		Token       string `json:"token"`
		NewPassword string `json:"newPassword"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pedido inválido"})
		return
	}

	user, err := h.service.ResetPassword(req.Token, req.NewPassword)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Quem repôs a senha acabou de provar que controla o endereço — abrir-lhe já a sessão poupa-lhe
	// um segundo início de sessão com a senha que escreveu há dez segundos.
	if token, err := h.sessionFor(user); err == nil {
		h.setSessionCookie(c, token)
	}

	c.JSON(http.StatusOK, gin.H{"user": userPayload(user)})
}

// ── Senha ─────────────────────────────────────────────────────────────────────

func (h *Handler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
		return
	}

	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pedido inválido"})
		return
	}

	user, err := h.service.ChangePassword(userID.(uint), req.CurrentPassword, req.NewPassword)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// A troca de senha revoga as sessões anteriores, incluindo esta. Emitir um cookie novo mantém
	// a sessão actual viva — que é o que se espera — e deixa as outras de fora.
	if token, err := h.sessionFor(user); err == nil {
		h.setSessionCookie(c, token)
	}

	c.JSON(http.StatusOK, gin.H{"user": userPayload(user)})
}

func (h *Handler) LogoutAll(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
		return
	}

	if err := h.service.LogoutAll(userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao terminar as sessões"})
		return
	}

	h.clearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{"message": "todas as sessões foram terminadas"})
}

// ── Perfil ────────────────────────────────────────────────────────────────────

func (h *Handler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
		return
	}

	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pedido inválido"})
		return
	}

	user, err := h.service.UpdateProfile(userID.(uint), req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": userPayload(user)})
}

// SetAvatar recebe a imagem já redimensionada pelo browser.
func (h *Handler) SetAvatar(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
		return
	}

	// O limite é aplicado no leitor, não depois: ler um corpo de 50 MB para só então o recusar é
	// dar a qualquer pessoa autenticada uma forma barata de encher a memória do servidor.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAvatarBytes+1024)

	fileHeader, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nenhuma imagem recebida"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "falha ao ler a imagem"})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxAvatarBytes+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "falha ao ler a imagem"})
		return
	}

	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = http.DetectContentType(data)
	}

	user, err := h.service.SetAvatar(userID.(uint), data, mimeType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": userPayload(user)})
}

func (h *Handler) ClearAvatar(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
		return
	}

	user, err := h.service.ClearAvatar(userID.(uint))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": userPayload(user)})
}

// Avatar serve a imagem carregada. Fica atrás de autenticação: o <img> é da mesma origem e por
// isso leva o cookie, e uma fotografia de perfil não tem de ser pública.
func (h *Handler) Avatar(c *gin.Context) {
	var id uint
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "identificador inválido"})
		return
	}

	data, mimeType, err := h.service.Avatar(id)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	c.Header("Cache-Control", "private, max-age=300")
	c.Data(http.StatusOK, mimeType, data)
}

// ── Google ────────────────────────────────────────────────────────────────────

// GoogleStart manda o browser para o Google com um state aleatório guardado num cookie.
func (h *Handler) GoogleStart(c *gin.Context) {
	if !h.google.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "login com Google não está configurado"})
		return
	}

	state, err := NewState()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao iniciar o login"})
		return
	}

	// O state fica no cookie e é conferido na volta. Sem isto, um atacante pode forçar a vítima a
	// completar um callback com um código que não é dela — é o CSRF clássico deste fluxo.
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(googleStateCookie, state, int(googleStateTTL.Seconds()), "/", "", h.shouldUseSecureCookie(c), true)

	c.Redirect(http.StatusTemporaryRedirect, h.google.AuthCodeURL(state))
}

// GoogleCallback fecha o fluxo e devolve o utilizador à aplicação.
//
// Erros vão por redirect com uma mensagem na query, e não como JSON: quem chega aqui vem de uma
// navegação do browser, e uma resposta JSON deixaria a pessoa numa página branca sem forma de
// voltar.
func (h *Handler) GoogleCallback(c *gin.Context) {
	if !h.google.Enabled() {
		h.redirectGoogleError(c, "login com Google não está configurado")
		return
	}

	expectedState, err := c.Cookie(googleStateCookie)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(googleStateCookie, "", -1, "/", "", h.shouldUseSecureCookie(c), true)

	if err != nil || expectedState == "" {
		h.redirectGoogleError(c, "a sessão de login expirou — tente novamente")
		return
	}
	// Comparação em tempo constante para o state também: é um valor comparado contra entrada
	// externa, e não há razão para o comparar de forma que revele informação.
	if !constantTimeEquals(expectedState, c.Query("state")) {
		h.redirectGoogleError(c, "pedido de login inválido — tente novamente")
		return
	}

	if errParam := c.Query("error"); errParam != "" {
		h.redirectGoogleError(c, "login com Google cancelado")
		return
	}

	code := c.Query("code")
	if code == "" {
		h.redirectGoogleError(c, "o Google não devolveu um código de autorização")
		return
	}

	// O utilizador não é usado aqui: quem chega do Google volta para o painel e é o /auth/me da
	// aplicação que carrega o perfil. O que interessa deste passo é a sessão.
	_, token, err := h.service.LoginWithGoogle(c.Request.Context(), h.google, code)
	if err != nil {
		h.redirectGoogleError(c, err.Error())
		return
	}

	h.setSessionCookie(c, token)
	c.Redirect(http.StatusTemporaryRedirect, h.appPublicURL+"/dashboard")
}

func (h *Handler) redirectGoogleError(c *gin.Context, message string) {
	c.Redirect(http.StatusTemporaryRedirect,
		h.appPublicURL+"/login?error="+url.QueryEscape(message))
}

// sessionFor emite uma sessão nova para o utilizador.
func (h *Handler) sessionFor(user *model.User) (string, error) {
	return jwt.GenerateToken(user.ID, user.Role, h.service.jwtSecret)
}
