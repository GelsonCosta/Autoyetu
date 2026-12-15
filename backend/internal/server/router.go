package server

import (
	"log"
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
	"github.com/gelsoncosta/autoyetu/pkg/mailer"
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
	spaStyleHref := encontrarEstiloSPA(app.Config.SPADir)
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "home.html", gin.H{
			"StyleHref": spaStyleHref,
		})
	})

	// Verificação de saúde. Existe para o empacotamento: é o que permite a um
	// orquestrador de contentores saber se o serviço está pronto, e é o que a
	// documentação de instalação manda consultar para confirmar que arrancou.
	//
	// Não consulta a base de dados nem a cache de propósito: serve para dizer
	// que o processo está vivo e a atender, e não para repetir o que já se vê
	// nos registos quando alguma dependência falta.
	r.Match([]string{"GET", "HEAD"}, "/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"estado": "ok"})
	})
	// O cliente web é servido a partir de SPA_DIR quando essa pasta existe, o
	// que é o caso de qualquer instalação. Sem ela, mantém-se o
	// encaminhamento para o servidor de desenvolvimento do cliente, que é o que
	// se quer durante o desenvolvimento: aí o cliente é servido pelo Vite, com
	// recarregamento a quente, e não a partir de uma compilação estática.
	if !registarClienteWeb(r, app.Config.SPADir) {
		if app.Config.IsProduction() {
			log.Printf("AVISO: SPA_DIR não está configurado e o ambiente é de produção. O cliente web não será servido.")
		}
		r.GET("/app", func(c *gin.Context) {
			c.Redirect(http.StatusTemporaryRedirect, "http://localhost:3000/app/")
		})
		r.GET("/app/*filepath", func(c *gin.Context) {
			c.Redirect(http.StatusTemporaryRedirect, "http://localhost:3000"+c.Request.RequestURI)
		})
	}

	// 3. Instantiate Feature Services
	authService := auth.NewService(app.DB, app.Config.JWTSecret, app.Config.AppPublicURL, mailer.Config{
		Host:     app.Config.SMTPHost,
		Port:     app.Config.SMTPPort,
		User:     app.Config.SMTPUser,
		Password: app.Config.SMTPPassword,
		From:     app.Config.SMTPFrom,
		FromName: app.Config.SMTPFromName,
		TLS:      app.Config.SMTPTLS,
	}, auth.Policy{
		AllowPublicRegistration:  app.Config.AllowPublicRegistration,
		RequireEmailVerification: app.Config.RequireEmailVerification,
	})
	userService := user.NewService(app.DB)
	workspaceService := workspace.NewService(app.DB)
	folderService := folder.NewService(app.DB)
	workflowService := workflow.NewService(app.DB, app.Scheduler, app.NodeRegistry)
	executionService := execution.NewService(app.DB, app.WorkerPool, app.Engine)
	webhookService := webhook.NewService(app.DB, app.Engine, app.WorkerPool, app.WsHub, app.NodeRegistry)
	scheduleService := schedule.NewService(app.Scheduler, app.DB)
	credentialService := credential.NewService(app.DB)
	oauthAppService := oauth_app.NewService(app.DB, app.WsHub)
	customNodeService := custom_node.NewService(app.DB, app.NodeRegistry, app.Engine)
	nodeCatalogService := node_catalog.NewService(app.NodeRegistry, app.DB)
	metricsService := metrics.NewService(app.DB, app.WorkerPool)
	aiAssistantService := ai_assistant.NewService(app.DB)
	nodeAssistantService := node_assistant.NewService(app.DB)

	// 4. Instantiate Feature Handlers
	//
	// O login com Google monta-se a partir do ambiente e devolve nil quando não está configurado —
	// nesse caso o botão não é oferecido, em vez de levar a um erro.
	//
	// `AllowGoogleLogin` é um portão separado das credenciais, e existe para uma instalação
	// organizacional poder desligar o Google sem apagar GOOGLE_CLIENT_ID/SECRET/REDIRECT_URL.
	//
	// Não montar o cliente é o único sítio onde isto precisa de ser dito: daqui para a frente o
	// Enabled() é falso, o /auth/config responde google_enabled=false, o SPA esconde o botão, e o
	// /auth/google/start devolve 503 em vez de abrir um fluxo a meio.
	var googleAuth *auth.GoogleAuth
	if app.Config.AllowGoogleLogin {
		googleAuth = auth.NewGoogleAuth(
			app.Config.GoogleClientID,
			app.Config.GoogleClientSecret,
			app.Config.GoogleRedirectURL,
		)
	}
	authHandler := auth.NewHandler(authService, googleAuth, app.Config.IsProduction(), app.Config.AppPublicURL)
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
	protectedApi.Use(middleware.AuthRequired(app.Config.JWTSecret, app.DB))
	protectedApi.Use(middleware.WorkspaceResolver(app.DB))

	// verifiedApi é o portão do painel: além de sessão válida, exige conta confirmada. As rotas de
	// /auth ficam de fora porque quem ainda não confirmou o email tem de conseguir ver o estado,
	// pedir outro link e definir uma senha — se estivessem aqui, ficava trancado sem saída.
	//
	// O portão só existe quando a instalação o exige. Numa instalação autohospedada, onde as contas
	// são criadas por um administrador, exigi-lo faria o acesso depender da entrega de email — e
	// sem SMTP configurava-se um sistema onde ninguém entra.
	verifiedApi := protectedApi
	if app.Config.RequireEmailVerification {
		verifiedApi = protectedApi.Group("", middleware.RequireVerified(app.DB))
	}

	{
		auth.RegisterProtectedRoutes(protectedApi, authHandler)
		user.RegisterRoutes(verifiedApi, userHandler)
		workspace.RegisterRoutes(verifiedApi, workspaceHandler)
		folder.RegisterRoutes(verifiedApi, folderHandler)
		workflow.RegisterRoutes(verifiedApi, workflowHandler)
		execution.RegisterRoutes(verifiedApi, executionHandler, app.Config.ExecuteRateLimit)
		webhook.RegisterProtectedRoutes(verifiedApi, webhookHandler, app.Config.ExecuteRateLimit)
		schedule.RegisterRoutes(verifiedApi, scheduleHandler)
		credential.RegisterRoutes(verifiedApi, credentialHandler)
		oauth_app.RegisterProtectedRoutes(verifiedApi, oauthAppHandler)
		custom_node.RegisterRoutes(verifiedApi, customNodeHandler)
		node_catalog.RegisterRoutes(verifiedApi, nodeCatalogHandler)
		metrics.RegisterRoutes(verifiedApi, metricsHandler)
		ai_assistant.RegisterRoutes(verifiedApi, aiAssistantHandler)
		node_assistant.RegisterRoutes(verifiedApi, nodeAssistantHandler)
	}

	return r
}
