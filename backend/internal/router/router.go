package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/handler"
	inngestInternal "github.com/gelsoncosta/autoyetu/internal/inngest"
	customMiddleware "github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/repository"
	"github.com/gelsoncosta/autoyetu/internal/service"
	"github.com/gelsoncosta/autoyetu/pkg/database"
	"github.com/inngest/inngestgo"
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
	workflowRepo := repository.NewWorkflowRepository(db.DB)
	
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	userSvc := service.NewUserService(userRepo)
	workflowSvc := service.NewWorkflowService(workflowRepo)
	
	authHdl := handler.NewAuthHandler(authSvc)
	userHdl := handler.NewUserHandler(userSvc)
	workflowHdl := handler.NewWorkflowHandler(workflowSvc)

	// Basic health check route
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	// Inngest endpoint
	r.Mount("/api/inngest", inngestInternal.Handler())

	// API routes group
	r.Route("/api/v1", func(r chi.Router) {
		
		// Inngest test trigger
		r.Get("/inngest/test", func(w http.ResponseWriter, r *http.Request) {
			_, err := inngestInternal.Client.Send(r.Context(), inngestgo.Event{
				Name: "test/hello.world",
				Data: map[string]any{
					"message": "Hello from Inngest Test Route!",
				},
			})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"success","message":"Event 'test/hello.world' sent to Inngest"}`))
		})

		// Public routes
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHdl.Register)
			r.Post("/login", authHdl.Login)
		})

		// Protected User routes (authenticated users can manage their workflows)
		r.Group(func(r chi.Router) {
			r.Use(customMiddleware.RequireAuth(cfg.JWTSecret))

			r.Route("/workflows", func(r chi.Router) {
				r.Post("/", workflowHdl.CreateWorkflow)
				r.Get("/", workflowHdl.ListWorkflows)
				r.Get("/{id}", workflowHdl.GetWorkflow)
				r.Put("/{id}", workflowHdl.UpdateWorkflow)
				r.Delete("/{id}", workflowHdl.DeleteWorkflow)
			})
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
