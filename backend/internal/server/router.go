package server

import (
	"net/http"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/app"
	"github.com/gelsoncosta/autoyetu/internal/handler"
	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/service"
	"github.com/gin-gonic/gin"
)

// SetupRouter initializes the Gin engine, global middlewares, and all domain routes
func SetupRouter(app *app.Components) *gin.Engine {
	r := gin.Default()

	// 1. CORS Middleware
	r.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
		} else {
			c.Header("Access-Control-Allow-Origin", "*")
		}

		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Workspace-ID")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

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

	// 3. Services & Handlers Initialization
	workflowService := service.NewWorkflowService(app.DB, app.Scheduler, app.NodeRegistry)
	webhookService := service.NewWebhookService(app.DB, app.Engine, app.WorkerPool, app.WsHub, app.NodeRegistry)

	authHandler := handler.NewAuthHandler(app.DB, app.Config)
	userHandler := handler.NewUserHandler(app.DB)
	workflowHandler := handler.NewWorkflowHandler(workflowService)
	credentialHandler := handler.NewCredentialHandler(app.DB)
	executionHandler := handler.NewExecutionHandler(app.DB, app.WorkerPool)
	executeHandler := handler.NewExecuteHandler(app.DB, app.Engine, app.WorkerPool, app.WsHub)
	scheduleHandler := handler.NewScheduleHandler(app.Scheduler)
	logHandler := handler.NewLogHandler(app.DB)
	metricsHandler := handler.NewMetricsHandler(app.DB, app.WorkerPool)
	nodeTypesHandler := handler.NewNodeTypesHandler(app.NodeRegistry, app.DB)
	suggestionsHandler := handler.NewTemplateSuggestionsHandler(app.DB, app.NodeRegistry)
	customNodeHandler := handler.NewCustomNodeHandler(app.DB, app.NodeRegistry, app.Engine)
	oauthHandler := handler.NewOAuthHandler(app.DB, app.WsHub)
	workspaceHandler := handler.NewWorkspaceHandler(app.DB)
	folderHandler := handler.NewFolderHandler(app.DB)
	webhookHandler := handler.NewWebhookHandler(webhookService, app.DB)
	binaryHandler := handler.NewBinaryHandler(app.DB)

	// 4. Public API Routes
	r.POST("/api/auth/register", authHandler.Register)
	r.POST("/api/auth/login", authHandler.Login)
	r.POST("/api/auth/logout", authHandler.Logout)

	r.Any("/api/webhooks/:workflowId", webhookHandler.Trigger)
	r.Any("/api/webhooks/:workflowId/:webhookPath", webhookHandler.Trigger)
	r.Any("/api/webhook-test/:workflowId", webhookHandler.TriggerTest)
	r.Any("/api/webhook-test/:workflowId/:webhookPath", webhookHandler.TriggerTest)

	r.GET("/api/ws", func(c *gin.Context) {
		app.WsHub.HandleWebSocket(c, app.Config.JWTSecret)
	})
	r.GET("/api/template-suggestions", suggestionsHandler.GetSuggestions)
	r.GET("/api/oauth/callback", oauthHandler.Callback)

	// 5. Authenticated API Routes
	auth := r.Group("/api")
	auth.Use(middleware.AuthRequired(app.Config.JWTSecret))
	auth.Use(middleware.WorkspaceResolver(app.DB))
	{
		// Node Catalog
		auth.GET("/node-types", nodeTypesHandler.List)
		auth.GET("/node-types/resources", nodeTypesHandler.GetResourceOptions)
		auth.GET("/node-types/:type", nodeTypesHandler.Get)
		auth.GET("/node-types/integrations", nodeTypesHandler.ListIntegrations)
		auth.GET("/node-types/integrations/:integrationId/groups", nodeTypesHandler.ListGroups)

		// Auth & User Profile
		auth.GET("/auth/me", authHandler.Me)
		auth.GET("/auth/ws-token", authHandler.WsToken)

		// Admin User Management
		adminUsers := auth.Group("/admin/users")
		adminUsers.Use(middleware.AdminRequired())
		{
			adminUsers.POST("", userHandler.Create)
			adminUsers.GET("", userHandler.List)
			adminUsers.GET("/:id", userHandler.Get)
			adminUsers.PUT("/:id", userHandler.Update)
			adminUsers.DELETE("/:id", userHandler.Delete)
		}

		// Workspaces & Folders
		auth.GET("/workspaces", workspaceHandler.List)
		auth.POST("/workspaces", workspaceHandler.Create)
		auth.GET("/workspaces/:id/members", workspaceHandler.ListMembers)
		auth.POST("/workspaces/:id/invite", workspaceHandler.Invite)
		auth.PUT("/workspaces/:id/members/:userId", workspaceHandler.UpdateMemberRole)

		auth.GET("/folders", folderHandler.List)
		auth.POST("/folders", folderHandler.Create)
		auth.PUT("/folders/:id", folderHandler.Update)
		auth.DELETE("/folders/:id", folderHandler.Delete)

		// Workflows
		auth.POST("/workflows", workflowHandler.Create)
		auth.GET("/workflows", workflowHandler.List)
		auth.GET("/workflows/:id", workflowHandler.Get)
		auth.PUT("/workflows/:id", workflowHandler.Update)
		auth.DELETE("/workflows/:id", workflowHandler.Delete)
		auth.POST("/workflows/:id/publish", workflowHandler.Publish)
		auth.GET("/workflows/:id/versions", workflowHandler.ListVersions)
		auth.POST("/workflows/:id/versions/:versionId/restore", workflowHandler.RestoreVersion)

		// Execution & Testing
		execRateLimit := middleware.RateLimit(redis.Client, 100, time.Minute)
		auth.POST("/workflows/:id/execute", execRateLimit, executeHandler.Execute)
		auth.POST("/workflows/:id/schedule", scheduleHandler.CreateSchedule)
		auth.POST("/webhooks/:workflowId/test", execRateLimit, webhookHandler.TestTrigger)

		// Credentials & OAuth Apps
		auth.POST("/credentials", credentialHandler.Create)
		auth.GET("/credentials", credentialHandler.List)
		auth.GET("/credentials/:id", credentialHandler.Get)
		auth.PUT("/credentials/:id", credentialHandler.Update)
		auth.DELETE("/credentials/:id", credentialHandler.Delete)
		auth.POST("/credentials/:id/restore", credentialHandler.Restore)

		auth.POST("/oauth-apps", oauthHandler.RegisterApp)
		auth.GET("/oauth-apps", oauthHandler.ListApps)
		auth.GET("/oauth-apps/:appId/connect", oauthHandler.Connect)
		auth.PUT("/oauth-apps/:appId", oauthHandler.UpdateApp)
		auth.DELETE("/oauth-apps/:appId", oauthHandler.DeleteApp)

		// Custom & Native Nodes
		auth.POST("/custom-nodes", customNodeHandler.Create)
		auth.GET("/custom-nodes", customNodeHandler.List)
		auth.GET("/custom-nodes/export", customNodeHandler.Export)
		auth.POST("/custom-nodes/import", customNodeHandler.Import)
		auth.GET("/custom-nodes/by-type/:type/published-versions", customNodeHandler.GetPublishedVersionDescriptors)
		auth.GET("/custom-nodes/:id", customNodeHandler.Get)
		auth.PUT("/custom-nodes/:id", customNodeHandler.Update)
		auth.DELETE("/custom-nodes/:id", customNodeHandler.Delete)
		auth.GET("/custom-nodes/:id/versions", customNodeHandler.ListVersions)
		auth.POST("/custom-nodes/:id/publish", customNodeHandler.PublishVersion)
		auth.POST("/custom-nodes/:id/versions/:version/restore", customNodeHandler.RestoreVersion)
		auth.POST("/custom-nodes/:id/versions/:version/publish", customNodeHandler.SetPublishedVersion)

		// Executions & Logs
		auth.GET("/executions", executionHandler.List)
		auth.GET("/executions/:id", executionHandler.Get)
		auth.GET("/executions/:id/logs", logHandler.GetExecutionLogs)
		auth.GET("/executions/:id/binary/:fileId", binaryHandler.DownloadBinary)
		auth.POST("/executions/:id/resume", executionHandler.Resume)
		auth.PATCH("/executions/:id/logs/:nodeId", logHandler.UpdateNodeName)

		// Schedules & Metrics
		auth.GET("/schedules", scheduleHandler.ListSchedules)
		auth.DELETE("/schedules/:id", scheduleHandler.DeleteSchedule)
		auth.GET("/metrics", metricsHandler.GetMetrics)
	}

	return r
}
