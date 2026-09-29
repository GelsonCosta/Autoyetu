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
}

func RegisterProtectedRoutes(protected *gin.RouterGroup, handler *Handler) {
	if protected == nil {
		return
	}
	protected.GET("/auth/me", handler.Me)
	// Não há /auth/ws-token. Havia, e devolvia um JWT novo com o mesmo acesso e a mesma validade de
	// 24h do login — ou seja, um endpoint que trocava o cookie de sessão por uma cópia portátil da
	// credencial. Isso anulava o HttpOnly: o cookie não é legível por JavaScript, mas qualquer XSS
	// podia pedir um token novo a este endpoint e levá-lo para fora. Com o SPA e a API na mesma
	// origem, o cookie autentica também o WebSocket, e o endpoint deixou de ter razão para existir.
	//
	// Se um dia for preciso um cliente noutra origem, a resposta não é ressuscitar este endpoint:
	// é um token de vida curta e âmbito restrito, que não sirva para chamar a API toda.
}

func RegisterRoutes(public *gin.RouterGroup, protected *gin.RouterGroup, handler *Handler) {
	RegisterPublicRoutes(public, handler)
	RegisterProtectedRoutes(protected, handler)
}
