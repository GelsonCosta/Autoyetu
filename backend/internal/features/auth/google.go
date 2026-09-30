package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

// Endpoints do Google. Escritos à mão em vez de trazer `google.golang.org/api`, que são dezenas de
// megabytes de cliente gerado para dois URLs e uma chamada JSON.
const (
	googleAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenURL    = "https://oauth2.googleapis.com/token"
	googleUserInfoURL = "https://www.googleapis.com/oauth2/v3/userinfo"

	// O state vive num cookie de vida curta entre o redireccionamento e a volta.
	googleStateCookie = "oauth_state"
	googleStateTTL    = 5 * time.Minute
)

// GoogleUser é o que interessa do userinfo do Google.
type GoogleUser struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

// GoogleAuth encapsula o cliente OAuth da plataforma. Distinto do pkg/oauthmanager, que serve as
// credenciais por-workspace dos nós de workflow: aqui o cliente é da plataforma e vem do ambiente.
type GoogleAuth struct {
	config *oauth2.Config
}

// NewGoogleAuth monta o cliente. Devolve nil quando não está configurado, e nesse caso o botão do
// Google simplesmente não é oferecido — melhor do que um botão que leva a um erro.
func NewGoogleAuth(clientID, clientSecret, redirectURL string) *GoogleAuth {
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(clientSecret) == "" || strings.TrimSpace(redirectURL) == "" {
		return nil
	}

	return &GoogleAuth{
		config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  googleAuthURL,
				TokenURL: googleTokenURL,
			},
		},
	}
}

// Enabled diz se o login com Google está disponível.
func (g *GoogleAuth) Enabled() bool {
	return g != nil && g.config != nil
}

// NewState gera o valor anti-CSRF que acompanha o pedido.
//
// O fluxo OAuth que já existe no projecto não valida o state contra nada guardado — não há nonce
// nem PKCE. Aqui o state é aleatório e é conferido na volta: sem isso, um atacante pode forçar a
// vítima a completar um callback com um código que não é dela.
func NewState() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("falha ao gerar o state do OAuth: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// AuthCodeURL é para onde se manda o browser.
func (g *GoogleAuth) AuthCodeURL(state string) string {
	return g.config.AuthCodeURL(state, oauth2.AccessTypeOnline, oauth2.SetAuthURLParam("prompt", "select_account"))
}

// Exchange troca o código pelo token.
func (g *GoogleAuth) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	token, err := g.config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("falha ao trocar o código do Google: %w", err)
	}
	return token, nil
}

// FetchUserInfo lê o perfil da conta que acabou de se autenticar.
func (g *GoogleAuth) FetchUserInfo(ctx context.Context, token *oauth2.Token) (*GoogleUser, error) {
	client := g.config.Client(ctx, token)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleUserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao preparar o pedido ao Google: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao contactar o Google: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("o Google respondeu %d ao pedido de perfil", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("falha ao ler a resposta do Google: %w", err)
	}

	var user GoogleUser
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, fmt.Errorf("resposta do Google em formato inesperado: %w", err)
	}
	if user.Sub == "" || user.Email == "" {
		return nil, errors.New("o Google não devolveu identificação suficiente")
	}

	return &user, nil
}

// LoginWithGoogle encontra, liga ou cria a conta correspondente e emite a sessão.
//
// A decisão que importa é o que fazer quando já existe uma conta com aquele email:
//
//   - verificada → liga. O Google confirma que o endereço é de quem está a entrar, portanto provar
//     isso é pelo menos tão forte como o link que nós enviaríamos.
//   - por verificar → recusa. É esta a regra que impede o sequestro: sem ela, alguém registava o
//     email da vítima, não confirmava nada, e ficava com a conta no momento em que a vítima
//     entrasse pelo Google.
func (s *Service) LoginWithGoogle(ctx context.Context, g *GoogleAuth, code string) (*model.User, string, error) {
	token, err := g.Exchange(ctx, code)
	if err != nil {
		return nil, "", err
	}

	info, err := g.FetchUserInfo(ctx, token)
	if err != nil {
		return nil, "", err
	}

	if !info.EmailVerified {
		return nil, "", errors.New("o Google não confirma este endereço de email")
	}

	email := strings.ToLower(strings.TrimSpace(info.Email))

	// 1. Conta já ligada ao Google.
	var user model.User
	if err := s.db.Where("google_id = ?", info.Sub).First(&user).Error; err == nil {
		s.refreshGoogleProfile(&user, info)
		return s.issueSession(&user)
	}

	// 2. Conta com o mesmo email.
	err = s.db.Where("email = ?", email).First(&user).Error
	switch {
	case err == nil:
		if !user.EmailVerified {
			return nil, "", ErrGoogleEmailUnverified
		}
		googleID := info.Sub
		if err := s.db.Model(&user).Update("google_id", googleID).Error; err != nil {
			return nil, "", fmt.Errorf("falha ao ligar a conta Google: %w", err)
		}
		user.GoogleID = &googleID
		s.refreshGoogleProfile(&user, info)
		return s.issueSession(&user)

	case errors.Is(err, gorm.ErrRecordNotFound):
		// 3. Conta nova — só se a instalação aceitar contas novas.
		//
		// Este é o par do registo público: sem esta guarda, desligar o registo e deixar o Google
		// ligado continuava a deixar entrar qualquer pessoa com uma conta Google, que é
		// exactamente o que o interruptor existe para impedir.
		if !s.policy.AllowPublicRegistration {
			return nil, "", ErrGoogleWouldCreateAccount
		}

		googleID := info.Sub
		created := model.User{
			Name:          displayName(info),
			Email:         email,
			PasswordHash:  "", // só-Google: o login detecta o vazio e diz para usar o botão
			Role:          "user",
			EmailVerified: true, // o Google já confirmou o endereço
			GoogleID:      &googleID,
			AvatarURL:     info.Picture,
		}
		if err := s.db.Create(&created).Error; err != nil {
			return nil, "", fmt.Errorf("falha ao criar a conta: %w", err)
		}
		return s.issueSession(&created)

	default:
		return nil, "", fmt.Errorf("falha ao procurar a conta: %w", err)
	}
}

// refreshGoogleProfile actualiza o que o Google manda e pode ter mudado. Não toca no avatar
// carregado pelo utilizador — esse ganha.
func (s *Service) refreshGoogleProfile(user *model.User, info *GoogleUser) {
	updates := map[string]any{}
	if info.Picture != "" && user.AvatarURL != info.Picture {
		updates["avatar_url"] = info.Picture
		user.AvatarURL = info.Picture
	}
	if len(updates) > 0 {
		_ = s.db.Model(user).Updates(updates).Error
	}
}

func (s *Service) issueSession(user *model.User) (*model.User, string, error) {
	token, err := jwt.GenerateToken(user.ID, user.Role, s.jwtSecret)
	if err != nil {
		return nil, "", fmt.Errorf("erro ao gerar token JWT: %w", err)
	}
	return user, token, nil
}

func displayName(info *GoogleUser) string {
	if name := strings.TrimSpace(info.Name); name != "" {
		return name
	}
	// sem nome no perfil, o que resta do email é melhor do que uma conta sem nome
	if i := strings.IndexByte(info.Email, '@'); i > 0 {
		return info.Email[:i]
	}
	return "Utilizador"
}
