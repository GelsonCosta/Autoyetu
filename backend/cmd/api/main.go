package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/handler"
	"github.com/gelsoncosta/autoyetu/internal/logger"
	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger" // Novo import necessário
)

func main() {
	cfg := config.Load()

	// Inicializa OpenTelemetry Tracing
	tp := tracing.Init()
	defer func() {
		if tp != nil {
			tracing.Shutdown(tp)
		}
	}()

	logger.Setup(logger.LogLevelInfo)
	log.Printf("Autoyetu API iniciando na porta %s", cfg.Port)

	// Configuração otimizada do GORM
	gormCfg := &gorm.Config{
		Logger:      gormLogger.Default.LogMode(gormLogger.Silent), // Desativa logs de SQL no terminal (essencial em prod)
		PrepareStmt: cfg.DBPrepareStmt,                             // Reutiliza prepared statements (boost massivo de performance)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), gormCfg)
	if err != nil {
		log.Fatalf("Falha ao conectar ao banco PostgreSQL: %v", err)
	}

	// Extrai o sql.DB genérico para configurar o pool de conexões
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Falha ao obter a instância sql.DB do GORM: %v", err)
	}

	// Aplica as configurações do pool de conexões
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)                                     // Máximo de conexões simultâneas abertas no banco
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)                                     // Máximo de conexões inativas mantidas vivas no pool
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.DBConnMaxLifetimeHrs) * time.Hour) // Renova conexões velhas para evitar resets do DB

	log.Printf("Pool do Postgres configurado: MaxOpen=%d, MaxIdle=%d, Lifetime=%dh",
		cfg.DBMaxOpenConns, cfg.DBMaxIdleConns, cfg.DBConnMaxLifetimeHrs)
	// AutoMigrate com os novos modelos de Workspace e Folder
	err = db.AutoMigrate(
		&model.User{},
		&model.Workspace{},
		&model.WorkspaceMember{},
		&model.Folder{},
		&model.Workflow{},
		&model.WorkflowVersion{},
		&model.Credential{},
		&model.OAuthApp{},
		&model.Execution{},
		&model.ExecutionLog{},
		&model.ScheduledWorkflow{},
		&model.NodeIOData{},
		&model.CustomNode{},
		&model.CustomNodeVersion{},
		&orchestrator.StepResult{},
	)
	if err != nil {
		log.Fatalf("Falha ao executar AutoMigrate: %v", err)
	}
	log.Println("Migrações de banco de dados concluídas com sucesso")

	dropOldConstraints(db)

	if err := encryption.Init(cfg.EncryptionKey); err != nil {
		log.Fatalf("Falha ao inicializar chave de encriptação: %v", err)
	}

	if err := redis.Init(cfg.RedisURL, cfg.RedisPoolSize); err != nil {
		log.Printf("Aviso: Redis indisponível. Durabilidade cross-processo desativada.")
	}

	// Inicializa o Sandbox QuickJS (necessário para testes/execuções síncronas do Node CODE via API)
	executors.InitCodeSandboxPool(sandbox.DefaultPoolConfig(cfg.SandboxPoolSize))
	defer executors.ShutdownCodeSandboxPool()

	wsHub := realtime.NewHub()
	go wsHub.Run()

	nodeRegistry := node_definition.NewNodeRegistry()
	node_definition.RegisterBuiltinNodes(nodeRegistry)

	// Sanitize any existing DB custom nodes that accidentally usurped built-in system node types (e.g., 'CODE') or lack NATIVE_ prefix
	var conflictingNodes []model.CustomNode
	if err := db.Where("(is_native = ? AND (type NOT LIKE 'NATIVE_%' OR descriptor->>'type' NOT LIKE 'NATIVE_%')) OR type IN (?) OR descriptor->>'type' IN (?)", true, []string{"CODE", "HTTP", "HTTP_REQUEST", "IF", "SWITCH", "GEMINI", "MANUAL_TRIGGER", "WEBHOOK"}, []string{"CODE", "HTTP", "HTTP_REQUEST", "IF", "SWITCH", "GEMINI", "MANUAL_TRIGGER", "WEBHOOK"}).Find(&conflictingNodes).Error; err == nil {
		for _, cn := range conflictingNodes {
			slug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(cn.Name, "_"))
			if slug == "" {
				slug = "NODE"
			}
			shortID := cn.ID
			if len(shortID) >= 8 {
				shortID = shortID[:8]
			}
			newType := fmt.Sprintf("NATIVE_%s_%s", slug, shortID)
			if !cn.IsNative {
				newType = fmt.Sprintf("CUSTOM_%s_%s", slug, shortID)
			}
			var descMap map[string]any
			if b, err := json.Marshal(cn.Descriptor); err == nil {
				_ = json.Unmarshal(b, &descMap)
				descMap["type"] = newType
				bNew, _ := json.Marshal(descMap)
				_ = json.Unmarshal(bNew, &cn.Descriptor)
			}
			db.Model(&model.CustomNode{}).Where("id = ?", cn.ID).Updates(map[string]any{
				"type":       newType,
				"descriptor": cn.Descriptor,
			})
			log.Printf("[Sanitize] Renomeado tipo do custom/native node '%s' (ID: %s) de '%s' para '%s' para liberar nó nativo.", cn.Name, cn.ID, cn.Type, newType)
		}
	}

	engine := orchestrator.NewEngine(db, cfg.MaxNodeRunsLogged, cfg.MaxNodeOutputsRetained)
	engine.SetCustomExecutorFactory(func(cnType model.CustomNodeType, config []byte) orchestrator.Executor {
		sType := strings.ToUpper(strings.TrimSpace(string(cnType)))
		sConfig := string(config)
		if sType == "CODE" || strings.Contains(sType, "CODE") || strings.Contains(sConfig, `"code"`) {
			return executors.NewCustomCodeExecutor(config)
		} else if sType == "EXPR" || strings.Contains(sType, "EXPR") {
			return executors.NewExprTransformExecutor(config)
		}
		return executors.NewCustomHTTPExecutor(config)
	})

	for nodeType, execFn := range nodeRegistry.AllExecutors() {
		engine.Register(nodeType, execFn)
	}

	// INICIA O LOGGER ASSÍNCRONO NA API TAMBÉM!
	// Necessário porque a API executa o motor diretamente para testes síncronos e webhooks
	engine.GetAsyncLogger().Start()
	defer engine.GetAsyncLogger().Stop()

	// WorkerPool agora recebe db, engine e wsHub para poder consumir do Redis e executar
	pool := orchestrator.NewWorkerPool(0, nil, nil, wsHub)

	sched := scheduler.NewScheduler(db, func(ctx context.Context, workflowID string) error {
		var wf model.Workflow
		if err := db.First(&wf, "id = ?", workflowID).Error; err != nil {
			return err
		}

		execution := model.Execution{
			ID:         uuid.New().String(),
			WorkflowID: workflowID,
			UserID:     wf.CreatedByUserID,
			Status:     "QUEUED",
			StartedAt:  time.Now(),
		}
		if err := db.Create(&execution).Error; err != nil {
			return err
		}

		if !pool.Submit(orchestrator.Job{
			ExecutionID: execution.ID,
			WorkflowID:  workflowID,
			UserID:      wf.CreatedByUserID,
			WorkspaceID: wf.WorkspaceID,
			IsFreshJob:  true,
		}) {
			return fmt.Errorf("fila cheia ou redis indisponível")
		}
		return nil
	})
	sched.Start()
	defer sched.Stop()

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
		} else {
			c.Header("Access-Control-Allow-Origin", "*")
		}

		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// Adicionado X-Workspace-ID aos headers permitidos
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Workspace-ID")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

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

	authHandler := handler.NewAuthHandler(db, cfg)
	userHandler := handler.NewUserHandler(db)
	workflowHandler := handler.NewWorkflowHandler(db, sched)
	credentialHandler := handler.NewCredentialHandler(db)
	executionHandler := handler.NewExecutionHandler(db, pool)
	executeHandler := handler.NewExecuteHandler(db, engine, pool, wsHub)
	scheduleHandler := handler.NewScheduleHandler(sched)
	logHandler := handler.NewLogHandler(db)
	metricsHandler := handler.NewMetricsHandler(db, pool)
	nodeTypesHandler := handler.NewNodeTypesHandler(nodeRegistry, db)
	suggestionsHandler := handler.NewTemplateSuggestionsHandler(db, nodeRegistry)
	customNodeHandler := handler.NewCustomNodeHandler(db, nodeRegistry, engine)
	oauthHandler := handler.NewOAuthHandler(db, wsHub)

	// Novos Handlers
	workspaceHandler := handler.NewWorkspaceHandler(db)
	folderHandler := handler.NewFolderHandler(db)

	r.POST("/api/auth/register", authHandler.Register)
	r.POST("/api/auth/login", authHandler.Login)
	r.POST("/api/auth/logout", authHandler.Logout)

	webhookHandler := handler.NewWebhookHandler(db, engine, pool, wsHub)
	r.Any("/api/webhooks/:workflowId", webhookHandler.Trigger)
	r.Any("/api/webhooks/:workflowId/:webhookPath", webhookHandler.Trigger)
	r.Any("/api/webhook-test/:workflowId", webhookHandler.TriggerTest)
	r.Any("/api/webhook-test/:workflowId/:webhookPath", webhookHandler.TriggerTest)

	r.GET("/api/ws", func(c *gin.Context) {
		wsHub.HandleWebSocket(c, cfg.JWTSecret)
	})

	r.GET("/api/template-suggestions", suggestionsHandler.GetSuggestions)
	r.GET("/api/oauth/callback", oauthHandler.Callback)

	// Grupo Autenticado COM Workspace Resolver
	auth := r.Group("/api")
	auth.Use(middleware.AuthRequired(cfg.JWTSecret))
	auth.Use(middleware.WorkspaceResolver(db))
	{
		auth.GET("/node-types", nodeTypesHandler.List)
		auth.GET("/node-types/:type", nodeTypesHandler.Get)
		auth.GET("/node-types/integrations", nodeTypesHandler.ListIntegrations)
		auth.GET("/node-types/integrations/:integrationId/groups", nodeTypesHandler.ListGroups)

		auth.GET("/auth/me", authHandler.Me)
		auth.GET("/auth/ws-token", authHandler.WsToken)
		adminUsers := auth.Group("/admin/users")
		adminUsers.Use(middleware.AdminRequired())
		{
			adminUsers.POST("", userHandler.Create)
			adminUsers.GET("", userHandler.List)
			adminUsers.GET("/:id", userHandler.Get)
			adminUsers.PUT("/:id", userHandler.Update)
			adminUsers.DELETE("/:id", userHandler.Delete)
		}

		// Rotas de Workspaces e Folders
		auth.GET("/workspaces", workspaceHandler.List)
		auth.POST("/workspaces", workspaceHandler.Create)
		auth.GET("/workspaces/:id/members", workspaceHandler.ListMembers)
		auth.POST("/workspaces/:id/invite", workspaceHandler.Invite)
		auth.PUT("/workspaces/:id/members/:userId", workspaceHandler.UpdateMemberRole)

		auth.GET("/folders", folderHandler.List)
		auth.POST("/folders", folderHandler.Create)
		auth.PUT("/folders/:id", folderHandler.Update)
		auth.DELETE("/folders/:id", folderHandler.Delete)

		auth.POST("/workflows", workflowHandler.Create)
		auth.GET("/workflows", workflowHandler.List)
		auth.GET("/workflows/:id", workflowHandler.Get)
		auth.PUT("/workflows/:id", workflowHandler.Update)
		auth.DELETE("/workflows/:id", workflowHandler.Delete)
		auth.POST("/workflows/:id/publish", workflowHandler.Publish)

		// NOVAS ROTAS DE VERSIONAMENTO
		auth.GET("/workflows/:id/versions", workflowHandler.ListVersions)
		auth.POST("/workflows/:id/versions/:versionId/restore", workflowHandler.RestoreVersion)

		execRateLimit := middleware.RateLimit(redis.Client, 100, time.Minute)

		auth.POST("/workflows/:id/execute", execRateLimit, executeHandler.Execute)
		auth.POST("/workflows/:id/schedule", scheduleHandler.CreateSchedule)
		auth.POST("/webhooks/:workflowId/test", execRateLimit, webhookHandler.TestTrigger)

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

		auth.GET("/executions", executionHandler.List)
		auth.GET("/executions/:id", executionHandler.Get)
		auth.GET("/executions/:id/logs", logHandler.GetExecutionLogs)
		auth.POST("/executions/:id/resume", executionHandler.Resume)
		auth.PATCH("/executions/:id/logs/:nodeId", logHandler.UpdateNodeName)

		auth.GET("/schedules", scheduleHandler.ListSchedules)
		auth.DELETE("/schedules/:id", scheduleHandler.DeleteSchedule)

		auth.GET("/metrics", metricsHandler.GetMetrics)
	}

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Erro ao iniciar servidor HTTP: %v", err)
	}
}

func dropOldConstraints(db *gorm.DB) {
	constraints := []struct {
		Table string
		Name  string
	}{
		{"workflows", "fk_executions_workflow"},
		{"nodes", "fk_nodes_workflow"},
		{"connections", "fk_connections_workflow"},
		{"credentials", "fk_credentials_user"},
		{"execution_logs", "fk_execution_logs_execution"},
		{"scheduled_workflows", "fk_scheduled_workflows_workflow"},
	}

	for _, c := range constraints {
		sql := fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT IF EXISTS %s", c.Table, c.Name)
		if err := db.Exec(sql).Error; err != nil {
			log.Printf("Aviso: não foi possível dropar constraint %s: %v", c.Name, err)
		} else {
			log.Printf("Constraint %s removida (será recriada com CASCADE)", c.Name)
		}
	}

	recreateConstraints := []struct {
		SQL string
	}{
		{`ALTER TABLE executions ADD CONSTRAINT fk_executions_workflow FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE`},
		{`ALTER TABLE execution_logs ADD CONSTRAINT fk_execution_logs_execution FOREIGN KEY (execution_id) REFERENCES executions(id) ON DELETE CASCADE`},
		{`ALTER TABLE nodes ADD CONSTRAINT fk_nodes_workflow FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE`},
		{`ALTER TABLE connections ADD CONSTRAINT fk_connections_workflow FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE`},
		{`ALTER TABLE credentials ADD CONSTRAINT fk_credentials_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE`},
		{`ALTER TABLE scheduled_workflows ADD CONSTRAINT fk_scheduled_workflows_workflow FOREIGN KEY (workflow_id) REFERENCES workflows(id) ON DELETE CASCADE`},
		{`ALTER TABLE nodes ADD CONSTRAINT fk_nodes_credential FOREIGN KEY (credential_id) REFERENCES credentials(id) ON DELETE SET NULL`},
	}

	for _, c := range recreateConstraints {
		if err := db.Exec(c.SQL).Error; err != nil {
			log.Printf("Aviso: constraint já existe ou erro: %v", err)
		}
	}

	log.Println("Constraints atualizadas com CASCADE")
}
