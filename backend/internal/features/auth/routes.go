package auth

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/redis"
)

func RegisterPublicRoutes(public *gin.RouterGroup, handler *Handler) {
	if public == nil {
		return
	}

	// O login é o alvo natural de força bruta, e o registo serve para criar contas em série. Sem
	// limite, a única coisa a travar uma lista de palavras-passe é a latência de cada pedido.
	public.POST("/auth/register",
		middleware.AuthRateLimit(redis.Client, "register", 5, time.Hour),
		handler.Register,
	)
	public.POST("/auth/login",
		middleware.AuthRateLimit(redis.Client, "login", 10, time.Minute),
		handler.Login,
	)
	public.POST("/auth/logout", handler.Logout)

	// O que esta instalação oferece: se o registo está aberto, se há Google, se é preciso
	// confirmar o email. Público porque quem ainda não entrou é exactamente quem precisa de saber.
	public.GET("/auth/config", handler.Config)

	// Recuperação de senha. O limite no pedido é o que trava o uso do formulário como bombardeamento
	// de emails contra um endereço que não é de quem pede; o do reset é para o caso de alguém andar
	// a tentar tokens, ainda que 256 bits aleatórios não se adivinhem.
	public.POST("/auth/forgot-password",
		middleware.AuthRateLimit(redis.Client, "forgot-password", 5, time.Hour),
		handler.ForgotPassword,
	)
	public.POST("/auth/reset-password",
		middleware.AuthRateLimit(redis.Client, "reset-password", 10, time.Hour),
		handler.ResetPassword,
	)

	// O Google tem o seu próprio limite: o state impede o CSRF, mas nada impede alguém de começar
	// milhares de fluxos só para gastar recursos.
	public.GET("/auth/google/start",
		middleware.AuthRateLimit(redis.Client, "google-start", 20, time.Minute),
		handler.GoogleStart,
	)
	public.GET("/auth/google/callback", handler.GoogleCallback)
}

// RegisterProtectedRoutes serve dois públicos diferentes de propósito.
//
// Estas rotas ficam no grupo autenticado mas FORA do portão de conta confirmada: quem se registou e
// ainda não clicou no link tem de conseguir ver o seu estado, pedir outro email e definir uma
// senha. Se estivessem atrás do portão, um utilizador por verificar ficava trancado sem forma de
// resolver a situação — precisamente o problema que o portão cria.
func RegisterProtectedRoutes(protected *gin.RouterGroup, handler *Handler) {
	if protected == nil {
		return
	}

	protected.GET("/auth/me", handler.Me)

	protected.POST("/auth/verify-email",
		middleware.AuthRateLimit(redis.Client, "verify-email", 20, time.Minute),
		handler.VerifyEmail,
	)
	protected.POST("/auth/resend-verification",
		middleware.AuthRateLimit(redis.Client, "resend-verification", 3, time.Hour),
		handler.ResendVerification,
	)

	protected.PUT("/auth/password", handler.ChangePassword)
	protected.POST("/auth/logout-all", handler.LogoutAll)

	protected.PUT("/auth/profile", handler.UpdateProfile)
	protected.POST("/auth/avatar", handler.SetAvatar)
	protected.DELETE("/auth/avatar", handler.ClearAvatar)

	// A foto é servida por id porque o menu e a tabela de utilizadores mostram fotos de outras
	// pessoas, não só a própria.
	protected.GET("/users/:id/avatar", handler.Avatar)
}

func RegisterRoutes(public *gin.RouterGroup, protected *gin.RouterGroup, handler *Handler) {
	RegisterPublicRoutes(public, handler)
	RegisterProtectedRoutes(protected, handler)
}
