package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service

	// secureCookies liga o atributo Secure ao cookie de sessão. Fica a falso em desenvolvimento
	// (que corre em HTTP simples) e a verdadeiro em produção, onde um cookie sem Secure viaja em
	// claro em qualquer salto de rede.
	secureCookies bool
}

func NewHandler(service *Service, secureCookies bool) *Handler {
	return &Handler{service: service, secureCookies: secureCookies}
}

// setSessionCookie escreve o cookie de sessão com os atributos que o protegem.
//
// O HttpOnly já lá estava; faltavam os outros dois. Sem SameSite, o browser decide por conta
// própria e pode acabar por enviar o cookie em pedidos vindos de outros sites (CSRF). Com Lax, o
// cookie acompanha a navegação normal mas não um pedido disparado por um site terceiro.
func (h *Handler) setSessionCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("token", token, 3600*24, "/", "", h.secureCookies, true)
}

// clearSessionCookie apaga o cookie com os mesmos atributos com que foi escrito — um cookie
// removido com atributos diferentes pode não corresponder ao que está guardado.
func (h *Handler) clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("token", "", -1, "/", "", h.secureCookies, true)
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, token, err := h.service.Register(RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if err.Error() == "email já existe" {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.setSessionCookie(c, token)
	// O token vai no cookie, e só no cookie. Devolvê-lo também no corpo dava ao cliente uma cópia
	// que ele acabava por guardar em sítios legíveis por JavaScript — e era por aí que o HttpOnly
	// deixava de valer de alguma coisa.
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, token, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	h.setSessionCookie(c, token)
	// Ver a nota no Register: a sessão vive no cookie, não numa cópia que o cliente guarde.
	c.JSON(http.StatusOK, gin.H{"user": user})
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

	c.JSON(http.StatusOK, gin.H{
		"user":  user,
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
		"role":  user.Role,
	})
}

func (h *Handler) Logout(c *gin.Context) {
	h.clearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{"message": "sessão terminada"})
}
