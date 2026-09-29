package server

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/app"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant"
	"github.com/gelsoncosta/autoyetu/internal/features/auth"
	"github.com/gelsoncosta/autoyetu/internal/features/credential"
	"github.com/gelsoncosta/autoyetu/internal/features/custom_node"
	"github.com/gelsoncosta/autoyetu/internal/features/execution"
	"github.com/gelsoncosta/autoyetu/internal/features/folder"
	"github.com/gelsoncosta/autoyetu/internal/features/metrics"
	"github.com/gelsoncosta/autoyetu/internal/features/node_assistant"
	"github.com/gelsoncosta/autoyetu/internal/features/node_catalog"
	"github.com/gelsoncosta/autoyetu/internal/features/oauth_app"
	"github.com/gelsoncosta/autoyetu/internal/features/schedule"
	"github.com/gelsoncosta/autoyetu/internal/features/user"
	"github.com/gelsoncosta/autoyetu/internal/features/webhook"
	"github.com/gelsoncosta/autoyetu/internal/features/workflow"
	"github.com/gelsoncosta/autoyetu/internal/features/workspace"
	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gin-gonic/gin"
)

// SetupRouter initializes the Gin engine, global middlewares, and all domain feature routes
func SetupRouter(app *app.Components) *gin.Engine {
	r := gin.Default()

	// 1. Global CORS Middleware — só as origens configuradas podem chamar a API a partir de um
	// browser. Ver middleware.CORS para o que estava errado antes.
	r.Use(middleware.CORS(app.Config.CORSAllowedOrigins))

	// 1.1 Cabeçalhos de segurança. Antes do CORS não, depois sim: ambos escrevem no cabeçalho da
	// resposta e não competem, mas a ordem fica legível — primeiro quem decide se a origem é
	// aceite, depois o que se diz ao browser sobre o que pode fazer.
	r.Use(middleware.SecurityHeaders(app.Config.IsProduction()))

	// 2. HTML Templates / Home Redirects
	r.LoadHTMLGlob("templates/*.html")
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "home.html", gin.H{})
	})
	r.GET("/app", func(c *gin.Context) {
		c.Redirect(http.StatusTemporaryRedirect, "http://localhost:3000/app/")
	})
	r.GET("/app/*filepath", func(c *gin.Context) {
		c.Redirect(http.StatusTemporaryRedirect, "http://localhost:3000"+c.Request.RequestURI)
	})

	// 3. Instantiate Feature Services
	authService := auth.NewService(app.DB, app.Config.JWTSecret)
	userService := user.NewService(app.DB)
	workspaceService := workspace.NewService(app.DB)
	folderService := folder.NewService(app.DB)
	workflowService := workflow.NewService(app.DB, app.Scheduler, app.NodeRegistry)
	executionService := execution.NewService(app.DB, app.WorkerPool, app.Engine)
	webhookService := webhook.NewService(app.DB, app.Engine, app.WorkerPool, app.WsHub, app.NodeRegistry)
	scheduleService := schedule.NewService(app.Scheduler)
	credentialService := credential.NewService(app.DB)
	oauthAppService := oauth_app.NewService(app.DB, app.WsHub)
	customNodeService := custom_node.NewService(app.DB, app.NodeRegistry, app.Engine)
	nodeCatalogService := node_catalog.NewService(app.NodeRegistry, app.DB)
	metricsService := metrics.NewService(app.DB, app.WorkerPool)
	aiAssistantService := ai_assistant.NewService(app.DB)
	nodeAssistantService := node_assistant.NewService(app.DB)

	// 4. Instantiate Feature Handlers
	authHandler := auth.NewHandler(authService, app.Config.IsProduction())
	userHandler := user.NewHandler(userService)
	workspaceHandler := workspace.NewHandler(workspaceService)
	folderHandler := folder.NewHandler(folderService)
	workflowHandler := workflow.NewHandler(workflowService)
	executionHandler := execution.NewHandler(executionService, app.DB, app.Engine, app.WorkerPool, app.WsHub)
	webhookHandler := webhook.NewHandler(webhookService, app.DB)
	scheduleHandler := schedule.NewHandler(scheduleService)
	credentialHandler := credential.NewHandler(credentialService)
	oauthAppHandler := oauth_app.NewHandler(oauthAppService)
	customNodeHandler := custom_node.NewHandler(customNodeService, app.DB, app.NodeRegistry)
	nodeCatalogHandler := node_catalog.NewHandler(nodeCatalogService, app.NodeRegistry)
	metricsHandler := metrics.NewHandler(metricsService)
	aiAssistantHandler := ai_assistant.NewHandler(aiAssistantService)
	nodeAssistantHandler := node_assistant.NewHandler(nodeAssistantService)

	// 5. Public Routes
	publicApi := r.Group("/api")
	{
		auth.RegisterPublicRoutes(publicApi, authHandler)
		webhook.RegisterPublicRoutes(publicApi, webhookHandler)
		oauth_app.RegisterPublicRoutes(publicApi, oauthAppHandler)

		// WebSocket connection
		publicApi.GET("/ws", func(c *gin.Context) {
			app.WsHub.HandleWebSocket(c, app.Config.JWTSecret)
		})
	}

	// 6. Authenticated Routes
	protectedApi := r.Group("/api")
	protectedApi.Use(middleware.AuthRequired(app.Config.JWTSecret))
	protectedApi.Use(middleware.WorkspaceResolver(app.DB))
	{
		auth.RegisterProtectedRoutes(protectedApi, authHandler)
		user.RegisterRoutes(protectedApi, userHandler)
		workspace.RegisterRoutes(protectedApi, workspaceHandler)
		folder.RegisterRoutes(protectedApi, folderHandler)
		workflow.RegisterRoutes(protectedApi, workflowHandler)
		execution.RegisterRoutes(protectedApi, executionHandler)
		webhook.RegisterProtectedRoutes(protectedApi, webhookHandler)
		schedule.RegisterRoutes(protectedApi, scheduleHandler)
		credential.RegisterRoutes(protectedApi, credentialHandler)
		oauth_app.RegisterProtectedRoutes(protectedApi, oauthAppHandler)
		custom_node.RegisterRoutes(protectedApi, customNodeHandler)
		node_catalog.RegisterRoutes(protectedApi, nodeCatalogHandler)
		metrics.RegisterRoutes(protectedApi, metricsHandler)
		ai_assistant.RegisterRoutes(protectedApi, aiAssistantHandler)
		node_assistant.RegisterRoutes(protectedApi, nodeAssistantHandler)
	}

	return r
}
