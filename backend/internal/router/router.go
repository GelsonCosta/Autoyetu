package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/handler"
	customMiddleware "github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/repository"
	"github.com/gelsoncosta/autoyetu/internal/service"
	"github.com/gelsoncosta/autoyetu/pkg/database"
)

// Setup creates and configures the chi router.
func Setup(db *database.DB, cfg *config.Config) *chi.Mux {
	r := chi.NewRouter()

	// Middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Dependency Injection Setup
	userRepo := repository.NewUserRepository(db.DB)
	
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	userSvc := service.NewUserService(userRepo)
	
	authHdl := handler.NewAuthHandler(authSvc)
	userHdl := handler.NewUserHandler(userSvc)

	// Basic health check route
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	// API routes group
	r.Route("/api/v1", func(r chi.Router) {
		
		// Public routes
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHdl.Register)
			r.Post("/login", authHdl.Login)
		})

		// Protected Admin routes
		r.Group(func(r chi.Router) {
			r.Use(customMiddleware.RequireAuth(cfg.JWTSecret))
			r.Use(customMiddleware.RequireRole("admin"))

			r.Route("/users", func(r chi.Router) {
				r.Get("/", userHdl.ListUsers)
				r.Delete("/{id}", userHdl.DeleteUser)
			})
		})
	})

	return r
}
