# Merged Backend Files

Total files: 102

---

## `backend/cmd/api/main.go`

```go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	json "github.com/goccy/go-json"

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

	var customNodes []model.CustomNode
	if err := db.Find(&customNodes).Error; err == nil {
		for _, cn := range customNodes {
			var desc node_definition.NodeDescriptor
			b, _ := json.Marshal(cn.Descriptor)
			_ = json.Unmarshal(b, &desc)

			bConfig, _ := json.Marshal(cn.ExecutionConfig)
			var exec orchestrator.Executor
			if cn.Type == model.CustomNodeExpr {
				exec = executors.NewExprTransformExecutor(bConfig)
			} else {
				exec = executors.NewCustomHTTPExecutor(bConfig)
			}
			nodeRegistry.RegisterCustom(desc, exec)
		}
	}
	engine := orchestrator.NewEngine(db, cfg.EngineWorkerPoolSize, cfg.MaxNodeRunsLogged)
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
	nodeTypesHandler := handler.NewNodeTypesHandler(nodeRegistry)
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
	r.POST("/api/webhooks/:workflowId", webhookHandler.Trigger)

	r.GET("/api/ws", func(c *gin.Context) {
		wsHub.HandleWebSocket(c, cfg.JWTSecret)
	})

	r.GET("/api/node-types", nodeTypesHandler.List)
	r.GET("/api/template-suggestions", suggestionsHandler.GetSuggestions)
	r.GET("/api/node-types/:type", nodeTypesHandler.Get)
	r.GET("/api/node-types/integrations", nodeTypesHandler.ListIntegrations)
	r.GET("/api/node-types/integrations/:integrationId/groups", nodeTypesHandler.ListGroups)

	r.GET("/api/oauth/callback", oauthHandler.Callback)

	// Grupo Autenticado COM Workspace Resolver
	auth := r.Group("/api")
	auth.Use(middleware.AuthRequired(cfg.JWTSecret))
	auth.Use(middleware.WorkspaceResolver(db))
	{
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
```

---

## `backend/cmd/seed/main.go`

```go
package main

import (
	"fmt"
	"log"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/password"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	log.Printf("Conectando ao banco de dados para execução do seed em: %s", cfg.DatabaseURL)

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
	}

	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("Erro ao executar AutoMigrate de Utilizadores: %v", err)
	}

	// 1. Criar Utilizador Administrador
	adminEmail := "admin@autoyetu.com"
	adminPass := "admin123"
	adminHash, err := password.Hash(adminPass)
	if err != nil {
		log.Fatalf("Erro ao gerar hash de senha do admin: %v", err)
	}

	adminUser := model.User{
		Name:         "Administrador do Sistema",
		Email:        adminEmail,
		PasswordHash: adminHash,
		Role:         "admin",
	}

	var existingAdmin model.User
	if err := db.Where("email = ?", adminEmail).First(&existingAdmin).Error; err == gorm.ErrRecordNotFound {
		if err := db.Create(&adminUser).Error; err != nil {
			log.Fatalf("Erro ao criar utilizador Admin: %v", err)
		}
		log.Printf(" [1/21] Admin criado com sucesso: %s (Role: admin)", adminEmail)
	} else {
		existingAdmin.Name = adminUser.Name
		existingAdmin.Role = "admin"
		existingAdmin.PasswordHash = adminHash
		db.Save(&existingAdmin)
		log.Printf(" [1/21] Admin atualizado com sucesso: %s (Role: admin)", adminEmail)
	}

	// 2. Criar 20 Utilizadores Normais
	log.Println("Semeando 20 utilizadores normais...")
	for i := 1; i <= 20; i++ {
		email := fmt.Sprintf("user%d@autoyetu.com", i)
		pass := "password123"
		userHash, err := password.Hash(pass)
		if err != nil {
			log.Fatalf("Erro ao gerar hash para utilizador %d: %v", i, err)
		}

		user := model.User{
			Name:         fmt.Sprintf("Utilizador Teste %d", i),
			Email:        email,
			PasswordHash: userHash,
			Role:         "user",
		}

		var existingUser model.User
		if err := db.Where("email = ?", email).First(&existingUser).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&user).Error; err != nil {
				log.Fatalf("Erro ao criar utilizador %s: %v", email, err)
			}
			log.Printf(" [%d/21] Utilizador criado com sucesso: %s (Role: user)", i+1, email)
		} else {
			existingUser.Name = user.Name
			existingUser.Role = "user"
			existingUser.PasswordHash = userHash
			db.Save(&existingUser)
			log.Printf(" [%d/21] Utilizador atualizado com sucesso: %s (Role: user)", i+1, email)
		}
	}

	log.Println("Seeding concluído com sucesso! 21 utilizadores (1 Admin + 20 Normais) disponíveis na base de dados.")
}
```

---

## `backend/cmd/worker/main.go`

```go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/logger"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/tracing"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()

	tp := tracing.Init()
	defer func() {
		if tp != nil {
			tracing.Shutdown(tp)
		}
	}()

	logger.Setup(logger.LogLevelInfo)
	log.Printf("Autoyetu Worker iniciando...")

	// 1. Database Setup
	gormCfg := &gorm.Config{
		Logger:      gormLogger.Default.LogMode(gormLogger.Silent),
		PrepareStmt: cfg.DBPrepareStmt,
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), gormCfg)
	if err != nil {
		log.Fatalf("Falha ao conectar ao banco PostgreSQL: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.DBConnMaxLifetimeHrs) * time.Hour)

	// NOVO: Garante que a tabela de StepResult existe no Worker (caso seja iniciado isolado)
	_ = db.AutoMigrate(&orchestrator.StepResult{})

	if err := encryption.Init(cfg.EncryptionKey); err != nil {
		log.Fatalf("Falha ao inicializar chave de encriptação: %v", err)
	}
	if err := redis.Init(cfg.RedisURL, cfg.RedisPoolSize); err != nil {
		log.Printf("Aviso: Redis indisponível. Durabilidade cross-processo desativada.")
	}

	// 2. Inicializa o Sandbox QuickJS
	executors.InitCodeSandboxPool(sandbox.DefaultPoolConfig(cfg.SandboxPoolSize))
	defer executors.ShutdownCodeSandboxPool()

	// 3. WebSocket Hub (Apenas para publicar no Redis, não aceita conexões diretas)
	wsHub := realtime.NewHub()
	go wsHub.Run()

	// 4. Node Registry
	nodeRegistry := node_definition.NewNodeRegistry()
	node_definition.RegisterBuiltinNodes(nodeRegistry)

	var customNodes []model.CustomNode
	if err := db.Find(&customNodes).Error; err == nil {
		for _, cn := range customNodes {
			var desc node_definition.NodeDescriptor
			b, _ := json.Marshal(cn.Descriptor)
			_ = json.Unmarshal(b, &desc)

			bConfig, _ := json.Marshal(cn.ExecutionConfig)
			var exec orchestrator.Executor
			if cn.Type == model.CustomNodeExpr {
				exec = executors.NewExprTransformExecutor(bConfig)
			} else {
				exec = executors.NewCustomHTTPExecutor(bConfig)
			}
			nodeRegistry.RegisterCustom(desc, exec)
		}
	}

	// 5. Engine e AsyncLogger
	engine := orchestrator.NewEngine(db, cfg.EngineWorkerPoolSize, cfg.MaxNodeRunsLogged)
	for nodeType, execFn := range nodeRegistry.AllExecutors() {
		engine.Register(nodeType, execFn)
	}
	engine.GetAsyncLogger().Start()
	defer engine.GetAsyncLogger().Stop()

	// 6. Worker Pool (Aqui os workers reais começam a consumir a fila)
	pool := orchestrator.NewWorkerPool(cfg.WorkerPoolSize, db, engine, wsHub)
	pool.Start()

	// 7. Background Tasks (Devem rodar no Worker, não na API)
	integrity := orchestrator.NewIntegrityChecker(db)
	integrity.RepairOrphanedExecutions(context.Background())

	recovery := orchestrator.NewRecoveryAgent(db, engine, pool, wsHub)
	recovery.Start()
	defer recovery.Stop()
	recovery.RecoverStuckExecutions()

	retention := orchestrator.NewRetentionService(db)
	retention.Start()
	defer retention.Stop()

	log.Println("Worker pronto para processar jobs.")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Sinal de desligamento recebido. Aguardando execuções em andamento (máx 60s)...")

	// Canal para sinalizar quando o pool parar completamente
	done := make(chan struct{})
	go func() {
		pool.Stop() // Isso fecha o canal 'quit' interno e espera as WaitGroups
		close(done)
	}()

	select {
	case <-done:
		log.Println("Worker parado graciosamente. Todas as execuções concluídas.")
	case <-time.After(60 * time.Second):
		log.Println("Timeout de 60s atingido. Forçando encerramento do Worker (execuções em andamento podem ser interrompidas).")
	}
}
```

---

## `backend/internal/config/config.go`

```go
package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DatabaseURL   string
	RedisURL      string
	JWTSecret     string
	EncryptionKey string

	// Configurações do Banco de Dados
	DBMaxOpenConns       int
	DBMaxIdleConns       int
	DBConnMaxLifetimeHrs int

	// NOVO: Configurações de Concorrência
	WorkerPoolSize       int // Workers externos consumindo a fila Redis
	EngineWorkerPoolSize int // Goroutines internas processando ramos do DAG
	SandboxPoolSize      int // VMs QuickJS para o Node CODE

	// Loggs Limit
	MaxNodeRunsLogged int

	RedisPoolSize int
	DBPrepareStmt bool
}

func Load() *Config {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	return &Config{
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://user:password@localhost:5433/autoyetu?sslmode=disable"),
		RedisURL:      getEnv("REDIS_URL", "localhost:6379"),
		JWTSecret:     getEnv("JWT_SECRET", "minha_chave_secreta_muda_em_producao"),
		EncryptionKey: getEnv("ENCRYPTION_KEY", "12345678901234567890123456789012"),

		DBMaxOpenConns:       getEnvInt("DB_MAX_OPEN_CONNS", 50),
		DBMaxIdleConns:       getEnvInt("DB_MAX_IDLE_CONNS", 25),
		DBConnMaxLifetimeHrs: getEnvInt("DB_CONN_MAX_LIFETIME_HRS", 1),

		// Defaults seguros para concorrência
		WorkerPoolSize:       getEnvInt("WORKER_POOL_SIZE", 10),
		EngineWorkerPoolSize: getEnvInt("ENGINE_WORKER_POOL_SIZE", 10),
		SandboxPoolSize:      getEnvInt("SANDBOX_POOL_SIZE", 8),

		// Default: Se um node rodar mais de 500 vezes (ex: em um loop),
		// paramos de gravar o Input/Output no banco para não estourar a tabela.
		MaxNodeRunsLogged: getEnvInt("MAX_NODE_RUNS_LOGGED", 500),
		RedisPoolSize:     getEnvInt("REDIS_POOL_SIZE", 20),
		// Desativado por padrão para compatibilidade com o modo transaction do PgBouncer
		DBPrepareStmt: getEnvBool("DB_PREPARE_STMT", false),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if val := os.Getenv(key); val != "" {
		return val == "true" || val == "1"
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}
```

---

## `backend/internal/handler/auth.go`

```go
package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gelsoncosta/autoyetu/pkg/password"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db        *gorm.DB
	jwtSecret string
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		db:        db,
		jwtSecret: cfg.JWTSecret,
	}
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao processar password"})
		return
	}

	user := model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Role:         "user",
	}

	if err := h.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "email já existe"})
		return
	}

	token, err := jwt.GenerateToken(user.ID, user.Role, h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar token"})
		return
	}

	c.SetCookie("token", token, 3600*24, "/", "", false, true)
	c.JSON(http.StatusCreated, gin.H{"token": token, "user": user})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user model.User
	if err := h.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "credenciais inválidas"})
		return
	}

	if !password.Compare(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "credenciais inválidas"})
		return
	}

	token, err := jwt.GenerateToken(user.ID, user.Role, h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar token"})
		return
	}

	c.SetCookie("token", token, 3600*24, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
		return
	}
	var user model.User
	if err := h.db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "utilizador não encontrado"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *AuthHandler) WsToken(c *gin.Context) {
	cookie, err := c.Cookie("token")
	if err != nil || cookie == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "cookie não encontrado"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": cookie})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "sucesso"})
}
```

---

## `backend/internal/handler/credential.go`

```go
package handler

import (
	"fmt"
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CredentialHandler struct {
    db *gorm.DB
}

func NewCredentialHandler(db *gorm.DB) *CredentialHandler {
    return &CredentialHandler{db: db}
}

func (h *CredentialHandler) Create(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")

    var req model.CreateCredentialRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    encryptedValue, err := encryption.Encrypt(req.Value)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao encriptar credencial"})
        return
    }

    cred := model.Credential{
        ID:              uuid.New().String(),
        Name:            req.Name,
        Value:           encryptedValue,
        Type:            req.Type,
        WorkspaceID:     workspaceID,
        CreatedByUserID: userID,
    }

    if err := h.db.Create(&cred).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar credencial"})
        return
    }

    cred.Value = "***"
    c.JSON(http.StatusCreated, cred)
}

func (h *CredentialHandler) Get(c *gin.Context) {
    userID := c.GetUint("userID")
    role, _ := c.Get("userRole")
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var cred model.Credential
    // Usamos Unscoped caso queiramos ver detalhes de uma credencial arquivada (soft-deleted)
    if err := h.db.Unscoped().Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    if cred.CreatedByUserID != userID && role != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Apenas o criador ou admins podem ver o valor da credencial."})
        return
    }

    decryptedValue, err := encryption.Decrypt(cred.Value)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao desencriptar credencial"})
        return
    }
    cred.Value = decryptedValue

    c.JSON(http.StatusOK, cred)
}

func (h *CredentialHandler) List(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    showArchived := c.Query("archived") == "true"

    var creds []model.Credential
    query := h.db.Where("workspace_id = ?", workspaceID)

    if showArchived {
        // Mostra apenas os arquivados
        query = query.Unscoped().Where("deleted_at IS NOT NULL")
    } else {
        // Mostra apenas os ativos (GORM faz isto por defeito, mas garantimos)
        query = query.Where("deleted_at IS NULL")
    }

    query.Order("created_at DESC").Find(&creds)

    for i := range creds {
        creds[i].Value = "***"
        searchPattern := fmt.Sprintf(`%%%s%%`, creds[i].ID)
        var count int64
        h.db.Model(&model.WorkflowVersion{}).
            Joins("JOIN workflows ON workflows.id = workflow_versions.workflow_id").
            Where("workflows.workspace_id = ? AND workflow_versions.snapshot::text ILIKE ?", workspaceID, searchPattern).
            Count(&count)
        creds[i].UsageCount = count
    }

    c.JSON(http.StatusOK, gin.H{"credentials": creds})
}

func (h *CredentialHandler) Update(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var cred model.Credential
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    if cred.CreatedByUserID != userID && c.GetString("workspaceRole") != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para alterar esta credencial"})
        return
    }

    var req struct {
        Name  *string `json:"name"`
        Value *string `json:"value"`
        Type  *string `json:"type"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if req.Name != nil {
        cred.Name = *req.Name
    }
    if req.Value != nil {
        encryptedValue, err := encryption.Encrypt(*req.Value)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao encriptar"})
            return
        }
        cred.Value = encryptedValue
    }
    if req.Type != nil {
        cred.Type = *req.Type
    }

    h.db.Save(&cred)
    cred.Value = "***"
    c.JSON(http.StatusOK, cred)
}

func (h *CredentialHandler) Delete(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var cred model.Credential
    // Usamos Unscoped() para conseguir encontrar a credencial MESMO QUE ela já esteja arquivada (soft-deleted)
    if err := h.db.Unscoped().Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    // 1. Verificar se a credencial está a ser usada em algum Snapshot de Workflow
    searchPattern := fmt.Sprintf(`%%%s%%`, id)
    
    var usageCount int64
    if err := h.db.Model(&model.WorkflowVersion{}).
        Joins("JOIN workflows ON workflows.id = workflow_versions.workflow_id").
        Where("workflows.workspace_id = ? AND workflow_versions.snapshot::text ILIKE ?", workspaceID, searchPattern).
        Count(&usageCount).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar utilização da credencial"})
        return
    }

    if usageCount > 0 {
        // 2. Se estiver em uso:
        // Se ainda NÃO estiver arquivada -> Arquiva agora (Soft Delete)
        if cred.DeletedAt.Time.IsZero() {
            if err := h.db.Delete(&cred).Error; err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao arquivar credencial"})
                return
            }
            c.JSON(http.StatusOK, gin.H{
                "message": fmt.Sprintf("Credencial arquivada com sucesso. Está a ser utilizada em %d versão(ões) de workflows.", usageCount),
            })
            return
        }
        
        // Se JÁ estiver arquivada e ainda estiver em uso -> Bloqueia o Hard Delete
        c.JSON(http.StatusForbidden, gin.H{
            "error": fmt.Sprintf("Não é possível eliminar permanentemente. A credencial ainda está a ser usada em %d versão(ões) de workflows.", usageCount),
        })
        return
    }

    // 3. Se NÃO estiver em uso (usageCount == 0):
    // Elimina permanentemente (Hard Delete), não importa se estava ativa ou arquivada
    if err := h.db.Unscoped().Delete(&cred).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao eliminar credencial permanentemente"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "credencial eliminada permanentemente"})
}

// RestoreCredential - Permite restaurar uma credencial arquivada
func (h *CredentialHandler) Restore(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var cred model.Credential
    if err := h.db.Unscoped().Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    cred.DeletedAt = gorm.DeletedAt{} // Limpa o deleted_at
    h.db.Unscoped().Save(&cred)

    c.JSON(http.StatusOK, gin.H{"message": "credencial restaurada com sucesso"})
}
```

---

## `backend/internal/handler/custom_nodes.go`

```go
package handler

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CustomNodeHandler struct {
	db       *gorm.DB
	registry *node_definition.NodeRegistry
	engine   *orchestrator.Engine
}

func NewCustomNodeHandler(db *gorm.DB, registry *node_definition.NodeRegistry, engine *orchestrator.Engine) *CustomNodeHandler {
	return &CustomNodeHandler{db: db, registry: registry, engine: engine}
}

func (h *CustomNodeHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID") // ADICIONADO

	var input struct {
		Name            string               `json:"name" binding:"required"`
		Type            model.CustomNodeType `json:"type" binding:"required"`
		Descriptor      model.JSON           `json:"descriptor" binding:"required"`
		ExecutionConfig model.JSON           `json:"execution_config" binding:"required"`
		IntegrationID   string               `json:"integration_id"`
		GroupID         string               `json:"group_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos", "details": err.Error()})
		return
	}

	var desc node_definition.NodeDescriptor
	if bDesc, err := json.Marshal(input.Descriptor); err == nil {
		_ = json.Unmarshal(bDesc, &desc)
	}

	targetType := desc.Type
	if targetType == "" || targetType == "CUSTOM_MY_NODE" || targetType == "CUSTOM_NODE" {
		slug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(input.Name, "_"))
		if slug == "" {
			slug = "NODE"
		}
		shortID := strings.ToUpper(uuid.New().String()[:8])
		targetType = fmt.Sprintf("CUSTOM_%s_%s", slug, shortID)
	} else if !strings.HasPrefix(targetType, "CUSTOM_") {
		targetType = "CUSTOM_" + strings.ToUpper(strings.ReplaceAll(targetType, " ", "_"))
	}

	// Check collision with built-in system nodes
	if _, isBuiltin := h.registry.GetDescriptor(strings.TrimPrefix(targetType, "CUSTOM_")); isBuiltin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Identificador reservado por nós nativos do sistema"})
		return
	}

	desc.Type = targetType
	desc.IsCustom = true
	if desc.RootCategoryID == "" {
		desc.RootCategoryID = "custom"
	}
	bDescUpdated, _ := json.Marshal(desc)
	var mapDesc model.JSON
	_ = json.Unmarshal(bDescUpdated, &mapDesc)

	customNode := model.CustomNode{
		ID:              uuid.New().String(),
		UserID:          userID,
		WorkspaceID:     workspaceID,
		Name:            input.Name,
		Type:            input.Type,
		Descriptor:      mapDesc,
		ExecutionConfig: input.ExecutionConfig,
		IntegrationID:   input.IntegrationID,
		GroupID:         input.GroupID,
		DraftVersion:    1,
		ActiveVersion:   0,
	}

	if err := h.db.Create(&customNode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar custom node"})
		return
	}

	draftVer := model.CustomNodeVersion{
		CustomNodeID:    customNode.ID,
		Version:         1,
		Status:          model.CustomNodeVersionDraft,
		Name:            customNode.Name,
		Descriptor:      customNode.Descriptor,
		ExecutionConfig: customNode.ExecutionConfig,
		AuthorID:        userID,
	}
	_ = h.db.Create(&draftVer)

	h.registerCustomNode(customNode)
	c.JSON(http.StatusCreated, customNode)
}

func (h *CustomNodeHandler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")

	var customNodes []model.CustomNode
	if err := h.db.Where("workspace_id = ?", workspaceID).Find(&customNodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao listar custom nodes"})
		return
	}

	c.JSON(http.StatusOK, customNodes)
}

func (h *CustomNodeHandler) Get(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	c.JSON(http.StatusOK, customNode)
}

func (h *CustomNodeHandler) ListVersions(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	var versions []model.CustomNodeVersion
	if err := h.db.Where("custom_node_id = ?", id).Order("version desc").Find(&versions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar histórico de versões"})
		return
	}

	c.JSON(http.StatusOK, versions)
}

func (h *CustomNodeHandler) PublishVersion(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")
	userID := c.GetUint("userID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	newVersionNum := customNode.ActiveVersion + 1
	if newVersionNum <= 0 {
		newVersionNum = 1
	}

	tx := h.db.Begin()

	var existingVer model.CustomNodeVersion
	if err := tx.Where("custom_node_id = ? AND version = ?", customNode.ID, newVersionNum).First(&existingVer).Error; err == nil {
		// Atualizar registo existente para PUBLISHED
		if err := tx.Model(&existingVer).Updates(map[string]interface{}{
			"status":           model.CustomNodeVersionPublished,
			"name":             customNode.Name,
			"descriptor":       customNode.Descriptor,
			"execution_config": customNode.ExecutionConfig,
			"author_id":        userID,
		}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar versão publicada"})
			return
		}
	} else {
		pubVersion := model.CustomNodeVersion{
			CustomNodeID:    customNode.ID,
			Version:         newVersionNum,
			Status:          model.CustomNodeVersionPublished,
			Name:            customNode.Name,
			Descriptor:      customNode.Descriptor,
			ExecutionConfig: customNode.ExecutionConfig,
			AuthorID:        userID,
		}
		if err := tx.Create(&pubVersion).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao publicar versão"})
			return
		}
	}

	customNode.ActiveVersion = newVersionNum
	customNode.DraftVersion = newVersionNum + 1

	if err := tx.Model(&customNode).Select("ActiveVersion", "DraftVersion").Updates(map[string]interface{}{
		"active_version": customNode.ActiveVersion,
		"draft_version":  customNode.DraftVersion,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar versão ativa do nó"})
		return
	}

	tx.Commit()
	h.registerCustomNode(customNode)
	c.JSON(http.StatusOK, gin.H{
		"message":     fmt.Sprintf("Versão %d publicada com sucesso", newVersionNum),
		"custom_node": customNode,
	})
}

func (h *CustomNodeHandler) RestoreVersion(c *gin.Context) {
	id := c.Param("id")
	versionStr := c.Param("version")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	var targetVer model.CustomNodeVersion
	if err := h.db.Where("custom_node_id = ? AND version = ?", id, versionStr).First(&targetVer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Versão não encontrada"})
		return
	}

	customNode.Descriptor = targetVer.Descriptor
	customNode.ExecutionConfig = targetVer.ExecutionConfig

	if err := h.db.Model(&customNode).Select("Descriptor", "ExecutionConfig").Updates(map[string]interface{}{
		"descriptor":       targetVer.Descriptor,
		"execution_config": targetVer.ExecutionConfig,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao restaurar versão no rascunho"})
		return
	}

	h.registerCustomNode(customNode)
	c.JSON(http.StatusOK, gin.H{
		"message":     fmt.Sprintf("Versão %s restaurada no rascunho com sucesso", versionStr),
		"custom_node": customNode,
	})
}

func (h *CustomNodeHandler) SetPublishedVersion(c *gin.Context) {
	id := c.Param("id")
	versionStr := c.Param("version")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	var targetVer model.CustomNodeVersion
	if err := h.db.Where("custom_node_id = ? AND version = ?", id, versionStr).First(&targetVer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Versão não encontrada"})
		return
	}

	verNum := targetVer.Version
	if err := h.db.Model(&customNode).Update("active_version", verNum).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar versão publicada"})
		return
	}

	customNode.ActiveVersion = verNum
	h.registerCustomNode(customNode)
	c.JSON(http.StatusOK, gin.H{
		"message":     fmt.Sprintf("Versão %d definida como publicada", verNum),
		"custom_node": customNode,
	})
}

func (h *CustomNodeHandler) GetPublishedVersionDescriptors(c *gin.Context) {
	nodeType := c.Param("type")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	query := h.db.Where("type = ? OR id::text = ? OR descriptor->>'type' = ?", nodeType, nodeType, nodeType)
	if workspaceID != "" {
		query = query.Where("workspace_id = ?", workspaceID)
	}
	if err := query.First(&customNode).Error; err != nil {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	var versions []model.CustomNodeVersion
	h.db.Where("custom_node_id = ?", customNode.ID).Order("version desc").Find(&versions)

	type PublishedVerDesc struct {
		Version    int                            `json:"version"`
		IsActive   bool                           `json:"is_active"`
		Status     string                         `json:"status"`
		Descriptor node_definition.NodeDescriptor `json:"descriptor"`
	}

	var result []PublishedVerDesc
	for _, v := range versions {
		var desc node_definition.NodeDescriptor
		b, _ := json.Marshal(v.Descriptor)
		_ = json.Unmarshal(b, &desc)
		desc.Version = v.Version

		result = append(result, PublishedVerDesc{
			Version:    v.Version,
			IsActive:   v.Version == customNode.ActiveVersion,
			Status:     string(v.Status),
			Descriptor: desc,
		})
	}

	if len(result) == 0 {
		maxVer := customNode.DraftVersion
		if customNode.ActiveVersion > maxVer {
			maxVer = customNode.ActiveVersion
		}
		var baseDesc node_definition.NodeDescriptor
		b, _ := json.Marshal(customNode.Descriptor)
		_ = json.Unmarshal(b, &baseDesc)

		if maxVer < 1 {
			maxVer = 1
		}
		for v := maxVer; v >= 1; v-- {
			d := baseDesc
			d.Version = v
			result = append(result, PublishedVerDesc{
				Version:    v,
				IsActive:   v == customNode.ActiveVersion || (customNode.ActiveVersion == 0 && v == 1),
				Status:     "PUBLISHED",
				Descriptor: d,
			})
		}
	}

	c.JSON(http.StatusOK, result)
}

func (h *CustomNodeHandler) Update(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado ou sem permissão"})
		return
	}

	var input struct {
		Name            string               `json:"name"`
		Type            model.CustomNodeType `json:"type"`
		Descriptor      model.JSON           `json:"descriptor"`
		ExecutionConfig model.JSON           `json:"execution_config"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos", "details": err.Error()})
		return
	}

	updates := map[string]interface{}{}
	if input.Name != "" {
		updates["name"] = input.Name
	}
	if input.Type != "" {
		updates["type"] = input.Type
	}
	if input.Descriptor != nil {
		var desc node_definition.NodeDescriptor
		if bDesc, err := json.Marshal(input.Descriptor); err == nil {
			_ = json.Unmarshal(bDesc, &desc)
			if !strings.HasPrefix(desc.Type, "CUSTOM_") && desc.Type != "" {
				desc.Type = "CUSTOM_" + desc.Type
			}
			desc.IsCustom = true
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "custom"
			}
			bDescUpdated, _ := json.Marshal(desc)
			var mapDesc model.JSON
			_ = json.Unmarshal(bDescUpdated, &mapDesc)
			updates["descriptor"] = mapDesc
		} else {
			updates["descriptor"] = input.Descriptor
		}
	}
	if input.ExecutionConfig != nil {
		updates["execution_config"] = input.ExecutionConfig
	}

	if err := h.db.Model(&customNode).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar custom node"})
		return
	}

	h.db.First(&customNode, id)
	h.registerCustomNode(customNode)
	c.JSON(http.StatusOK, customNode)
}

func (h *CustomNodeHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado ou sem permissão"})
		return
	}

	if err := h.db.Delete(&customNode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao eliminar custom node"})
		return
	}

	var desc node_definition.NodeDescriptor
	b, _ := json.Marshal(customNode.Descriptor)
	if err := json.Unmarshal(b, &desc); err == nil && desc.Type != "" {
		h.registry.UnregisterCustom(desc.Type)
		if h.engine != nil {
			h.engine.Unregister(desc.Type)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Custom node eliminado com sucesso"})
}

func (h *CustomNodeHandler) registerCustomNode(cn model.CustomNode) {
	var desc node_definition.NodeDescriptor
	b, _ := json.Marshal(cn.Descriptor)
	_ = json.Unmarshal(b, &desc)

	if !strings.HasPrefix(desc.Type, "CUSTOM_") && desc.Type != "" {
		desc.Type = "CUSTOM_" + desc.Type
	}
	desc.IsCustom = true
	if desc.RootCategoryID == "" {
		desc.RootCategoryID = "custom"
	}

	if desc.IntegrationID == "" || desc.IntegrationID == "custom" || desc.IntegrationID == "custom_integration" {
		desc.IntegrationID = cn.IntegrationID
		if desc.IntegrationID == "" || desc.IntegrationID == "custom_integration" || desc.IntegrationID == "custom" {
			slug := strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9_]+`).ReplaceAllString(cn.Name, "_"))
			desc.IntegrationID = "custom_" + slug
		}
	}
	if desc.GroupID == "" {
		desc.GroupID = cn.GroupID
		if desc.GroupID == "" {
			desc.GroupID = desc.IntegrationID + "_custom_actions"
		}
	}
	bConfig, _ := json.Marshal(cn.ExecutionConfig)
	var exec orchestrator.Executor
	if cn.Type == model.CustomNodeExpr {
		exec = executors.NewExprTransformExecutor(bConfig)
	} else {
		exec = executors.NewCustomHTTPExecutor(bConfig)
	}
	h.registry.RegisterCustom(desc, exec)
	if h.engine != nil {
		h.engine.Register(desc.Type, exec)
	}

	// Regista todas as versões publicadas deste nó no registry
	var pubVersions []model.CustomNodeVersion
	h.db.Where("custom_node_id = ? AND status = ?", cn.ID, model.CustomNodeVersionPublished).Find(&pubVersions)
	for _, pv := range pubVersions {
		var pDesc node_definition.NodeDescriptor
		pb, _ := json.Marshal(pv.Descriptor)
		_ = json.Unmarshal(pb, &pDesc)
		pDesc.Version = pv.Version
		pDesc.IsCustom = true

		pvConfig, _ := json.Marshal(pv.ExecutionConfig)
		var pvExec orchestrator.Executor
		if cn.Type == model.CustomNodeExpr {
			pvExec = executors.NewExprTransformExecutor(pvConfig)
		} else {
			pvExec = executors.NewCustomHTTPExecutor(pvConfig)
		}
		h.registry.RegisterCustom(pDesc, pvExec)
	}
}
```

---

## `backend/internal/handler/execute.go`

```go
package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ExecuteHandler struct {
	db     *gorm.DB
	engine *orchestrator.Engine
	pool   *orchestrator.WorkerPool
	sseHub *realtime.Hub
}

func NewExecuteHandler(
	db *gorm.DB,
	engine *orchestrator.Engine,
	pool *orchestrator.WorkerPool,
	sseHub *realtime.Hub,
) *ExecuteHandler {
	return &ExecuteHandler{
		db:     db,
		engine: engine,
		pool:   pool,
		sseHub: sseHub,
	}
}

func (h *ExecuteHandler) Execute(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	workflowID := c.Param("id")

	var workflow model.Workflow
	if err := h.db.Where("id = ? AND workspace_id = ?", workflowID, workspaceID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	version := workflow.DraftVersion
	if c.Query("version") == "active" && workflow.ActiveVersion > 0 {
		version = workflow.ActiveVersion
	}

	var wv model.WorkflowVersion
	if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "versão do workflow não encontrada"})
		return
	}

	var snapshot model.WorkflowSnapshot
	json.Unmarshal(wv.Snapshot, &snapshot)

	nodes := snapshot.Nodes
	connections := snapshot.Connections

	// === NOVO: Parsear opções de execução ===
	var execOptions orchestrator.ExecutionOptions
	nodeID := c.Query("nodeId")
	mode := c.DefaultQuery("mode", "full")

	execOptions.IsTest = c.Query("editor") == "true"

	// ====================================================================
	// LÓGICA DE PERSISTÊNCIA (Onde resolvemos o seu erro)
	// ====================================================================
	if execOptions.IsTest {
		// Testes no editor rodam 100% na RAM para não liar o banco e serem instantâneos
		execOptions.PersistenceMode = "in_memory"
	} else {
		// Execuções reais usam apenas o Redis para idempotência (aliviando o Postgres)
		// Se preferires máxima segurança para produção, mude para "postgres"
		execOptions.PersistenceMode = "redis_only"
	}
	// ====================================================================

	if nodeID != "" && mode != "full" {
		execOptions.Mode = mode
		execOptions.TargetNodeID = nodeID
		execOptions.SkipTriggerCheck = (mode == "single")
	}

	// Permitir receber pinnedData e inputData do body
	var body struct {
		PinnedData map[string]map[string]any `json:"pinnedData"`
		InputData  map[string]any            `json:"inputData"`
	}
	execOptions.PinnedData = make(map[string]orchestrator.WorkflowContext)
	if err := c.ShouldBindJSON(&body); err == nil {
		if body.PinnedData != nil {
			for k, v := range body.PinnedData {
				execOptions.PinnedData[k] = v
			}
		}
	}

	// Adicionar pinnedData dos próprios nós do snapshot
	for _, node := range nodes {
		if pinned, ok := node.Data["pinnedData"]; ok && pinned != nil {
			if pinnedMap, isMap := pinned.(map[string]any); isMap {
				execOptions.PinnedData[node.ID] = pinnedMap
			}
		}
	}
	// ========================================

	// === MODIFICADO: validação de trigger condicional ===
	if !execOptions.SkipTriggerCheck {
		var hasTrigger bool
		for _, node := range nodes {
			if isTriggerNode(node.Type) {
				hasTrigger = true
				hasConnection := false
				for _, conn := range connections {
					if conn.FromNodeID == node.ID {
						hasConnection = true
						break
					}
				}
				if !hasConnection {
					c.JSON(http.StatusBadRequest, gin.H{"error": "o trigger não está conectado a nenhum node"})
					return
				}
			}
		}
		if !hasTrigger {
			c.JSON(http.StatusBadRequest, gin.H{"error": "workflow não tem um trigger configurado"})
			return
		}
	}
	// ====================================================

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     userID,
		Version:    version,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
		TestMode:   execOptions.Mode, // NOVO
	}
	if err := h.db.Create(&execution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução"})
		return
	}

	isTest := c.Query("test") == "true"
	initialCtx := map[string]any{"$isTest": isTest}
	if body.InputData != nil {
		for k, v := range body.InputData {
			initialCtx[k] = v
		}
	}

	job := orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         userID,
		WorkspaceID:    workspaceID,
		Version:        version,
		InitialContext: initialCtx,
		ExecOptions:    execOptions,
		IsFreshJob:     true,
	}

	if h.pool != nil {
		submitted := h.pool.Submit(job)
		if !submitted {
			errMsg := "sistema ocupado, fila Redis cheia ou indisponível"
			now := time.Now()
			h.db.Model(&execution).Updates(map[string]any{
				"status":       "FAILED",
				"error":        errMsg,
				"completed_at": now,
			})
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": errMsg})
			return
		}
	} else {
		var engineNodes []orchestrator.NodeData
		for _, n := range nodes {
			engineNodes = append(engineNodes, orchestrator.NodeData{ID: n.ID, Type: n.Type, Data: map[string]any(n.Data)})
		}
		var engineConns []orchestrator.ConnectionData
		for _, conn := range connections {
			fromPort := conn.FromOutput
			if fromPort == "" {
				fromPort = "main"
			}
			toPort := conn.ToInput
			if toPort == "" {
				toPort = "main"
			}
			engineConns = append(engineConns, orchestrator.ConnectionData{
				FromNodeID: conn.FromNodeID, FromPort: fromPort,
				ToNodeID: conn.ToNodeID, ToPort: toPort,
			})
		}

		go func() {
			_, err := h.engine.ExecuteWithOptions(context.Background(), workflowID, execution.ID, engineNodes, engineConns, userID, workspaceID, h.sseHub, initialCtx, execOptions)
			if err != nil && h.sseHub != nil {
				h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "failed"})
			} else if h.sseHub != nil {
				h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "success"})
			}
		}()
	}

	c.JSON(http.StatusAccepted, gin.H{
		"execution_id": execution.ID,
		"status":       "QUEUED",
		"mode":         execOptions.Mode,
		"target_node":  execOptions.TargetNodeID,
	})
}

func isTriggerNode(nodeType string) bool {
	return nodeType == "MANUAL_TRIGGER" ||
		nodeType == "WEBHOOK_TRIGGER" ||
		nodeType == "POLLING_TRIGGER" ||
		nodeType == "CRON_TRIGGER" ||
		strings.HasSuffix(nodeType, "_TRIGGER") ||
		strings.Contains(nodeType, "TRIGGER")
}
```

---

## `backend/internal/handler/execution.go`

```go
package handler

import (
	"net/http"
	"strconv"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ExecutionHandler struct {
	db   *gorm.DB
	pool *orchestrator.WorkerPool
}

func NewExecutionHandler(db *gorm.DB, pool *orchestrator.WorkerPool) *ExecutionHandler {
	return &ExecutionHandler{db: db, pool: pool}
}

// List - Lista apenas as execuções do Workspace atual com filtro opcional por estado
func (h *ExecutionHandler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	query := h.db.
		Preload("Workflow").
		Joins("JOIN workflows ON workflows.id = executions.workflow_id").
		Where("workflows.workspace_id = ?", workspaceID)

	if status != "" && status != "all" {
		query = query.Where("executions.status = ?", status)
	}

	var executions []model.Execution
	query.
		Order("started_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&executions)

	countQuery := h.db.
		Model(&model.Execution{}).
		Joins("JOIN workflows ON workflows.id = executions.workflow_id").
		Where("workflows.workspace_id = ?", workspaceID)

	if status != "" && status != "all" {
		countQuery = countQuery.Where("executions.status = ?", status)
	}

	var total int64
	countQuery.Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"executions": executions,
		"page":       page,
		"limit":      limit,
		"total":      total,
		"totalPages": (total + int64(limit) - 1) / int64(limit),
	})
}

// Get - Busca detalhes de uma execução garantindo isolamento estrito
func (h *ExecutionHandler) Get(c *gin.Context) {
	userID := c.GetUint("userID")
	role, _ := c.Get("userRole")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var execution model.Execution
	if err := h.db.
		Preload("Workflow").
		Where("id = ?", id).
		First(&execution).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	// Verificação de posse por Workspace
	if execution.Workflow.WorkspaceID != workspaceID {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	if execution.UserID != userID {
		if role == "admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Administradores não têm acesso aos inputs e outputs confidenciais das execuções dos utilizadores.",
			})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	c.JSON(http.StatusOK, execution)
}

// Resume - Retoma uma execução pausada (WAIT_APPROVAL)
func (h *ExecutionHandler) Resume(c *gin.Context) {
	userID := c.GetUint("userID")
	role, _ := c.Get("userRole")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var execution model.Execution
	if err := h.db.Where("id = ?", id).First(&execution).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	// Acesso restrito ao Workspace
	var wf model.Workflow
	if err := h.db.First(&wf, "id = ?", execution.WorkflowID).Error; err != nil || wf.WorkspaceID != workspaceID {
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	if execution.UserID != userID {
		if role == "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Administradores não podem retomar execuções de utilizadores."})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
		return
	}

	if execution.Status != "PAUSED" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "execução não está pausada"})
		return
	}

	// Marca como aprovada e voltar a QUEUE
	if err := h.db.Model(&execution).Updates(map[string]any{
		"resume_approved": true,
		"status":          "QUEUED",
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao aprovar execução"})
		return
	}

	if h.pool == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "worker pool indisponível"})
		return
	}

	// Re-enfileirar o job. O engine vai ver que resume_approved=true e prosseguir.
	submitted := h.pool.Submit(orchestrator.Job{
		ExecutionID: execution.ID,
		WorkflowID:  execution.WorkflowID,
		UserID:      execution.UserID,
		WorkspaceID: workspaceID,
	})
	if !submitted {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "fila Redis cheia ou indisponível"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "execução retomada com sucesso"})
}
```

---

## `backend/internal/handler/folder.go`

```go
package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FolderHandler struct {
    db *gorm.DB
}

func NewFolderHandler(db *gorm.DB) *FolderHandler {
    return &FolderHandler{db: db}
}

// List - Retorna as pastas. Pode filtrar por parent_folder_id, raiz, ou todas (all=true)
func (h *FolderHandler) List(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    parentID := c.Query("parent_id")
    all := c.Query("all") == "true"

    var folders []model.Folder
    query := h.db.Where("workspace_id = ?", workspaceID)

    if !all {
        if parentID != "" {
            query = query.Where("parent_folder_id = ?", parentID)
        } else {
            query = query.Where("parent_folder_id IS NULL")
        }
    }

    if err := query.Order("name ASC").Find(&folders).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar pastas"})
        return
    }

    // Calcula breadcrumbs (ancestors)
    var ancestors []model.Folder
    if parentID != "" {
        currentID := parentID
        // Limite de profundidade para evitar loops infinitos acidentais
        for i := 0; i < 20; i++ {
            if currentID == "" {
                break
            }
            var folder model.Folder
            if err := h.db.Where("id = ? AND workspace_id = ?", currentID, workspaceID).First(&folder).Error; err != nil {
                break // Pasta não encontrada ou pertence a outro workspace
            }
            // Prepend
            ancestors = append([]model.Folder{folder}, ancestors...)
            if folder.ParentFolderID != nil {
                currentID = *folder.ParentFolderID
            } else {
                currentID = ""
            }
        }
    } else {
        ancestors = []model.Folder{}
    }

    c.JSON(http.StatusOK, gin.H{
        "folders": folders,
        "ancestors": ancestors,
    })
}

// Create - Cria uma nova pasta
func (h *FolderHandler) Create(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")

    var req struct {
        Name           string  `json:"name" binding:"required,min=1,max=255"`
        ParentFolderID *string `json:"parent_folder_id"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Se veio parent_id, garantir que pertence ao mesmo workspace
    if req.ParentFolderID != nil {
        var parent model.Folder
        if err := h.db.Where("id = ? AND workspace_id = ?", *req.ParentFolderID, workspaceID).First(&parent).Error; err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Pasta pai inválida"})
            return
        }
    }

    // Verificar duplicação de nome no mesmo nível
    var count int64
    if req.ParentFolderID != nil {
        h.db.Model(&model.Folder{}).Where("workspace_id = ? AND parent_folder_id = ? AND LOWER(name) = LOWER(?)", workspaceID, *req.ParentFolderID, req.Name).Count(&count)
    } else {
        h.db.Model(&model.Folder{}).Where("workspace_id = ? AND parent_folder_id IS NULL AND LOWER(name) = LOWER(?)", workspaceID, req.Name).Count(&count)
    }
    if count > 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Já existe uma pasta com esse nome neste diretório"})
        return
    }

    folder := model.Folder{
        ID:             uuid.New().String(),
        WorkspaceID:    workspaceID,
        ParentFolderID: req.ParentFolderID,
        Name:           req.Name,
    }

    if err := h.db.Create(&folder).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao criar pasta"})
        return
    }

    c.JSON(http.StatusCreated, folder)
}

// Update - Atualiza o nome ou move a pasta
func (h *FolderHandler) Update(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var folder model.Folder
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&folder).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Pasta não encontrada"})
        return
    }

    var req struct {
        Name           *string `json:"name"`
        ParentFolderID *string `json:"parent_folder_id"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if req.Name != nil {
        folder.Name = *req.Name
    }
    if req.ParentFolderID != nil {
        // Impedir que a pasta seja pai dela mesma
        if *req.ParentFolderID == id {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Uma pasta não pode ser movida para dentro dela mesma"})
            return
        }
        folder.ParentFolderID = req.ParentFolderID
    }

    // Verificar duplicação no mesmo nível
    var count int64
    if folder.ParentFolderID != nil {
        h.db.Model(&model.Folder{}).Where("workspace_id = ? AND parent_folder_id = ? AND LOWER(name) = LOWER(?) AND id != ?", workspaceID, *folder.ParentFolderID, folder.Name, id).Count(&count)
    } else {
        h.db.Model(&model.Folder{}).Where("workspace_id = ? AND parent_folder_id IS NULL AND LOWER(name) = LOWER(?) AND id != ?", workspaceID, folder.Name, id).Count(&count)
    }
    if count > 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Já existe uma pasta com esse nome no diretório de destino"})
        return
    }

    h.db.Save(&folder)
    c.JSON(http.StatusOK, folder)
}

// Delete - Elimina a pasta (Workflows dentro voltam à raiz)
func (h *FolderHandler) Delete(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    // Desvincular workflows da pasta antes de apagar
    h.db.Model(&model.Workflow{}).Where("folder_id = ? AND workspace_id = ?", id, workspaceID).Update("folder_id", nil)

    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).Delete(&model.Folder{}).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao eliminar pasta"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Pasta eliminada com sucesso"})
}
```

---

## `backend/internal/handler/logs.go`

```go
package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LogHandler struct {
    db *gorm.DB
}

func NewLogHandler(db *gorm.DB) *LogHandler {
    return &LogHandler{db: db}
}

func (h *LogHandler) GetExecutionLogs(c *gin.Context) {
    userID := c.GetUint("userID")
    role, _ := c.Get("userRole")
    workspaceID := c.GetString("workspaceID")
    executionID := c.Param("id")

    var execution model.Execution
    if err := h.db.Where("id = ?", executionID).First(&execution).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    // Acesso restrito ao Workspace
    var wf model.Workflow
    if err := h.db.First(&wf, "id = ?", execution.WorkflowID).Error; err != nil || wf.WorkspaceID != workspaceID {
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    if execution.UserID != userID {
        if role == "admin" {
            c.JSON(http.StatusForbidden, gin.H{"error": "Administradores não têm acesso aos logs confidenciais de execuções dos utilizadores."})
            return
        }
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    var logs []model.ExecutionLog
    h.db.Where("execution_id = ?", executionID).
        Order("created_at ASC").
        Find(&logs)

    c.JSON(http.StatusOK, gin.H{"logs": logs})
}

type UpdateNodeNameRequest struct {
    NodeName string `json:"node_name" binding:"required"`
}

func (h *LogHandler) UpdateNodeName(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")
    executionID := c.Param("id")
    nodeID := c.Param("nodeId")

    var execution model.Execution
    if err := h.db.Where("id = ?", executionID).First(&execution).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    var wf model.Workflow
    if err := h.db.First(&wf, "id = ?", execution.WorkflowID).Error; err != nil || wf.WorkspaceID != workspaceID {
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    if execution.UserID != userID {
        c.JSON(http.StatusNotFound, gin.H{"error": "execução não encontrada"})
        return
    }

    var req UpdateNodeNameRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "node_name é obrigatório"})
        return
    }

    result := h.db.Model(&model.ExecutionLog{}).
        Where("execution_id = ? AND node_id = ?", executionID, nodeID).
        Update("node_name", req.NodeName)

    if result.RowsAffected == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "node não encontrado nos logs"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "nome atualizado com sucesso"})
}
```

---

## `backend/internal/handler/metrics.go`

```go
package handler

import (
	"context"
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MetricsHandler struct {
	db   *gorm.DB
	pool *orchestrator.WorkerPool
}

func NewMetricsHandler(db *gorm.DB, pool *orchestrator.WorkerPool) *MetricsHandler {
	return &MetricsHandler{
		db:   db,
		pool: pool,
	}
}

func (h *MetricsHandler) GetMetrics(c *gin.Context) {
	userID := c.GetUint("userID")
	role, _ := c.Get("userRole")
	workspaceID := c.GetString("workspaceID")
	ctx := context.Background()

	if role == "admin" {
		stats := map[string]int{
			"workers":    0,
			"queue_size": 0,
			"queue_used": 0,
		}
		if h.pool != nil {
			stats = h.pool.Stats()
		}

		load := 0.0

		if stats["workers"] > 0 {
			load = float64(stats["queue_used"]) / float64(stats["workers"])
		}

		var totalUsers int64
		var totalWorkflows int64
		var totalExecutions int64

		if h.db != nil {
			h.db.Model(&model.User{}).Count(&totalUsers)
			h.db.Model(&model.Workflow{}).Count(&totalWorkflows)
			h.db.Model(&model.Execution{}).Count(&totalExecutions)
		}

		nodesExecuted := redis.GetMetric(ctx, "nodes:executed")
		workflowsExecuted := redis.GetMetric(ctx, "workflows:executed")

		c.JSON(http.StatusOK, gin.H{
			"role":               "admin",
			"workers":            stats["workers"],
			"queue_used":         stats["queue_used"],
			"queue_size":         stats["queue_size"],
			"load_per_worker":    load,
			"total_users":        totalUsers,
			"total_workflows":    totalWorkflows,
			"total_executions":   totalExecutions,
			"nodes_executed":     nodesExecuted,
			"workflows_executed": workflowsExecuted,
		})
		return
	}

	var userWorkflows int64
	var userExecutions int64
	var userSuccessExecutions int64
	var userFailedExecutions int64

	if h.db != nil {
		// Filtra por WorkspaceID em vez de UserID
		h.db.Model(&model.Workflow{}).Where("workspace_id = ?", workspaceID).Count(&userWorkflows)

		h.db.Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID).
			Count(&userExecutions)

		h.db.Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ? AND executions.status = ?", workspaceID, "SUCCESS").
			Count(&userSuccessExecutions)

		h.db.Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ? AND executions.status = ?", workspaceID, "FAILED").
			Count(&userFailedExecutions)
	}

	_ = userID // Mantido para o caso de precisar de lógica personalizada no futuro

	c.JSON(http.StatusOK, gin.H{
		"role":               "user",
		"user_workflows":     userWorkflows,
		"user_executions":    userExecutions,
		"success_executions": userSuccessExecutions,
		"failed_executions":  userFailedExecutions,
	})
}
```

---

## `backend/internal/handler/node_types.go`

```go
package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gin-gonic/gin"
)

// NodeTypesHandler serves node type descriptors to the frontend.
type NodeTypesHandler struct {
	registry *node_definition.NodeRegistry
}

func NewNodeTypesHandler(registry *node_definition.NodeRegistry) *NodeTypesHandler {
	return &NodeTypesHandler{registry: registry}
}

// List returns all registered node descriptors.
// GET /api/node-types
// Query params:
//
//	?search=texto  → busca textual em todos os nodes (displayName, description, tags)
//	?flat=true     → retorna apenas uma lista flat de nodes (sem a árvore hierárquica)
func (h *NodeTypesHandler) List(c *gin.Context) {
	search := c.Query("search")
	flat := c.Query("flat") == "true"

	// 1. Modo Busca (Search)
	if search != "" {
		results := h.registry.SearchNodes(search)
		c.JSON(http.StatusOK, gin.H{
			"nodeTypes": results,
			"total":     len(results),
		})
		return
	}

	// 2. Modo Lista Plana (Flat)
	if flat {
		descriptors := h.registry.AllDescriptors()
		c.JSON(http.StatusOK, gin.H{
			"nodeTypes": descriptors,
		})
		return
	}

	// 3. Modo Padrão: Retorna a árvore hierárquica completa (4 níveis)
	tree := h.registry.GetHierarchyTree()

	// Mantemos AllDescriptors também para retrocompatibilidade com possíveis
	// componentes antigos do frontend que esperavam uma lista plana.
	descriptors := h.registry.AllDescriptors()

	c.JSON(http.StatusOK, gin.H{
		"hierarchy":  tree,
		"nodeTypes":  descriptors,
		"totalNodes": len(descriptors),
	})
}

// Get returns a single node descriptor by type.
// GET /api/node-types/:type
func (h *NodeTypesHandler) Get(c *gin.Context) {
	nodeType := c.Param("type")
	desc, ok := h.registry.GetDescriptor(nodeType)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "node type not found"})
		return
	}
	c.JSON(http.StatusOK, desc)
}

// ListIntegrations returns only the available integrations (Level 1),
// grouped by their Root Category (Level 0).
// GET /api/node-types/integrations
func (h *NodeTypesHandler) ListIntegrations(c *gin.Context) {
	tree := h.registry.GetHierarchyTree()

	// Para facilitar o frontend, retornamos as integrações com o ID da sua categoria raiz
	type IntegrationWithRoot struct {
		node_definition.Integration
		RootCategoryID string `json:"rootCategoryId"`
	}

	var integrations []IntegrationWithRoot

	for _, rootCat := range tree.RootCategories {
		for _, integ := range rootCat.Integrations {
			integrations = append(integrations, IntegrationWithRoot{
				Integration:    integ.Integration,
				RootCategoryID: rootCat.ID,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"integrations": integrations,
	})
}

// ListGroups returns the action groups (Level 2) for a specific integration.
// GET /api/node-types/integrations/:integrationId/groups
func (h *NodeTypesHandler) ListGroups(c *gin.Context) {
	integID := c.Param("integrationId")
	tree := h.registry.GetHierarchyTree()

	// Percorre a árvore para encontrar a integração solicitada
	for _, rootCat := range tree.RootCategories {
		for _, integ := range rootCat.Integrations {
			if integ.ID == integID {
				c.JSON(http.StatusOK, gin.H{
					"groups": integ.Groups,
				})
				return
			}
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "integration not found"})
}
```

---

## `backend/internal/handler/oauth.go`

```go
package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OAuthHandler struct {
    db    *gorm.DB
    wsHub *realtime.Hub
}

func NewOAuthHandler(db *gorm.DB, wsHub *realtime.Hub) *OAuthHandler {
    return &OAuthHandler{db: db, wsHub: wsHub}
}

// RegisterApp - Cadastra uma nova aplicação OAuth2 (Client ID, Secret, etc)
func (h *OAuthHandler) RegisterApp(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")

    var req struct {
        Name         string `json:"name" binding:"required"`
        ClientID     string `json:"client_id" binding:"required"`
        ClientSecret string `json:"client_secret" binding:"required"`
        AuthURL      string `json:"auth_url" binding:"required"`
        TokenURL     string `json:"token_url" binding:"required"`
        Scopes       string `json:"scopes"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    app := model.OAuthApp{
        ID:           uuid.New().String(),
        UserID:       userID,
        WorkspaceID:  workspaceID,
        Name:         req.Name,
        ClientID:     req.ClientID,
        ClientSecret: req.ClientSecret,
        AuthURL:      req.AuthURL,
        TokenURL:     req.TokenURL,
        Scopes:       req.Scopes,
    }

    if err := h.db.Create(&app).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao cadastrar app"})
        return
    }

    app.ClientSecret = ""
    c.JSON(http.StatusCreated, app)
}

// ListApps - Lista as apps OAuth2 do Workspace
func (h *OAuthHandler) ListApps(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    var apps []model.OAuthApp
    h.db.Where("workspace_id = ?", workspaceID).Find(&apps)

    for i := range apps {
        apps[i].ClientSecret = ""
    }
    c.JSON(http.StatusOK, gin.H{"apps": apps})
}

// Connect - Inicia o fluxo OAuth2 retornando a URL de autorização
func (h *OAuthHandler) Connect(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    appID := c.Param("appId")

    var app model.OAuthApp
    if err := h.db.Where("id = ? AND workspace_id = ?", appID, workspaceID).First(&app).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "App não encontrada"})
        return
    }

    redirectURL := fmt.Sprintf("http://localhost:8080/api/oauth/callback")
    state := fmt.Sprintf("%s_%s", appID, uuid.New().String())
    
    authURL := oauthmanager.GetAuthURL(&app, redirectURL, state)

    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

// Callback - Rota pública chamada pelo provedor (Google, GitHub, etc) após a autorização
func (h *OAuthHandler) Callback(c *gin.Context) {
    code := c.Query("code")
    state := c.Query("state")

    if code == "" || state == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Parâmetros inválidos"})
        return
    }

    parts := strings.SplitN(state, "_", 2)
    if len(parts) != 2 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "State inválido"})
        return
    }
    appID := parts[0]

    var app model.OAuthApp
    if err := h.db.Where("id = ?", appID).First(&app).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "App não encontrada"})
        return
    }

    redirectURL := fmt.Sprintf("http://localhost:8080/api/oauth/callback")
    token, err := oauthmanager.ExchangeCodeForToken(&app, code, redirectURL)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao obter token: " + err.Error()})
        return
    }

    encAccess, _ := encryption.Encrypt(token.AccessToken)
    encRefresh, _ := encryption.Encrypt(token.RefreshToken)
    expiry := token.Expiry

    cred := model.Credential{
        ID:              uuid.New().String(),
        Name:            fmt.Sprintf("%s OAuth Connection", app.Name),
        WorkspaceID:     app.WorkspaceID,
        CreatedByUserID: app.UserID,
        Type:            "oauth2",
        Provider:        app.Name,
        OAuthAppID:      &app.ID,
        AccessToken:     &encAccess,
        RefreshToken:    &encRefresh,
        TokenExpiry:     &expiry,
    }

    if err := h.db.Create(&cred).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao salvar credencial"})
        return
    }

    if h.wsHub != nil {
        h.wsHub.BroadcastToUser(app.UserID, realtime.Event{
            Type:    "oauth-success",
            Message: fmt.Sprintf("Conectado a %s com sucesso!", app.Name),
            Data:    cred.ID,
        })
    }

    c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`
        <script>window.close();</script>
    `))
}

// UpdateApp - Atualiza uma aplicação OAuth2 existente
func (h *OAuthHandler) UpdateApp(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    appID := c.Param("appId")

    var app model.OAuthApp
    if err := h.db.Where("id = ? AND workspace_id = ?", appID, workspaceID).First(&app).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "App não encontrada"})
        return
    }

    var req struct {
        Name         string `json:"name"`
        ClientID     string `json:"client_id"`
        ClientSecret string `json:"client_secret"`
        AuthURL      string `json:"auth_url"`
        TokenURL     string `json:"token_url"`
        Scopes       string `json:"scopes"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if req.Name != "" {
        app.Name = req.Name
    }
    if req.ClientID != "" {
        app.ClientID = req.ClientID
    }
    if req.ClientSecret != "" {
        app.ClientSecret = req.ClientSecret
    }
    if req.AuthURL != "" {
        app.AuthURL = req.AuthURL
    }
    if req.TokenURL != "" {
        app.TokenURL = req.TokenURL
    }
    app.Scopes = req.Scopes

    if err := h.db.Save(&app).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao atualizar app"})
        return
    }

    app.ClientSecret = ""
    c.JSON(http.StatusOK, app)
}

// DeleteApp - Exclui uma aplicação OAuth2
func (h *OAuthHandler) DeleteApp(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    appID := c.Param("appId")

    var app model.OAuthApp
    if err := h.db.Where("id = ? AND workspace_id = ?", appID, workspaceID).First(&app).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "App não encontrada"})
        return
    }

    if err := h.db.Delete(&app).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao eliminar app"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Aplicação OAuth2 removida com sucesso"})
}
```

---

## `backend/internal/handler/schedule.go`

```go
package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

type ScheduleHandler struct {
	scheduler *scheduler.Scheduler
}

func NewScheduleHandler(sched *scheduler.Scheduler) *ScheduleHandler {
	return &ScheduleHandler{scheduler: sched}
}

func (h *ScheduleHandler) CreateSchedule(c *gin.Context) {
	workflowID := c.Param("id")

	var req struct {
		CronExpr string `json:"cron_expr" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if _, err := cron.ParseStandard(req.CronExpr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "expressão cron inválida"})
		return
	}

	sched, err := h.scheduler.AddSchedule(workflowID, req.CronExpr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar agendamento"})
		return
	}

	c.JSON(http.StatusCreated, sched)
}

func (h *ScheduleHandler) DeleteSchedule(c *gin.Context) {
	id := c.Param("id")

	if err := h.scheduler.RemoveSchedule(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao eliminar agendamento"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "agendamento eliminado"})
}

func (h *ScheduleHandler) ListSchedules(c *gin.Context) {
	schedules := h.scheduler.ListSchedules()
	c.JSON(http.StatusOK, gin.H{"schedules": schedules})
}
```

---

## `backend/internal/handler/template_suggestions.go`

```go
package handler

import (
	"net/http"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TemplateSuggestionsHandler struct {
	db  *gorm.DB
	reg *node_definition.NodeRegistry
}

func NewTemplateSuggestionsHandler(db *gorm.DB, reg *node_definition.NodeRegistry) *TemplateSuggestionsHandler {
	return &TemplateSuggestionsHandler{db: db, reg: reg}
}

type VariableNode struct {
	Path     string         `json:"path"`
	Type     string         `json:"type"`
	Children []VariableNode `json:"children,omitempty"`
}

type FunctionDef struct {
	Name        string `json:"name"`
	Signature   string `json:"signature"`
	Description string `json:"description"`
}

// GetSuggestions returns variables and functions available for intellisense
func (h *TemplateSuggestionsHandler) GetSuggestions(c *gin.Context) {
	workflowID := c.Query("workflowId")
	nodeID := c.Query("nodeId")

	variables := []VariableNode{
		{
			Path: "self",
			Type: "object",
			Children: []VariableNode{
				{Path: "self.name", Type: "string"},
			},
		},
		{
			Path: "webhookData",
			Type: "object",
			Children: []VariableNode{
				{Path: "webhookData.body", Type: "object"},
				{Path: "webhookData.headers", Type: "object"},
				{Path: "webhookData.method", Type: "string"},
				{Path: "webhookData.path", Type: "string"},
			},
		},
	}

	if workflowID != "" && nodeID != "" {
		// Carregar o workflow para saber qual é a versão de rascunho atual
		var workflow model.Workflow
		if err := h.db.First(&workflow, "id = ?", workflowID).Error; err == nil {

			// Carregar a versão de rascunho
			var wv model.WorkflowVersion
			if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, workflow.DraftVersion).Order("created_at DESC").First(&wv).Error; err == nil {

				// Desserializar o Snapshot JSON
				var snapshot model.WorkflowSnapshot
				if err := json.Unmarshal(wv.Snapshot, &snapshot); err == nil {

					// Mapear conexões para o formato do orquestrador
					var conns []orchestrator.ConnectionData
					for _, c := range snapshot.Connections {
						conns = append(conns, orchestrator.ConnectionData{
							FromNodeID: c.FromNodeID,
							ToNodeID:   c.ToNodeID,
						})
					}

					// Encontrar nós predecessores
					predecessors := getPredecessors(nodeID, conns)

					for _, predID := range predecessors {
						var predNode *model.Node
						for i, n := range snapshot.Nodes {
							if n.ID == predID {
								predNode = &snapshot.Nodes[i]
								break
							}
						}

						if predNode != nil {
							// Verificar se é um nó de ação com variableName
							if predNode.Type == "HTTP_REQUEST" {
								varName := "httpRequest"
								if val, exists := predNode.Data["variableName"]; exists && val != "" {
									if strVal, ok := val.(string); ok && strVal != "" {
										varName = strVal
									}
								}

								variables = append(variables, VariableNode{
									Path: varName,
									Type: "object",
									Children: []VariableNode{
										{Path: varName + ".httpResponse", Type: "object", Children: []VariableNode{
											{Path: varName + ".httpResponse.data", Type: "any"},
											{Path: varName + ".httpResponse.status", Type: "number"},
											{Path: varName + ".httpResponse.headers", Type: "object"},
										}},
									},
								})
							}
						}
					}
				}
			}
		}
	}

	functions := []FunctionDef{
		{Name: "json", Signature: "json .value", Description: "Serializes to JSON string"},
		{Name: "toJSON", Signature: "toJSON .value", Description: "Serializes to JSON string"},
		{Name: "fromJSON", Signature: "fromJSON .str", Description: "Parses JSON string to object"},
		{Name: "default", Signature: "default fallback .value", Description: "Returns fallback if value is empty"},
		{Name: "upper", Signature: "upper .str", Description: "Converts to uppercase"},
		{Name: "lower", Signature: "lower .str", Description: "Converts to lowercase"},
		{Name: "join", Signature: "join \", \" .array", Description: "Joins array into string"},
		{Name: "contains", Signature: "contains .str \"substr\"", Description: "Checks if string contains substring"},
		{Name: "add", Signature: "add a b", Description: "Adds two numbers"},
		{Name: "sub", Signature: "sub a b", Description: "Subtracts two numbers"},
		{Name: "mul", Signature: "mul a b", Description: "Multiplies two numbers"},
		{Name: "div", Signature: "div a b", Description: "Divides two numbers"},
		{Name: "ternary", Signature: "ternary condition valTrue valFalse", Description: "Ternary operator"},
		{Name: "date", Signature: "date \"2006-01-02\"", Description: "Returns current formatted date"},
		{Name: "uuid", Signature: "uuid", Description: "Generates a new UUID"},
		{Name: "base64Encode", Signature: "base64Encode .str", Description: "Encodes string to Base64"},
		{Name: "base64Decode", Signature: "base64Decode .str", Description: "Decodes Base64 to string"},
		{Name: "urlEncode", Signature: "urlEncode .str", Description: "URL encodes a string"},
	}

	c.JSON(http.StatusOK, gin.H{
		"variables": variables,
		"functions": functions,
	})
}

// getPredecessors returns all upstream node IDs from the target node
func getPredecessors(targetNodeID string, conns []orchestrator.ConnectionData) []string {
	visited := make(map[string]bool)
	var queue []string

	// Find immediate predecessors
	for _, c := range conns {
		if c.ToNodeID == targetNodeID {
			queue = append(queue, c.FromNodeID)
		}
	}

	var result []string

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if !visited[curr] {
			visited[curr] = true
			result = append(result, curr)

			for _, c := range conns {
				if c.ToNodeID == curr {
					queue = append(queue, c.FromNodeID)
				}
			}
		}
	}

	return result
}
```

---

## `backend/internal/handler/user.go`

```go
package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/password"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct {
	db *gorm.DB
}

func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{db: db}
}

type CreateUserRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role" binding:"omitempty,oneof=user admin"`
}

type UpdateUserRequest struct {
	Name     *string `json:"name" binding:"omitempty,min=2,max=100"`
	Email    *string `json:"email" binding:"omitempty,email"`
	Password *string `json:"password" binding:"omitempty,min=6"`
	Role     *string `json:"role" binding:"omitempty,oneof=user admin"`
}

// List - Lista utilizadores com pesquisa e paginação (apenas Admin)
func (h *UserHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := strings.TrimSpace(c.Query("search"))
	roleFilter := strings.TrimSpace(c.Query("role"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	query := h.db.Model(&model.User{})

	if search != "" {
		searchTerm := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(email) LIKE ?", searchTerm, searchTerm)
	}

	if roleFilter != "" {
		query = query.Where("role = ?", roleFilter)
	}

	var total int64
	query.Count(&total)

	var users []model.User
	query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&users)

	c.JSON(http.StatusOK, gin.H{
		"users":      users,
		"page":       page,
		"limit":      limit,
		"total":      total,
		"totalPages": (total + int64(limit) - 1) / int64(limit),
	})
}

// Get - Busca detalhes de um utilizador (apenas Admin)
func (h *UserHandler) Get(c *gin.Context) {
	id := c.Param("id")

	var user model.User
	if err := h.db.Where("id = ?", id).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "utilizador não encontrado"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Create - Criar utilizador pelo Admin
func (h *UserHandler) Create(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao processar password"})
		return
	}

	role := req.Role
	if role == "" {
		role = "user"
	}

	user := model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Role:         role,
	}

	if err := h.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "email já existe"})
		return
	}

	c.JSON(http.StatusCreated, user)
}

// Update - Atualizar dados de um utilizador pelo Admin
func (h *UserHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var user model.User
	if err := h.db.Where("id = ?", id).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "utilizador não encontrado"})
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.Password != nil && *req.Password != "" {
		hashedPassword, err := password.Hash(*req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao processar password"})
			return
		}
		user.PasswordHash = hashedPassword
	}

	if err := h.db.Save(&user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "falha ao atualizar utilizador (email pode já existir)"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Delete - Remover utilizador pelo Admin
func (h *UserHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	result := h.db.Where("id = ?", id).Delete(&model.User{})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "utilizador não encontrado"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "utilizador eliminado com sucesso"})
}
```

---

## `backend/internal/handler/webhook.go`

```go
package handler

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WebhookHandler struct {
	db     *gorm.DB
	engine *orchestrator.Engine
	pool   *orchestrator.WorkerPool
	wsHub  *realtime.Hub
}

func NewWebhookHandler(db *gorm.DB, engine *orchestrator.Engine, pool *orchestrator.WorkerPool, wsHub *realtime.Hub) *WebhookHandler {
	return &WebhookHandler{
		db:     db,
		engine: engine,
		pool:   pool,
		wsHub:  wsHub,
	}
}

type WebhookConfig struct {
	ActiveVersion    int    `json:"active_version"`
	WebhookSecret    string `json:"webhook_secret"`
	RequireSignature bool   `json:"require_signature"`
	HasRespondNode   bool   `json:"has_respond_node"`
	UserID           uint   `json:"created_by_user_id"`
	WorkspaceID      string `json:"workspace_id"`
}

func (h *WebhookHandler) Trigger(c *gin.Context) {
	workflowID := c.Param("workflowId")

	// OTIMIZAÇÃO: Tentar ler a config do webhook direto do Redis (0 idas ao Postgres)
	var wfCfg WebhookConfig
	redisKey := fmt.Sprintf("wf:webhookcfg:%s", workflowID)

	if redis.Client != nil {
		raw, err := redis.Client.Get(c.Request.Context(), redisKey).Bytes()
		if err == nil && len(raw) > 0 {
			json.Unmarshal(raw, &wfCfg)
		}
	}

	// Fallback: Se não estiver no Redis, lê do Postgres e aquece o cache
	if wfCfg.ActiveVersion == 0 {
		var workflow model.Workflow
		if err := h.db.Where("id = ?", workflowID).First(&workflow).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
			return
		}
		if workflow.ActiveVersion == 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "workflow não está publicado"})
			return
		}

		var wv model.WorkflowVersion
		if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, workflow.ActiveVersion).Order("created_at DESC").First(&wv).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "versão do workflow não encontrada"})
			return
		}

		var snapshot model.WorkflowSnapshot
		json.Unmarshal(wv.Snapshot, &snapshot)

		requireSig, hasRespondNode := extractWebhookFlags(snapshot.Nodes)
		wfCfg = WebhookConfig{
			ActiveVersion:    workflow.ActiveVersion,
			WebhookSecret:    workflow.WebhookSecret,
			RequireSignature: requireSig,
			HasRespondNode:   hasRespondNode,
			UserID:           workflow.CreatedByUserID,
			WorkspaceID:      workflow.WorkspaceID,
		}

		if redis.Client != nil {
			b, _ := json.Marshal(wfCfg)
			redis.Client.Set(c.Request.Context(), redisKey, b, 0)
		}
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload excede o limite máximo de 10MB"})
		return
	}
	defer c.Request.Body.Close()

	// Validação de Assinatura
	if wfCfg.RequireSignature && wfCfg.WebhookSecret != "" {
		sig := c.GetHeader("X-Autoyetu-Signature")
		if sig == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "header X-Autoyetu-Signature em falta"})
			return
		}

		mac := hmac.New(sha256.New, []byte(wfCfg.WebhookSecret))
		mac.Write(body)
		expectedSig := hex.EncodeToString(mac.Sum(nil))

		if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "assinatura HMAC inválida"})
			return
		}
	}

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     wfCfg.UserID,
		Version:    wfCfg.ActiveVersion,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
	}

	webhookData := map[string]any{
		"webhook": map[string]any{
			"method":  c.Request.Method,
			"headers": c.Request.Header,
			"body":    parseBody(body, c.GetHeader("Content-Type")),
			"path":    c.Request.URL.Path,
		},
	}

	// OTIMIZAÇÃO: Paralelizar o INSERT no Postgres com o RPush no Redis
	var wg sync.WaitGroup
	var insertErr error
	wg.Add(1)
	go func() {
		defer wg.Done()
		insertErr = h.db.Create(&execution).Error
	}()

	// === MODO SÍNCRONO (Respond to Webhook) ===
	if wfCfg.HasRespondNode && redis.Client != nil {
		syncCtx, syncCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer syncCancel()

		channel := fmt.Sprintf("webhook:response:%s", execution.ID)
		pubsub := redis.Client.Subscribe(syncCtx, channel)
		defer pubsub.Close()

		if _, err := pubsub.Receive(syncCtx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar subscrição Redis"})
			return
		}

		submitted := h.pool.Submit(orchestrator.Job{
			ExecutionID:    execution.ID,
			WorkflowID:     workflowID,
			UserID:         wfCfg.UserID,
			WorkspaceID:    wfCfg.WorkspaceID,
			Version:        wfCfg.ActiveVersion,
			InitialContext: webhookData,
			IsFreshJob:     true, // NOVO
		})
		wg.Wait() // Espera o INSERT terminar para garantir consistência caso o worker seja muito rápido

		if !submitted {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
			return
		}

		select {
		case msg := <-pubsub.Channel():
			var respData map[string]any
			if err := json.Unmarshal([]byte(msg.Payload), &respData); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "resposta malformada do workflow"})
				return
			}

			statusCode, _ := respData["statusCode"].(float64)
			status := int(statusCode)
			if status < 200 || status > 599 {
				status = 200
			}
			bodyStr, _ := respData["body"].(string)

			contentType := "application/json; charset=utf-8"
			if hdrs, ok := respData["headers"].([]any); ok {
				for _, hVal := range hdrs {
					if hm, ok := hVal.(map[string]any); ok {
						k, _ := hm["name"].(string)
						v, _ := hm["value"].(string)
						if k != "" {
							c.Header(k, v)
							if strings.EqualFold(k, "Content-Type") {
								contentType = v
							}
						}
					}
				}
			}

			c.Data(status, contentType, []byte(bodyStr))
			return

		case <-syncCtx.Done():
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "workflow execution timed out waiting for response"})
			return
		}
	}

	// === MODO ASSÍNCRONO (Padrão) ===
	submitted := h.pool.Submit(orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         wfCfg.UserID,
		WorkspaceID:    wfCfg.WorkspaceID,
		Version:        wfCfg.ActiveVersion,
		InitialContext: webhookData,
		IsFreshJob:     true, // NOVO
	})
	wg.Wait()

	if insertErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução"})
		return
	}
	if !submitted {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "webhook recebido, execução iniciada",
		"execution_id": execution.ID,
	})
}

func (h *WebhookHandler) TestTrigger(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	workflowID := c.Param("workflowId")

	var workflow model.Workflow
	if err := h.db.Where("id = ? AND workspace_id = ?", workflowID, workspaceID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload excede o limite máximo de 10MB"})
		return
	}
	defer c.Request.Body.Close()

	version := workflow.DraftVersion
	var wv model.WorkflowVersion
	if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "versão do workflow não encontrada"})
		return
	}

	var snapshot model.WorkflowSnapshot
	json.Unmarshal(wv.Snapshot, &snapshot)
	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     userID,
		Version:    version,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
	}
	if err := h.db.Create(&execution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução de teste"})
		return
	}

	webhookData := map[string]any{
		"$isTest": true,
		"webhook": map[string]any{
			"method":  c.Request.Method,
			"headers": c.Request.Header,
			"body":    parseBody(body, c.GetHeader("Content-Type")),
			"path":    c.Request.URL.Path,
		},
	}
	if h.pool != nil {
		submitted := h.pool.Submit(orchestrator.Job{
			ExecutionID:    execution.ID,
			WorkflowID:     workflowID,
			UserID:         userID,
			WorkspaceID:    workspaceID,
			Version:        version,
			InitialContext: webhookData,
			IsFreshJob:     true, // NOVO
		})
		if !submitted {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
			return
		}
	} else {
		var nodes []orchestrator.NodeData
		var connections []orchestrator.ConnectionData
		go func() {
			_, err := h.engine.ExecuteWithOptions(context.Background(), workflowID, execution.ID, nodes, connections, userID, workspaceID, h.wsHub, webhookData, orchestrator.ExecutionOptions{})
			if err != nil {
				h.wsHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "failed"})
				return
			}
			h.wsHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "success"})
		}()
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "webhook de teste recebido, execução do rascunho iniciada",
		"execution_id": execution.ID,
	})
}

func parseBody(body []byte, contentType string) any {
	if len(body) == 0 {
		return nil
	}

	if len(contentType) > 0 && (contentType == "application/json" || contentType == "text/json") {
		var jsonBody any
		if err := json.Unmarshal(body, &jsonBody); err == nil {
			return jsonBody
		}
	}

	return string(body)
}
```

---

## `backend/internal/handler/workflow.go`

```go
package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type WorkflowHandler struct {
	db        *gorm.DB
	scheduler *scheduler.Scheduler
}

func NewWorkflowHandler(db *gorm.DB, sched *scheduler.Scheduler) *WorkflowHandler {
	return &WorkflowHandler{db: db, scheduler: sched}
}

// cacheWorkflowSnapshot salva o snapshot no Redis para leitura ultra-rápida pelos workers
func (h *WorkflowHandler) cacheWorkflowSnapshot(workflowID string, version int, snapshotBytes []byte) {
	if redis.Client == nil {
		return
	}
	key := fmt.Sprintf("wf:snapshot:%s:%d", workflowID, version)
	redis.Client.Set(context.Background(), key, snapshotBytes, 1*time.Hour)
}

// NOVO: Extrai as flags do webhook e cachefica para o handler do webhook não ir ao Postgres
func extractWebhookFlags(nodes []model.Node) (bool, bool) {
	requireSig := true
	hasRespondNode := false
	for _, n := range nodes {
		if n.Type == "WEBHOOK_TRIGGER" {
			if val, ok := n.Data["requireSignature"].(bool); ok {
				requireSig = val
			}
		}
		if n.Type == "RESPOND_TO_WEBHOOK" {
			hasRespondNode = true
		}
	}
	return requireSig, hasRespondNode
}

func (h *WorkflowHandler) cacheWebhookConfig(workflowID string, wf model.Workflow, snapshotBytes []byte) {
	if redis.Client == nil {
		return
	}
	var snapshot model.WorkflowSnapshot
	json.Unmarshal(snapshotBytes, &snapshot)

	requireSig, hasRespondNode := extractWebhookFlags(snapshot.Nodes)

	cfg := map[string]any{
		"active_version":     wf.ActiveVersion,
		"webhook_secret":     wf.WebhookSecret,
		"require_signature":  requireSig,
		"has_respond_node":   hasRespondNode,
		"created_by_user_id": wf.CreatedByUserID,
		"workspace_id":       wf.WorkspaceID,
	}
	b, _ := json.Marshal(cfg)
	redis.Client.Set(context.Background(), "wf:webhookcfg:"+workflowID, b, 0) // Sem TTL, invalidado no próximo publish
}

func (h *WorkflowHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")

	var req struct {
		Name     string  `json:"name" binding:"required,min=2,max=255"`
		FolderID *string `json:"folder_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workflow := model.Workflow{
		ID:              uuid.New().String(),
		Name:            req.Name,
		WorkspaceID:     workspaceID,
		CreatedByUserID: userID,
		FolderID:        req.FolderID,
		WebhookSecret:   uuid.New().String(),
		ActiveVersion:   0,
		DraftVersion:    1,
	}

	tx := h.db.Begin()
	if err := tx.Create(&workflow).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar workflow"})
		return
	}

	snapshot := model.WorkflowSnapshot{
		Nodes:       []model.Node{},
		Connections: []model.Connection{},
	}
	snapshotBytes, _ := json.Marshal(snapshot)

	wv := model.WorkflowVersion{
		WorkflowID: workflow.ID,
		Version:    1,
		AuthorID:   userID,
		Message:    "Workflow criado",
		Snapshot:   datatypes.JSON(snapshotBytes),
	}
	if err := tx.Create(&wv).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar versão inicial"})
		return
	}

	tx.Commit()

	h.cacheWorkflowSnapshot(workflow.ID, 1, snapshotBytes)

	c.JSON(http.StatusCreated, workflow)
}

func (h *WorkflowHandler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := strings.TrimSpace(c.Query("search"))
	folderID := c.Query("folder_id")
	all := c.Query("all") == "true" || folderID == "all" || folderID == "*"

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	query := h.db.Model(&model.Workflow{}).Where("workspace_id = ?", workspaceID)

	if search != "" {
		searchTerm := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(name) LIKE ?", searchTerm)

		if folderID != "" && folderID != "all" && folderID != "*" && !all {
			var allFolders []model.Folder
			h.db.Where("workspace_id = ?", workspaceID).Find(&allFolders)

			childrenMap := make(map[string][]string)
			for _, f := range allFolders {
				if f.ParentFolderID != nil {
					childrenMap[*f.ParentFolderID] = append(childrenMap[*f.ParentFolderID], f.ID)
				}
			}

			var descendantIDs []string
			descendantIDs = append(descendantIDs, folderID)

			queue := []string{folderID}
			for len(queue) > 0 {
				curr := queue[0]
				queue = queue[1:]
				for _, childID := range childrenMap[curr] {
					descendantIDs = append(descendantIDs, childID)
					queue = append(queue, childID)
				}
			}

			query = query.Where("folder_id IN ?", descendantIDs)
		}
	} else {
		if all {
			// Do not filter by folder_id, return workflows across all folders
		} else if folderID != "" {
			if folderID == "root" || folderID == "null" {
				query = query.Where("folder_id IS NULL")
			} else {
				query = query.Where("folder_id = ?", folderID)
			}
		} else {
			query = query.Where("folder_id IS NULL")
		}
	}

	var total int64
	query.Count(&total)

	var workflows []model.Workflow
	query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&workflows)

	folderPaths := make(map[string]string)
	if search != "" || all {
		var allFolders []model.Folder
		h.db.Where("workspace_id = ?", workspaceID).Find(&allFolders)

		folderMap := make(map[string]model.Folder)
		for _, f := range allFolders {
			folderMap[f.ID] = f
		}

		for _, wf := range workflows {
			if wf.FolderID != nil && folderPaths[*wf.FolderID] == "" {
				path := ""
				currID := *wf.FolderID
				for depth := 0; depth < 20 && currID != ""; depth++ {
					if f, ok := folderMap[currID]; ok {
						if path == "" {
							path = f.Name
						} else {
							path = f.Name + " / " + path
						}
						if f.ParentFolderID != nil {
							currID = *f.ParentFolderID
						} else {
							currID = ""
						}
					} else {
						break
					}
				}
				folderPaths[*wf.FolderID] = path
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"workflows":    workflows,
		"page":         page,
		"limit":        limit,
		"total":        total,
		"totalPages":   (total + int64(limit) - 1) / int64(limit),
		"folder_paths": folderPaths,
	})
}

func (h *WorkflowHandler) Get(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var workflow model.Workflow
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	version := workflow.DraftVersion
	if c.Query("version") == "active" && workflow.ActiveVersion > 0 {
		version = workflow.ActiveVersion
	}

	var wv model.WorkflowVersion
	if err := h.db.Where("workflow_id = ? AND version = ?", id, version).Order("created_at DESC").First(&wv).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "versão do workflow não encontrada"})
		return
	}

	var snapshot model.WorkflowSnapshot
	json.Unmarshal(wv.Snapshot, &snapshot)

	workflow.Nodes = snapshot.Nodes
	workflow.Connections = snapshot.Connections

	c.JSON(http.StatusOK, workflow)
}

func (h *WorkflowHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var workflow model.Workflow
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	var req struct {
		Name          *string            `json:"name"`
		WebhookSecret *string            `json:"webhook_secret"`
		Nodes         []model.Node       `json:"nodes"`
		Connections   []model.Connection `json:"connections"`
		FolderID      *string            `json:"folder_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for _, node := range req.Nodes {
		if varName, ok := node.Data["variableName"].(string); ok && strings.HasPrefix(varName, "__") {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("O nome da variável '%s' no node '%s' não pode começar com '__' (prefixo reservado do sistema).", varName, node.Name),
			})
			return
		}
	}

	tx := h.db.Begin()

	if req.Name != nil {
		workflow.Name = *req.Name
	}
	if req.WebhookSecret != nil && *req.WebhookSecret != "" {
		workflow.WebhookSecret = *req.WebhookSecret
	}
	if req.FolderID != nil {
		workflow.FolderID = req.FolderID
	}

	if workflow.ActiveVersion > 0 && workflow.ActiveVersion == workflow.DraftVersion {
		workflow.DraftVersion = workflow.DraftVersion + 1
	}

	snapshot := model.WorkflowSnapshot{
		Nodes:       req.Nodes,
		Connections: req.Connections,
	}
	snapshotBytes, _ := json.Marshal(snapshot)

	var existingWv model.WorkflowVersion
	if err := tx.Where("workflow_id = ? AND version = ?", workflow.ID, workflow.DraftVersion).Order("created_at DESC").First(&existingWv).Error; err == nil {
		existingWv.Snapshot = datatypes.JSON(snapshotBytes)
		existingWv.Message = "Rascunho atualizado"
		if err := tx.Save(&existingWv).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao atualizar rascunho"})
			return
		}
	} else {
		wv := model.WorkflowVersion{
			WorkflowID: workflow.ID,
			Version:    workflow.DraftVersion,
			AuthorID:   userID,
			Message:    "Rascunho atualizado",
			Snapshot:   datatypes.JSON(snapshotBytes),
		}
		if err := tx.Create(&wv).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao salvar nova versão do rascunho"})
			return
		}
	}

	var versionsToDelete []string
	tx.Model(&model.WorkflowVersion{}).
		Where("workflow_id = ?", workflow.ID).
		Order("version DESC").
		Offset(50).
		Pluck("id", &versionsToDelete)
	if len(versionsToDelete) > 0 {
		tx.Where("id IN ?", versionsToDelete).Delete(&model.WorkflowVersion{})
	}

	if err := tx.Save(&workflow).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao actualizar workflow"})
		return
	}

	tx.Commit()

	h.cacheWorkflowSnapshot(workflow.ID, workflow.DraftVersion, snapshotBytes)

	warnings := detectNamingConflicts(req.Nodes, req.Connections)
	workflow.Nodes = req.Nodes
	workflow.Connections = req.Connections

	c.JSON(http.StatusOK, gin.H{
		"workflow": workflow,
		"warnings": warnings,
	})
}

func (h *WorkflowHandler) Publish(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var req struct {
		Version int `json:"version"`
	}
	_ = c.ShouldBindJSON(&req)

	var workflow model.Workflow
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	var publishedSnapshotBytes []byte
	if req.Version > 0 {
		var wv model.WorkflowVersion
		if err := h.db.Where("workflow_id = ? AND version = ?", id, req.Version).Order("created_at DESC").First(&wv).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "versão especificada não encontrada"})
			return
		}
		workflow.ActiveVersion = req.Version
		publishedSnapshotBytes = wv.Snapshot
	} else {
		workflow.ActiveVersion = workflow.DraftVersion
		var draftWv model.WorkflowVersion
		if err := h.db.Where("workflow_id = ? AND version = ?", workflow.ID, workflow.DraftVersion).First(&draftWv).Error; err == nil {
			publishedSnapshotBytes = draftWv.Snapshot
		}
	}

	tx := h.db.Begin()
	if err := tx.Save(&workflow).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao publicar workflow"})
		return
	}

	tx.Model(&model.WorkflowVersion{}).
		Where("workflow_id = ? AND version = ?", workflow.ID, workflow.ActiveVersion).
		Update("message", "Versão publicada")
	tx.Commit()

	// OTIMIZAÇÃO: Cachear snapshot e config do webhook no Redis
	if len(publishedSnapshotBytes) > 0 {
		h.cacheWorkflowSnapshot(workflow.ID, workflow.ActiveVersion, publishedSnapshotBytes)
		h.cacheWebhookConfig(workflow.ID, workflow, publishedSnapshotBytes)
	}

	h.syncWorkflowSchedules(&workflow)

	c.JSON(http.StatusOK, gin.H{"message": "workflow publicado com sucesso", "active_version": workflow.ActiveVersion})
}

func (h *WorkflowHandler) ListVersions(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var workflow model.Workflow
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	var versions []model.WorkflowVersion
	h.db.Where("workflow_id = ?", id).Order("version DESC").Find(&versions)

	c.JSON(http.StatusOK, gin.H{"versions": versions})
}

func (h *WorkflowHandler) RestoreVersion(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")
	versionID := c.Param("versionId")

	var workflow model.Workflow
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	var oldVersion model.WorkflowVersion
	if err := h.db.Where("id = ? AND workflow_id = ?", versionID, id).First(&oldVersion).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "versão não encontrada"})
		return
	}

	workflow.DraftVersion = workflow.DraftVersion + 1

	newVersion := model.WorkflowVersion{
		WorkflowID: workflow.ID,
		Version:    workflow.DraftVersion,
		AuthorID:   userID,
		Message:    fmt.Sprintf("Restaurado da versão %d", oldVersion.Version),
		Snapshot:   oldVersion.Snapshot,
	}

	tx := h.db.Begin()
	if err := tx.Create(&newVersion).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao restaurar versão"})
		return
	}
	if err := tx.Save(&workflow).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao atualizar rascunho do workflow"})
		return
	}
	tx.Commit()

	h.cacheWorkflowSnapshot(workflow.ID, workflow.DraftVersion, oldVersion.Snapshot)

	c.JSON(http.StatusOK, gin.H{"message": "versão restaurada com sucesso", "new_draft_version": workflow.DraftVersion})
}

func (h *WorkflowHandler) syncWorkflowSchedules(workflow *model.Workflow) {
	if workflow.ActiveVersion == 0 {
		return
	}

	var wv model.WorkflowVersion
	if err := h.db.Where("workflow_id = ? AND version = ?", workflow.ID, workflow.ActiveVersion).Order("created_at DESC").First(&wv).Error; err != nil {
		return
	}

	var snapshot model.WorkflowSnapshot
	json.Unmarshal(wv.Snapshot, &snapshot)

	var cronExpr string
	for _, node := range snapshot.Nodes {
		if node.Type == "POLLING_TRIGGER" || node.Type == "CRON_TRIGGER" {
			nodeData := map[string]any(node.Data)
			if nodeData == nil {
				continue
			}

			interval := ""
			if v, ok := nodeData["pollInterval"].(string); ok && v != "" {
				interval = v
			} else if v, ok := nodeData["interval"].(string); ok && v != "" {
				interval = v
			}

			customCron := ""
			if v, ok := nodeData["cronExpression"].(string); ok {
				customCron = v
			}

			switch interval {
			case "1m":
				cronExpr = "*/1 * * * *"
			case "5m":
				cronExpr = "*/5 * * * *"
			case "15m":
				cronExpr = "*/15 * * * *"
			case "1h":
				cronExpr = "0 * * * *"
			case "cron":
				if customCron != "" {
					cronExpr = customCron
				}
			default:
				if interval != "" && strings.Contains(interval, "*") {
					cronExpr = interval
				} else if customCron != "" {
					cronExpr = customCron
				}
			}

			if cronExpr != "" {
				break
			}
		}
	}

	if h.scheduler != nil {
		h.scheduler.SyncWorkflowSchedule(workflow.ID, cronExpr, cronExpr != "")
	}
}

func (h *WorkflowHandler) Delete(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var workflow model.Workflow
	if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	h.db.Where("execution_id IN (SELECT id FROM executions WHERE workflow_id = ?)", id).Delete(&model.ExecutionLog{})
	h.db.Where("workflow_id = ?", id).Delete(&model.Execution{})
	h.db.Where("workflow_id = ?", id).Delete(&model.ScheduledWorkflow{})
	h.db.Where("workflow_id = ?", id).Delete(&model.WorkflowVersion{})
	h.db.Delete(&workflow)

	c.JSON(http.StatusOK, gin.H{"message": "workflow eliminado"})
}

func hasPath(nodes []model.Node, conns []model.Connection, from, to string) bool {
	adj := make(map[string][]string)
	for _, c := range conns {
		adj[c.FromNodeID] = append(adj[c.FromNodeID], c.ToNodeID)
	}

	visited := make(map[string]bool)
	queue := []string{from}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if curr == to {
			return true
		}
		if visited[curr] {
			continue
		}
		visited[curr] = true

		queue = append(queue, adj[curr]...)
	}
	return false
}

func detectNamingConflicts(nodes []model.Node, conns []model.Connection) []string {
	var conflicts []string
	byName := make(map[string][]model.Node)

	for _, n := range nodes {
		if varName, ok := n.Data["variableName"].(string); ok && varName != "" {
			byName[varName] = append(byName[varName], n)
		}
	}

	for name, group := range byName {
		if len(group) < 2 {
			continue
		}

		for i := 0; i < len(group); i++ {
			for j := i + 1; j < len(group); j++ {
				nodeA := group[i]
				nodeB := group[j]

				if !hasPath(nodes, conns, nodeA.ID, nodeB.ID) && !hasPath(nodes, conns, nodeB.ID, nodeA.ID) {
					conflicts = append(conflicts, fmt.Sprintf(
						"Os nodes '%s' e '%s' rodam em paralelo e usam o mesmo VariableName '%s'. Isso pode causar sobrescrita não-determinística. Considere renomear ou usar {{node.UUID.campo}}.",
						nodeA.Name, nodeB.Name, name,
					))
				} else {
					conflicts = append(conflicts, fmt.Sprintf(
						"Os nodes '%s' e '%s' compartilham o VariableName '%s'. O segundo irá sobrescrever os dados do primeiro.",
						nodeA.Name, nodeB.Name, name,
					))
				}
			}
		}
	}

	return conflicts
}
```

---

## `backend/internal/handler/workspace.go`

```go
package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkspaceHandler struct {
    db *gorm.DB
}

func NewWorkspaceHandler(db *gorm.DB) *WorkspaceHandler {
    return &WorkspaceHandler{db: db}
}

// List - Retorna todos os workspaces (Pessoal e Equipas) do utilizador autenticado
func (h *WorkspaceHandler) List(c *gin.Context) {
    userID := c.GetUint("userID")

    var workspaces []model.Workspace
    if err := h.db.
        Joins("JOIN workspace_members ON workspace_members.workspace_id = workspaces.id").
        Where("workspace_members.user_id = ?", userID).
        Find(&workspaces).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar workspaces"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"workspaces": workspaces})
}

// Create - Cria um novo Workspace do tipo "team"
func (h *WorkspaceHandler) Create(c *gin.Context) {
    userID := c.GetUint("userID")

    var req struct {
        Name string `json:"name" binding:"required,min=2,max=100"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    tx := h.db.Begin()

    ws := model.Workspace{
        ID:      uuid.New().String(),
        Name:    req.Name,
        Type:    "team",
        OwnerID: userID,
    }

    if err := tx.Create(&ws).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao criar workspace"})
        return
    }

    // Adiciona o criador como Admin do workspace
    member := model.WorkspaceMember{
        ID:          uuid.New().String(),
        WorkspaceID: ws.ID,
        UserID:      userID,
        Role:        "admin",
    }
    if err := tx.Create(&member).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao atribuir admin ao workspace"})
        return
    }

    tx.Commit()
    c.JSON(http.StatusCreated, ws)
}

// Invite - Convida um utilizador (por email) para um Workspace
func (h *WorkspaceHandler) Invite(c *gin.Context) {
    workspaceID := c.Param("id")
    inviterRole := c.GetString("workspaceRole")

    // Apenas admins do workspace podem convidar
    if inviterRole != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Apenas admins podem convidar utilizadores"})
        return
    }

    var req struct {
        Email string `json:"email" binding:"required,email"`
        Role  string `json:"role" binding:"required,oneof=editor viewer"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Procurar utilizador pelo email
    var user model.User
    if err := h.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Utilizador não encontrado no sistema"})
        return
    }

    // Verificar se já é membro
    var existing model.WorkspaceMember
    if err := h.db.Where("workspace_id = ? AND user_id = ?", workspaceID, user.ID).First(&existing).Error; err == nil {
        c.JSON(http.StatusConflict, gin.H{"error": "Utilizador já é membro deste workspace"})
        return
    }

    member := model.WorkspaceMember{
        ID:          uuid.New().String(),
        WorkspaceID: workspaceID,
        UserID:      user.ID,
        Role:        req.Role,
    }
    if err := h.db.Create(&member).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao adicionar membro"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"message": "Utilizador convidado com sucesso", "member": member})
}

// ListMembers - Lista os membros de um workspace
func (h *WorkspaceHandler) ListMembers(c *gin.Context) {
    workspaceID := c.Param("id")

    var members []model.WorkspaceMember
    if err := h.db.Preload("User").Where("workspace_id = ?", workspaceID).Find(&members).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar membros"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"members": members})
}

// UpdateMemberRole - Atualiza a role de um membro
func (h *WorkspaceHandler) UpdateMemberRole(c *gin.Context) {
    workspaceID := c.Param("id")
    userIDStr := c.Param("userId")
    inviterRole := c.GetString("workspaceRole")

    if inviterRole != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Apenas admins podem alterar roles"})
        return
    }

    var req struct {
        Role string `json:"role" binding:"required,oneof=admin editor viewer"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    var member model.WorkspaceMember
    if err := h.db.Where("workspace_id = ? AND user_id = ?", workspaceID, userIDStr).First(&member).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Membro não encontrado"})
        return
    }

    member.Role = req.Role
    h.db.Save(&member)

    c.JSON(http.StatusOK, gin.H{"message": "Role atualizada com sucesso"})
}
```

---

## `backend/internal/logger/logger.go`

```go
package logger

import (
	"log/slog"
	"os"
	"time"
)

type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

func Setup(level LogLevel) {
	var logLevel slog.Level
	switch level {
	case LogLevelDebug:
		logLevel = slog.LevelDebug
	case LogLevelInfo:
		logLevel = slog.LevelInfo
	case LogLevelWarn:
		logLevel = slog.LevelWarn
	case LogLevelError:
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})

	slog.SetDefault(slog.New(handler))
}

type WorkflowLog struct {
	Timestamp   time.Time `json:"timestamp"`
	ExecutionID string    `json:"execution_id"`
	WorkflowID  string    `json:"workflow_id"`
	NodeID      string    `json:"node_id,omitempty"`
	NodeType    string    `json:"node_type,omitempty"`
	Status      string    `json:"status"`
	Message     string    `json:"message"`
	Details     any       `json:"details,omitempty"`
	Duration    string    `json:"duration,omitempty"`
}

func LogWorkflowStarted(executionID, workflowID string) {
	slog.Info("Workflow iniciado",
		"component", "orchestrator",
		"execution_id", executionID,
		"workflow_id", workflowID,
	)
}

func LogNodeStarted(executionID, nodeID, nodeType string) {
	slog.Info("Node iniciado",
		"component", "orchestrator",
		"execution_id", executionID,
		"node_id", nodeID,
		"node_type", nodeType,
	)
}

func LogNodeCompleted(executionID, nodeID string, duration time.Duration) {
	slog.Info("Node concluído",
		"component", "orchestrator",
		"execution_id", executionID,
		"node_id", nodeID,
		"duration_ms", duration.Milliseconds(),
	)
}

func LogNodeFailed(executionID, nodeID, nodeType, reason string) {
	slog.Error("Node falhou",
		"component", "orchestrator",
		"execution_id", executionID,
		"node_id", nodeID,
		"node_type", nodeType,
		"reason", reason,
	)
}

func LogRetryAttempt(executionID, nodeID string, attempt, maxRetries int) {
	slog.Warn("Retry em andamento",
		"component", "retry",
		"execution_id", executionID,
		"node_id", nodeID,
		"attempt", attempt,
		"max_retries", maxRetries,
	)
}

func LogWorkflowCompleted(executionID string, duration time.Duration) {
	slog.Info("Workflow concluído",
		"component", "orchestrator",
		"execution_id", executionID,
		"duration_ms", duration.Milliseconds(),
	)
}

func LogWorkflowFailed(executionID, reason string) {
	slog.Error("Workflow falhou",
		"component", "orchestrator",
		"execution_id", executionID,
		"reason", reason,
	)
}
```

---

## `backend/internal/middleware/auth.go`

```go
package middleware

import (
	"net/http"
	"strings"

	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func AuthRequired(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		var token string

		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				token = parts[1]
			}
		}

		if token == "" {
			cookieToken, err := c.Cookie("token")
			if err == nil && cookieToken != "" {
				token = cookieToken
			}
		}

		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token não fornecido ou inválido"})
			return
		}

		claims, err := jwt.ValidateToken(token, secret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token inválido"})
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("userRole", claims.Role)
		c.Next()
	}
}

// AdminRequired garante que apenas utilizadores com role "admin" têm acesso
func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("userRole")
		if !exists || role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "acesso restrito a administradores"})
			return
		}
		c.Next()
	}
}
```

---

## `backend/internal/middleware/middleware.go`

```go
// Package middleware contains HTTP middleware functions.
package middleware
```

---

## `backend/internal/middleware/rate_limit.go`

```go
package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimit cria um middleware que limita execuções por workspace usando Redis
func RateLimit(redisClient *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if redisClient == nil {
			c.Next()
			return
		}

		workspaceID := c.GetString("workspaceID")
		if workspaceID == "" {
			c.Next()
			return
		}

		key := fmt.Sprintf("ratelimit:exec:%s", workspaceID)
		ctx := c.Request.Context()

		count, err := redisClient.Incr(ctx, key).Result()
		if err != nil {
			// Se o Redis falhar, preferimos permitir a execução a negar (fail-open)
			c.Next()
			return
		}

		if count == 1 {
			redisClient.Expire(ctx, key, window)
		}

		if count > int64(limit) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit excedido. Muitas execuções disparadas em pouco tempo.",
			})
			return
		}

		c.Next()
	}
}
```

---

## `backend/internal/middleware/workspace.go`

```go
package middleware

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// WorkspaceResolver garante que o utilizador tem acesso ao Workspace solicitado
// e injeta o ID no contexto. Se não for enviado, usa o Personal Space.
func WorkspaceResolver(db *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetUint("userID")
        workspaceID := c.GetHeader("X-Workspace-ID")

        var member model.WorkspaceMember

        // Se não veio no header, busca o Personal Space do utilizador
        if workspaceID == "" {
            var ws model.Workspace
            if err := db.Where("owner_id = ? AND type = ?", userID, "personal").First(&ws).Error; err != nil {
                c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Nenhum workspace pessoal encontrado"})
                return
            }
            workspaceID = ws.ID
        }

        // Verifica se o utilizador tem acesso ao workspace solicitado
        if err := db.Where("workspace_id = ? AND user_id = ?", workspaceID, userID).First(&member).Error; err != nil {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Sem acesso a este workspace"})
            return
        }

        // Injeta no contexto para os handlers usarem
        c.Set("workspaceID", workspaceID)
        c.Set("workspaceRole", member.Role)
        c.Next()
    }
}
```

---

## `backend/internal/model/credential.go`

```go
package model

import (
	"time"

	"gorm.io/gorm"
)

type Credential struct {
    ID        string         `json:"id" gorm:"type:uuid;primaryKey"`
    Name      string         `json:"name" gorm:"size:255;not null"`
    Value     string         `json:"value,omitempty" gorm:"type:text"`
    Type      string         `json:"type" gorm:"size:50;not null"`
    
    WorkspaceID     string         `json:"workspace_id" gorm:"type:uuid;not null;index"`
    Workspace       Workspace      `json:"-" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    CreatedByUserID uint           `json:"created_by_user_id" gorm:"not null"`
    User            User           `json:"user,omitempty" gorm:"foreignKey:CreatedByUserID;constraint:OnDelete:SET NULL"`

    OAuthAppID   *string    `json:"oauth_app_id,omitempty" gorm:"type:uuid"`
    OAuthApp     *OAuthApp  `json:"oauth_app,omitempty" gorm:"foreignKey:OAuthAppID;constraint:OnDelete:SET NULL"`

    AccessToken  *string    `json:"-" gorm:"type:text"`
    RefreshToken *string    `json:"-" gorm:"type:text"`
    TokenExpiry  *time.Time `json:"token_expiry,omitempty"`
    Provider     string     `json:"provider,omitempty" gorm:"size:50"`

    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
    UsageCount int64         `json:"usage_count" gorm:"-"`
}

type CreateCredentialRequest struct {
    Name  string `json:"name" binding:"required,min=2,max=255"`
    Value string `json:"value"`
    Type  string `json:"type" binding:"required"`
}
```

---

## `backend/internal/model/custom_node.go`

```go
package model

import (
	"time"
)

type CustomNodeType string

const (
	CustomNodeHTTP CustomNodeType = "HTTP"
	CustomNodeExpr CustomNodeType = "EXPR"
)

type CustomNode struct {
	ID              string         `json:"id" gorm:"type:uuid;primaryKey"`
	UserID          uint           `json:"user_id" gorm:"not null"`
	WorkspaceID     string         `json:"workspace_id" gorm:"type:uuid;not null;index"`
	Name            string         `json:"name" gorm:"type:varchar(255);not null"`
	Type            CustomNodeType `json:"type" gorm:"type:varchar(50);not null"`
	Descriptor      JSON           `json:"descriptor" gorm:"type:jsonb;not null"`
	ExecutionConfig JSON           `json:"execution_config" gorm:"type:jsonb;not null"`

	// === CAMPOS DE VERSIONAMENTO ===
	ActiveVersion int `json:"active_version" gorm:"default:0"`
	DraftVersion  int `json:"draft_version" gorm:"default:1"`

	// === NOVOS CAMPOS HIERÁRQUICOS ===
	IntegrationID string `json:"integration_id" gorm:"type:varchar(100);index"` // ex: "custom_http_my_api"
	GroupID       string `json:"group_id" gorm:"type:varchar(100)"`             // ex: "custom_actions"

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	User      *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
}
```

---

## `backend/internal/model/custom_node_version.go`

```go
package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CustomNodeVersionStatus string

const (
	CustomNodeVersionDraft     CustomNodeVersionStatus = "DRAFT"
	CustomNodeVersionPublished CustomNodeVersionStatus = "PUBLISHED"
)

// CustomNodeVersion guarda o snapshot completo de um custom node numa dada versão
type CustomNodeVersion struct {
	ID              string                  `json:"id" gorm:"type:uuid;primaryKey"`
	CustomNodeID    string                  `json:"custom_node_id" gorm:"type:uuid;not null;index"`
	CustomNode      CustomNode              `json:"-" gorm:"foreignKey:CustomNodeID;constraint:OnDelete:CASCADE"`
	Version         int                     `json:"version" gorm:"not null"`
	Status          CustomNodeVersionStatus `json:"status" gorm:"type:varchar(20);not null;default:'DRAFT'"`
	Name            string                  `json:"name" gorm:"type:varchar(255);not null"`
	Description     string                  `json:"description" gorm:"type:text"`
	Descriptor      JSON                    `json:"descriptor" gorm:"type:jsonb;not null"`
	ExecutionConfig JSON                    `json:"execution_config" gorm:"type:jsonb;not null"`
	AuthorID        uint                    `json:"author_id"`
	CreatedAt       time.Time               `json:"created_at"`
}

func (cnv *CustomNodeVersion) BeforeCreate(tx *gorm.DB) (err error) {
	if cnv.ID == "" {
		cnv.ID = uuid.New().String()
	}
	return
}
```

---

## `backend/internal/model/execution.go`

```go
package model

import (
	"time"

	"gorm.io/datatypes"
)

type Execution struct {
	ID          string         `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID  string         `json:"workflow_id" gorm:"type:uuid;not null"`
	Workflow    Workflow       `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
	UserID      uint           `json:"user_id" gorm:"not null"`
	Version     int            `json:"version" gorm:"default:0"`
	Status      string         `json:"status" gorm:"size:20;default:QUEUED;index:idx_exec_waiting"`
	Error       *string        `json:"error,omitempty" gorm:"type:text"`
	Output      datatypes.JSON `json:"output,omitempty" gorm:"type:jsonb"`
	StartedAt   time.Time      `json:"started_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	DurationMs  int64          `json:"duration_ms" gorm:"default:0"`

	// Human-in-the-loop & Stateful Wait
	PausedNodeID   string     `json:"paused_node_id,omitempty" gorm:"size:255"`
	ResumeApproved bool       `json:"resume_approved" gorm:"default:false"`
	ResumeAt       *time.Time `json:"resume_at,omitempty" gorm:"index:idx_exec_waiting"`

	// Sub-workflows (Call Workflow) - Usamos ponteiros (*string) para que possam ser NULL na base de dados
	ParentExecutionID *string `json:"parent_execution_id,omitempty" gorm:"type:uuid;index"`
	ParentWorkflowID  *string `json:"parent_workflow_id,omitempty" gorm:"type:uuid"`
	ParentNodeID      string  `json:"parent_node_id,omitempty" gorm:"size:255"`
	ChildExecutionID  *string `json:"child_execution_id,omitempty" gorm:"type:uuid"`

	// NOVO: Identifica o modo de execução para o frontend ("", "single", "upto", "from")
	TestMode string `json:"test_mode,omitempty" gorm:"size:20"`

	InngestEventID string    `json:"event_id,omitempty" gorm:"size:255"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ExecutionLog struct {
	ID           string     `json:"id" gorm:"primaryKey"`
	ExecutionID  string     `json:"execution_id" gorm:"index;not null"`
	Execution    Execution  `json:"execution,omitempty" gorm:"foreignKey:ExecutionID;constraint:OnDelete:CASCADE"`
	NodeID       string     `json:"node_id" gorm:"index"`
	RunIndex     int        `json:"run_index" gorm:"default:0"`
	NodeType     string     `json:"node_type,omitempty"`
	NodeName     string     `json:"node_name" gorm:"size:255"`
	StepOrder    int        `json:"step_order"`
	Status       string     `json:"status" gorm:"size:20"`
	Level        string     `json:"level" gorm:"size:10"`
	Message      string     `json:"message" gorm:"type:text"`
	DurationMs   int64      `json:"duration_ms"`
	Details      JSON       `json:"details,omitempty" gorm:"type:jsonb"`
	RetryCount   int        `json:"retry_count"`
	ErrorMessage string     `json:"error_message" gorm:"type:text"`
	StartedAt    time.Time  `json:"started_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at" gorm:"index"`
}

type NodeIOData struct {
	ID          string    `json:"id" gorm:"type:uuid;primaryKey"`
	ExecutionID string    `json:"execution_id" gorm:"index;not null"`
	Execution   Execution `json:"-" gorm:"foreignKey:ExecutionID;constraint:OnDelete:CASCADE"`
	NodeID      string    `json:"node_id" gorm:"index;not null"`
	RunIndex    int       `json:"run_index" gorm:"default:0"`
	InputData   JSON      `json:"input_data,omitempty" gorm:"type:jsonb"`
	OutputData  JSON      `json:"output_data,omitempty" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at" gorm:"index"`
}
```

---

## `backend/internal/model/folder.go`

```go
package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Folder struct {
    ID            string    `json:"id" gorm:"type:uuid;primaryKey"`
    WorkspaceID   string    `json:"workspace_id" gorm:"type:uuid;not null;index"`
    Workspace     Workspace `json:"-" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    ParentFolderID *string  `json:"parent_folder_id,omitempty" gorm:"type:uuid;index"`
    ParentFolder  *Folder   `json:"-" gorm:"foreignKey:ParentFolderID;constraint:OnDelete:CASCADE"`
    Name          string    `json:"name" gorm:"size:255;not null"`
    CreatedAt     time.Time `json:"created_at"`
    UpdatedAt     time.Time `json:"updated_at"`
}

func (f *Folder) BeforeCreate(tx *gorm.DB) (err error) {
    if f.ID == "" {
        f.ID = uuid.New().String()
    }
    return
}
```

---

## `backend/internal/model/oauth_app.go`

```go
package model

import (
	"time"

	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// OAuthApp armazena as configurações de um provedor OAuth2 cadastrado pelo usuário
type OAuthApp struct {
    ID           string    `json:"id" gorm:"type:uuid;primaryKey"`
    UserID       uint      `json:"user_id" gorm:"not null"`
    User         User      `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:SET NULL"` // Se o user for apagado, a app fica no workspace
    
    WorkspaceID  string    `json:"workspace_id" gorm:"type:uuid;not null;index"`
    Workspace    Workspace `json:"-" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    
    Name         string    `json:"name" gorm:"size:255;not null"` // Ex: "Minha App do Notion"
    
    ClientID     string    `json:"client_id" gorm:"type:text;not null"`
    ClientSecret string    `json:"client_secret,omitempty" gorm:"type:text;not null"` // Encriptado no hook BeforeCreate/BeforeUpdate
    
    AuthURL      string    `json:"auth_url" gorm:"type:text;not null"`
    TokenURL     string    `json:"token_url" gorm:"type:text;not null"`
    Scopes       string    `json:"scopes" gorm:"type:text"` // Ex: "read:posts write:posts"
    
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

// BeforeCreate hook para gerar UUID e encriptar o ClientSecret antes de salvar no banco
func (oa *OAuthApp) BeforeCreate(tx *gorm.DB) error {
    if oa.ID == "" {
        oa.ID = uuid.New().String()
    }
    if oa.ClientSecret != "" {
        encrypted, err := encryption.Encrypt(oa.ClientSecret)
        if err != nil {
            return err
        }
        oa.ClientSecret = encrypted
    }
    return nil
}

// BeforeUpdate hook para encriptar o ClientSecret se ele foi alterado
func (oa *OAuthApp) BeforeUpdate(tx *gorm.DB) error {
    if oa.ClientSecret != "" && len(oa.ClientSecret) < 100 { // Validação simples para não encriptar 2x
        encrypted, err := encryption.Encrypt(oa.ClientSecret)
        if err != nil {
            return err
        }
        oa.ClientSecret = encrypted
    }
    return nil
}
```

---

## `backend/internal/model/schedule.go`

```go
package model

import "time"

type ScheduledWorkflow struct {
	ID         string     `json:"id" gorm:"primaryKey"`
	WorkflowID string     `json:"workflow_id" gorm:"type:uuid;not null"`
	CronExpr   string     `json:"cron_expr" gorm:"size:100;not null"`
	Enabled    bool       `json:"enabled" gorm:"default:true"`
	LastRun    *time.Time `json:"last_run,omitempty"`
	NextRun    *time.Time `json:"next_run,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}
```

---

## `backend/internal/model/user.go`

```go
package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
    ID           uint           `json:"id" gorm:"primaryKey"`
    Name         string         `json:"name" gorm:"size:100;not null"`
    Email        string         `json:"email" gorm:"size:255;uniqueIndex;not null"`
    PasswordHash string         `json:"-" gorm:"size:255;not null"`
    Role         string         `json:"role" gorm:"size:20;default:user"`
    CreatedAt    time.Time      `json:"created_at"`
    UpdatedAt    time.Time      `json:"updated_at"`
    DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// AfterCreate hook: Cria automaticamente o "Personal Space" para o utilizador
func (u *User) AfterCreate(tx *gorm.DB) (err error) {
    workspace := Workspace{
        Name:    "Personal Space",
        Type:    "personal",
        OwnerID: u.ID,
    }
    if err = tx.Create(&workspace).Error; err != nil {
        return err
    }

    member := WorkspaceMember{
        WorkspaceID: workspace.ID,
        UserID:      u.ID,
        Role:        "admin",
    }
    if err = tx.Create(&member).Error; err != nil {
        return err
    }
    return nil
}
```

---

## `backend/internal/model/workflow.go`

```go
package model

import (
	"database/sql/driver"
	"fmt"
	"time"

	json "github.com/goccy/go-json"
)

type Workflow struct {
	ID              string    `json:"id" gorm:"type:uuid;primaryKey"`
	Name            string    `json:"name" gorm:"size:255;not null"`
	WorkspaceID     string    `json:"workspace_id" gorm:"type:uuid;not null;index"`
	Workspace       Workspace `json:"-" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
	CreatedByUserID uint      `json:"created_by_user_id" gorm:"not null"`
	User            User      `json:"user,omitempty" gorm:"foreignKey:CreatedByUserID;constraint:OnDelete:SET NULL"`
	FolderID        *string   `json:"folder_id,omitempty" gorm:"type:uuid;index"`
	Folder          *Folder   `json:"folder,omitempty" gorm:"foreignKey:FolderID;constraint:OnDelete:SET NULL"`
	WebhookSecret   string    `json:"webhook_secret,omitempty" gorm:"type:varchar(255)"`

	ActiveVersion int `json:"active_version" gorm:"default:0"`
	DraftVersion  int `json:"draft_version" gorm:"default:1"`

	// Transitório (não guardado na BD, vem do Snapshot)
	Nodes       []Node       `json:"nodes,omitempty" gorm:"-"`
	Connections []Connection `json:"connections,omitempty" gorm:"-"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Node struct {
	ID           string      `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID   string      `json:"workflow_id" gorm:"type:uuid;not null"`
	Name         string      `json:"name" gorm:"size:255;not null"`
	Type         string      `json:"type" gorm:"size:50;not null"`
	PositionX    float64     `json:"position_x"`
	PositionY    float64     `json:"position_y"`
	Data         JSON        `json:"data" gorm:"type:jsonb"`
	CredentialID *string     `json:"credential_id" gorm:"type:uuid"`
	Credential   *Credential `json:"credential,omitempty" gorm:"foreignKey:CredentialID;constraint:OnDelete:SET NULL"`
	Version      int         `json:"version" gorm:"default:0"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

func (n *Node) UnmarshalJSON(data []byte) error {
	type Alias Node
	aux := &struct {
		Position *struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		} `json:"position"`
		*Alias
	}{
		Alias: (*Alias)(n),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Position != nil {
		n.PositionX = aux.Position.X
		n.PositionY = aux.Position.Y
	}
	return nil
}

func (n Node) MarshalJSON() ([]byte, error) {
	type Alias Node
	return json.Marshal(&struct {
		Alias
		Position map[string]float64 `json:"position"`
	}{
		Alias: Alias(n),
		Position: map[string]float64{
			"x": n.PositionX,
			"y": n.PositionY,
		},
	})
}

type Connection struct {
	ID         string    `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID string    `json:"workflow_id" gorm:"type:uuid;not null"`
	FromNodeID string    `json:"from_node_id" gorm:"type:uuid;not null"`
	ToNodeID   string    `json:"to_node_id" gorm:"type:uuid;not null"`
	FromOutput string    `json:"from_output" gorm:"default:main"`
	ToInput    string    `json:"to_input" gorm:"default:main"`
	Version    int       `json:"version" gorm:"default:0"`
	CreatedAt  time.Time `json:"created_at"`
}

type JSON map[string]any

func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSON)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		strVal, isStr := value.(string)
		if !isStr {
			return fmt.Errorf("failed to scan JSON: %v", value)
		}
		bytes = []byte(strVal)
	}
	result := make(JSON)
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}
	*j = result
	return nil
}

func (j JSON) Value() (driver.Value, error) {
	if j == nil {
		return "{}", nil
	}
	return json.Marshal(j)
}
```

---

## `backend/internal/model/workflow_version.go`

```go
package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// WorkflowVersion guarda o snapshot completo de um workflow numa dada altura
type WorkflowVersion struct {
    ID          string         `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID  string         `json:"workflow_id" gorm:"type:uuid;not null;index"`
    Workflow    Workflow       `json:"-" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
    Version     int            `json:"version" gorm:"not null"`
    AuthorID    uint           `json:"author_id"`
    Message     string         `json:"message"` // "Corrigido bug do webhook"
    Snapshot    datatypes.JSON `json:"snapshot" gorm:"type:jsonb"`
    CreatedAt   time.Time      `json:"created_at"`
}

// WorkflowSnapshot é a estrutura dos dados guardados no JSON
type WorkflowSnapshot struct {
    Nodes       []Node       `json:"nodes"`
    Connections []Connection `json:"connections"`
}

func (wv *WorkflowVersion) BeforeCreate(tx *gorm.DB) (err error) {
    if wv.ID == "" {
        wv.ID = uuid.New().String()
    }
    return
}
```

---

## `backend/internal/model/workspace.go`

```go
package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Workspace struct {
    ID        string             `json:"id" gorm:"type:uuid;primaryKey"`
    Name      string             `json:"name" gorm:"size:255;not null"`
    Type      string             `json:"type" gorm:"size:20;not null;default:personal"` // 'personal' ou 'team'
    OwnerID   uint               `json:"owner_id" gorm:"not null"`
    Owner     User               `json:"owner,omitempty" gorm:"foreignKey:OwnerID;constraint:OnDelete:CASCADE"`
    Members   []WorkspaceMember  `json:"members,omitempty" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    Folders   []Folder           `json:"folders,omitempty" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    CreatedAt time.Time          `json:"created_at"`
    UpdatedAt time.Time          `json:"updated_at"`
}

type WorkspaceMember struct {
    ID          string    `json:"id" gorm:"type:uuid;primaryKey"`
    WorkspaceID string    `json:"workspace_id" gorm:"type:uuid;not null;uniqueIndex:idx_workspace_user_unique"`
    Workspace   Workspace `json:"-" gorm:"foreignKey:WorkspaceID;constraint:OnDelete:CASCADE"`
    UserID      uint      `json:"user_id" gorm:"not null;uniqueIndex:idx_workspace_user_unique"`
    User        User      `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
    Role        string    `json:"role" gorm:"size:20;not null;default:editor"` // 'admin', 'editor', 'viewer'
    JoinedAt    time.Time `json:"joined_at"`
}

// Hook para gerar UUID automaticamente antes de criar
func (w *Workspace) BeforeCreate(tx *gorm.DB) (err error) {
    if w.ID == "" {
        w.ID = uuid.New().String()
    }
    return
}

func (wm *WorkspaceMember) BeforeCreate(tx *gorm.DB) (err error) {
    if wm.ID == "" {
        wm.ID = uuid.New().String()
    }
    return
}
```

---

## `backend/internal/node_definition/builtin_nodes.go`

```go
package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

// RegisterBuiltinNodes registers all built-in node types into the given registry.
func RegisterBuiltinNodes(reg *NodeRegistry) {
	// ── Triggers ──────────────────────────────────────────────
	reg.Register(ManualTriggerDescriptor, executors.ManualTrigger)
	reg.Register(WebhookTriggerDescriptor, executors.WebhookTrigger)
	reg.Register(PollingTriggerDescriptor, executors.PollingTrigger)
	reg.Register(CronTriggerDescriptor, executors.CronTrigger)

	// ── Core ──────────────────────────────────────────────────
	reg.Register(HTTPRequestDescriptor, executors.HTTPRequest)
	reg.Register(CallWorkflowDescriptor, executors.CallWorkflowExecutor)
	reg.Register(WaitNodeDescriptor, executors.WaitExecutor)
	RegisterRespondToWebhookNode(reg)

	// ── Data Transformation ───────────────────────────────────
	reg.Register(IfNodeDescriptor, executors.IfExecutor)
	reg.Register(SwitchNodeDescriptor, executors.SwitchExecutor)
	reg.Register(LoopNodeDescriptor, executors.LoopExecutor)
	reg.Register(SplitNodeDescriptor, executors.SplitExecutor)
	reg.Register(MergeNodeDescriptor, executors.MergeExecutor)
	reg.Register(EditFieldsNodeDescriptor, executors.EditFieldsExecutor)
	reg.Register(FilterNodeDescriptor, executors.FilterExecutor)
	reg.Register(AggregateNodeDescriptor, executors.AggregateExecutor)
	reg.Register(SortNodeDescriptor, executors.SortExecutor)
	reg.Register(LimitNodeDescriptor, executors.LimitExecutor)
	reg.Register(RemoveDuplicatesNodeDescriptor, executors.RemoveDuplicatesExecutor)
	reg.Register(DateTimeNodeDescriptor, executors.DateTimeExecutor)
	// ── Code Node (Sandbox) ────────────────────────────────────
	RegisterCodeNode(reg) // <--- ADICIONE ESTA LINHA
	// ── Human Review ──────────────────────────────────────────
	reg.Register(WaitApprovalDescriptor, executors.WaitApprovalExecutor)

	// ── AI Integrations ───────────────────────────────────────
	RegisterGeminiNodes(reg)

	// ── Coming Soon Integrations ──────────────────────────────
	reg.RegisterComingSoon(DiscordDescriptor)
	reg.RegisterComingSoon(SlackDescriptor)
	reg.RegisterComingSoon(GoogleFormTriggerDescriptor)
}

// ─── MANUAL TRIGGER ───────────────────────────────────────────

var ManualTriggerDescriptor = NodeDescriptor{
	Type:           "MANUAL_TRIGGER",
	DisplayName:    "Manual Trigger",
	Description:    "Runs the flow on clicking a button. Good for getting started quickly.",
	Icon:           "mouse-pointer",
	Category:       "trigger",
	RootCategoryID: "core",
	IntegrationID:  "manual",
	GroupID:        "manual_trigger",
	Version:        1,
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Manual Trigger",
			Placeholder: "e.g. Start Here",
			Description: "Custom name for this trigger node",
		},
	},
}

// ─── WEBHOOK TRIGGER ──────────────────────────────────────────

var WebhookTriggerDescriptor = NodeDescriptor{
	Type:           "WEBHOOK_TRIGGER",
	DisplayName:    "Webhook",
	Description:    "Runs the flow when a webhook is received (POST request).",
	Icon:           "webhook",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "webhook_trigger",
	GroupID:        "webhook_trigger",
	Version:        2, // Incrementado
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Webhook Trigger",
			Placeholder: "e.g. Receive Order",
			Description: "Custom name for this webhook node",
		},
		{
			DisplayName: "Require Signature (HMAC)",
			Name:        "requireSignature",
			Type:        "boolean",
			Default:     true, // Ativo por defeito
			Description: "If true, requests must include the X-Autoyetu-Signature header matching the workflow's Webhook Secret. Disable for public/unsecured endpoints.",
			Group:       "setting",
		},
	},
}

// ─── POLLING TRIGGER ──────────────────────────────────────────

var PollingTriggerDescriptor = NodeDescriptor{
	Type:           "POLLING_TRIGGER",
	DisplayName:    "Polling Trigger",
	Description:    "Checks an API for new items on a schedule and triggers the workflow only for new data using Redis deduplication.",
	Icon:           "refresh-cw",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "polling",
	GroupID:        "polling",
	Version:        1,
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Credentials:    []CredentialRef{{Name: "httpAuth", Required: false}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Polling Trigger",
			Description: "Custom name for this trigger node",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "polling",
			Description: "Reference in context: {{polling.polling_items}} or {{polling.count}}",
		},
		{
			DisplayName: "Method",
			Name:        "method",
			Type:        "options",
			Default:     "GET",
			Required:    true,
			Options: []OptionValue{
				{Name: "GET", Value: "GET"},
				{Name: "POST", Value: "POST"},
			},
			Description: "HTTP method to poll the endpoint",
		},
		{
			DisplayName: "URL",
			Name:        "url",
			Type:        "string",
			Required:    true,
			Placeholder: "https://api.example.com/items",
			Description: "The API URL to poll for new items",
		},
		{
			DisplayName: "Items Path (JSONPath)",
			Name:        "itemsPath",
			Type:        "string",
			Required:    true,
			Default:     "@this",
			Placeholder: "data.items or @this",
			Description: "JSONPath to the array of items in the API response (e.g. 'data.items' or '@this' for root array).",
		},
		{
			DisplayName: "Unique ID Path",
			Name:        "idPath",
			Type:        "string",
			Required:    true,
			Default:     "id",
			Placeholder: "id",
			Description: "JSONPath (relative to item) for the unique identifier used for Redis deduplication.",
		},
		{
			DisplayName: "Credential",
			Name:        "credentialId",
			Type:        "credential",
			Required:    false,
			Description: "Select an API Key, Bearer Token, or OAuth2 credential for authentication",
		},
		{
			DisplayName: "Authentication Type",
			Name:        "authType",
			Type:        "options",
			Default:     "bearer",
			Options: []OptionValue{
				{Name: "Header (Bearer)", Value: "bearer"},
				{Name: "Query Parameter", Value: "query"},
				{Name: "Header (API Key)", Value: "header"},
				{Name: "Basic Auth", Value: "basic"},
			},
			Description: "How to attach the credential value to the request",
		},
		{
			DisplayName: "Poll Interval",
			Name:        "pollInterval",
			Type:        "options",
			Default:     "5m",
			Options: []OptionValue{
				{Name: "Every 1 Minute", Value: "1m"},
				{Name: "Every 5 Minutes", Value: "5m"},
				{Name: "Every 15 Minutes", Value: "15m"},
				{Name: "Every 1 Hour", Value: "1h"},
				{Name: "Custom Cron Expression", Value: "cron"},
			},
			Description: "How often the system will automatically poll this API for new data",
		},
		{
			DisplayName: "Cron Expression",
			Name:        "cronExpression",
			Type:        "string",
			Placeholder: "*/10 * * * *",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{
					"pollInterval": {"cron"},
				},
			},
			Description: "Standard 5-part cron expression (e.g. '*/10 * * * *' for every 10 minutes)",
		},
	},
}

// ─── CRON TRIGGER ──────────────────────────────────────────────

var CronTriggerDescriptor = NodeDescriptor{
	Type:           "CRON_TRIGGER",
	DisplayName:    "Schedule Trigger (Cron)",
	Description:    "Triggers the workflow automatically on a specified time interval or cron schedule.",
	Icon:           "clock",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "schedule",
	GroupID:        "schedule",
	Version:        1,
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Schedule Trigger",
			Description: "Custom name for this schedule trigger node",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "schedule",
			Description: "Reference in context: {{schedule.timestamp}}",
		},
		{
			DisplayName: "Trigger Interval",
			Name:        "interval",
			Type:        "options",
			Default:     "5m",
			Required:    true,
			Options: []OptionValue{
				{Name: "Every 1 Minute", Value: "1m"},
				{Name: "Every 5 Minutes", Value: "5m"},
				{Name: "Every 15 Minutes", Value: "15m"},
				{Name: "Every 1 Hour", Value: "1h"},
				{Name: "Every Day at Midnight", Value: "0 0 * * *"},
				{Name: "Custom Cron Expression", Value: "cron"},
			},
			Description: "Frequency at which this workflow will run automatically",
		},
		{
			DisplayName: "Cron Expression",
			Name:        "cronExpression",
			Type:        "string",
			Placeholder: "0 9 * * 1-5",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{
					"interval": {"cron"},
				},
			},
			Description: "Standard 5-part cron expression (e.g. '0 9 * * 1-5' for Mon-Fri at 9 AM)",
		},
	},
}

// ─── HTTP REQUEST ─────────────────────────────────────────────

var HTTPRequestDescriptor = NodeDescriptor{
	Type:           "HTTP_REQUEST",
	DisplayName:    "HTTP Request",
	Description:    "Makes an HTTP request to any URL. Supports headers, query parameters, body, auth, and advanced options.",
	Icon:           "globe",
	Category:       "action",
	RootCategoryID: "core",
	IntegrationID:  "http_request",
	GroupID:        "http_requests",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}, {Name: "error", Type: "main"}},
	Credentials:    []CredentialRef{{Name: "httpAuth", Required: false}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Placeholder: "e.g. Fetch User Data",
			Description: "Custom name for this node to identify it in execution logs",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "httpRequest",
			Placeholder: "myApiCall",
			Description: "Use this name to reference the result in other nodes: {{variableName.httpResponse.data}}",
		},
		{
			DisplayName: "Method",
			Name:        "method",
			Type:        "options",
			Default:     "GET",
			Required:    true,
			Options: []OptionValue{
				{Name: "GET", Value: "GET"},
				{Name: "POST", Value: "POST"},
				{Name: "PUT", Value: "PUT"},
				{Name: "PATCH", Value: "PATCH"},
				{Name: "DELETE", Value: "DELETE"},
				{Name: "HEAD", Value: "HEAD"},
				{Name: "OPTIONS", Value: "OPTIONS"},
			},
			Description: "The HTTP method to use for this request",
		},
		{
			DisplayName: "URL",
			Name:        "url",
			Type:        "string",
			Required:    true,
			Placeholder: "https://api.example.com/endpoint",
			Description: "The URL to send the request to. Use {{variables}} for dynamic values.",
		},
		{
			DisplayName: "Send Headers",
			Name:        "sendHeaders",
			Type:        "boolean",
			Default:     false,
			Description: "Whether to include custom headers in the request",
		},
		{
			DisplayName: "Headers",
			Name:        "headers",
			Type:        "keyValuePairs",
			Description: "Custom headers to include in the request",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendHeaders": {true}},
			},
		},
		{
			DisplayName: "Send Query Parameters",
			Name:        "sendQueryParams",
			Type:        "boolean",
			Default:     false,
			Description: "Whether to include query parameters in the URL",
		},
		{
			DisplayName: "Query Parameters",
			Name:        "queryParams",
			Type:        "keyValuePairs",
			Description: "Query parameters to append to the URL",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendQueryParams": {true}},
			},
		},
		{
			DisplayName: "Send Body",
			Name:        "sendBody",
			Type:        "boolean",
			Default:     false,
			Description: "Whether to include a body in the request",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"method": {"POST", "PUT", "PATCH"}},
			},
		},
		{
			DisplayName: "Content Type",
			Name:        "contentType",
			Type:        "options",
			Default:     "json",
			Options: []OptionValue{
				{Name: "JSON", Value: "json"},
				{Name: "Form URL-encoded", Value: "form-urlencoded"},
				{Name: "Multipart / Form-Data", Value: "multipart"},
				{Name: "Raw / Custom", Value: "raw"},
			},
			Description: "The format of the request body",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendBody": {true}},
			},
		},
		{
			DisplayName: "Body",
			Name:        "body",
			Type:        "json",
			Description: "Request body content. Use {{variables}} for dynamic values.",
			Placeholder: `{"key": "value"}`,
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendBody": {true}},
			},
		},
		{
			DisplayName: "Credential",
			Name:        "credentialId",
			Type:        "string",
			Description: "Credential to use for authentication (adds Authorization header)",
		},
		{
			DisplayName: "Auth Type",
			Name:        "authType",
			Type:        "options",
			Default:     "bearer",
			Options: []OptionValue{
				{Name: "Bearer Token", Value: "bearer"},
				{Name: "Basic Auth", Value: "basic"},
				{Name: "Custom Header", Value: "header"},
			},
			Description: "How credentials are applied to the request header",
		},
		{
			DisplayName: "Pagination Strategy",
			Name:        "paginationStrategy",
			Type:        "options",
			Default:     "none",
			Options: []OptionValue{
				{Name: "None", Value: "none"},
				{Name: "Cursor / Next URL", Value: "cursor"},
				{Name: "Page Number", Value: "page"},
				{Name: "Offset", Value: "offset"},
			},
			Description: "Automatically fetch multiple pages of results",
		},
		{
			DisplayName: "Next Page Token / Path",
			Name:        "tokenPath",
			Type:        "string",
			Placeholder: "next_cursor (or meta.next_url)",
			Description: "JSON path to extract next page cursor or URL from response body",
			DisplayOptions: &DisplayRule{
				Hide: map[string][]any{"paginationStrategy": {"none"}},
			},
		},
		{
			DisplayName: "Max Pages",
			Name:        "maxPages",
			Type:        "number",
			Default:     float64(5),
			Description: "Maximum number of pages to fetch automatically (max 100)",
			DisplayOptions: &DisplayRule{
				Hide: map[string][]any{"paginationStrategy": {"none"}},
			},
		},
		{
			DisplayName: "Timeout (ms)",
			Name:        "timeout",
			Type:        "number",
			Default:     float64(30000),
			Description: "Maximum time to wait for a response in milliseconds",
			Group:       "setting",
		},
		{
			DisplayName: "Follow Redirects",
			Name:        "followRedirects",
			Type:        "boolean",
			Default:     true,
			Description: "Whether to automatically follow HTTP redirects",
			Group:       "setting",
		},
		{
			DisplayName: "Max Redirects",
			Name:        "maxRedirects",
			Type:        "number",
			Default:     float64(5),
			Description: "Maximum number of redirects to follow",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"followRedirects": {true}},
			},
		},
		{
			DisplayName: "Ignore SSL Errors",
			Name:        "ignoreSslErrors",
			Type:        "boolean",
			Default:     false,
			Description: "Allow connections to servers with invalid SSL certificates",
			Group:       "setting",
		},
		{
			DisplayName: "Response Format",
			Name:        "responseFormat",
			Type:        "options",
			Default:     "autodetect",
			Options: []OptionValue{
				{Name: "Auto-detect", Value: "autodetect"},
				{Name: "JSON", Value: "json"},
				{Name: "Text", Value: "text"},
			},
			Description: "How to parse the response body",
			Group:       "setting",
		},
		{
			DisplayName: "Include Response Headers",
			Name:        "includeHeaders",
			Type:        "boolean",
			Default:     false,
			Description: "Include the response headers in the output data",
			Group:       "setting",
		},
		{
			DisplayName: "Continue on Fail",
			Name:        "continueOnFail",
			Type:        "boolean",
			Default:     false,
			Description: "Continue the workflow through the main port even if this request fails",
			Group:       "setting",
		},
		{
			DisplayName: "Retry on Fail",
			Name:        "retryOnFail",
			Type:        "boolean",
			Default:     false,
			Description: "Retry the request even if the method is non-idempotent (POST, PUT, etc.)",
			Group:       "setting",
		},
		{
			DisplayName: "Max Tries",
			Name:        "maxTries",
			Type:        "number",
			Default:     float64(3),
			Description: "Maximum number of attempts for this node",
			Group:       "setting",
		},
		{
			DisplayName: "Retry Interval (ms)",
			Name:        "retryIntervalMs",
			Type:        "number",
			Default:     float64(1000),
			Description: "Initial wait time between retries in milliseconds (backoff multiplier is 2x)",
			Group:       "setting",
		},
		{
			DisplayName: "Cleaned Output",
			Name:        "cleanedOutput",
			Type:        "boolean",
			Default:     true,
			Description: "Simplify output visualization by stripping internal system keys and unpacking responses. Turn off for debugging.",
			Group:       "setting",
		},
	},
}

// ─── FLOW NODES (Data Transformation) ────────────────────────

var IfNodeDescriptor = NodeDescriptor{
	Type:           "IF",
	DisplayName:    "If / Else",
	Description:    "Branches the workflow based on a condition.",
	Icon:           "git-branch",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        2, // Incrementado
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "true", Type: "main"}, {Name: "false", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Mode",
			Name:        "mode",
			Type:        "options",
			Default:     "expression",
			Options: []OptionValue{
				{Name: "Expression (Go Template / Expr)", Value: "expression"},
				{Name: "Rules", Value: "rules"},
			},
		},
		{
			DisplayName: "Condition Expression",
			Name:        "condition",
			Type:        "string",
			Description: "Example: `items[0].age > 18 and items[0].active == true`",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"mode": {"expression"}},
			},
		},
		{
			DisplayName: "Rules",
			Name:        "rules",
			Type:        "collection",
			Description: "Define rules to evaluate. All rules must pass (AND logic).",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"mode": {"rules"}},
			},
			TypeOptions: map[string]any{
				"multipleValues": true,
			},
			// AQUI ESTÁ A ESTRUTURA INTERNA DE CADA REGRA:
			Properties: []NodeProperty{
				{
					DisplayName: "Field Path",
					Name:        "field",
					Type:        "string",
					Placeholder: "e.g. items.0.age",
					Required:    true,
				},
				{
					DisplayName: "Operator",
					Name:        "operator",
					Type:        "options",
					Default:     "eq",
					Options: []OptionValue{
						{Name: "Equal", Value: "eq"},
						{Name: "Not Equal", Value: "ne"},
						{Name: "Greater Than", Value: "gt"},
						{Name: "Less Than", Value: "lt"},
						{Name: "Greater or Equal", Value: "gte"},
						{Name: "Less or Equal", Value: "lte"},
						{Name: "Contains", Value: "contains"},
						{Name: "Starts With", Value: "startsWith"},
						{Name: "Is Empty", Value: "isEmpty"},
						{Name: "Is Not Empty", Value: "isNotEmpty"},
					},
				},
				{
					DisplayName: "Value",
					Name:        "value",
					Type:        "string",
					Placeholder: "e.g. 100 or active",
				},
			},
		},
	},
}

var SwitchNodeDescriptor = NodeDescriptor{
	Type:           "SWITCH",
	DisplayName:    "Switch",
	Description:    "Routes the workflow into one of many branches based on a value.",
	Icon:           "git-commit",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        3, // Incrementado
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	// O frontend deve ignorar este array estático se a flag "hasDynamicOutputs" estiver ativa
	Outputs: []PortDef{
		{Name: "default", Type: "main"},
	},
	// Nova flag mágica para o frontend
	Defaults: map[string]any{
		"hasDynamicOutputs": true,
	},
	Properties: []NodeProperty{
		{
			DisplayName: "Switch Value",
			Name:        "switchValue",
			Type:        "string",
			Description: "The value to evaluate (e.g. items.0.status or {{ myApi.data.type }})",
		},
		{
			DisplayName: "Cases",
			Name:        "cases",
			Type:        "collection",
			Default:     []any{map[string]any{"value": "option1"}},
			Description: "Add as many cases as you need. Each case generates a new output port.",
			TypeOptions: map[string]any{
				"multipleValues": true,
			},
			Properties: []NodeProperty{
				{
					DisplayName: "Value to Match",
					Name:        "value",
					Type:        "string",
					Placeholder: "e.g. pending",
					Required:    true,
				},
			},
		},
	},
}

var LoopNodeDescriptor = NodeDescriptor{
	Type:           "LOOP",
	DisplayName:    "Loop Over Items",
	Description:    "Executes a branch for each item in an array.",
	Icon:           "repeat",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "loop", Type: "main"}, {Name: "done", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "inputPath",
			Type:        "string",
			Placeholder: "$.myApi.httpResponse.data.items",
			Description: "JSONPath to the array in the context",
		},
		{
			DisplayName: "Max Iterations",
			Name:        "maxIterations",
			Type:        "number",
			Default:     float64(1000),
			Description: "Maximum number of items to process. Protects against excessively large arrays.",
		},
	},
}

var SplitNodeDescriptor = NodeDescriptor{
	Type:           "SPLIT",
	DisplayName:    "Parallel Split",
	Description:    "Executes all connected outgoing branches in parallel.",
	Icon:           "git-merge",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_combine",
	GroupID:        "combine_actions",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "branch_0", Type: "main"}, {Name: "branch_1", Type: "main"}, {Name: "branch_2", Type: "main"}},
	Properties:     []NodeProperty{},
}

var MergeNodeDescriptor = NodeDescriptor{
	Type:           "MERGE",
	DisplayName:    "Merge",
	Description:    "Waits for multiple branches to complete and merges their outputs.",
	Icon:           "git-pull-request",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_combine",
	GroupID:        "combine_actions",
	Version:        1,
	Inputs: []PortDef{
		{Name: "input_0", Type: "main"},
		{Name: "input_1", Type: "main"},
	},
	Outputs: []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Combination Strategy",
			Name:        "combinationStrategy",
			Type:        "options",
			Default:     "append",
			Options: []OptionValue{
				{Name: "Append (Array)", Value: "append"},
				{Name: "Merge (Object)", Value: "merge"},
				{Name: "Keep First", Value: "first"},
			},
		},
	},
}

var EditFieldsNodeDescriptor = NodeDescriptor{
	Type:           "EDIT_FIELDS",
	DisplayName:    "Edit Fields (Set)",
	Description:    "Modify, add, or set property fields on an array of items in the context.",
	Icon:           "edit-3",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_items",
	GroupID:        "items_actions",
	Version:        3, // Incrementado
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
			Placeholder: "e.g. items or users.list",
			Description: "JSONPath to the array of items you want to edit.",
		},
		{
			DisplayName: "Fields to Set",
			Name:        "fields",
			Type:        "collection",
			Default:     []any{}, // Diz ao frontend para iniciar vazio
			Description: "Fields to add or modify in each item of the array.",
			// TypeOptions avisa o frontend que pode adicionar múltiplas linhas
			TypeOptions: map[string]any{
				"multipleValues": true,
			},
			Properties: []NodeProperty{
				{
					DisplayName: "Name",
					Name:        "name",
					Type:        "string",
					Placeholder: "e.g. status",
					Required:    true,
				},
				{
					DisplayName: "Value",
					Name:        "value",
					Type:        "string",
					Placeholder: "e.g. active or {{ $json.name }}",
					Description: "The value to assign.",
				},
			},
		},
	},
}

var FilterNodeDescriptor = NodeDescriptor{
	Type:           "FILTER",
	DisplayName:    "Filter",
	Description:    "Filters data items based on condition criteria.",
	Icon:           "filter",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_items",
	GroupID:        "items_actions",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "kept", Type: "main"}, {Name: "discarded", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array to Filter",
			Name:        "arrayPath",
			Type:        "string",
			Description: "Path to the array in the context to filter (e.g. 'items' or 'myApi.httpResponse.data.users'). Leave empty to filter the entire context as a single item.",
			Placeholder: "items",
		},
		{
			DisplayName: "Mode",
			Name:        "mode",
			Type:        "options",
			Default:     "expression",
			Options: []OptionValue{
				{Name: "Expression (Go Template / Expr)", Value: "expression"},
				{Name: "Rules", Value: "rules"},
			},
		},
		{
			DisplayName: "Condition",
			Name:        "condition",
			Type:        "string",
			Description: "Expression evaluating to boolean. If filtering an array, use 'item' to refer to the current item (e.g. `item.active == true`)",
		},
	},
}
var AggregateNodeDescriptor = NodeDescriptor{
	Type:           "AGGREGATE",
	DisplayName:    "Aggregate",
	Description:    "Combines items from a context array into a list or computes math operations.",
	Icon:           "layers",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_combine",
	GroupID:        "combine_actions",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
		},
		{
			DisplayName: "Variable Name (Output)",
			Name:        "variableName",
			Type:        "string",
			Default:     "aggregateResult",
			Description: "Name to save the result in the context (e.g. {{aggregateResult.value}})",
		},
		{
			DisplayName: "Operation",
			Name:        "operation",
			Type:        "options",
			Default:     "aggregateAllItemData",
			Options: []OptionValue{
				{Name: "Aggregate All Items to List", Value: "aggregateAllItemData"},
				{Name: "Count", Value: "count"},
				{Name: "Sum", Value: "sum"},
				{Name: "Average", Value: "average"},
				{Name: "Min", Value: "min"},
				{Name: "Max", Value: "max"},
			},
		},
		{
			DisplayName: "Field to Aggregate",
			Name:        "fieldToAggregate",
			Type:        "string",
			Placeholder: "e.g. amount (used for sum, average, etc.)",
		},
	},
}

var SortNodeDescriptor = NodeDescriptor{
	Type:           "SORT",
	DisplayName:    "Sort",
	Description:    "Sorts an array of items in the context based on a target property.",
	Icon:           "arrow-down-up",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_ops",
	GroupID:        "ops_actions",
	Version:        2, // Incrementado
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
			Placeholder: "e.g. items or myApi.httpResponse.data.users",
			Description: "JSONPath to the array in the context to be sorted.",
		},
		{
			DisplayName: "Sort Field",
			Name:        "sortField",
			Type:        "string",
			Required:    true,
			Placeholder: "e.g. createdAt",
		},
		{
			DisplayName: "Order",
			Name:        "order",
			Type:        "options",
			Default:     "ascending",
			Options: []OptionValue{
				{Name: "Ascending (A-Z, 0-9)", Value: "ascending"},
				{Name: "Descending (Z-A, 9-0)", Value: "descending"},
			},
		},
	},
}

var LimitNodeDescriptor = NodeDescriptor{
	Type:           "LIMIT",
	DisplayName:    "Limit",
	Description:    "Restricts the number of items in a specific context array.",
	Icon:           "minimize-2",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_items",
	GroupID:        "items_actions",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
			Placeholder: "e.g. items or users.list",
		},
		{
			DisplayName: "Max Items",
			Name:        "maxItems",
			Type:        "number",
			Default:     float64(10),
		},
		{
			DisplayName: "Keep Items",
			Name:        "keep",
			Type:        "options",
			Default:     "first",
			Options: []OptionValue{
				{Name: "First N Items", Value: "first"},
				{Name: "Last N Items", Value: "last"},
			},
		},
	},
}

var RemoveDuplicatesNodeDescriptor = NodeDescriptor{
	Type:           "REMOVE_DUPLICATES",
	DisplayName:    "Remove Duplicates",
	Description:    "Removes duplicate items from a specific context array.",
	Icon:           "copy-slash",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_items",
	GroupID:        "items_actions",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
		},
		{
			DisplayName: "Key Field to Compare",
			Name:        "field",
			Type:        "string",
			Placeholder: "e.g. email (leave empty for full object comparison)",
		},
	},
}

var DateTimeNodeDescriptor = NodeDescriptor{
	Type:           "DATE_TIME",
	DisplayName:    "Date & Time",
	Description:    "Formats, adds/subtracts durations, or calculates date values.",
	Icon:           "calendar",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_ops",
	GroupID:        "ops_actions",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "dateTime",
			Description: "Name to store the result in the context (e.g. use {{dateTime.formattedDate}} in next nodes).",
		},
		{
			DisplayName: "Action",
			Name:        "action",
			Type:        "options",
			Default:     "getCurrentDate",
			Options: []OptionValue{
				{Name: "Get Current Date", Value: "getCurrentDate"},
				{Name: "Format Date", Value: "formatDate"},
				{Name: "Add Duration to Date", Value: "addToDate"},
				{Name: "Subtract Duration from Date", Value: "subtractFromDate"},
			},
		},
		{
			DisplayName: "Date String / Expression",
			Name:        "date",
			Type:        "string",
			Placeholder: "e.g. {{ .prev.createdAt }}",
			Description: "The date to operate on. If empty, uses the current date.",
		},
		{
			DisplayName: "Format",
			Name:        "format",
			Type:        "string",
			Default:     "2006-01-02 15:04:05",
			Description: "Go time format layout (e.g. 2006-01-02 15:04:05).",
		},
		{
			DisplayName: "Magnitude",
			Name:        "magnitude",
			Type:        "number",
			Default:     float64(1),
			Description: "The amount to add or subtract.",
		},
		{
			DisplayName: "Time Unit",
			Name:        "timeUnit",
			Type:        "options",
			Default:     "hours",
			Options: []OptionValue{
				{Name: "Seconds", Value: "seconds"},
				{Name: "Minutes", Value: "minutes"},
				{Name: "Hours", Value: "hours"},
				{Name: "Days", Value: "days"},
				{Name: "Months", Value: "months"},
				{Name: "Years", Value: "years"},
			},
		},
	},
}

// ─── HUMAN REVIEW NODE ───────────────────────────────────────

var WaitApprovalDescriptor = NodeDescriptor{
	Type:           "WAIT_APPROVAL",
	DisplayName:    "Wait for Approval",
	Description:    "Pauses the workflow until manually approved via API.",
	Icon:           "pause-circle",
	Category:       "flow",
	RootCategoryID: "human_review",
	IntegrationID:  "approvals",
	GroupID:        "approval_actions",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Wait for Approval",
			Placeholder: "e.g. Aprovar Pagamento",
			Description: "Pauses the workflow. Use POST /api/executions/:id/resume to continue.",
		},
	},
}

// ─── CORE SUBROUTINES ────────────────────────────────────────

var CallWorkflowDescriptor = NodeDescriptor{
	Type:           "CALL_WORKFLOW",
	DisplayName:    "Call Workflow",
	Description:    "Executes another workflow asynchronously and returns its output.",
	Icon:           "workflow",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_subroutines",
	GroupID:        "subroutines",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}, {Name: "error", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Call Workflow",
			Placeholder: "e.g. Validar User",
			Description: "Pauses this workflow and executes the target workflow. Resumes automatically when the child finishes.",
		},
		{
			DisplayName: "Target Workflow ID",
			Name:        "workflowId",
			Type:        "string",
			Required:    true,
			Placeholder: "UUID do workflow a chamar",
			Description: "The ID of the workflow to execute.",
		},
	},
}

// ─── WAIT DELAY NODE ─────────────────────────────────────────

var WaitNodeDescriptor = NodeDescriptor{
	Type:           "WAIT",
	DisplayName:    "Wait / Delay",
	Description:    "Pauses the workflow execution for a specified duration or until a target date/time.",
	Icon:           "clock",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_delays",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Wait",
			Description: "Custom name for this wait node",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "wait",
			Description: "Reference in context: {{wait.waited_seconds}}",
		},
		{
			DisplayName: "Wait Mode",
			Name:        "mode",
			Type:        "options",
			Default:     "duration",
			Required:    true,
			Options: []OptionValue{
				{Name: "Delay for a Duration (Relative)", Value: "duration"},
				{Name: "Wait Until Specific Date/Time (Absolute)", Value: "untilDate"},
			},
			Description: "Choose whether to wait for a fixed duration or until a specific date",
		},
		{
			DisplayName: "Amount",
			Name:        "amount",
			Type:        "number",
			Default:     float64(5),
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{
					"mode": {"duration"},
				},
			},
			Description: "Number of units to wait (e.g. 5, 10, or template {{input.delay}})",
		},
		{
			DisplayName: "Unit",
			Name:        "unit",
			Type:        "options",
			Default:     "seconds",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{
					"mode": {"duration"},
				},
			},
			Options: []OptionValue{
				{Name: "Seconds", Value: "seconds"},
				{Name: "Minutes", Value: "minutes"},
				{Name: "Hours", Value: "hours"},
				{Name: "Days", Value: "days"},
			},
			Description: "Time unit for duration delay",
		},
		{
			DisplayName: "Target Date / Time",
			Name:        "targetDate",
			Type:        "string",
			Placeholder: "2026-08-01T09:00:00Z or {{input.targetDate}}",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{
					"mode": {"untilDate"},
				},
			},
			Description: "ISO 8601 Timestamp or template variable until which to wait",
		},
	},
}

// ─── COMING SOON NODES ────────────────────────────────────────

var DiscordDescriptor = NodeDescriptor{
	Type:           "DISCORD",
	DisplayName:    "Send Message",
	Description:    "Send a message to Discord",
	Icon:           "/logos/discord.svg",
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "discord",
	GroupID:        "discord_messages",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties:     []NodeProperty{},
	ComingSoon:     true,
}

var SlackDescriptor = NodeDescriptor{
	Type:           "SLACK",
	DisplayName:    "Send Message",
	Description:    "Send a message to Slack",
	Icon:           "/logos/slack.svg",
	Category:       "action",
	RootCategoryID: "action",
	IntegrationID:  "slack",
	GroupID:        "slack_messages",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties:     []NodeProperty{},
	ComingSoon:     true,
}

var GoogleFormTriggerDescriptor = NodeDescriptor{
	Type:           "GOOGLE_FORM_TRIGGER",
	DisplayName:    "Form Submitted",
	Description:    "Runs the flow when a Google Form is submitted",
	Icon:           "/logos/googleform.svg",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "google_forms",
	GroupID:        "google_forms_triggers",
	Version:        1,
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties:     []NodeProperty{},
	ComingSoon:     true,
}
```

---

## `backend/internal/node_definition/catalog.go`

```go
package node_definition

// === CATÁLOGO NÍVEL 0 (Categorias Raiz) ===
var RootCategoriesCatalog = map[string]RootCategory{
	"triggers": {
		ID: "triggers", DisplayName: "Triggers", Icon: "zap", Order: 0,
	},
	"core": {
		ID: "core", DisplayName: "Core", Icon: "cpu", Order: 1,
	},
	"action": {
		ID: "action", DisplayName: "Actions", Icon: "box", Order: 2,
	},
	"data_transformation": {
		ID: "data_transformation", DisplayName: "Data Transformation", Icon: "shuffle", Order: 3,
	},
	"human_review": {
		ID: "human_review", DisplayName: "Human Review", Icon: "user-check", Order: 4,
	},
	"custom": {
		ID: "custom", DisplayName: "Custom Nodes", Icon: "sparkles", Order: 5,
	},
}

// === CATÁLOGO NÍVEL 1 (Integrações) ===
// Adicionado o campo RootCategoryID em cada uma
var IntegrationsCatalog = map[string]Integration{
	// Triggers
	"webhook_trigger": {ID: "webhook_trigger", RootCategoryID: "triggers", DisplayName: "Webhook", Icon: "webhook", Color: "#F59E0B", Order: 0},
	"schedule":        {ID: "schedule", RootCategoryID: "triggers", DisplayName: "Schedule", Icon: "clock", Color: "#F59E0B", Order: 1},
	"polling":         {ID: "polling", RootCategoryID: "triggers", DisplayName: "Polling", Icon: "refresh-cw", Color: "#F59E0B", Order: 2},

	// Core
	"http_request":     {ID: "http_request", RootCategoryID: "core", DisplayName: "HTTP Request", Icon: "globe", Color: "#3B82F6", Order: 0},
	"manual":           {ID: "manual", RootCategoryID: "core", DisplayName: "Manual Trigger", Icon: "mouse-pointer", Color: "#6B7280", Order: 1},
	"core_flow":        {ID: "core_flow", RootCategoryID: "core", DisplayName: "Core Flow", Icon: "git-branch", Color: "#3B82F6", Order: 2},
	"core_subroutines": {ID: "core_subroutines", RootCategoryID: "core", DisplayName: "Core Subroutines", Icon: "workflow", Color: "#3B82F6", Order: 3},

	// Actions (Integrações de IA, APIs, etc)
	"google_gemini": {
		ID: "google_gemini", RootCategoryID: "action", DisplayName: "Google Gemini", Icon: "/logos/gemini.svg", Color: "#4285F4", Order: 10,
	},
	"openai": {
		ID: "openai", RootCategoryID: "action", DisplayName: "OpenAI", Icon: "/logos/openai.svg", Color: "#10A37F", Order: 11, IsComingSoon: true,
	},
	"slack": {
		ID: "slack", RootCategoryID: "action", DisplayName: "Slack", Icon: "/logos/slack.svg", Color: "#4A154B", Order: 20, IsComingSoon: true,
	},
	"discord": {
		ID: "discord", RootCategoryID: "action", DisplayName: "Discord", Icon: "/logos/discord.svg", Color: "#5865F2", Order: 21, IsComingSoon: true,
	},

	// Data Transformation
	"data_transform_items":   {ID: "data_transform_items", RootCategoryID: "data_transformation", DisplayName: "Add or Remove Items", Icon: "filter", Color: "#8B5CF6", Order: 0},
	"data_transform_combine": {ID: "data_transform_combine", RootCategoryID: "data_transformation", DisplayName: "Combine & Split Data", Icon: "git-merge", Color: "#8B5CF6", Order: 1},
	"data_transform_ops":     {ID: "data_transform_ops", RootCategoryID: "data_transformation", DisplayName: "Data Operations & Math", Icon: "calculator", Color: "#8B5CF6", Order: 2},

	// Human Review
	"approvals": {ID: "approvals", RootCategoryID: "human_review", DisplayName: "Approvals", Icon: "user-check", Color: "#EC4899", Order: 0},
}

// === CATÁLOGO NÍVEL 2 (Action Groups) ===
var ActionGroupsCatalog = map[string]ActionGroup{
	// Gemini Groups
	"gemini_text_actions":        {ID: "gemini_text_actions", IntegrationID: "google_gemini", DisplayName: "Text Actions", Icon: "file-text", Order: 0},
	"gemini_image_actions":       {ID: "gemini_image_actions", IntegrationID: "google_gemini", DisplayName: "Image Actions", Icon: "image", Order: 1},
	"gemini_audio_actions":       {ID: "gemini_audio_actions", IntegrationID: "google_gemini", DisplayName: "Audio Actions", Icon: "music", Order: 2},
	"gemini_video_actions":       {ID: "gemini_video_actions", IntegrationID: "google_gemini", DisplayName: "Video Actions", Icon: "video", Order: 3},
	"gemini_document_actions":    {ID: "gemini_document_actions", IntegrationID: "google_gemini", DisplayName: "Document Actions", Icon: "file", Order: 4},
	"gemini_file_search_actions": {ID: "gemini_file_search_actions", IntegrationID: "google_gemini", DisplayName: "File Search Actions", Icon: "search", Order: 5},
	"gemini_media_file_actions":  {ID: "gemini_media_file_actions", IntegrationID: "google_gemini", DisplayName: "Media File Actions", Icon: "film", Order: 6},

	// Core / Flow Groups
	"http_requests":  {ID: "http_requests", IntegrationID: "http_request", DisplayName: "Requests", Icon: "globe", Order: 0},
	"manual_trigger": {ID: "manual_trigger", IntegrationID: "manual", DisplayName: "Manual", Icon: "mouse-pointer", Order: 0},
	"core_delays":    {ID: "core_delays", IntegrationID: "core_flow", DisplayName: "Delays", Icon: "clock", Order: 0},
	"core_logic":     {ID: "core_logic", IntegrationID: "core_flow", DisplayName: "Flow Control", Icon: "git-branch", Order: 1},
	"subroutines":    {ID: "subroutines", IntegrationID: "core_subroutines", DisplayName: "Subroutines", Icon: "workflow", Order: 0},

	// Data Transformation Groups
	"items_actions":   {ID: "items_actions", IntegrationID: "data_transform_items", DisplayName: "Items", Icon: "filter", Order: 0},
	"combine_actions": {ID: "combine_actions", IntegrationID: "data_transform_combine", DisplayName: "Combine", Icon: "git-merge", Order: 0},
	"ops_actions":     {ID: "ops_actions", IntegrationID: "data_transform_ops", DisplayName: "Operations", Icon: "calculator", Order: 0},

	// Human Review Groups
	"approval_actions": {ID: "approval_actions", IntegrationID: "approvals", DisplayName: "Actions", Icon: "user-check", Order: 0},
}
```

---

## `backend/internal/node_definition/code_node.go`

```go
package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

var CodeNodeDescriptor = NodeDescriptor{
	Type:           "CODE",
	DisplayName:    "Code",
	Description:    "Run custom JavaScript code to transform data or implement custom logic. Sandboxed and resource-limited.",
	Icon:           "code",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}, {Name: "error", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Placeholder: "e.g. Transform Data",
			Description: "Custom name for this code node",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "items", // Padrão para manter compatibilidade
			Description: "The name to store the result in the workflow context (e.g. use {{processedUsers[0]}} in next nodes).",
		},
		{
			DisplayName: "Execution Mode",
			Name:        "mode",
			Type:        "options",
			Default:     "once",
			Required:    true,
			Options: []OptionValue{
				{Name: "Run Once for All Items", Value: "once"},
				{Name: "Run Once for Each Item", Value: "item"},
			},
			Description: "In 'Once' mode, $input.all() returns all items. In 'Each Item' mode, the code runs N times with $input.first() being the current item.",
		},

		{
			DisplayName: "JavaScript Code",
			Name:        "code",
			Type:        "javascript", // Frontend renders as Monaco code editor
			Required:    true,
			Placeholder: `// Available: $input, $context, $workflow, $execution, console
// Use 'return' to output items
const items = $input.all();
return items.map(item => ({
  ...item,
  processed: true,
  timestamp: new Date().toISOString()
}));`,
			Description: "Your JavaScript code. Must `return` an array of objects (or a single object).",
		},
		{
			DisplayName: "Timeout (ms)",
			Name:        "timeoutMs",
			Type:        "number",
			Default:     float64(10000),
			Group:       "setting",
			Description: "Maximum execution time. Hard cap: 60 seconds.",
		},
		{
			DisplayName: "Memory Limit (MB)",
			Name:        "memoryLimitMB",
			Type:        "number",
			Default:     float64(128),
			Group:       "setting",
			Description: "Maximum memory usage. Hard cap: 256 MB.",
		},
		{
			DisplayName: "Cleaned Output",
			Name:        "cleanedOutput",
			Type:        "boolean",
			Default:     true,
			Group:       "setting",
			Description: "Simplify output visualization by stripping system metadata. Turn off for debugging.",
		},
	},
}

// RegisterCodeNode deve ser chamado em RegisterBuiltinNodes
func RegisterCodeNode(reg *NodeRegistry) {
	reg.Register(CodeNodeDescriptor, executors.CodeExecutor)
}
```

---

## `backend/internal/node_definition/gemini_nodes.go`

```go
package node_definition

// RegisterGeminiNodes registra todos os nodes do Google Gemini organizados por Action Group.
func RegisterGeminiNodes(reg *NodeRegistry) {
	// === TEXT ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_TEXT_MESSAGE",
		DisplayName:    "Message a Model",
		Description:    "Send a text prompt to Gemini and receive a generated response",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_text_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties: []NodeProperty{
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "gemini-1.5-flash",
				Required:    true,
				Options: []OptionValue{
					{Name: "Gemini 1.5 Flash", Value: "gemini-1.5-flash"},
					{Name: "Gemini 1.5 Pro", Value: "gemini-1.5-pro"},
					{Name: "Gemini 2.0 Flash", Value: "gemini-2.0-flash"},
				},
			},
			{
				DisplayName: "Prompt",
				Name:        "prompt",
				Type:        "string",
				Required:    true,
				Placeholder: "Enter your prompt here. Use {{variables}} for dynamic content.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     float64(0.7),
				Description: "0 = deterministic, 1 = creative",
			},
		},
	})

	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_TEXT_SUMMARIZE",
		DisplayName:    "Summarize Text",
		Description:    "Generate a concise summary of the input text",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_text_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_TEXT_TRANSLATE",
		DisplayName:    "Translate Text",
		Description:    "Translate text between languages using Gemini",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_text_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === IMAGE ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_IMAGE_GENERATE",
		DisplayName:    "Generate Image",
		Description:    "Generate an image from a text description using Gemini",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_image_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_IMAGE_ANALYZE",
		DisplayName:    "Analyze Image",
		Description:    "Describe or extract information from an image",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_image_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === AUDIO ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_AUDIO_TRANSCRIBE",
		DisplayName:    "Transcribe Audio",
		Description:    "Convert audio file to text",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_audio_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_AUDIO_SPEECH",
		DisplayName:    "Generate Speech",
		Description:    "Convert text to speech audio",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_audio_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === VIDEO ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_VIDEO_ANALYZE",
		DisplayName:    "Analyze Video",
		Description:    "Analyze and extract information from a video",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_video_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === DOCUMENT ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_DOC_PROCESS",
		DisplayName:    "Process Document",
		Description:    "Extract structured data from PDF/DOCX files",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_document_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === FILE SEARCH ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_FILE_SEARCH",
		DisplayName:    "Search Files",
		Description:    "Semantic search across uploaded files",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_file_search_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === MEDIA FILE ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_MEDIA_UPLOAD",
		DisplayName:    "Upload Media",
		Description:    "Upload media files to Gemini for processing",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_media_file_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})
}
```

---

## `backend/internal/node_definition/hierarchy.go`

```go
package node_definition

// === NÍVEL 0 ===
// RootCategory define a divisão principal na sidebar.
type RootCategory struct {
	ID          string `json:"id"`          // ex: "triggers", "action", "core"
	DisplayName string `json:"displayName"` // ex: "Triggers", "Actions"
	Icon        string `json:"icon"`        // ex: "zap", "box"
	Order       int    `json:"order"`       // Ordem de exibição na sidebar
}

// === NÍVEL 1 ===
type Integration struct {
	ID             string `json:"id"`
	RootCategoryID string `json:"rootCategoryId"` // NOVO: Atrela a Integration a um Nível 0
	DisplayName    string `json:"displayName"`
	Description    string `json:"description"`
	Icon           string `json:"icon"`
	Color          string `json:"color"`
	Order          int    `json:"order"`
	IsComingSoon   bool   `json:"isComingSoon"`
}

// === NÍVEL 2 ===
type ActionGroup struct {
	ID            string `json:"id"`
	IntegrationID string `json:"integrationId"`
	DisplayName   string `json:"displayName"`
	Icon          string `json:"icon"`
	Order         int    `json:"order"`
}

// === ÁRVORE COMPLETA ===
type HierarchyTree struct {
	RootCategories []RootCategoryWithIntegrations `json:"rootCategories"`
}

type RootCategoryWithIntegrations struct {
	RootCategory
	Integrations []IntegrationWithGroups `json:"integrations"`
}

type IntegrationWithGroups struct {
	Integration
	Groups []GroupWithNodes `json:"groups"`
}

type GroupWithNodes struct {
	ActionGroup
	Nodes []NodeDescriptor `json:"nodes"`
}
```

---

## `backend/internal/node_definition/node_descriptor.go`

```go
package node_definition

// NodeDescriptor defines a node type declaratively — its UI, inputs, outputs, and configurable properties.
// This is the single source of truth for both backend validation and frontend rendering.
type NodeDescriptor struct {
	Type        string `json:"type"`        // e.g. "HTTP_REQUEST"
	DisplayName string `json:"displayName"` // e.g. "HTTP Request"
	Description string `json:"description"` // Human-readable description
	Icon        string `json:"icon"`        // Lucide icon name or path to SVG
	Category    string `json:"category"`    // "trigger" | "action" | "transform"
	Version     int    `json:"version"`     // Node version for migrations

	RootCategoryID string   `json:"rootCategoryId,omitempty"` // NÍVEL 0: ex: "action"
	IntegrationID  string   `json:"integrationId,omitempty"`  // NÍVEL 1: ex: "google_gemini"
	GroupID        string   `json:"groupId,omitempty"`        // NÍVEL 2: ex: "text_actions"
	Tags           []string `json:"tags,omitempty"`           // Para busca: ["ai","gemini","text"]

	// Campos auxiliares para UI
	Author           string          `json:"author,omitempty"`
	DocumentationURL string          `json:"documentationUrl,omitempty"`
	Beta             bool            `json:"beta,omitempty"`
	Inputs           []PortDef       `json:"inputs"`                // Input connection ports
	Outputs          []PortDef       `json:"outputs"`               // Output connection ports
	Credentials      []CredentialRef `json:"credentials,omitempty"` // Accepted credential types
	Properties       []NodeProperty  `json:"properties"`            // Configurable fields
	Defaults         map[string]any  `json:"defaults,omitempty"`    // Default data values
	ComingSoon       bool            `json:"comingSoon,omitempty"`  // Nodes shown but not yet functional
	IsCustom         bool            `json:"isCustom,omitempty"`    // True for user-created custom nodes
}

// PortDef defines a connection port on a node.
type PortDef struct {
	Name string `json:"name"` // e.g. "main"
	Type string `json:"type"` // e.g. "main"
}

// CredentialRef references a credential type the node can use.
type CredentialRef struct {
	Name     string `json:"name"`     // e.g. "httpAuth"
	Required bool   `json:"required"` // Whether credential is mandatory
}

// NodeProperty defines a single configurable field in the node's settings panel.
type NodeProperty struct {
	DisplayName    string         `json:"displayName"`              // Label in UI
	Name           string         `json:"name"`                     // Key in data map
	Type           string         `json:"type"`                     // "string"|"number"|"boolean"|"options"|"json"|"keyValuePairs"|"collection"
	Default        any            `json:"default,omitempty"`        // Default value
	Required       bool           `json:"required,omitempty"`       // Required field
	Description    string         `json:"description,omitempty"`    // Help text
	Placeholder    string         `json:"placeholder,omitempty"`    // Input placeholder
	Options        []OptionValue  `json:"options,omitempty"`        // For type="options"
	TypeOptions    map[string]any `json:"typeOptions,omitempty"`    // For field-specific options (e.g. rows for textarea)
	DisplayOptions *DisplayRule   `json:"displayOptions,omitempty"` // Conditional visibility
	Properties     []NodeProperty `json:"properties,omitempty"`     // For type="collection" (nested)
	Group          string         `json:"group,omitempty"`          // "parameter" (default when empty) | "setting" — controls which tab renders this field
}

// OptionValue represents a selectable option.
type OptionValue struct {
	Name        string `json:"name"`                  // Display label
	Value       any    `json:"value"`                 // Actual value stored
	Description string `json:"description,omitempty"` // Optional hint
}

// DisplayRule defines when a property should be shown or hidden based on other property values.
type DisplayRule struct {
	Show map[string][]any `json:"show,omitempty"` // Show when: {"method": ["POST","PUT","PATCH"]}
	Hide map[string][]any `json:"hide,omitempty"` // Hide when
}
```

---

## `backend/internal/node_definition/registry.go`

```go
package node_definition

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// NodeRegistry is the central registry that stores both NodeDescriptors (metadata)
// and Executors (runtime functions) for all registered node types.
type NodeRegistry struct {
	mu          sync.RWMutex
	descriptors map[string]NodeDescriptor
	executors   map[string]orchestrator.Executor
}

// NewNodeRegistry creates a new empty registry.
func NewNodeRegistry() *NodeRegistry {
	return &NodeRegistry{
		descriptors: make(map[string]NodeDescriptor),
		executors:   make(map[string]orchestrator.Executor),
	}
}

// Register adds a node type with its descriptor and executor.
// Panics if the type is already registered (catches bugs at startup).
func (r *NodeRegistry) Register(desc NodeDescriptor, exec orchestrator.Executor) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.descriptors[desc.Type]; exists {
		panic(fmt.Sprintf("node type %q already registered", desc.Type))
	}
	r.descriptors[desc.Type] = desc
	if exec != nil {
		r.executors[desc.Type] = exec
	}
}

// RegisterComingSoon registers a descriptor without an executor (for "Coming Soon" nodes).
func (r *NodeRegistry) RegisterComingSoon(desc NodeDescriptor) {
	desc.ComingSoon = true
	r.mu.Lock()
	defer r.mu.Unlock()
	r.descriptors[desc.Type] = desc
}

// RegisterCustom registers or updates a custom node type dynamically.
func (r *NodeRegistry) RegisterCustom(desc NodeDescriptor, exec orchestrator.Executor) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.descriptors[desc.Type] = desc
	if exec != nil {
		r.executors[desc.Type] = exec
	}
	if desc.Version > 0 {
		versionKey := fmt.Sprintf("%s:v%d", desc.Type, desc.Version)
		r.descriptors[versionKey] = desc
		if exec != nil {
			r.executors[versionKey] = exec
		}
	}
}

// UnregisterCustom removes a custom node type.
func (r *NodeRegistry) UnregisterCustom(nodeType string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.descriptors, nodeType)
	delete(r.executors, nodeType)
	for k := range r.descriptors {
		if strings.HasPrefix(k, nodeType+":v") {
			delete(r.descriptors, k)
			delete(r.executors, k)
		}
	}
}

// GetDescriptor returns the descriptor for a node type.
func (r *NodeRegistry) GetDescriptor(nodeType string) (NodeDescriptor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	desc, ok := r.descriptors[nodeType]
	return desc, ok
}

// GetDescriptorVersion returns the descriptor for a specific node type and version.
func (r *NodeRegistry) GetDescriptorVersion(nodeType string, version int) (NodeDescriptor, bool) {
	if version <= 0 {
		return r.GetDescriptor(nodeType)
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	versionKey := fmt.Sprintf("%s:v%d", nodeType, version)
	if desc, ok := r.descriptors[versionKey]; ok {
		return desc, ok
	}
	desc, ok := r.descriptors[nodeType]
	return desc, ok
}

// GetExecutor returns the executor for a node type.
func (r *NodeRegistry) GetExecutor(nodeType string) (orchestrator.Executor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	exec, ok := r.executors[nodeType]
	return exec, ok
}

// AllDescriptors returns all registered descriptors (for the API endpoint).
func (r *NodeRegistry) AllDescriptors() []NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]NodeDescriptor, 0, len(r.descriptors))
	for key, desc := range r.descriptors {
		if !strings.Contains(key, ":v") {
			result = append(result, desc)
		}
	}
	return result
}

// AllExecutors returns all registered executors keyed by type.
func (r *NodeRegistry) AllExecutors() map[string]orchestrator.Executor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]orchestrator.Executor, len(r.executors))
	for k, v := range r.executors {
		result[k] = v
	}
	return result
}

// DescriptorsByCategory groups descriptors by category (legacy/compat).
func (r *NodeRegistry) DescriptorsByCategory() map[string][]NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string][]NodeDescriptor)
	for key, desc := range r.descriptors {
		if !strings.Contains(key, ":v") {
			result[desc.Category] = append(result[desc.Category], desc)
		}
	}
	return result
}

func formatTitleCase(s string) string {
	if s == "" {
		return ""
	}
	words := strings.Split(s, "_")
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}

// GetHierarchyTree constrói a árvore completa de 4 níveis para o frontend.
func (r *NodeRegistry) GetHierarchyTree() HierarchyTree {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Mapa: rootCatID -> integID -> groupID -> []nodes
	tree := make(map[string]map[string]map[string][]NodeDescriptor)

	for key, desc := range r.descriptors {
		if strings.Contains(key, ":v") {
			continue
		}
		rootID := desc.RootCategoryID
		if desc.IsCustom || strings.HasPrefix(desc.Type, "CUSTOM_") {
			if rootID == "" || rootID == "action" {
				rootID = "custom"
			}
		}
		if rootID == "" {
			rootID = "action" // fallback
		}
		integID := desc.IntegrationID
		if integID == "" {
			integID = rootID + "_default"
		}
		groupID := desc.GroupID
		if groupID == "" {
			groupID = integID + "_default"
		}

		if tree[rootID] == nil {
			tree[rootID] = make(map[string]map[string][]NodeDescriptor)
		}
		if tree[rootID][integID] == nil {
			tree[rootID][integID] = make(map[string][]NodeDescriptor)
		}
		// Check for duplicate type within this group before appending
		alreadyAdded := false
		for _, existing := range tree[rootID][integID][groupID] {
			if existing.Type == desc.Type {
				alreadyAdded = true
				break
			}
		}
		if !alreadyAdded {
			tree[rootID][integID][groupID] = append(tree[rootID][integID][groupID], desc)
		}
	}

	allRootIDs := make(map[string]bool)
	for id := range RootCategoriesCatalog {
		allRootIDs[id] = true
	}
	for id := range tree {
		allRootIDs[id] = true
	}

	var rootCats []RootCategoryWithIntegrations

	for rootID := range allRootIDs {
		rootCat, ok := RootCategoriesCatalog[rootID]
		if !ok {
			rootCat = RootCategory{ID: rootID, DisplayName: formatTitleCase(rootID), Order: 999}
		}

		integrations := tree[rootID]
		var integrationsList []IntegrationWithGroups
		for integID, groups := range integrations {
			integ, ok := IntegrationsCatalog[integID]
			if !ok {
				displayName := formatTitleCase(integID)
				if strings.HasPrefix(integID, "custom_") {
					cleanID := strings.TrimPrefix(integID, "custom_")
					if cleanID != "" {
						displayName = formatTitleCase(cleanID)
					}
				}
				integ = Integration{ID: integID, RootCategoryID: rootID, DisplayName: displayName, Order: 999}
			}

			// If all nodes in this integration are coming soon, mark integration as coming soon
			hasNodes := false
			allComing := true
			for _, gNodes := range groups {
				for _, n := range gNodes {
					hasNodes = true
					if !n.ComingSoon {
						allComing = false
					}
				}
			}
			if hasNodes && allComing {
				integ.IsComingSoon = true
			}

			var groupsList []GroupWithNodes
			for groupID, nodes := range groups {
				group, ok := ActionGroupsCatalog[groupID]
				if !ok {
					cleanGroupID := groupID
					if strings.HasPrefix(cleanGroupID, integID+"_") {
						cleanGroupID = strings.TrimPrefix(cleanGroupID, integID+"_")
					} else if strings.HasPrefix(cleanGroupID, "custom_") {
						cleanGroupID = strings.TrimPrefix(cleanGroupID, "custom_")
					}
					group = ActionGroup{ID: groupID, IntegrationID: integID, DisplayName: formatTitleCase(cleanGroupID), Order: 999}
				}
				groupsList = append(groupsList, GroupWithNodes{
					ActionGroup: group,
					Nodes:       nodes,
				})
			}
			sort.Slice(groupsList, func(i, j int) bool { return groupsList[i].Order < groupsList[j].Order })

			integrationsList = append(integrationsList, IntegrationWithGroups{
				Integration: integ,
				Groups:      groupsList,
			})
		}
		sort.Slice(integrationsList, func(i, j int) bool { return integrationsList[i].Order < integrationsList[j].Order })

		rootCats = append(rootCats, RootCategoryWithIntegrations{
			RootCategory: rootCat,
			Integrations: integrationsList,
		})
	}

	sort.Slice(rootCats, func(i, j int) bool { return rootCats[i].Order < rootCats[j].Order })

	return HierarchyTree{RootCategories: rootCats}
}

// SearchNodes permite buscar nodes por texto (para o autocomplete do frontend).
func (r *NodeRegistry) SearchNodes(query string) []NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()

	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return r.AllDescriptors()
	}

	var results []NodeDescriptor
	for key, desc := range r.descriptors {
		// Skip versioned entries (e.g. CUSTOM_X:v1) — same as AllDescriptors
		if strings.Contains(key, ":v") {
			continue
		}
		haystack := strings.ToLower(
			desc.DisplayName + " " +
				desc.Description + " " +
				desc.Type + " " +
				desc.IntegrationID + " " +
				desc.GroupID + " " +
				strings.Join(desc.Tags, " "),
		)
		if strings.Contains(haystack, query) {
			results = append(results, desc)
		}
	}
	return results
}
```

---

## `backend/internal/node_definition/respond_webhook.go`

```go
package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

var RespondToWebhookDescriptor = NodeDescriptor{
	Type:           "RESPOND_TO_WEBHOOK",
	DisplayName:    "Respond to Webhook",
	Description:    "Sends a custom HTTP response to the original webhook caller.",
	Icon:           "corner-up-left",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{}, // Não tem saídas, termina o fluxo
	Properties: []NodeProperty{
		{
			DisplayName: "Status Code",
			Name:        "statusCode",
			Type:        "number",
			Default:     float64(200),
			Description: "HTTP status code to return (e.g. 200, 404, 500).",
		},
		{
			DisplayName: "Response Body",
			Name:        "body",
			Type:        "json",
			Default:     `{ "message": "Success" }`,
			Description: "The JSON body to send back. Use {{ }} for variables.",
		},
		{
			DisplayName: "Response Headers",
			Name:        "headers",
			Type:        "collection",
			Description: "Custom response headers to send back.",
			Properties: []NodeProperty{
				{
					DisplayName: "Name",
					Name:        "name",
					Type:        "string",
					Placeholder: "Content-Type",
				},
				{
					DisplayName: "Value",
					Name:        "value",
					Type:        "string",
					Placeholder: "application/json",
				},
			},
		},
	},
}

func RegisterRespondToWebhookNode(reg *NodeRegistry) {
	reg.Register(RespondToWebhookDescriptor, executors.RespondToWebhookExecutor)
}
```

---

## `backend/internal/orchestrator/async_logger.go`

```go
package orchestrator

import (
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AsyncLogger struct {
	db        *gorm.DB
	logQueue  chan *model.ExecutionLog
	ioQueue   chan *model.NodeIOData
	stepQueue chan *StepResult
	batchSize int
	quit      chan struct{}
}

func NewAsyncLogger(db *gorm.DB) *AsyncLogger {
	return &AsyncLogger{
		db:        db,
		logQueue:  make(chan *model.ExecutionLog, 10000), // Aumentado buffer
		ioQueue:   make(chan *model.NodeIOData, 10000),   // Aumentado buffer
		stepQueue: make(chan *StepResult, 10000),         // Aumentado buffer
		batchSize: 200,
		quit:      make(chan struct{}),
	}
}

func (al *AsyncLogger) Start() {
	go al.processLogs()
	go al.processNodeIOs()
	go al.processStepResults()
	log.Println("AsyncLogger iniciado: Processando logs, IOs e StepResults em lote")
}

func (al *AsyncLogger) Stop() {
	close(al.quit)
	al.flushLogs()
	al.flushNodeIOs()
	al.flushStepResults()
	log.Println("AsyncLogger parado graciosamente")
}

// --- Métodos para Logs ---

func (al *AsyncLogger) EnqueueLog(logEntry *model.ExecutionLog) {
	select {
	case al.logQueue <- logEntry:
	default:
		// CORREÇÃO: Se a fila encher, descarta em background para não bloquear o motor
		go func(l *model.ExecutionLog) {
			if al.db != nil {
				al.db.Create(l)
			}
		}(logEntry)
	}
}

func (al *AsyncLogger) processLogs() {
	batch := make([]*model.ExecutionLog, 0, al.batchSize)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case logEntry := <-al.logQueue:
			batch = append(batch, logEntry)
			if len(batch) >= al.batchSize {
				al.insertLogBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				al.insertLogBatch(batch)
				batch = batch[:0]
			}
		case <-al.quit:
			return
		}
	}
}

func (al *AsyncLogger) flushLogs() {
	batch := make([]*model.ExecutionLog, 0, al.batchSize)
	for {
		select {
		case logEntry := <-al.logQueue:
			batch = append(batch, logEntry)
			if len(batch) >= al.batchSize {
				al.insertLogBatch(batch)
				batch = batch[:0]
			}
		default:
			if len(batch) > 0 {
				al.insertLogBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) insertLogBatch(batch []*model.ExecutionLog) {
	if len(batch) == 0 || al.db == nil {
		return
	}
	if err := al.db.CreateInBatches(batch, len(batch)).Error; err != nil {
		log.Printf("Erro ao inserir lote de logs: %v", err)
	}
}

// --- Métodos para NodeIO ---

func (al *AsyncLogger) EnqueueNodeIO(ioData *model.NodeIOData) {
	select {
	case al.ioQueue <- ioData:
	default:
		go func(d *model.NodeIOData) {
			if al.db != nil {
				al.db.Create(d)
			}
		}(ioData)
	}
}

func (al *AsyncLogger) processNodeIOs() {
	batch := make([]*model.NodeIOData, 0, al.batchSize)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case ioData := <-al.ioQueue:
			batch = append(batch, ioData)
			if len(batch) >= al.batchSize {
				al.insertIOBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				al.insertIOBatch(batch)
				batch = batch[:0]
			}
		case <-al.quit:
			return
		}
	}
}

func (al *AsyncLogger) flushNodeIOs() {
	batch := make([]*model.NodeIOData, 0, al.batchSize)
	for {
		select {
		case ioData := <-al.ioQueue:
			batch = append(batch, ioData)
			if len(batch) >= al.batchSize {
				al.insertIOBatch(batch)
				batch = batch[:0]
			}
		default:
			if len(batch) > 0 {
				al.insertIOBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) insertIOBatch(batch []*model.NodeIOData) {
	if len(batch) == 0 || al.db == nil {
		return
	}
	if err := al.db.CreateInBatches(batch, len(batch)).Error; err != nil {
		log.Printf("Erro ao inserir lote de NodeIO: %v", err)
	}
}

// --- Métodos para StepResults ---

func (al *AsyncLogger) EnqueueStepResult(result *StepResult) {
	select {
	case al.stepQueue <- result:
	default:
		go func(r *StepResult) {
			if al.db != nil {
				al.db.Clauses(clause.OnConflict{DoNothing: true}).Create(r)
			}
		}(result)
	}
}

func (al *AsyncLogger) processStepResults() {
	batch := make([]*StepResult, 0, al.batchSize)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case result := <-al.stepQueue:
			batch = append(batch, result)
			if len(batch) >= al.batchSize {
				al.insertStepBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				al.insertStepBatch(batch)
				batch = batch[:0]
			}
		case <-al.quit:
			return
		}
	}
}

func (al *AsyncLogger) flushStepResults() {
	batch := make([]*StepResult, 0, al.batchSize)
	for {
		select {
		case result := <-al.stepQueue:
			batch = append(batch, result)
			if len(batch) >= al.batchSize {
				al.insertStepBatch(batch)
				batch = batch[:0]
			}
		default:
			if len(batch) > 0 {
				al.insertStepBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) insertStepBatch(batch []*StepResult) {
	if len(batch) == 0 || al.db == nil {
		return
	}
	if err := al.db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}).CreateInBatches(batch, len(batch)).Error; err != nil {
		log.Printf("Erro ao inserir lote de StepResults: %v", err)
	}
}
```

---

## `backend/internal/orchestrator/circuit_breaker.go`

```go
package orchestrator

import (
	"net/url"
	"sync"
	"time"
)

type CircuitState int

const (
    StateClosed CircuitState = iota
    StateOpen
    StateHalfOpen
)

type HostCircuit struct {
    mu               sync.Mutex
    state            CircuitState
    failureCount     int
    failureThreshold int
    lastFailure      time.Time
    timeout          time.Duration
}

type CircuitBreakerManager struct {
    mu    sync.Mutex
    hosts map[string]*HostCircuit
}

func NewCircuitBreakerManager() *CircuitBreakerManager {
    return &CircuitBreakerManager{
        hosts: make(map[string]*HostCircuit),
    }
}

func (m *CircuitBreakerManager) getOrCreate(host string) *HostCircuit {
    m.mu.Lock()
    defer m.mu.Unlock()
    cb, ok := m.hosts[host]
    if !ok {
        cb = &HostCircuit{
            state:            StateClosed,
            failureThreshold: 5,
            timeout:          30 * time.Second,
        }
        m.hosts[host] = cb
    }
    return cb
}

func (m *CircuitBreakerManager) AllowRequest(rawURL string) bool {
    host := getHost(rawURL)
    if host == "" {
        return true
    }
    cb := m.getOrCreate(host)
    cb.mu.Lock()
    defer cb.mu.Unlock()

    if cb.state == StateOpen {
        if time.Since(cb.lastFailure) > cb.timeout {
            cb.state = StateHalfOpen
            return true // Permite um pedido de teste
        }
        return false
    }
    return true
}

func (m *CircuitBreakerManager) RecordSuccess(rawURL string) {
    host := getHost(rawURL)
    if host == "" {
        return
    }
    cb := m.getOrCreate(host)
    cb.mu.Lock()
    defer cb.mu.Unlock()

    if cb.state != StateClosed {
        cb.state = StateClosed
    }
    cb.failureCount = 0
}

func (m *CircuitBreakerManager) RecordFailure(rawURL string) {
    host := getHost(rawURL)
    if host == "" {
        return
    }
    cb := m.getOrCreate(host)
    cb.mu.Lock()
    defer cb.mu.Unlock()

    cb.failureCount++
    cb.lastFailure = time.Now()

    if cb.failureCount >= cb.failureThreshold {
        cb.state = StateOpen
    }
}

func getHost(rawURL string) string {
    u, err := url.Parse(rawURL)
    if err != nil {
        return ""
    }
    return u.Host
}
```

---

## `backend/internal/orchestrator/engine.go`

```go
package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type WorkflowContext = map[string]any

type Executor func(ctx context.Context, params ExecutorParams) (WorkflowContext, error)

type ExecutorParams struct {
	NodeID         string
	NodeType       string
	Data           map[string]any
	InputItems     []map[string]any
	UserID         uint
	WorkspaceID    string
	Context        WorkflowContext
	WorkflowID     string
	SSEHub         *realtime.Hub
	DB             *gorm.DB
	CircuitBreaker *CircuitBreakerManager
}

type ExecutionOptions struct {
	Mode             string                     `json:"mode,omitempty"`
	TargetNodeID     string                     `json:"target_node_id,omitempty"`
	PinnedData       map[string]WorkflowContext `json:"pinned_data,omitempty"`
	SkipTriggerCheck bool                       `json:"skip_trigger_check,omitempty"`
	IsTest           bool                       `json:"is_test,omitempty"`
	PersistenceMode  string                     `json:"persistence_mode,omitempty"`
	Version          int                        `json:"version,omitempty"`
	IsFreshJob       bool                       `json:"is_fresh_job,omitempty"`
}

type Engine struct {
	db                  *gorm.DB
	executors           map[string]Executor
	cb                  *CircuitBreakerManager
	asyncLogger         *AsyncLogger
	idempotencyMgr      *IdempotencyManager
	internalWorkerCount int
	maxNodeRunsLogged   int
	topoCache           sync.Map

	taskQueue chan ExecTask
	taskWg    sync.WaitGroup
}

type topoCacheVal struct {
	Err error
}

type executionCtx struct {
	e              *Engine
	ctx            context.Context
	execID         string
	workflowID     string
	userID         uint
	workspaceID    string
	options        ExecutionOptions
	currentExec    model.Execution
	tracer         trace.Tracer
	sseHub         *realtime.Hub
	idempotencyMgr *IdempotencyManager

	nodes         []NodeData
	connections   []ConnectionData
	incomingConns map[string][]ConnectionData
	nodeMap       map[string]NodeData

	wfContext     WorkflowContext
	nodeOutputs   map[string]map[string]any
	nodeRuns      map[string]int
	mergeArrivals map[string]int

	wg        sync.WaitGroup
	errMu     sync.Mutex
	contextMu sync.Mutex

	engineErr     error
	hasFailedNode bool
	hasPausedNode bool
}

func NewEngine(db *gorm.DB, internalWorkerCount, maxNodeRunsLogged int) *Engine {
	if internalWorkerCount <= 0 {
		internalWorkerCount = 10
	}
	if maxNodeRunsLogged <= 0 {
		maxNodeRunsLogged = 500
	}
	e := &Engine{
		db:                  db,
		executors:           make(map[string]Executor),
		cb:                  NewCircuitBreakerManager(),
		asyncLogger:         NewAsyncLogger(db),
		idempotencyMgr:      NewIdempotencyManager(db),
		internalWorkerCount: internalWorkerCount,
		maxNodeRunsLogged:   maxNodeRunsLogged,
		taskQueue:           make(chan ExecTask, 50000),
	}
	e.Start()
	return e
}

func (e *Engine) Start() {
	for i := 0; i < e.internalWorkerCount; i++ {
		e.taskWg.Add(1)
		go e.workerLoop()
	}
	log.Printf("Engine iniciado com %d workers persistentes", e.internalWorkerCount)
}

func (e *Engine) GetAsyncLogger() *AsyncLogger {
	return e.asyncLogger
}

func (e *Engine) Register(nodeType string, executor Executor) {
	e.executors[nodeType] = executor
}

func (e *Engine) Unregister(nodeType string) {
	delete(e.executors, nodeType)
}

func (e *Engine) newLogEntry(execID string, node NodeData, stepOrder int, runIndex int, status, level, message string, startedAt time.Time) *model.ExecutionLog {
	if execID == "" {
		return nil
	}
	nodeName := ""
	if name, ok := node.Data["name"]; ok {
		if nameStr, ok := name.(string); ok {
			nodeName = nameStr
		}
	}
	return &model.ExecutionLog{
		ID:          uuid.New().String(),
		ExecutionID: execID,
		NodeID:      node.ID,
		NodeType:    node.Type,
		NodeName:    nodeName,
		StepOrder:   stepOrder,
		RunIndex:    runIndex,
		Status:      status,
		Level:       level,
		Message:     message,
		StartedAt:   startedAt,
		CreatedAt:   time.Now(),
	}
}

func (e *Engine) finalizeLog(logEntry *model.ExecutionLog, status, level, message string, durationMs int64, details any, errorMessage string) {
	if logEntry == nil {
		return
	}
	now := time.Now()
	logEntry.Status = status
	logEntry.Level = level
	logEntry.Message = message
	logEntry.DurationMs = durationMs
	logEntry.CompletedAt = &now

	if errorMessage != "" {
		logEntry.ErrorMessage = errorMessage
	}
	if details != nil {
		logEntry.Details = model.JSON(details.(map[string]any))
	}
	e.asyncLogger.EnqueueLog(logEntry)
}

// CORREÇÃO CRÍTICA: Proteção contra Race Condition de ordenação no banco de dados.
// Impede que um update assíncrono atrasado de "RUNNING" sobrescreva um estado terminal.
func (e *Engine) updateExecutionState(execID string, status ExecutionStatus, errMsg *string, output []byte, durationMs int64) {
	if e.db == nil || execID == "" {
		return
	}
	updates := map[string]any{
		"status":     string(status),
		"updated_at": time.Now(),
	}
	if status == StatusRunning {
		updates["started_at"] = time.Now()
	}
	if status.IsTerminal() {
		now := time.Now()
		updates["completed_at"] = &now
		if durationMs > 0 {
			updates["duration_ms"] = durationMs
		}
	}
	if errMsg != nil {
		updates["error"] = *errMsg
	}
	if output != nil {
		updates["output"] = datatypes.JSON(output)
	}

	q := e.db.Model(&model.Execution{}).Where("id = ?", execID)
	if !status.IsTerminal() {
		// nunca deixa um update "RUNNING" atrasado sobrescrever um status já terminal
		q = q.Where("status NOT IN ?", []string{string(StatusSuccess), string(StatusFailed), string(StatusCancelled)})
	}

	if err := q.Updates(updates).Error; err != nil {
		log.Printf("[updateExecutionState] falha ao atualizar execução %s para %s: %v", execID, status, err)
	}
}

func collectInputItems(nodeID string, incomingConns map[string][]ConnectionData, nodeOutputs map[string]map[string]any) []map[string]any {
	var inputItems []map[string]any
	for _, conn := range incomingConns[nodeID] {
		if output, ok := nodeOutputs[conn.FromNodeID]; ok {
			cleanOutput := make(map[string]any)
			for k, v := range output {
				if k != "__activePorts" && k != "__parallel" && k != "__pause" && !strings.HasPrefix(k, "__") {
					cleanOutput[k] = v
				}
			}
			inputItems = append(inputItems, cleanOutput)
		}
	}
	return inputItems
}

func (e *Engine) persistNodeIO(execID, nodeID string, runIndex int, inputItems []map[string]any, outputData map[string]any) {
	if execID == "" {
		return
	}
	if runIndex >= e.maxNodeRunsLogged {
		return
	}
	ioData := model.NodeIOData{
		ID:          uuid.New().String(),
		ExecutionID: execID,
		NodeID:      nodeID,
		RunIndex:    runIndex,
	}
	if len(inputItems) > 0 {
		inputMap := make(map[string]any)
		for i, item := range inputItems {
			inputMap[fmt.Sprintf("input_%d", i)] = item
		}
		ioData.InputData = model.JSON(inputMap)
	}
	if outputData != nil {
		outMap := make(map[string]any)
		for k, v := range outputData {
			outMap[k] = v
		}
		ioData.OutputData = model.JSON(outMap)
	}
	e.asyncLogger.EnqueueNodeIO(&ioData)
}

type ExecTask struct {
	State     *executionCtx
	NodeID    string
	StepOrder int
	FromNode  string
}

func (e *Engine) Execute(
	ctx context.Context,
	workflowID string,
	execID string,
	nodes []NodeData,
	connections []ConnectionData,
	userID uint,
	workspaceID string,
	sseHub *realtime.Hub,
) (WorkflowContext, error) {
	return e.ExecuteWithOptions(ctx, workflowID, execID, nodes, connections, userID, workspaceID, sseHub, nil, ExecutionOptions{})
}

func (e *Engine) ExecuteWithOptions(
	ctx context.Context,
	workflowID string,
	execID string,
	nodes []NodeData,
	connections []ConnectionData,
	userID uint,
	workspaceID string,
	sseHub *realtime.Hub,
	initialContext WorkflowContext,
	options ExecutionOptions,
) (WorkflowContext, error) {
	workflowStartTime := time.Now()

	if options.PersistenceMode == "" {
		options.PersistenceMode = "postgres"
	}

	cacheKey := fmt.Sprintf("%s:%d", workflowID, options.Version)
	if options.Version > 0 {
		if _, ok := e.topoCache.Load(cacheKey); !ok {
			if _, err := TopologicalSort(nodes, connections); err != nil {
				return nil, fmt.Errorf("ciclo acidental detectado no workflow: %w", err)
			}
			e.topoCache.Store(cacheKey, &topoCacheVal{Err: nil})
		}
	} else {
		if _, err := TopologicalSort(nodes, connections); err != nil {
			return nil, fmt.Errorf("ciclo acidental detectado no workflow: %w", err)
		}
	}

	incomingConns := make(map[string][]ConnectionData)
	for _, conn := range connections {
		incomingConns[conn.ToNodeID] = append(incomingConns[conn.ToNodeID], conn)
	}

	lockToken := ""
	if execID != "" {
		var err error
		lockToken, err = redis.AcquireLock(ctx, execID, 2*time.Minute)
		if err != nil {
			return nil, fmt.Errorf("execução %s já está a ser processada", execID)
		}

		if lockToken != "" {
			heartbeatCtx, heartbeatCancel := context.WithCancel(context.Background())
			defer heartbeatCancel()
			go func() {
				ticker := time.NewTicker(1 * time.Minute)
				defer ticker.Stop()
				for {
					select {
					case <-ticker.C:
						if !redis.ExtendLock(heartbeatCtx, execID, lockToken, 2*time.Minute) {
							return
						}
					case <-heartbeatCtx.Done():
						return
					}
				}
			}()
		}
	}

	sm := NewStateMachine(execID, 3)
	if err := sm.Transition(StatusRunning, ""); err == nil {
		go e.updateExecutionState(execID, sm.Status, nil, nil, 0)
	}

	defer func() {
		if lockToken != "" {
			redis.ReleaseLock(context.Background(), execID, lockToken)
		}
	}()

	tracer := otel.Tracer("autoyetu")
	ctx, span := tracer.Start(ctx, "Engine.ExecuteWorkflow", trace.WithAttributes(
		attribute.String("workflow_id", workflowID),
		attribute.String("execution_id", execID),
	))
	defer span.End()

	var currentExec model.Execution
	if !options.IsFreshJob && execID != "" {
		e.db.First(&currentExec, "id = ?", execID)
	}

	wfContext := make(WorkflowContext)
	for k, v := range initialContext {
		wfContext[k] = v
	}
	wfContext["__byNode"] = make(map[string]any)

	nodeMap := make(map[string]NodeData)
	triggerNodes := []string{}
	inDegree := make(map[string]int)

	for _, n := range nodes {
		nodeMap[n.ID] = n
		inDegree[n.ID] = 0
		if isTriggerNode(n.Type) {
			triggerNodes = append(triggerNodes, n.ID)
		}
	}
	for _, c := range connections {
		inDegree[c.ToNodeID]++
	}

	var startNodes []string
	switch options.Mode {
	case "single":
		if targetNode, exists := nodeMap[options.TargetNodeID]; exists {
			if targetNode.Type == "CALL_WORKFLOW" {
				return nil, fmt.Errorf("execução isolada (single) não é suportada para o node Call Workflow")
			}
			startNodes = []string{options.TargetNodeID}
		} else {
			return nil, fmt.Errorf("target node %s não encontrado no workflow", options.TargetNodeID)
		}
	case "from":
		if _, exists := nodeMap[options.TargetNodeID]; exists {
			startNodes = []string{options.TargetNodeID}
		} else {
			return nil, fmt.Errorf("target node %s não encontrado no workflow", options.TargetNodeID)
		}
	case "upto":
		startNodes = triggerNodes
		if _, exists := nodeMap[options.TargetNodeID]; !exists {
			return nil, fmt.Errorf("target node %s não encontrado no workflow", options.TargetNodeID)
		}
	default:
		if len(triggerNodes) == 0 {
			for _, n := range nodes {
				if inDegree[n.ID] == 0 {
					startNodes = append(startNodes, n.ID)
				}
			}
			if len(startNodes) == 0 && len(nodes) > 0 {
				startNodes = append(startNodes, nodes[0].ID)
			}
		} else {
			startNodes = triggerNodes
		}
	}

	state := &executionCtx{
		e:              e,
		ctx:            ctx,
		execID:         execID,
		workflowID:     workflowID,
		userID:         userID,
		workspaceID:    workspaceID,
		options:        options,
		currentExec:    currentExec,
		tracer:         tracer,
		sseHub:         sseHub,
		idempotencyMgr: e.idempotencyMgr,
		nodes:          nodes,
		connections:    connections,
		incomingConns:  incomingConns,
		nodeMap:        nodeMap,
		wfContext:      wfContext,
		nodeOutputs:    make(map[string]map[string]any),
		nodeRuns:       make(map[string]int),
		mergeArrivals:  make(map[string]int),
	}

	for _, t := range startNodes {
		state.wg.Add(1)
		e.taskQueue <- ExecTask{State: state, NodeID: t, StepOrder: 1}
	}

	state.wg.Wait()

	resumeParent := func() {
		if execID != "" && currentExec.ParentExecutionID != nil && *currentExec.ParentExecutionID != "" {
			parentExecID := *currentExec.ParentExecutionID
			var parentExec model.Execution
			if err := e.db.First(&parentExec, "id = ?", parentExecID).Error; err == nil {
				e.db.Model(&parentExec).Updates(map[string]any{
					"resume_approved": true,
					"status":          "QUEUED",
				})
				redis.EnqueueJob(ctx, redis.Job{
					ExecutionID: parentExec.ID,
					WorkflowID:  parentExec.WorkflowID,
					UserID:      userID,
					WorkspaceID: workspaceID,
					Version:     parentExec.Version,
				})
			}
		}
	}

	if state.engineErr != nil {
		sm.ToFailed(state.engineErr.Error())
		go e.updateExecutionState(execID, sm.Status, &sm.LastError, nil, time.Since(workflowStartTime).Milliseconds())
		if execID != "" && options.Mode != "single" && options.PersistenceMode == "postgres" {
			go func(execID string) {
				_ = state.idempotencyMgr.CleanupStepResults(context.Background(), execID)
			}(execID)
		}
		resumeParent()
		return nil, state.engineErr
	}

	if state.hasPausedNode {
		return state.wfContext, nil
	}
	if state.hasFailedNode {
		errMsg := "Workflow concluído com falhas em um ou mais nodes"
		sm.ToFailed(errMsg)
		go e.updateExecutionState(execID, sm.Status, &errMsg, nil, time.Since(workflowStartTime).Milliseconds())
		if execID != "" && options.Mode != "single" && options.PersistenceMode == "postgres" {
			go func(execID string) {
				_ = state.idempotencyMgr.CleanupStepResults(context.Background(), execID)
			}(execID)
		}
		resumeParent()
		return nil, errors.New(errMsg)
	}

	sm.ToSuccess()

	outputCtx := make(WorkflowContext)
	for k, v := range state.wfContext {
		if !strings.HasPrefix(k, "__") {
			outputCtx[k] = v
		}
	}
	outputBytes, _ := json.Marshal(outputCtx)

	go e.updateExecutionState(execID, sm.Status, nil, outputBytes, time.Since(workflowStartTime).Milliseconds())

	if execID != "" && options.Mode != "single" && options.PersistenceMode == "postgres" {
		go func(execID string) {
			_ = state.idempotencyMgr.CleanupStepResults(context.Background(), execID)
		}(execID)
	}

	go redis.IncrMetric(context.Background(), "workflows:executed")
	resumeParent()

	return state.wfContext, nil
}

func (e *Engine) workerLoop() {
	defer e.taskWg.Done()
	for task := range e.taskQueue {
		e.executeNode(task)
	}
}

func (e *Engine) executeNode(task ExecTask) {
	state := task.State

	defer func() {
		if r := recover(); r != nil {
			state.errMu.Lock()
			if state.engineErr == nil {
				state.engineErr = fmt.Errorf("pânico interno no node: %v", r)
			}
			state.errMu.Unlock()
			log.Printf("Engine Worker Recovery: %v", r)
			state.wg.Done()
		}
	}()

	select {
	case <-state.ctx.Done():
		state.errMu.Lock()
		if state.engineErr == nil {
			state.engineErr = state.ctx.Err()
		}
		state.errMu.Unlock()
		state.wg.Done()
		return
	default:
	}

	node := state.nodeMap[task.NodeID]

	state.contextMu.Lock()
	runIndex := state.nodeRuns[task.NodeID]
	state.nodeRuns[task.NodeID]++
	inputItems := collectInputItems(task.NodeID, state.incomingConns, state.nodeOutputs)

	if node.Type == "MERGE" {
		totalInputs := 0
		for _, conn := range state.connections {
			if conn.ToNodeID == task.NodeID {
				totalInputs++
			}
		}

		if totalInputs > 1 {
			state.mergeArrivals[task.NodeID]++
			arrived := state.mergeArrivals[task.NodeID]
			if arrived < totalInputs {
				state.contextMu.Unlock()
				state.wg.Done()
				return
			}
			delete(state.mergeArrivals, task.NodeID)
			inputItems = collectInputItems(task.NodeID, state.incomingConns, state.nodeOutputs)
		}
	}

	if mockData, ok := state.options.PinnedData[task.NodeID]; ok && len(inputItems) == 0 {
		inputItems = []map[string]any{mockData}
	}

	execContext := make(WorkflowContext)
	for k, v := range state.wfContext {
		execContext[k] = v
	}
	execContext["self"] = node.Data
	execContext["$runIndex"] = runIndex
	execContext["$executionID"] = state.execID

	if state.currentExec.ResumeApproved {
		execContext["$resumeApproved"] = true
	}
	if state.currentExec.ChildExecutionID != nil && *state.currentExec.ChildExecutionID != "" {
		execContext["$childExecutionID"] = *state.currentExec.ChildExecutionID
	}

	state.contextMu.Unlock()

	startedAt := time.Now()

	executorFn, ok := e.executors[node.Type]
	if !ok {
		state.wg.Done()
		return
	}

	if state.sseHub != nil && state.options.IsTest {
		state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: "loading"})
		if len(inputItems) > 0 {
			state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-input", ExecutionID: state.execID, NodeID: node.ID, Data: inputItems})
		}
	}

	logEntry := e.newLogEntry(state.execID, node, task.StepOrder, runIndex, "running", "info", fmt.Sprintf("A executar node %s (Run %d)", node.Type, runIndex), startedAt)

	var newContext map[string]any
	var execErr error
	duration := int64(0)
	fromCache := false

	if pinned, isPinned := state.options.PinnedData[node.ID]; isPinned {
		newContext = pinned
		duration = time.Since(startedAt).Milliseconds()
		fromCache = true
		if logEntry != nil {
			e.finalizeLog(logEntry, "success", "info", "Node executado com Pinned Data (mock)", duration, newContext, "")
		}
	} else if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != "in_memory" {
		isResume := state.currentExec.ResumeApproved
		if isResume {
			checkPostgres := state.options.PersistenceMode == "postgres"
			cached, cacheErr := state.idempotencyMgr.GetStepResult(state.ctx, state.execID, node.ID, runIndex, inputItems, checkPostgres)
			if cacheErr == nil && cached != nil && cached.Status == "success" {
				var cachedOutput map[string]any
				if jsonErr := json.Unmarshal(cached.Output, &cachedOutput); jsonErr == nil {
					newContext = cachedOutput
					duration = time.Since(startedAt).Milliseconds()
					fromCache = true
				}
			}
		}
	}

	if !fromCache {
		nodeTraceCtx, nodeSpan := state.tracer.Start(state.ctx, fmt.Sprintf("Node: %s", node.Type), trace.WithAttributes(
			attribute.String("node_id", node.ID),
			attribute.String("node_type", node.Type),
			attribute.Int("run_index", runIndex),
		))

		params := ExecutorParams{
			NodeID:         node.ID,
			NodeType:       node.Type,
			Data:           node.Data,
			InputItems:     inputItems,
			UserID:         state.userID,
			WorkspaceID:    state.workspaceID,
			Context:        execContext,
			WorkflowID:     state.workflowID,
			SSEHub:         state.sseHub,
			DB:             e.db,
			CircuitBreaker: e.cb,
		}

		timeoutMs := int64(getFloat(node.Data, "timeout", 0))
		if node.Type == "WAIT" {
			mode := getStr(node.Data, "mode", "duration")
			if mode == "untilDate" {
				rawTarget := getStr(node.Data, "targetDate", "")
				if renderedTarget, err := template.Render(rawTarget, execContext); err == nil {
					if targetTime, err := time.Parse(time.RFC3339, renderedTarget); err == nil {
						waitSecs := time.Until(targetTime).Seconds()
						if waitSecs > 0 {
							timeoutMs = int64((waitSecs + 30) * 1000)
						}
					}
				}
			} else {
				amount := getFloat(node.Data, "amount", 5)
				unit := getStr(node.Data, "unit", "seconds")
				var mult float64 = 1
				switch unit {
				case "minutes":
					mult = 60
				case "hours":
					mult = 3600
				case "days":
					mult = 86400
				}
				waitSecs := amount * mult
				timeoutMs = int64((waitSecs + 30) * 1000)
			}
		}
		if timeoutMs <= 0 {
			timeoutMs = 30000
		}
		nodeCtx, cancel := context.WithTimeout(nodeTraceCtx, time.Duration(timeoutMs)*time.Millisecond)

		shouldRetry := true
		if node.Type == "HTTP_REQUEST" {
			method := strings.ToUpper(getStr(node.Data, "method", "GET"))
			if method != "GET" && method != "HEAD" && method != "OPTIONS" {
				shouldRetry = getBool(node.Data, "retryOnFail")
			}
		} else if node.Type == "LOOP" || node.Type == "IF" || node.Type == "SWITCH" || node.Type == "SPLIT" || node.Type == "MERGE" || node.Type == "WAIT_APPROVAL" || node.Type == "CALL_WORKFLOW" || node.Type == "WAIT" {
			shouldRetry = false
		}

		if shouldRetry {
			maxTries := int(getFloat(node.Data, "maxTries", 3))
			if maxTries < 1 {
				maxTries = 1
			}
			retryIntervalMs := int64(getFloat(node.Data, "retryIntervalMs", 1000))
			if retryIntervalMs <= 0 {
				retryIntervalMs = 1000
			}

			retryCfg := RetryConfig{
				MaxRetries:  maxTries - 1,
				InitialWait: time.Duration(retryIntervalMs) * time.Millisecond,
				MaxWait:     30 * time.Second,
				Backoff:     2.0,
			}
			retryable := &RetryableExecutor{Executor: executorFn, Config: retryCfg}
			newContext, execErr = retryable.Execute(nodeCtx, params)
		} else {
			newContext, execErr = executorFn(nodeCtx, params)
		}
		cancel()

		if execErr != nil {
			nodeSpan.RecordError(execErr)
		}
		nodeSpan.End()

		duration = time.Since(startedAt).Milliseconds()

		if newContext != nil && newContext["__waitSuspended"] == true {
			delete(newContext, "__waitSuspended")
			if logEntry != nil {
				e.finalizeLog(logEntry, "paused", "info", "Workflow pausado com sucesso no Wait Node (Worker libertado).", duration, nil, "")
			}
			state.errMu.Lock()
			state.hasPausedNode = true
			state.errMu.Unlock()
			state.wg.Done()
			return
		}

		if newContext != nil {
			delete(newContext, "self")
			delete(newContext, "$runIndex")
			delete(newContext, "$executionID")
			delete(newContext, "$resumeApproved")
			delete(newContext, "$childExecutionID")
			delete(newContext, "__callStack")
			delete(newContext, "__byNode")
		}

		if execErr != nil {
			if logEntry != nil {
				e.finalizeLog(logEntry, "error", "error", fmt.Sprintf("Falha: %s", execErr.Error()), duration, nil, execErr.Error())
			}
			if state.sseHub != nil && state.options.IsTest {
				state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: "error"})
			}

			errOutput := WorkflowContext{
				"error":        true,
				"errorMessage": execErr.Error(),
			}

			var wfErr *WorkflowError
			if errors.As(execErr, &wfErr) && wfErr.Output != nil {
				for k, v := range wfErr.Output {
					errOutput[k] = v
				}
			}

			state.contextMu.Lock()
			state.nodeOutputs[node.ID] = errOutput
			for k, v := range errOutput {
				if k != "__activePorts" && k != "__parallel" {
					state.wfContext[k] = v
				}
			}

			if byNode, ok := state.wfContext["__byNode"].(map[string]any); ok {
				byNode[node.ID] = errOutput
				if varName, ok := node.Data["variableName"].(string); ok && varName != "" {
					byNode[varName] = errOutput
				}
			}

			var hasErrorBranch bool
			var errNextTasks []ExecTask
			for _, conn := range state.connections {
				if conn.FromNodeID == node.ID && conn.FromPort == "error" {
					hasErrorBranch = true
					state.wg.Add(1)
					errNextTasks = append(errNextTasks, ExecTask{State: state, NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID})
				}
			}

			if !hasErrorBranch && getBool(node.Data, "continueOnFail") {
				for _, conn := range state.connections {
					if conn.FromNodeID == node.ID && (conn.FromPort == "main" || conn.FromPort == "") {
						hasErrorBranch = true
						state.wg.Add(1)
						errNextTasks = append(errNextTasks, ExecTask{State: state, NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID})
					}
				}
			}
			state.contextMu.Unlock()

			for _, t := range errNextTasks {
				e.taskQueue <- t
			}

			if !hasErrorBranch {
				state.errMu.Lock()
				state.hasFailedNode = true
				state.errMu.Unlock()

				if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != "in_memory" {
					res := &StepResult{
						ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
						ExecutionID:  state.execID,
						NodeID:       node.ID,
						RunIndex:     runIndex,
						StepHash:     computeHash(inputItems),
						Output:       nil,
						Status:       "error",
						ErrorMessage: execErr.Error(),
						CreatedAt:    time.Now(),
					}
					if state.options.PersistenceMode != "in_memory" {
						go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
							state.idempotencyMgr.WarmCache(context.Background(), state.execID, nID, rIdx, in, r)
						}(res, inputItems, node.ID, runIndex)
					}
					if state.options.PersistenceMode == "postgres" {
						e.asyncLogger.EnqueueStepResult(res)
					}
				}

				state.wg.Done()
				return
			} else {
				if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != "in_memory" {
					outBytes, _ := json.Marshal(errOutput)
					res := &StepResult{
						ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
						ExecutionID:  state.execID,
						NodeID:       node.ID,
						RunIndex:     runIndex,
						StepHash:     computeHash(inputItems),
						Output:       outBytes,
						Status:       "error_handled",
						ErrorMessage: execErr.Error(),
						CreatedAt:    time.Now(),
					}
					if state.options.PersistenceMode != "in_memory" {
						go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
							state.idempotencyMgr.WarmCache(context.Background(), state.execID, nID, rIdx, in, r)
						}(res, inputItems, node.ID, runIndex)
					}
					if state.options.PersistenceMode == "postgres" {
						e.asyncLogger.EnqueueStepResult(res)
					}
				}

				state.wg.Done()
				return
			}
		}

		if newContext != nil && newContext["__pause"] == true {
			if logEntry != nil {
				e.finalizeLog(logEntry, "paused", "info", "Aguardando aprovação/manual resume ou sub-workflow", duration, nil, "")
			}
			if state.sseHub != nil && state.options.IsTest {
				state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: "paused"})
			}

			if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != "in_memory" {
				outBytes, _ := json.Marshal(newContext)
				res := &StepResult{
					ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
					ExecutionID:  state.execID,
					NodeID:       node.ID,
					RunIndex:     runIndex,
					StepHash:     computeHash(inputItems),
					Output:       outBytes,
					Status:       "paused",
					ErrorMessage: "",
					CreatedAt:    time.Now(),
				}
				if state.options.PersistenceMode != "in_memory" {
					go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
						state.idempotencyMgr.WarmCache(context.Background(), state.execID, nID, rIdx, in, r)
					}(res, inputItems, node.ID, runIndex)
				}
				if state.options.PersistenceMode == "postgres" {
					e.asyncLogger.EnqueueStepResult(res)
				}

				e.db.Model(&model.Execution{}).Where("id = ?", state.execID).Updates(map[string]any{
					"status":          string(StatusPaused),
					"paused_node_id":  node.ID,
					"resume_approved": false,
				})
			}
			state.errMu.Lock()
			state.hasPausedNode = true
			state.errMu.Unlock()
			state.wg.Done()
			return
		}

		activePorts := []string{"main"}
		if apRaw, ok := newContext["__activePorts"]; ok {
			if ap, ok := apRaw.([]string); ok {
				activePorts = ap
			}
		} else if newContext["__parallel"] == true {
			activePorts = nil
		}

		state.contextMu.Lock()
		for k, v := range newContext {
			if k != "__activePorts" && k != "__parallel" && k != "__pause" {
				state.wfContext[k] = v
			}
		}
		delete(state.wfContext, "__activePorts")
		delete(state.wfContext, "__parallel")
		delete(state.wfContext, "__pause")

		state.nodeOutputs[node.ID] = newContext

		varName, _ := node.Data["variableName"].(string)
		if varName != "" {
			if _, exists := newContext[varName]; !exists {
				cleanCtx := make(map[string]any)
				for k, v := range newContext {
					if k != "__activePorts" && k != "__parallel" && k != "__pause" {
						cleanCtx[k] = v
					}
				}
				state.wfContext[varName] = cleanCtx
			}
		}
		if byNode, ok := state.wfContext["__byNode"].(map[string]any); ok {
			safeCtx := make(map[string]any)
			for k, v := range newContext {
				if k != "__byNode" {
					safeCtx[k] = v
				}
			}
			byNode[node.ID] = safeCtx
			if varName != "" {
				byNode[varName] = safeCtx
			}
		}

		shouldStopHere := (state.options.Mode == "upto" || state.options.Mode == "single") && task.NodeID == state.options.TargetNodeID

		var nextTasks []ExecTask
		if !shouldStopHere {
			for _, conn := range state.connections {
				if conn.FromNodeID == node.ID {
					isActive := false
					if activePorts == nil {
						isActive = true
					} else {
						for _, port := range activePorts {
							if conn.FromPort == port || (conn.FromPort == "" && port == "main") {
								isActive = true
								break
							}
						}
					}

					if isActive {
						state.wg.Add(1)
						nextTasks = append(nextTasks, ExecTask{State: state, NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID})
					}
				}
			}
		}
		state.contextMu.Unlock()

		for _, t := range nextTasks {
			e.taskQueue <- t
		}

		if state.options.PersistenceMode == "postgres" {
			e.persistNodeIO(state.execID, node.ID, runIndex, inputItems, newContext)
		}

		if logEntry != nil {
			if fromCache {
				e.finalizeLog(logEntry, "success", "info",
					fmt.Sprintf("Node recuperado do cache idempotente (Run %d) — execução saltada", runIndex),
					duration, newContext, "")
			} else if shouldStopHere {
				e.finalizeLog(logEntry, "success", "info", "Execução parada aqui (modo "+state.options.Mode+")", duration, newContext, "")
			} else {
				e.finalizeLog(logEntry, "success", "success", "Node executado", duration, newContext, "")
			}
		}

		if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != "in_memory" {
			outBytes, _ := json.Marshal(newContext)
			res := &StepResult{
				ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
				ExecutionID:  state.execID,
				NodeID:       node.ID,
				RunIndex:     runIndex,
				StepHash:     computeHash(inputItems),
				Output:       outBytes,
				Status:       "success",
				ErrorMessage: "",
				CreatedAt:    time.Now(),
			}
			if state.options.PersistenceMode != "in_memory" {
				go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
					state.idempotencyMgr.WarmCache(context.Background(), state.execID, nID, rIdx, in, r)
					redis.IncrMetric(context.Background(), "nodes:executed")
				}(res, inputItems, node.ID, runIndex)
			}
			if state.options.PersistenceMode == "postgres" {
				e.asyncLogger.EnqueueStepResult(res)
			}
		} else {
			go redis.IncrMetric(context.Background(), "nodes:executed")
		}

		if state.sseHub != nil && state.options.IsTest {
			state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: "success"})
			state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-output", ExecutionID: state.execID, NodeID: node.ID, Data: newContext})
		}
	}

	state.wg.Done()
}

func getStr(m map[string]any, key, fallback string) string {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return fallback
}

func getBool(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func getBoolDefault(m map[string]any, key string, def bool) bool {
	if m == nil {
		return def
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

func getFloat(m map[string]any, key string, fallback float64) float64 {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok {
		switch n := v.(type) {
		case float64:
			return n
		case int:
			return float64(n)
		case int64:
			return float64(n)
		case json.Number:
			if f, err := n.Float64(); err == nil {
				return f
			}
		}
	}
	return fallback
}

func getMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key]; ok {
		if subMap, ok := v.(map[string]any); ok {
			return subMap
		}
	}
	return nil
}
```

---

## `backend/internal/orchestrator/errors.go`

```go
package orchestrator

// WorkflowError permite que os executores retornem um erro que contém
// dados de contexto (payload) para serem injetados na rota de erro.
type WorkflowError struct {
	Message string
	Output  WorkflowContext
}

func (e *WorkflowError) Error() string {
	return e.Message
}
```

---

## `backend/internal/orchestrator/executors/aggregate.go`

```go
package executors

import (
	"context"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func AggregateExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "aggregateResult"
	}

	operation, _ := params.Data["operation"].(string)
	if operation == "" {
		operation = "aggregateAllItemData"
	}
	fieldToAggregate := cleanPath(getStr(params.Data, "fieldToAggregate", ""))

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil {
		return params.Context, nil
	}

	count := len(arr)

	switch operation {
	case "count":
		return setPathInContext(params.Context, varName, map[string]any{
			"count": count,
		}), nil

	case "sum", "average", "min", "max":
		var sum float64
		var minVal, maxVal float64
		numericCount := 0

		for _, itemRes := range arr {
			var val any
			if fieldToAggregate != "" {
				val = itemRes.Get(fieldToAggregate).Value()
			}

			if num, ok := toFloat64(val); ok {
				sum += num
				if numericCount == 0 || num < minVal {
					minVal = num
				}
				if numericCount == 0 || num > maxVal {
					maxVal = num
				}
				numericCount++
			}
		}

		resultVal := float64(0)
		switch operation {
		case "sum":
			resultVal = sum
		case "average":
			if numericCount > 0 {
				resultVal = sum / float64(numericCount)
			}
		case "min":
			resultVal = minVal
		case "max":
			resultVal = maxVal
		}

		return setPathInContext(params.Context, varName, map[string]any{
			"value": resultVal,
			"count": numericCount,
			"sum":   sum,
		}), nil

	default: // aggregateAllItemData
		var aggregatedList []any
		for _, itemRes := range arr {
			if fieldToAggregate != "" {
				val := itemRes.Get(fieldToAggregate).Value()
				aggregatedList = append(aggregatedList, val)
			} else {
				var rawVal any
				json.Unmarshal([]byte(itemRes.Raw), &rawVal)
				aggregatedList = append(aggregatedList, rawVal)
			}
		}
		return setPathInContext(params.Context, varName, map[string]any{
			"aggregatedList": aggregatedList,
			"count":          count,
		}), nil
	}
}
```

---

## `backend/internal/orchestrator/executors/call_workflow.go`

```go
package executors

import (
	"context"
	"fmt"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/google/uuid"
)

// CallWorkflowExecutor invoca outro workflow de forma assíncrona.
// Ele pausa a execução atual, enfileira a nova execução no Redis, e espera que o filho termine.
func CallWorkflowExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	if params.DB == nil {
		return nil, fmt.Errorf("DB indisponível para Call Workflow")
	}

	execID, ok := params.Context["$executionID"].(string)
	if !ok || execID == "" {
		return nil, fmt.Errorf("execution ID do pai não encontrado no contexto")
	}

	// ── Verificar se estamos a retomar de uma pausa ──────────
	if resumeApproved, ok := params.Context["$resumeApproved"].(bool); ok && resumeApproved {
		childExecID, _ := params.Context["$childExecutionID"].(string)
		if childExecID == "" {
			return nil, fmt.Errorf("resume activo mas childExecutionID não encontrado no contexto")
		}

		var childExec model.Execution
		if err := params.DB.First(&childExec, "id = ?", childExecID).Error; err != nil {
			return nil, fmt.Errorf("child execution não encontrada: %w", err)
		}

		if childExec.Status == "SUCCESS" {
			var childOutput map[string]any
			if err := json.Unmarshal(childExec.Output, &childOutput); err == nil {
				// FASE 1: Remover o __byNode do filho para não sobrescrever o do pai
				delete(childOutput, "__byNode")
				return childOutput, nil
			}
			return orchestrator.WorkflowContext{}, nil
		} else {
			errMsg := "child workflow falhou"
			if childExec.Error != nil {
				errMsg = *childExec.Error
			}
			return nil, fmt.Errorf("%s", errMsg)
		}
	}

	// ── Iniciar nova chamada de workflow ─────────────────────
	targetWorkflowID := getStr(params.Data, "workflowId", "")
	if targetWorkflowID == "" {
		return nil, fmt.Errorf("workflowId é obrigatório no node CALL_WORKFLOW")
	}

	// Prevenção de ciclos infinitos (A chama B, B chama A)
	callStack, _ := params.Context["__callStack"].([]string)
	for _, wfID := range callStack {
		if wfID == targetWorkflowID {
			return nil, fmt.Errorf("infinite loop detected: workflow %s já está em execução na call stack", targetWorkflowID)
		}
	}

	// Buscar workflow de destino para determinar versão a executar
	var targetWorkflow model.Workflow
	if err := params.DB.First(&targetWorkflow, "id = ?", targetWorkflowID).Error; err != nil {
		return nil, fmt.Errorf("target workflow %s não encontrado: %w", targetWorkflowID, err)
	}

	targetVersion := targetWorkflow.ActiveVersion
	if targetVersion == 0 {
		targetVersion = targetWorkflow.DraftVersion
	}

	// Criar execução filha (usando ponteiros para os IDs do pai)
	childExec := model.Execution{
		ID:                uuid.New().String(),
		WorkflowID:        targetWorkflowID,
		UserID:            params.UserID,
		Version:           targetVersion,
		Status:            "QUEUED",
		StartedAt:         time.Now(),
		ParentExecutionID: &execID,
		ParentWorkflowID:  &params.WorkflowID,
		ParentNodeID:      params.NodeID,
	}
	if err := params.DB.Create(&childExec).Error; err != nil {
		return nil, fmt.Errorf("falha ao criar child execution: %w", err)
	}

	// Atualizar execução pai com o ID da filha
	params.DB.Model(&model.Execution{}).Where("id = ?", execID).Update("child_execution_id", childExec.ID)

	// Construir contexto inicial para o filho
	childInitialContext := map[string]any{
		"__callStack": append(callStack, params.WorkflowID),
	}

	// Passar o contexto atual do pai como input para o filho
	for k, v := range params.Context {
		// FASE 1: Garantir que o __byNode do pai não vaze para o filho
		if k != "self" && k != "$runIndex" && k != "$executionID" && k != "$resumeApproved" && k != "$childExecutionID" && k != "__callStack" && k != "__byNode" {
			childInitialContext[k] = v
		}
	}
	// Enfileirar o filho no Redis
	if err := redis.EnqueueJob(ctx, redis.Job{
		ExecutionID:    childExec.ID,
		WorkflowID:     childExec.WorkflowID,
		UserID:         childExec.UserID,
		Version:        targetVersion,
		InitialContext: childInitialContext,
	}); err != nil {
		return nil, fmt.Errorf("falha ao enfileirar child workflow: %w", err)
	}

	// Sinalizar o engine para pausar a execução pai
	return orchestrator.WorkflowContext{
		"__pause": true,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/code.go`

```go
package executors

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

var codeSandboxPool sandbox.SandboxEngine

func InitCodeSandboxPool(cfg sandbox.PoolConfig) {
	codeSandboxPool = sandbox.NewQuickJSEngine(cfg)
}

func ShutdownCodeSandboxPool() {
	if codeSandboxPool != nil {
		codeSandboxPool.Close()
	}
}

func CodeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	if codeSandboxPool == nil {
		return nil, fmt.Errorf("code sandbox pool not initialized")
	}

	data := params.Data
	userCode := getStr(data, "code", "")
	if strings.TrimSpace(userCode) == "" {
		return nil, fmt.Errorf("code is required")
	}

	renderedCode, err := template.Render(userCode, params.Context)
	if err != nil {
		return nil, fmt.Errorf("failed to render code template: %w", err)
	}

	mode := getStr(data, "mode", "once")

	var inputItems []map[string]any
	if len(params.InputItems) > 0 {
		for _, inCtx := range params.InputItems {
			if items, ok := inCtx["items"].([]map[string]any); ok {
				inputItems = append(inputItems, items...)
			} else if itemsAny, ok := inCtx["items"].([]any); ok {
				for _, it := range itemsAny {
					if m, ok := it.(map[string]any); ok {
						inputItems = append(inputItems, m)
					}
				}
			} else {
				inputItems = append(inputItems, inCtx)
			}
		}
	}
	if len(inputItems) == 0 && params.Context != nil {
		inputItems = []map[string]any{params.Context}
	}

	timeoutMs := int64(getFloat(data, "timeoutMs", 10000))
	if timeoutMs <= 0 || timeoutMs > 60000 {
		timeoutMs = 10000
	}

	memLimit := int64(getFloat(data, "memoryLimitMB", 128)) * 1024 * 1024
	if memLimit <= 0 || memLimit > 256*1024*1024 {
		memLimit = 128 * 1024 * 1024
	}

	execID, _ := params.Context["$executionID"].(string)

	safeContext := make(map[string]any)
	for k, v := range params.Context {
		if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
			safeContext[k] = v
		}
	}

	// ─── Constrói a função callback HTTP nativa ───
	nativeHTTPFunc := func(ctx context.Context, config map[string]any, context map[string]any) (map[string]any, error) {
		execContext := make(map[string]any)
		for k, v := range params.Context {
			execContext[k] = v
		}
		for k, v := range context {
			execContext[k] = v
		}

		execParams := orchestrator.ExecutorParams{
			NodeID:         params.NodeID,
			NodeType:       "HTTP_REQUEST",
			Data:           config,
			InputItems:     params.InputItems,
			UserID:         params.UserID,
			WorkspaceID:    params.WorkspaceID,
			Context:        execContext,
			WorkflowID:     params.WorkflowID,
			DB:             params.DB,
			CircuitBreaker: params.CircuitBreaker,
			SSEHub:         params.SSEHub,
		}

		// Chama o executor HTTP nativo do Autoyetu
		result, err := HTTPRequest(ctx, execParams)
		if err != nil {
			return nil, err
		}

		httpResponse, ok := result["httpResponse"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("malformed http response from engine (httpResponse not found)")
		}

		return httpResponse, nil
	}

	opts := sandbox.ExecOptions{
		Code:              renderedCode,
		Input:             inputItems,
		Context:           safeContext,
		WorkflowID:        params.WorkflowID,
		ExecutionID:       execID,
		Timeout:           time.Duration(timeoutMs) * time.Millisecond,
		MemoryLimit:       memLimit,
		NativeHTTPRequest: nativeHTTPFunc,
	}

	var finalOutput []map[string]any
	var allLogs []string

	if mode == "item" {
		for i, item := range inputItems {
			itemOpts := opts
			itemOpts.Input = []map[string]any{item}

			res, err := codeSandboxPool.Execute(ctx, itemOpts)
			if err != nil {
				return nil, fmt.Errorf("code execution failed on item %d: %w", i, err)
			}
			if len(res.Output) == 0 {
				finalOutput = append(finalOutput, item)
			} else {
				finalOutput = append(finalOutput, res.Output...)
			}
			allLogs = append(allLogs, res.Logs...)
		}
	} else {
		res, err := codeSandboxPool.Execute(ctx, opts)
		if err != nil {
			return nil, fmt.Errorf("code execution failed: %w", err)
		}
		finalOutput = res.Output
		allLogs = res.Logs

		if len(finalOutput) == 0 {
			// Garante que retornamos um array vazio em vez de nil
			finalOutput = []map[string]any{}
		}
	}

	// ... (código anterior do executor)

	if params.SSEHub != nil && len(allLogs) > 0 {
		params.SSEHub.BroadcastToUser(params.UserID, realtime.Event{
			Type:        "node-logs",
			ExecutionID: execID,
			NodeID:      params.NodeID,
			Data:        allLogs,
		})
	}

	// LÊ O VARIABLE NAME (usa "items" como padrão para não quebrar fluxos antigos)
	varName := getStr(data, "variableName", "items")

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		varName:         finalOutput, // AQUI usa o nome dinâmico
		"count":         len(finalOutput),
		"logs":          allLogs,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/context_utils.go`

```go
package executors

import (
	"strings"

	json "github.com/goccy/go-json"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// getArrayFromContext busca um array num path do contexto usando gjson
func getArrayFromContext(ctx map[string]any, path string) ([]gjson.Result, error) {
	if path == "" {
		path = "items"
	}

	ctxBytes, _ := json.Marshal(ctx)
	res := gjson.GetBytes(ctxBytes, path)
	if !res.Exists() {
		return nil, nil
	}
	if !res.IsArray() {
		return nil, nil
	}
	return res.Array(), nil
}

// setPathInContext insere um valor num path do contexto usando sjson
func setPathInContext(ctx map[string]any, path string, value any) map[string]any {
	if path == "" {
		path = "items"
	}

	ctxBytes, _ := json.Marshal(ctx)
	ctxBytes, err := sjson.SetBytes(ctxBytes, path, value)
	if err != nil {
		return ctx
	}

	var newCtx map[string]any
	json.Unmarshal(ctxBytes, &newCtx)
	return newCtx
}

// cleanExpr remove {{ }} de expressões lógicas para o expr-lang avaliar tipos nativos
func cleanExpr(expr string) string {
	expr = strings.TrimSpace(expr)
	if strings.Contains(expr, "{{") {
		expr = strings.ReplaceAll(expr, "{{", "")
		expr = strings.ReplaceAll(expr, "}}", "")
		expr = strings.TrimSpace(expr)
	}
	return expr
}

// cleanPath limpa {{ }} e converte colchetes [0] para pontos .0 (formato gjson)
func cleanPath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "{{", "")
	path = strings.ReplaceAll(path, "}}", "")
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "[", ".")
	path = strings.ReplaceAll(path, "]", "")
	return path
}
```

---

## `backend/internal/orchestrator/executors/cron_trigger.go`

```go
package executors

import (
	"context"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// CronTrigger executa o disparo baseado em tempo/cron.
func CronTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	now := time.Now().Format(time.RFC3339)

	return orchestrator.WorkflowContext{
		"__activePorts":  []string{"main"},
		"timestamp":      now,
		"execution_type": "scheduled",
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/custom_http.go`

```go
package executors

import (
	"context"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// NewCustomHTTPExecutor creates a wrapper around the existing HTTP request executor.
// It merges the node's static ExecutionConfig (which contains the base URL, auth method, etc.)
// with the dynamic parameters provided by the user in the UI.
func NewCustomHTTPExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		// Initialize params.Data if nil
		if params.Data == nil {
			params.Data = make(map[string]any)
		}

		// Merge static config into params.Data, prioritizing params.Data (dynamic user inputs)
		for k, v := range config {
			if _, exists := params.Data[k]; !exists {
				params.Data[k] = v
			}
		}

		// INJEÇÃO MÁGICA: Expõe os campos dinâmicos do node no Contexto Global
		// Isto permite que o usuário use {{ myCustomField }} no URL ou no Body
		if params.Context != nil {
			for k, v := range params.Data {
				// Ignora chaves de sistema e o próprio "self" para evitar poluição
				if !strings.HasPrefix(k, "__") && k != "self" && k != "name" && k != "variableName" {
					params.Context[k] = v
				}
			}
		}

		// Defer to the standard robust HTTP request executor
		return HTTPRequest(ctx, params)
	}
}
```

---

## `backend/internal/orchestrator/executors/date_time.go`

```go
package executors

import (
	"context"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// DateTimeExecutor performs date and time operations, formatting, and duration math.
func DateTimeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	action, _ := params.Data["action"].(string)
	if action == "" {
		action = "getCurrentDate"
	}

	dateStr, _ := params.Data["date"].(string)

	// Renderiza template se existir
	if dateStr != "" {
		if rendered, err := template.Render(dateStr, params.Context); err == nil {
			dateStr = rendered
		}
	}

	formatStr, _ := params.Data["format"].(string)
	if formatStr == "" {
		formatStr = time.RFC3339
	}

	targetTime := time.Now()
	if dateStr != "" {
		if t, err := time.Parse(time.RFC3339, dateStr); err == nil {
			targetTime = t
		} else if t, err := time.Parse("2006-01-02 15:04:05", dateStr); err == nil {
			targetTime = t
		} else if t, err := time.Parse("2006-01-02", dateStr); err == nil {
			targetTime = t
		}
	}

	magnitude := 0
	if rawMag, ok := params.Data["magnitude"]; ok {
		if m, ok := rawMag.(float64); ok {
			magnitude = int(m)
		} else if m, ok := rawMag.(int); ok {
			magnitude = m
		}
	}

	timeUnit, _ := params.Data["timeUnit"].(string)

	switch action {
	case "addToDate":
		targetTime = addDuration(targetTime, magnitude, timeUnit)
	case "subtractFromDate":
		targetTime = addDuration(targetTime, -magnitude, timeUnit)
	case "getCurrentDate":
		targetTime = time.Now()
	}

	formatted := targetTime.Format(formatStr)

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "dateTime"
	}

	return setPathInContext(params.Context, varName, map[string]any{
		"formattedDate": formatted,
		"iso":           targetTime.Format(time.RFC3339),
		"unix":          targetTime.Unix(),
	}), nil
}

// addDuration adiciona ou subtrai tempo de acordo com a unidade
func addDuration(t time.Time, magnitude int, unit string) time.Time {
	switch unit {
	case "seconds":
		return t.Add(time.Duration(magnitude) * time.Second)
	case "minutes":
		return t.Add(time.Duration(magnitude) * time.Minute)
	case "hours":
		return t.Add(time.Duration(magnitude) * time.Hour)
	case "days":
		return t.AddDate(0, 0, magnitude)
	case "months":
		return t.AddDate(0, magnitude, 0)
	case "years":
		return t.AddDate(magnitude, 0, 0)
	default:
		return t.Add(time.Duration(magnitude) * time.Hour)
	}
}
```

---

## `backend/internal/orchestrator/executors/edit_fields.go`

```go
package executors

import (
	"context"
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

func EditFieldsExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil {
		return params.Context, nil
	}

	// Função para tentar converter strings "true", "false", "123" para tipos nativos
	smartCast := func(val string) any {
		val = strings.TrimSpace(val)
		if val == "true" {
			return true
		}
		if val == "false" {
			return false
		}
		if val == "null" {
			return nil
		}
		// Tenta número inteiro
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
		// Tenta número decimal
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
		// Tenta JSON (objetos ou arrays)
		if strings.HasPrefix(val, "{") || strings.HasPrefix(val, "[") {
			var j any
			if json.Unmarshal([]byte(val), &j) == nil {
				return j
			}
		}
		// Se não for nenhum, mantém como string
		return val
	}

	processField := func(fMap map[string]any, itemCtx map[string]any) {
		nameStr, _ := fMap["name"].(string)
		keyStr, _ := fMap["key"].(string)

		fieldName := ""
		if keyStr != "" {
			fieldName = keyStr
		} else if nameStr != "" {
			fieldName = nameStr
		}
		if fieldName == "" {
			return
		}

		val := fMap["value"]
		if strVal, isStr := val.(string); isStr {
			if rendered, err := template.Render(strVal, itemCtx); err == nil {
				// Aplica o Smart Cast ao valor renderizado
				itemCtx[fieldName] = smartCast(rendered)
			} else {
				itemCtx[fieldName] = val
			}
		} else {
			// Se o frontend enviar um tipo nativo (ex: booleano de um toggle), mantém
			itemCtx[fieldName] = val
		}
	}

	var result []any

	for _, itemRes := range arr {
		var item map[string]any
		if err := json.Unmarshal([]byte(itemRes.Raw), &item); err != nil {
			result = append(result, itemRes.Value())
			continue
		}

		renderCtx := make(map[string]any)
		for k, v := range params.Context {
			if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
				renderCtx[k] = v
			}
		}
		for k, v := range item {
			renderCtx[k] = v
		}

		if rawFields, ok := params.Data["fields"]; ok {
			switch fields := rawFields.(type) {
			case []any:
				for _, fItem := range fields {
					if fMap, ok := fItem.(map[string]any); ok {
						processField(fMap, item)
					}
				}
			case map[string]any:
				_, hasName := fields["name"]
				_, hasKey := fields["key"]
				if hasName || hasKey {
					processField(fields, item)
				} else {
					for _, v := range fields {
						if fMap, ok := v.(map[string]any); ok {
							processField(fMap, item)
						}
					}
				}
			}
		}

		result = append(result, item)
	}

	cleanOutput := make(map[string]any)
	cleanOutput = setPathInContext(cleanOutput, arrayPath, result)
	cleanOutput["__activePorts"] = []string{"main"}

	return cleanOutput, nil
}
```

---

## `backend/internal/orchestrator/executors/expr_transform.go`

```go
package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// ExprTransformExecutor parses the executionConfig of a CustomNode which contains the expr script,
// and evaluates it against the current context.
func ExprTransformExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// executionConfig expected to have {"script": "..."}
	var scriptStr string
	if scriptVal, ok := params.Data["script"]; ok {
		if s, isStr := scriptVal.(string); isStr {
			scriptStr = s
		}
	}

	if scriptStr == "" {
		return nil, fmt.Errorf("script expression is empty")
	}

	// Prepare environment for expr
	env := map[string]interface{}{
		"$json": params.Context, // For backward compatibility or general access
		"$node": params.Context, // Usually node outputs
	}

	// If there are input items from previous nodes, provide them easily
	if len(params.InputItems) > 0 {
		env["$prev"] = params.InputItems[0]
		env["$inputItems"] = params.InputItems
	}

	program, err := expr.Compile(scriptStr, expr.Env(env))
	if err != nil {
		return nil, fmt.Errorf("failed to compile expression: %w", err)
	}

	output, err := expr.Run(program, env)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate expression: %w", err)
	}

	// Output must be a map[string]any to fit the execution engine pattern.
	// If it returns a map, use it.
	if outMap, ok := output.(map[string]any); ok {
		return outMap, nil
	}

	// If it returns something else, wrap it in a map
	return map[string]any{
		"result": output,
	}, nil
}

// Ensure the executor implements the interface if we define one,
// but for now Executor is func(orchestrator.ExecutorParams) (map[string]any, error)

// Helper to convert execution config bytes to a generic executor function
func NewExprTransformExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	script, _ := config["script"].(string)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		// Override params.Data with script from config if not passed dynamically
		if params.Data == nil {
			params.Data = make(map[string]any)
		}
		if _, ok := params.Data["script"]; !ok {
			params.Data["script"] = script
		}
		return ExprTransformExecutor(ctx, params)
	}
}
```

---

## `backend/internal/orchestrator/executors/filter.go`

```go
package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/tidwall/gjson"
)

func FilterExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	arrayPath := cleanPath(getStr(data, "arrayPath", "items"))

	// Se não houver arrayPath, age como um IF simples (decide o fluxo do contexto inteiro)
	if arrayPath == "" {
		return filterSingleContext(ctx, params)
	}

	// Busca o array no contexto usando gjson para suportar paths aninhados
	contextBytes, _ := json.Marshal(params.Context)
	res := gjson.GetBytes(contextBytes, arrayPath)

	if !res.IsArray() {
		return nil, fmt.Errorf("FILTER node: data at path '%s' is not an array or does not exist", arrayPath)
	}

	// Prepara o ambiente para avaliar a expressão
	condExpr := cleanExpr(getStr(data, "condition", ""))
	if condExpr == "" {
		return nil, fmt.Errorf("FILTER node: condition is empty")
	}

	env := map[string]any{
		"$context": params.Context,
		"item":     map[string]any{}, // Placeholder para o expr-lang
	}
	program, err := expr.Compile(condExpr, expr.Env(env), expr.AsBool())
	if err != nil {
		return nil, fmt.Errorf("FILTER node: invalid expression '%s': %v", condExpr, err)
	}

	var keptItems []any
	var discardedItems []any

	// Itera sobre o array original
	for _, itemRes := range res.Array() {
		var item any
		if err := json.Unmarshal([]byte(itemRes.Raw), &item); err != nil {
			item = itemRes.Value()
		}

		env["item"] = item

		output, err := expr.Run(program, env)
		if err != nil {
			return nil, fmt.Errorf("FILTER node: error evaluating condition: %v", err)
		}

		passed, _ := output.(bool)
		if passed {
			keptItems = append(keptItems, item)
		} else {
			discardedItems = append(discardedItems, item)
		}
	}

	// Se NENHUM item passou no filtro -> Vai para a porta 'discarded'
	if len(keptItems) == 0 {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{"discarded"},
			arrayPath:       discardedItems, // O array original é substituído pelos descartados
		}, nil
	}

	// Se ALGUM item passou no filtro -> Vai para a porta 'kept'
	// O array original é substituído APENAS pelos itens que passaram. Os descartados somem!
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"kept"},
		arrayPath:       keptItems,
	}, nil
}

// filterSingleContext mantém o comportamento de IF se o usuário não escolher um array
func filterSingleContext(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	res, err := IfExecutor(ctx, params)
	if err != nil {
		return nil, err
	}

	passed, _ := res["ifResult"].(bool)
	port := "discarded"
	if passed {
		port = "kept"
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{port},
		"passed":        passed,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/gemini.go`

```go
package executors

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// OTIMIZAÇÃO: Cliente HTTP global reutilizando conexões (Keep-Alive)
var geminiHTTPClient = &http.Client{
	Timeout: 60 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
	},
}

// GeminiTextMessage executa um prompt de texto no Gemini.
func GeminiTextMessage(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	apiKey := getGeminiAPIKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("credential for Google Gemini not configured")
	}

	model := getStr(data, "model", "gemini-1.5-flash")
	promptRaw := getStr(data, "prompt", "")
	if promptRaw == "" {
		return nil, fmt.Errorf("prompt is required")
	}

	prompt, err := template.Render(promptRaw, params.Context)
	if err != nil {
		return nil, fmt.Errorf("failed to render prompt: %w", err)
	}

	temperature := getFloat(data, "temperature", 0.7)

	body := map[string]any{
		"contents": []map[string]any{
			{
				"parts": []map[string]any{
					{"text": prompt},
				},
			},
		},
		"generationConfig": map[string]any{
			"temperature": temperature,
		},
	}
	bodyBytes, _ := json.Marshal(body)

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, apiKey)
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := geminiHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gemini API error %d: %s", resp.StatusCode, string(respBody))
	}

	var result map[string]any
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to parse gemini response: %w", err)
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		"response":      result,
		"model":         model,
		"prompt":        prompt,
		"rawResponse":   string(respBody),
	}, nil
}

func getGeminiAPIKey(params orchestrator.ExecutorParams) string {
	credentialID := getStr(params.Data, "credentialId", "")
	if credentialID == "" || params.DB == nil {
		return ""
	}

	var cred model.Credential
	if err := params.DB.Unscoped().Where("id = ? AND workspace_id = ?", credentialID, params.WorkspaceID).First(&cred).Error; err != nil {
		return ""
	}

	decrypted, err := encryption.Decrypt(cred.Value)
	if err != nil {
		return ""
	}
	return decrypted
}
```

---

## `backend/internal/orchestrator/executors/http_request.go`

```go
package executors

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
)

// Transportes HTTP reutilizados globalmente para manter Keep-Alive e conexões abertas
var (
	defaultTransport  = &http.Transport{MaxIdleConns: 100, MaxIdleConnsPerHost: 20}
	insecureTransport = &http.Transport{MaxIdleConns: 100, MaxIdleConnsPerHost: 20, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}} //nolint:gosec
)

// HTTPRequest executes an HTTP request based on the node's data configuration.
func HTTPRequest(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	// ── Credential Pre-processing ────────────────────────────
	credentialID := getStr(data, "credentialId", "")
	authType := getStr(data, "authType", "bearer")
	var decryptedCred string

	if credentialID != "" && params.DB != nil {
		var cred model.Credential
		// Busca a credencial para verificar o tipo
		// Usamos Unscoped para ignorar o Soft Delete, caso a credencial tenha sido arquivada mas uma versão antiga publicada a esteja a usar
		if err := params.DB.Unscoped().Where("id = ? AND workspace_id = ?", credentialID, params.WorkspaceID).First(&cred).Error; err == nil {

			if cred.Type == "oauth2" {
				// ── Fluxo OAuth2 ──
				// Chama o gerenciador que valida a expiração e usa o refresh_token se necessário
				token, err := oauthmanager.GetValidToken(params.DB, &cred) // <--- MUDADO AQUI
				if err == nil {
					decryptedCred = token
					// Injeta informações básicas no contexto (sem expor o token diretamente)
					params.Context["$credential"] = map[string]any{
						"type":     "oauth2",
						"provider": cred.Provider,
					}
					// OAuth2 na grande maioria das vezes usa Bearer
					authType = "bearer"
				}
			} else {
				// ── Fluxo Padrão (API Key / Bearer / Basic) ──
				if dec, err := encryption.Decrypt(cred.Value); err == nil {
					decryptedCred = dec
					var credMap map[string]any
					if err := json.Unmarshal([]byte(dec), &credMap); err == nil {
						params.Context["$credential"] = credMap
					} else {
						params.Context["$credential"] = map[string]any{"value": dec}
					}
				}
			}
		}
	}
	defer delete(params.Context, "$credential")

	// ── Pagination Setup ─────────────────────────────────────
	paginationOpts := getMap(data, "pagination")
	paginationStrategy := getStr(paginationOpts, "strategy", "")
	if paginationStrategy == "" {
		paginationStrategy = getStr(data, "paginationStrategy", "none")
	}
	maxPages := int(getFloat(paginationOpts, "maxPages", getFloat(data, "maxPages", 5)))
	if maxPages <= 0 || maxPages > 100 {
		maxPages = 100
	}
	tokenPath := getStr(paginationOpts, "tokenPath", "")
	if tokenPath == "" {
		tokenPath = getStr(data, "tokenPath", "")
	}

	var allData []any
	var lastHttpResponse map[string]any
	currentPage := 1

	variableName := getStr(data, "variableName", "httpRequest")

	for {
		// ── Extract core fields ──────────────────────────────────
		method := strings.ToUpper(getStr(data, "method", "GET"))
		rawURL := getStr(data, "url", "")
		if rawURL == "" {
			rawURL = getStr(data, "endpoint", "")
		}
		if rawURL == "" {
			return nil, fmt.Errorf("URL is required")
		}

		renderedURL, err := template.Render(rawURL, params.Context)
		if err != nil {
			return nil, fmt.Errorf("failed to render URL template '%s': %w", rawURL, err)
		}
		renderedURL = strings.TrimSpace(renderedURL)

		log.Printf("[HTTP_REQUEST] Node: %s, Method: %s, Executing URL: %s", params.NodeID, method, renderedURL)

		// ── Circuit Breaker Check ────────────────────────────────
		if params.CircuitBreaker != nil {
			if !params.CircuitBreaker.AllowRequest(renderedURL) {
				return nil, fmt.Errorf("circuit breaker aberto para a URL %s (API possivelmente em baixo)", renderedURL)
			}
		}

		// ── Query Parameters ─────────────────────────────────────
		sendQueryParams := getBool(data, "sendQueryParams")
		if sendQueryParams {
			parsedURL, err := url.Parse(renderedURL)
			if err != nil {
				return nil, fmt.Errorf("invalid URL: %w", err)
			}
			q := parsedURL.Query()
			kvPairs := getKeyValuePairs(data, "queryParams")
			if len(kvPairs) == 0 {
				kvPairs = getKeyValuePairs(data, "queryParameters")
			}
			if len(kvPairs) > 0 {
				for _, kv := range kvPairs {
					renderedVal, _ := template.Render(kv.Value, params.Context)
					q.Set(kv.Key, renderedVal)
				}
			}
			parsedURL.RawQuery = q.Encode()
			renderedURL = parsedURL.String()
		}

		// ── Body ─────────────────────────────────────────────────
		var bodyReader io.Reader
		var finalRenderedBody string

		sendBody := getBool(data, "sendBody")
		contentType := getStr(data, "contentType", "json")

		if sendBody && (method == "POST" || method == "PUT" || method == "PATCH") {
			rawBody := getStr(data, "body", "")
			if rawBody != "" {
				renderedBody, err := template.Render(rawBody, params.Context)
				if err != nil {
					return nil, fmt.Errorf("failed to render body template: %w", err)
				}
				finalRenderedBody = renderedBody

				switch contentType {
				case "json":
					bodyReader = strings.NewReader(renderedBody)
				case "form-urlencoded":
					formData := url.Values{}
					var formMap map[string]any
					if err := json.Unmarshal([]byte(renderedBody), &formMap); err == nil {
						for k, v := range formMap {
							formData.Set(k, fmt.Sprintf("%v", v))
						}
						bodyReader = strings.NewReader(formData.Encode())
					} else {
						bodyReader = strings.NewReader(renderedBody)
					}
				case "multipart/form-data":
					var b bytes.Buffer
					writer := multipart.NewWriter(&b)
					if mFields := getMultipartFields(data, "multipartFields"); len(mFields) > 0 {
						for _, mf := range mFields {
							renderedVal, _ := template.Render(mf.Value, params.Context)
							if mf.Type == "file" {
								file, err := os.Open(renderedVal)
								if err == nil {
									part, err := writer.CreateFormFile(mf.Name, filepath.Base(renderedVal))
									if err == nil {
										_, _ = io.Copy(part, file)
									}
									file.Close()
								}
							} else {
								_ = writer.WriteField(mf.Name, renderedVal)
							}
						}
					}
					writer.Close()
					bodyReader = &b
					contentType = writer.FormDataContentType()
				default:
					bodyReader = strings.NewReader(renderedBody)
				}
			}
		} else if !sendBody && (method == "POST" || method == "PUT" || method == "PATCH") {
			legacyBody := getStr(data, "body", "")
			if legacyBody != "" {
				renderedBody, _ := template.Render(legacyBody, params.Context)
				finalRenderedBody = renderedBody
				bodyReader = strings.NewReader(renderedBody)
				contentType = "json"
			}
		}

		// ── Advanced Options ─────────────────────────────────────
		timeout := time.Duration(getFloat(data, "timeout", 30000)) * time.Millisecond
		followRedirects := getBoolDefault(data, "followRedirects", true)
		maxRedirects := int(getFloat(data, "maxRedirects", 5))
		ignoreSslErrors := getBool(data, "ignoreSslErrors")
		responseFormat := getStr(data, "responseFormat", "autodetect")
		includeHeaders := getBool(data, "includeHeaders")
		continueOnFail := getBool(data, "continueOnFail")

		// ── Build Request ────────────────────────────────────────
		req, err := http.NewRequestWithContext(ctx, method, renderedURL, bodyReader)
		if err != nil {
			return nil, fmt.Errorf("failed to create HTTP request: %w", err)
		}

		if sendBody && bodyReader != nil {
			switch contentType {
			case "json":
				req.Header.Set("Content-Type", "application/json")
			case "form-urlencoded":
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
		} else if method == "POST" || method == "PUT" || method == "PATCH" {
			if bodyReader != nil {
				req.Header.Set("Content-Type", "application/json")
			}
		}

		sendHeaders := getBool(data, "sendHeaders")
		if sendHeaders {
			if kvPairs := getKeyValuePairs(data, "headers"); len(kvPairs) > 0 {
				for _, kv := range kvPairs {
					renderedVal, _ := template.Render(kv.Value, params.Context)
					req.Header.Set(kv.Key, renderedVal)
				}
			}
		}

		// ── Credential injection ─────────────────────────────────
		if decryptedCred != "" {
			switch authType {
			case "bearer":
				req.Header.Set("Authorization", "Bearer "+decryptedCred)
			case "basic":
				var credMap map[string]any
				if err := json.Unmarshal([]byte(decryptedCred), &credMap); err == nil {
					user := getStr(credMap, "username", "")
					pass := getStr(credMap, "password", "")
					req.SetBasicAuth(user, pass)
				} else {
					parts := strings.SplitN(decryptedCred, ":", 2)
					if len(parts) == 2 {
						req.SetBasicAuth(parts[0], parts[1])
					} else {
						req.SetBasicAuth(decryptedCred, "")
					}
				}
			case "apiKey":
				var credMap map[string]any
				if err := json.Unmarshal([]byte(decryptedCred), &credMap); err == nil {
					keyName := getStr(credMap, "key", "X-API-Key")
					keyValue := getStr(credMap, "value", "")
					in := getStr(credMap, "in", "header")
					if in == "header" {
						req.Header.Set(keyName, keyValue)
					}
				}
			}
		}

		// ── HTTP Client (Reutiliza conexões TCP/TLS) ─────────────
		transport := defaultTransport
		if ignoreSslErrors {
			transport = insecureTransport
		}

		client := &http.Client{
			Timeout:   timeout,
			Transport: transport,
		}

		if !followRedirects {
			client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			}
		} else if maxRedirects > 0 {
			client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				if len(via) >= maxRedirects {
					return fmt.Errorf("max redirects (%d) exceeded", maxRedirects)
				}
				return nil
			}
		}

		// ── Execute Request ──────────────────────────────────────
		resp, err := client.Do(req)
		if err != nil {
			// Record failure for circuit breaker
			if params.CircuitBreaker != nil {
				params.CircuitBreaker.RecordFailure(renderedURL)
			}

			if continueOnFail {
				return buildErrorResult(params.Context, variableName, err), nil
			}
			return nil, fmt.Errorf("HTTP request failed (URL: %s): %w", renderedURL, err)
		}
		defer resp.Body.Close()

		// ── Record Success/Failure for Circuit Breaker ───────────
		if params.CircuitBreaker != nil {
			if resp.StatusCode >= 500 {
				params.CircuitBreaker.RecordFailure(renderedURL)
			} else {
				params.CircuitBreaker.RecordSuccess(renderedURL)
			}
		}

		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			if continueOnFail {
				return buildErrorResult(params.Context, variableName, err), nil
			}
			return nil, fmt.Errorf("failed to read response body from %s: %w", renderedURL, err)
		}

		// ── Parse Response ───────────────────────────────────────
		var responseData any
		switch responseFormat {
		case "json":
			if err := json.Unmarshal(respBody, &responseData); err != nil {
				responseData = string(respBody)
			}
		case "text":
			responseData = string(respBody)
		default:
			if err := json.Unmarshal(respBody, &responseData); err != nil {
				responseData = string(respBody)
			}
		}

		// ── Build Output ─────────────────────────────────────────
		httpResponse := map[string]any{
			"status":     resp.StatusCode,
			"statusText": resp.Status,
			"data":       responseData,
		}

		if includeHeaders {
			headerMap := make(map[string]string)
			for k, v := range resp.Header {
				headerMap[k] = strings.Join(v, ", ")
			}
			httpResponse["headers"] = headerMap
		}
		if resp.StatusCode >= 400 {
			// Em vez de apenas retornar um erro de string, retornamos um WorkflowError
			// que carrega o httpResponse para a rota de erro!
			return nil, &orchestrator.WorkflowError{
				Message: fmt.Errorf("HTTP %d: %s ao chamar URL %s\n\n[Body Enviado]:\n%s\n\n[Resposta da API]:\n%s", resp.StatusCode, resp.Status, renderedURL, finalRenderedBody, string(respBody)).Error(),
				Output: orchestrator.WorkflowContext{
					"httpResponse": httpResponse,
				},
			}
		}

		lastHttpResponse = httpResponse

		// ── Pagination Aggregation & Next Token ──────────────────
		if paginationStrategy == "cursor" && tokenPath != "" {
			// Tenta extrair o array de items para agregar (procura por 'items', 'data', ou usa o próprio objeto)
			var itemsToAggregate []any
			if arr, ok := responseData.([]any); ok {
				itemsToAggregate = arr
			} else if obj, ok := responseData.(map[string]any); ok {
				// Auto-detecta arrays comuns dentro do objeto
				if arr, ok := obj["items"].([]any); ok {
					itemsToAggregate = arr
				} else if arr, ok := obj["data"].([]any); ok {
					itemsToAggregate = arr
				} else {
					itemsToAggregate = []any{obj}
				}
			} else {
				itemsToAggregate = []any{responseData}
			}
			allData = append(allData, itemsToAggregate...)

			jsonBytes, _ := json.Marshal(responseData)
			tokenRes := gjson.GetBytes(jsonBytes, tokenPath)

			if !tokenRes.Exists() || tokenRes.String() == "" {
				break // Não há mais páginas
			}
			if currentPage >= maxPages {
				break // Atingiu o limite
			}

			tokenStr := tokenRes.String()
			params.Context["$paginationToken"] = tokenStr

			// Se o token for uma URL completa, substitui a URL do node
			if strings.HasPrefix(tokenStr, "http") {
				data["url"] = tokenStr
			} else if !strings.Contains(rawURL, "$paginationToken") {
				// Se o usuário não usou {{ $paginationToken }} na URL, injeta automaticamente como Query Param
				parsedURL, err := url.Parse(renderedURL)
				if err == nil {
					q := parsedURL.Query()
					if q.Has("cursor") {
						q.Set("cursor", tokenStr)
					} else {
						q.Add("cursor", tokenStr)
					}
					parsedURL.RawQuery = q.Encode()
					data["url"] = parsedURL.String() // Atualiza a URL para a próxima iteração do loop
				}
			}
			currentPage++
		} else {
			break
		}
	}

	if paginationStrategy == "cursor" && tokenPath != "" {
		lastHttpResponse["data"] = allData
	}

	return orchestrator.WorkflowContext{
		"httpResponse": lastHttpResponse,
	}, nil
}

// ── Helper functions ─────────────────────────────────────────

type keyValuePair struct {
	Key   string
	Value string
}

func getStr(m map[string]any, key, fallback string) string {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return fallback
}

func getBool(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func getBoolDefault(m map[string]any, key string, def bool) bool {
	if m == nil {
		return def
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

func getFloat(m map[string]any, key string, fallback float64) float64 {
	if m == nil {
		return fallback
	}
	if v, ok := m[key]; ok {
		switch n := v.(type) {
		case float64:
			return n
		case int:
			return float64(n)
		case int64:
			return float64(n)
		case json.Number:
			if f, err := n.Float64(); err == nil {
				return f
			}
		}
	}
	return fallback
}

func getMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key]; ok {
		if subMap, ok := v.(map[string]any); ok {
			return subMap
		}
	}
	return nil
}

func getKeyValuePairs(m map[string]any, key string) []keyValuePair {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok {
		return nil
	}

	var pairs []keyValuePair

	if arr, ok := v.([]any); ok {
		for _, item := range arr {
			if obj, ok := item.(map[string]any); ok {
				k := getStr(obj, "key", "")
				val := obj["value"]
				if k != "" {
					pairs = append(pairs, keyValuePair{Key: k, Value: safeString(val)})
				}
			}
		}
	}

	if obj, ok := v.(map[string]any); ok {
		for k, val := range obj {
			pairs = append(pairs, keyValuePair{Key: k, Value: safeString(val)})
		}
	}

	return pairs
}

// safeString evita o stack overflow do fmt.Sprintf com maps/slices
func safeString(val any) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case float64, int, int64, bool:
		return fmt.Sprintf("%v", v) // Tipos primitivos são seguros
	default:
		bytes, err := json.Marshal(val)
		if err == nil {
			return string(bytes)
		}
		return ""
	}
}

func buildErrorResult(_ orchestrator.WorkflowContext, _ string, err error) orchestrator.WorkflowContext {
	return orchestrator.WorkflowContext{
		"httpResponse": map[string]any{
			"status":     0,
			"statusText": "Error",
			"data":       nil,
			"error":      true,
			"message":    err.Error(),
		},
	}
}

type multipartField struct {
	Name  string
	Value string
	Type  string
}

func getMultipartFields(m map[string]any, key string) []multipartField {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok {
		return nil
	}
	var fields []multipartField
	if arr, ok := v.([]any); ok {
		for _, item := range arr {
			if obj, ok := item.(map[string]any); ok {
				name := getStr(obj, "name", "")
				val := getStr(obj, "value", "")
				fType := getStr(obj, "type", "text")
				if name != "" {
					fields = append(fields, multipartField{Name: name, Value: val, Type: fType})
				}
			}
		}
	}
	return fields
}
```

---

## `backend/internal/orchestrator/executors/if_node.go`

```go
package executors

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
)

func IfExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	mode := getStr(data, "mode", "expression")

	var conditionResult bool

	switch mode {
	case "expression":
		condExpr := cleanExpr(getStr(data, "condition", ""))

		if strings.HasPrefix(condExpr, "`") && strings.HasSuffix(condExpr, "`") && len(condExpr) >= 2 {
			condExpr = condExpr[1 : len(condExpr)-1]
		}

		if condExpr == "" {
			return nil, fmt.Errorf("IF node: condition expression is empty")
		}

		// Se o usuário usar syntax de template, resolve para string
		rendered := condExpr
		// Passa o contexto direto para o expr-lang (preserva tipos nativos)
		env := map[string]any{
			"$context": params.Context,
		}
		for k, v := range params.Context {
			if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
				env[k] = v
			}
		}

		program, err := expr.Compile(condExpr, expr.Env(env), expr.AsBool())
		if err != nil {
			return nil, fmt.Errorf("IF node: invalid expression '%s': %v", rendered, err)
		}

		output, err := expr.Run(program, env)
		if err != nil {
			return nil, fmt.Errorf("IF node: failed to evaluate expression '%s': %v", rendered, err)
		}

		conditionResult = output.(bool)

	case "rules":
		rulesRaw, ok := data["rules"]
		if !ok {
			return nil, fmt.Errorf("IF node: no rules defined")
		}
		rules, ok := rulesRaw.([]any)
		if !ok {
			return nil, fmt.Errorf("IF node: rules must be an array")
		}

		// Prepara o contexto em bytes para gjson
		ctxBytes, _ := json.Marshal(params.Context)

		conditionResult = true
		for _, ruleRaw := range rules {
			rule, ok := ruleRaw.(map[string]any)
			if !ok {
				continue
			}
			field := cleanPath(getStr(rule, "field", ""))
			operator := getStr(rule, "operator", "eq")
			value := getStr(rule, "value", "")

			// Extrai o valor do field usando gjson (igual ao Switch)
			gjsonPath := strings.TrimSpace(field)
			gjsonPath = strings.TrimPrefix(gjsonPath, "{{")
			gjsonPath = strings.TrimSuffix(gjsonPath, "}}")
			gjsonPath = strings.TrimSpace(gjsonPath)
			gjsonPath = strings.ReplaceAll(gjsonPath, "[", ".")
			gjsonPath = strings.ReplaceAll(gjsonPath, "]", "")

			res := gjson.GetBytes(ctxBytes, gjsonPath)
			var renderedField string
			if res.Exists() {
				renderedField = res.String()
			} else {
				// Se não existir no contexto, talvez seja um valor literal
				renderedField = field
			}

			// Renderiza o value com template (para permitir variáveis no valor de comparação)
			renderedValue, _ := template.Render(value, params.Context)

			if !evaluateRule(renderedField, operator, renderedValue) {
				conditionResult = false
				break
			}
		}

	default:
		return nil, fmt.Errorf("IF node: unknown mode '%s'", mode)
	}

	port := "false"
	if conditionResult {
		port = "true"
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{port},
		"ifResult":      conditionResult,
	}, nil
}

func evaluateRule(fieldValue, operator, compareValue string) bool {
	fa, errA := strconv.ParseFloat(fieldValue, 64)
	fb, errB := strconv.ParseFloat(compareValue, 64)
	isNumeric := errA == nil && errB == nil

	switch operator {
	case "eq", "equals":
		return fieldValue == compareValue
	case "ne", "notEquals":
		return fieldValue != compareValue
	case "contains":
		return strings.Contains(fieldValue, compareValue)
	case "notContains":
		return !strings.Contains(fieldValue, compareValue)
	case "startsWith":
		return strings.HasPrefix(fieldValue, compareValue)
	case "endsWith":
		return strings.HasSuffix(fieldValue, compareValue)
	case "isEmpty":
		return fieldValue == ""
	case "isNotEmpty":
		return fieldValue != ""
	case "gt":
		if isNumeric {
			return fa > fb
		}
		return fieldValue > compareValue
	case "lt":
		if isNumeric {
			return fa < fb
		}
		return fieldValue < compareValue
	case "gte":
		if isNumeric {
			return fa >= fb
		}
		return fieldValue >= compareValue
	case "lte":
		if isNumeric {
			return fa <= fb
		}
		return fieldValue <= compareValue
	default:
		return fieldValue == compareValue
	}
}
```

---

## `backend/internal/orchestrator/executors/limit.go`

```go
package executors

import (
	"context"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func LimitExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath, _ := params.Data["arrayPath"].(string)
	if arrayPath == "" {
		arrayPath = "items"
	}

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil || len(arr) == 0 {
		return params.Context, nil
	}

	maxItems := 10
	if rawMax, ok := params.Data["maxItems"]; ok {
		if m, ok := rawMax.(float64); ok {
			maxItems = int(m)
		}
	}
	if maxItems <= 0 {
		maxItems = 1
	}

	keep, _ := params.Data["keep"].(string)

	var result []any
	if len(arr) <= maxItems {
		for _, item := range arr {
			var rawVal any
			json.Unmarshal([]byte(item.Raw), &rawVal)
			result = append(result, rawVal)
		}
	} else if keep == "last" {
		for _, item := range arr[len(arr)-maxItems:] {
			var rawVal any
			json.Unmarshal([]byte(item.Raw), &rawVal)
			result = append(result, rawVal)
		}
	} else {
		for _, item := range arr[:maxItems] {
			var rawVal any
			json.Unmarshal([]byte(item.Raw), &rawVal)
			result = append(result, rawVal)
		}
	}

	newCtx := setPathInContext(params.Context, arrayPath, result)
	return newCtx, nil
}
```

---

## `backend/internal/orchestrator/executors/loop_node.go`

```go
package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func LoopExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	stateKey := "__loopState_" + params.NodeID

	var state map[string]any
	if existingState, ok := params.Context[stateKey].(map[string]any); ok {
		state = existingState
	} else {
		inputPath, _ := data["inputPath"].(string)
		if inputPath == "" {
			return nil, fmt.Errorf("LOOP node: inputPath is empty")
		}

		// Usa o nosso utilitário seguro para obter o array
		arr, err := getArrayFromContext(params.Context, inputPath)
		if err != nil || len(arr) == 0 {
			// Se não houver array ou for vazio, vai direto para o "done"
			return orchestrator.WorkflowContext{
				"__activePorts": []string{"done"},
				"items":         []any{},
			}, nil
		}

		maxIterations := int(getFloat(data, "maxIterations", 1000))
		if maxIterations <= 0 {
			maxIterations = 1000
		}
		if len(arr) > maxIterations {
			return nil, fmt.Errorf("LOOP node: array has %d items, but max iterations is %d", len(arr), maxIterations)
		}

		var parsedItems []any
		for _, itemRes := range arr {
			var rawVal any
			json.Unmarshal([]byte(itemRes.Raw), &rawVal)
			parsedItems = append(parsedItems, rawVal)
		}

		state = map[string]any{
			"items": parsedItems,
			"index": 0,
		}
	}

	itemsRaw, ok := state["items"].([]any)
	if !ok {
		return nil, fmt.Errorf("LOOP node: internal state items corrupted")
	}

	indexFloat, ok := state["index"].(float64)
	var index int
	if ok {
		index = int(indexFloat)
	} else {
		index, _ = state["index"].(int)
	}

	// Se ainda há itens para processar, ativa a porta "loop"
	if index < len(itemsRaw) {
		item := itemsRaw[index]
		state["index"] = index + 1

		return orchestrator.WorkflowContext{
			"__activePorts": []string{"loop"},
			"item":          item, // O item atual fica disponível em {{ item.campo }}
			"index":         index,
			stateKey:        state,
		}, nil
	}

	// Se terminou de iterar, ativa a porta "done"
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"done"},
		"items":         itemsRaw, // Devolve o array original intacto
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/manual_trigger.go`

```go
package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func ManualTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// Manual trigger serves as entrypoint; passes context through
	return params.Context, nil
}
```

---

## `backend/internal/orchestrator/executors/merge_node.go`

```go
package executors

import (
	"context"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func MergeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	strategy := getStr(data, "combinationStrategy", "append")

	var mergedResult []any

	// Helper para limpar chaves de sistema de cada item antes de juntar
	cleanItem := func(item map[string]any) map[string]any {
		clean := make(map[string]any)
		for k, v := range item {
			if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
				clean[k] = v
			}
		}
		return clean
	}

	switch strategy {
	case "append":
		for _, item := range params.InputItems {
			mergedResult = append(mergedResult, cleanItem(item))
		}
	case "merge":
		mergedObj := make(map[string]any)
		for _, item := range params.InputItems {
			for k, v := range cleanItem(item) {
				mergedObj[k] = v
			}
		}
		mergedResult = append(mergedResult, mergedObj)
	case "first":
		if len(params.InputItems) > 0 {
			mergedResult = append(mergedResult, cleanItem(params.InputItems[0]))
		}
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		"merged":        mergedResult,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/polling_trigger.go`

```go
package executors

import (
	"context"
	"fmt"
	"log"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/tidwall/gjson"
)

// PollingTrigger executa uma requisição HTTP periódica e filtra apenas itens novos via Redis.
func PollingTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	// 1. Reutilizar o executor HTTPRequest para fazer a requisição HTTP com auth e headers
	httpResult, err := HTTPRequest(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("polling http request failed: %w", err)
	}

	// 2. Extrair configurações de Polling
	itemsPath := cleanPath(getStr(data, "itemsPath", "@this"))
	idPath := cleanPath(getStr(data, "idPath", "id"))
	varName := getStr(data, "variableName", "polling")

	httpResp, ok := httpResult["httpResponse"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("httpResponse object not found in polling http result")
	}

	respData := httpResp["data"]
	if respData == nil {
		log.Printf("Polling Trigger: Resposta HTTP vazia.")
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	// Converte para JSON para extração com gjson
	jsonBytes, err := json.Marshal(respData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal http response for jsonpath: %w", err)
	}

	// 3. Extrair o array de itens usando gjson
	var itemsResult gjson.Result
	if itemsPath == "@this" || itemsPath == "" {
		itemsResult = gjson.ParseBytes(jsonBytes)
	} else {
		itemsResult = gjson.GetBytes(jsonBytes, itemsPath)
	}

	if !itemsResult.IsArray() {
		return nil, fmt.Errorf("data at path '%s' is not an array", itemsPath)
	}

	items := itemsResult.Array()
	if len(items) == 0 {
		log.Printf("Polling Trigger: Nenhum item retornado pela API.")
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	isTest, _ := params.Context["$isTest"].(bool)
	if isTest {
		log.Printf("Polling Trigger (%s): Modo de teste ativo (isTest=true). Retornando todos os %d itens sem filtrar via Redis.", params.NodeID, len(items))
		var testItems []map[string]any
		for _, item := range items {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				testItems = append(testItems, itemMap)
			}
		}
		return orchestrator.WorkflowContext{
			"__activePorts": []string{"main"},
			varName: map[string]any{
				"items": testItems,
				"count": len(testItems),
			},
		}, nil
	}

	// 4. Verificar Redis para filtrar quais IDs já foram processados
	redisKey := fmt.Sprintf("polling:%s:%s", params.WorkflowID, params.NodeID)

	var newItems []map[string]any
	var newIDs []string

	for _, item := range items {
		// Extrai o ID do item
		idRes := item.Get(idPath)
		if !idRes.Exists() {
			// Se o idPath não existir no objeto, processa-o por garantia
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				newItems = append(newItems, itemMap)
			}
			continue
		}

		itemID := idRes.String()

		// Checa no Redis se o ID já existe
		exists := false
		if redis.Client != nil {
			var redisErr error
			exists, redisErr = redis.Client.SIsMember(ctx, redisKey, itemID).Result()
			if redisErr != nil {
				log.Printf("Polling Trigger: Erro ao acessar Redis: %v. Processando item.", redisErr)
				exists = false
			}
		}

		if !exists {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				newItems = append(newItems, itemMap)
				newIDs = append(newIDs, itemID)
			}
		}
	}

	// 5. Se não houver itens novos, encerra a execução da ramificação
	if len(newItems) == 0 {
		log.Printf("Polling Trigger: Nenhum item novo encontrado para o node %s.", params.NodeID)
		return orchestrator.WorkflowContext{
			"__activePorts": []string{}, // Pausa o fluxo sem disparar erros
			"polling_empty": true,
		}, nil
	}

	// 6. Registra os novos IDs no Redis com expiração de 30 dias
	if len(newIDs) > 0 && redis.Client != nil {
		pipe := redis.Client.Pipeline()
		for _, id := range newIDs {
			pipe.SAdd(ctx, redisKey, id)
		}
		pipe.Expire(ctx, redisKey, 30*24*time.Hour)
		if _, err := pipe.Exec(ctx); err != nil {
			log.Printf("Polling Trigger: Aviso: Falha ao guardar IDs no Redis: %v", err)
		}
	}

	// 7. Retorna os itens novos no contexto ativando a porta "main"
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		varName: map[string]any{
			"items": newItems,
			"count": len(newItems),
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/registry.go`

```go
package executors

import "github.com/gelsoncosta/autoyetu/internal/orchestrator"

// Registry is a lightweight executor-only registry.
// It is kept for backward compatibility with existing code that uses it.
// The primary registry is now node_definition.NodeRegistry which stores
// both descriptors and executors together.
type Registry struct {
	executors map[string]orchestrator.Executor
}

func NewRegistry() *Registry {
	r := &Registry{
		executors: make(map[string]orchestrator.Executor),
	}
	// Register default node executors
	r.Register("MANUAL_TRIGGER", ManualTrigger)
	r.Register("WEBHOOK_TRIGGER", WebhookTrigger)
	r.Register("HTTP_REQUEST", HTTPRequest)
	return r
}

func (r *Registry) Register(nodeType string, executor orchestrator.Executor) {
	r.executors[nodeType] = executor
}

func (r *Registry) Get(nodeType string) (orchestrator.Executor, bool) {
	ex, ok := r.executors[nodeType]
	return ex, ok
}

func (r *Registry) All() map[string]orchestrator.Executor {
	return r.executors
}
```

---

## `backend/internal/orchestrator/executors/remove_duplicates.go`

```go
package executors

import (
	"context"
	"fmt"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func RemoveDuplicatesExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil || len(arr) == 0 {
		return params.Context, nil
	}

	compareField := cleanPath(getStr(params.Data, "field", ""))

	seen := make(map[string]bool)
	var uniqueItems []any

	for _, itemRes := range arr {
		var val any = itemRes.Value()
		if compareField != "" {
			val = itemRes.Get(compareField).Value()
		}

		key := safeKey(val)
		if !seen[key] {
			seen[key] = true
			var rawVal any
			json.Unmarshal([]byte(itemRes.Raw), &rawVal)
			uniqueItems = append(uniqueItems, rawVal)
		}
	}

	newCtx := setPathInContext(params.Context, arrayPath, uniqueItems)
	return newCtx, nil
}

// safeKey serializes values safely avoiding infinite loops on circular references
func safeKey(val any) string {
	if val == nil {
		return "null"
	}
	bytes, err := json.Marshal(val)
	if err != nil {
		return fmt.Sprintf("%p", val)
	}
	return string(bytes)
}
```

---

## `backend/internal/orchestrator/executors/respond_webhook.go`

```go
package executors

import (
	"context"
	"fmt"
	"log"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

func RespondToWebhookExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	execID, _ := params.Context["$executionID"].(string)
	log.Printf("[RESPOND_TO_WEBHOOK] execID=%q redis=%v", execID, redis.Client != nil)

	if execID == "" {
		return nil, fmt.Errorf("RESPOND_TO_WEBHOOK: execution ID not found")
	}

	statusCode := int(getFloat(params.Data, "statusCode", 200))
	// Rejeitar 1xx (informational) e out-of-range: não têm corpo em HTTP
	if statusCode < 200 || statusCode > 599 {
		statusCode = 200
	}

	body := getStr(params.Data, "body", `{ "message": "Success" }`)
	renderedBody, err := template.Render(body, params.Context)
	if err != nil {
		log.Printf("[RESPOND_TO_WEBHOOK] erro ao renderizar body: %v", err)
	}
	log.Printf("[RESPOND_TO_WEBHOOK] statusCode=%d body=%q", statusCode, renderedBody)

	// Process Headers
	var headers []map[string]string
	if rawHeaders, ok := params.Data["headers"].([]any); ok {
		for _, h := range rawHeaders {
			if hMap, ok := h.(map[string]any); ok {
				name := getStr(hMap, "name", "")
				val := getStr(hMap, "value", "")
				if name != "" {
					renderedVal, _ := template.Render(val, params.Context)
					headers = append(headers, map[string]string{
						"name":  name,
						"value": renderedVal,
					})
				}
			}
		}
	}

	responseData := map[string]any{
		"statusCode": statusCode,
		"body":       renderedBody,
		"headers":    headers,
	}

	// Publica no canal do Redis à espera que o HTTP Handler escute
	if redis.Client != nil {
		data, _ := json.Marshal(responseData)
		channel := fmt.Sprintf("webhook:response:%s", execID)
		result := redis.Client.Publish(ctx, channel, data)
		log.Printf("[RESPOND_TO_WEBHOOK] Publicado no canal %q, receivers=%d err=%v", channel, result.Val(), result.Err())
	} else {
		log.Printf("[RESPOND_TO_WEBHOOK] AVISO: redis.Client é nil, não foi possível publicar resposta!")
	}

	// Para o fluxo de execução do workflow (não há portas de saída)
	return orchestrator.WorkflowContext{
		"__activePorts": []string{},
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/sort.go`

```go
package executors

import (
	"context"
	"sort"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func SortExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := cleanPath(getStr(params.Data, "arrayPath", "items"))

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil || len(arr) == 0 {
		return params.Context, nil
	}

	sortField := cleanPath(getStr(params.Data, "sortField", ""))
	order, _ := params.Data["order"].(string)
	if order == "" {
		order = "ascending"
	}

	sort.Slice(arr, func(i, j int) bool {
		itemA := arr[i]
		itemB := arr[j]

		if sortField != "" {
			itemA = itemA.Get(sortField)
			itemB = itemB.Get(sortField)
		}

		// Extrai o valor primitivo para comparar
		valA := itemA.Value()
		valB := itemB.Value()

		less := false
		fA, okA := toFloat64(valA)
		fB, okB := toFloat64(valB)

		if okA && okB {
			less = fA < fB
		} else if strA, ok := valA.(string); ok {
			if strB, ok2 := valB.(string); ok2 {
				less = strA < strB
			}
		}

		if order == "ascending" {
			return less
		}
		return !less
	})

	var result []any
	for _, item := range arr {
		var rawVal any
		json.Unmarshal([]byte(item.Raw), &rawVal)
		result = append(result, rawVal)
	}

	newCtx := setPathInContext(params.Context, arrayPath, result)
	return newCtx, nil
}
```

---

## `backend/internal/orchestrator/executors/split_node.go`

```go
package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// SplitExecutor signals the engine to execute all successors in parallel.
func SplitExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// The node itself does not process data, it just flags parallel execution for its outgoing branches.
	// Since the number of branches is dynamic, we don't explicitly list active ports here.
	// We'll let the engine default to all connected ports when __activePorts is nil, OR we set __parallel.
	return orchestrator.WorkflowContext{
		"__parallel": true,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/switch_node.go`

```go
package executors

import (
	"context"
	"fmt"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/tidwall/gjson"
)

// SwitchExecutor evaluates a single value against multiple cases.
// Returns "__activePorts": ["case_0"] or ["default"].
func SwitchExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	switchValueStr, _ := data["switchValue"].(string)
	gjsonPath := cleanPath(switchValueStr)

	// Converte items[0].status para items.0.status (formato do gjson)
	gjsonPath = strings.ReplaceAll(gjsonPath, "[", ".")
	gjsonPath = strings.ReplaceAll(gjsonPath, "]", "")

	// Lê o valor do contexto usando gjson
	ctxBytes, _ := json.Marshal(params.Context)
	res := gjson.GetBytes(ctxBytes, gjsonPath)

	var finalValue string
	if res.Exists() {
		finalValue = res.String()
	} else {
		// Se o path não existir, assume que o usuário escreveu um valor literal (ex: "pending")
		finalValue = switchValueStr
	}

	casesRaw, ok := data["cases"]
	if !ok {
		return orchestrator.WorkflowContext{"__activePorts": []string{"default"}, "switchValue": finalValue}, nil
	}

	var cases []any
	switch v := casesRaw.(type) {
	case []any:
		cases = v
	case string:
		if err := json.Unmarshal([]byte(v), &cases); err != nil {
			return nil, fmt.Errorf("SWITCH node: cases JSON inválido: %w", err)
		}
	default:
		return nil, fmt.Errorf("SWITCH node: cases must be an array or valid JSON array string")
	}

	for i, caseRaw := range cases {
		caseMap, ok := caseRaw.(map[string]any)
		if !ok {
			continue
		}

		caseValRaw, exists := caseMap["value"]
		if !exists {
			continue
		}

		var caseVal string
		if caseStr, isStr := caseValRaw.(string); isStr {
			// Se for um path (ex: {{ items.0.status }}), limpa e extrai com gjson
			casePath := cleanPath(caseStr)
			if strings.Contains(caseStr, "{{") || strings.Contains(caseStr, ".") {
				caseRes := gjson.GetBytes(ctxBytes, casePath)
				if caseRes.Exists() {
					caseVal = caseRes.String()
				} else {
					caseVal = caseStr
				}
			} else {
				caseVal = caseStr // String literal
			}
		} else {
			caseVal = fmt.Sprintf("%v", caseValRaw)
		}

		// Compara o valor extraído com o case
		if finalValue == caseVal {
			portName := fmt.Sprintf("case_%d", i)
			return orchestrator.WorkflowContext{
				"__activePorts": []string{portName},
				"switchValue":   finalValue,
				"matchedCase":   caseVal,
			}, nil
		}
	}

	// No matches, go to default
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"default"},
		"switchValue":   finalValue,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/switch_node_test.go`

```go
package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestSwitchExecutor(t *testing.T) {
	ctx := context.Background()
	workflowCtx := orchestrator.WorkflowContext{
		"myVar": "10",
	}

	t.Run("JSON String Cases Match", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"switchValue": "{{.myVar}}",
				"cases":        `[{"value": "10"}, {"value": "20"}]`,
			},
		}

		res, err := SwitchExecutor(ctx, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		activePorts, ok := res["__activePorts"].([]string)
		if !ok || len(activePorts) == 0 {
			t.Fatalf("expected activePorts slice, got %v", res["__activePorts"])
		}

		if activePorts[0] != "case_0" {
			t.Errorf("expected activePort case_0, got %s", activePorts[0])
		}
	})

	t.Run("Slice Cases Match", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"switchValue": "20",
				"cases": []any{
					map[string]any{"value": "10"},
					map[string]any{"value": "20"},
				},
			},
		}

		res, err := SwitchExecutor(ctx, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		activePorts := res["__activePorts"].([]string)
		if activePorts[0] != "case_1" {
			t.Errorf("expected activePort case_1, got %s", activePorts[0])
		}
	})

	t.Run("Default Fallback", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"switchValue": "99",
				"cases":        `[{"value": "10"}, {"value": "20"}]`,
			},
		}

		res, err := SwitchExecutor(ctx, params)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		activePorts := res["__activePorts"].([]string)
		if activePorts[0] != "default" {
			t.Errorf("expected activePort default, got %s", activePorts[0])
		}
	})
}
```

---

## `backend/internal/orchestrator/executors/utils.go`

```go
package executors

import json "github.com/goccy/go-json"

// toFloat64 tenta converter qualquer valor numérico para float64.
// Usado por SORT, AGGREGATE, etc.
func toFloat64(val any) (float64, bool) {
	if val == nil {
		return 0, false
	}
	switch v := val.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case json.Number:
		if f, err := v.Float64(); err == nil {
			return f, true
		}
	}
	return 0, false
}
```

---

## `backend/internal/orchestrator/executors/wait.go`

```go
package executors

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// WaitExecutor cuida da pausa/atraso na execução do workflow.
func WaitExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	mode := getStr(data, "mode", "duration")

	var waitDuration time.Duration

	if mode == "untilDate" {
		rawTarget := getStr(data, "targetDate", "")
		if rawTarget == "" {
			return nil, fmt.Errorf("targetDate is required when mode is 'untilDate'")
		}

		renderedTarget, err := template.Render(rawTarget, params.Context)
		if err != nil {
			return nil, fmt.Errorf("failed to render targetDate template: %w", err)
		}

		targetTime, err := time.Parse(time.RFC3339, renderedTarget)
		if err != nil {
			// Tenta fallback com data curta no formato 2006-01-02
			if t, parseErr := time.Parse("2006-01-02", renderedTarget); parseErr == nil {
				targetTime = t
			} else {
				return nil, fmt.Errorf("failed to parse targetDate '%s' (expected RFC3339 ISO format): %w", renderedTarget, err)
			}
		}

		waitDuration = time.Until(targetTime)
		if waitDuration < 0 {
			log.Printf("Wait Node: Target date %s is in the past. Proceeding immediately.", targetTime.Format(time.RFC3339))
			waitDuration = 0
		}
	} else {
		// Modo duration
		amount := getFloat(data, "amount", 5)
		if amount < 0 {
			amount = 0
		}

		unit := getStr(data, "unit", "seconds")
		switch unit {
		case "seconds":
			waitDuration = time.Duration(amount) * time.Second
		case "minutes":
			waitDuration = time.Duration(amount) * time.Minute
		case "hours":
			waitDuration = time.Duration(amount) * time.Hour
		case "days":
			waitDuration = time.Duration(amount) * 24 * time.Hour
		default:
			waitDuration = time.Duration(amount) * time.Second
		}
	}

	execID := getStr(params.Context, "$executionID", "")

	// Se for > 5 minutos, suspensão no banco (código mantido igual)
	if waitDuration > 5*time.Minute && params.DB != nil && execID != "" {
		// ... lógica de suspensão ...
		return orchestrator.WorkflowContext{
			"__activePorts":   []string{},
			"__waitSuspended": true,
			// Removido waited_seconds e completed_at daqui
		}, nil
	}

	if waitDuration > 0 {
		log.Printf("Wait Node (%s): Pausando execução inline por %v...", params.NodeID, waitDuration)
		timer := time.NewTimer(waitDuration)
		defer timer.Stop()

		select {
		case <-timer.C:
			log.Printf("Wait Node (%s): Pausa concluída.", params.NodeID)
		case <-ctx.Done():
			return nil, fmt.Errorf("wait execution cancelled or context expired: %w", ctx.Err())
		}
	}

	// RETORNO LIMPO: Apenas ativa a porta "main".
	// Não injeta chaves no contexto, preservando os dados originais do workflow.
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/wait_approval.go`

```go
package executors

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// WaitApprovalExecutor pausa a execução até que seja manualmente aprovada.
func WaitApprovalExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
    if params.DB == nil {
        return nil, fmt.Errorf("DB indisponível para verificação de aprovação")
    }

    execID, ok := params.Context["$executionID"].(string)
    if !ok || execID == "" {
        return nil, fmt.Errorf("execution ID não encontrado no contexto")
    }

    var exec model.Execution
    if err := params.DB.First(&exec, "id = ?", execID).Error; err != nil {
        return nil, fmt.Errorf("execução não encontrada para wait approval: %w", err)
    }

    if exec.ResumeApproved {
        // Já foi aprovado, resetamos a flag e prosseguimos
        params.DB.Model(&exec).Update("resume_approved", false)
        return orchestrator.WorkflowContext{
            "__activePorts": []string{"main"},
            "approved":      true,
        }, nil
    }

    // Não foi aprovado, sinalizamos o engine para pausar
    return orchestrator.WorkflowContext{
        "__pause": true,
    }, nil
}
```

---

## `backend/internal/orchestrator/executors/webhook_trigger.go`

```go
package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// WebhookTrigger serves as the entrypoint for webhook-triggered workflows.
// The actual webhook data is injected into the context by the webhook handler
// before the engine starts, so this executor just passes context through.
func WebhookTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return params.Context, nil
}
```

---

## `backend/internal/orchestrator/idempotency.go`

```go
package orchestrator

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/redis"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// StepResult regista o resultado de uma execução individual de um node.
type StepResult struct {
	ID           string `gorm:"primaryKey"`
	ExecutionID  string `gorm:"index:idx_exec_node_run"`
	NodeID       string `gorm:"index:idx_exec_node_run"`
	RunIndex     int    `gorm:"index:idx_exec_node_run"`
	StepHash     string `gorm:"index"`
	Output       []byte `gorm:"type:jsonb"`
	Status       string
	ErrorMessage string
	CreatedAt    time.Time `gorm:"index"`
}

type IdempotencyManager struct {
	db *gorm.DB
}

// NewIdempotencyManager inicializa o gerenciador de idempotência.
// CORREÇÃO: Removido o db.AutoMigrate daqui. A migração da tabela StepResult
// é responsabilidade do cmd/api/main.go e cmd/worker/main.go no arranque do sistema.
// Isso evita que o Postgres sofra locks de catálogo em cada execução de workflow.
func NewIdempotencyManager(db *gorm.DB) *IdempotencyManager {
	return &IdempotencyManager{db: db}
}

// GetStepResult tenta buscar o resultado primeiro no Redis.
// Se não estiver no Redis e checkPostgres for true, busca no Postgres (Fonte de Verdade) e reaquece o cache.
// Para execuções novas (checkPostgres=false), poupamos uma viagem ao banco de dados.
func (m *IdempotencyManager) GetStepResult(ctx context.Context, executionID, nodeID string, runIndex int, input any, checkPostgres bool) (*StepResult, error) {
	if redis.Client == nil {
		return nil, nil
	}

	hash := computeHash(input)
	redisKey := fmt.Sprintf("idem:%s:%s:%d:%s", executionID, nodeID, runIndex, hash)

	// 1. Tenta buscar do Redis (Super Rápido)
	val, err := redis.Client.Get(ctx, redisKey).Bytes()
	if err == nil && len(val) > 0 {
		var cachedResult StepResult
		if json.Unmarshal(val, &cachedResult) == nil {
			return &cachedResult, nil // Cache Hit!
		}
	}

	// 2. Se não estiver no Redis e for um resume/retry, busca no Postgres (Durável)
	if checkPostgres && m.db != nil {
		var result StepResult
		err := m.db.Where("execution_id = ? AND node_id = ? AND run_index = ? AND step_hash = ?",
			executionID, nodeID, runIndex, hash).First(&result).Error

		if err == gorm.ErrRecordNotFound {
			return nil, nil // Realmente nunca foi executado
		}
		if err != nil {
			return nil, err
		}

		// 3. Reaquece o cache do Redis para as próximas vezes (TTL de 7 dias)
		if cacheData, err := json.Marshal(result); err == nil {
			redis.Client.Set(ctx, redisKey, cacheData, 7*24*time.Hour)
		}
		return &result, nil
	}

	return nil, nil // Cache miss em execução nova = nunca executou
}

// SaveStepResult persiste o resultado no Postgres usando UPSERT (DoNothing se já existir).
// Depois, atualiza o cache do Redis.
func (m *IdempotencyManager) SaveStepResult(ctx context.Context, execID, nodeID string, runIndex int, input, output any, status, errMsg string) error {
	if m.db == nil {
		return nil
	}

	hash := computeHash(input)
	outputJSON, _ := json.Marshal(output)

	result := StepResult{
		ID:           fmt.Sprintf("%s-%s-%d", execID, nodeID, runIndex),
		ExecutionID:  execID,
		NodeID:       nodeID,
		RunIndex:     runIndex,
		StepHash:     hash,
		Output:       outputJSON,
		Status:       status,
		ErrorMessage: errMsg,
		CreatedAt:    time.Now(),
	}

	// UPSERT: Se o ID já existir (quem ganhou a corrida), não faz nada (DoNothing).
	// Isso protege contra reprocessamentos concorrentes do RecoveryAgent.
	err := m.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoNothing: true,
	}).Create(&result).Error

	if err != nil {
		return err
	}

	// Atualiza o cache do Redis
	if redis.Client != nil {
		redisKey := fmt.Sprintf("idem:%s:%s:%d:%s", execID, nodeID, runIndex, hash)
		if cacheData, err := json.Marshal(result); err == nil {
			redis.Client.Set(ctx, redisKey, cacheData, 7*24*time.Hour)
		}
	}

	return nil
}

// WarmCache salva o resultado imediatamente no Redis para leituras futuras rápidas,
// sem bloquear a execução esperando o UPSERT síncrono no Postgres.
func (m *IdempotencyManager) WarmCache(ctx context.Context, execID, nodeID string, runIndex int, input any, result *StepResult) {
	if redis.Client == nil || result == nil {
		return
	}

	hash := computeHash(input)
	redisKey := fmt.Sprintf("idem:%s:%s:%d:%s", execID, nodeID, runIndex, hash)

	if cacheData, err := json.Marshal(result); err == nil {
		// TTL de 7 dias para cobrir pausas longas
		redis.Client.Set(ctx, redisKey, cacheData, 7*24*time.Hour)
	}
}

// CleanupStepResults remove todos os StepResults de uma execução concluída do Postgres.
// Não precisamos limpar o Redis manualmente, o TTL cuidará disso.
func (m *IdempotencyManager) CleanupStepResults(ctx context.Context, execID string) error {
	if m.db == nil {
		return nil
	}
	return m.db.Where("execution_id = ?", execID).Delete(&StepResult{}).Error
}

func computeHash(input any) string {
	data, _ := json.Marshal(input)
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}
```

---

## `backend/internal/orchestrator/integrity.go`

```go
package orchestrator

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

type IntegrityChecker struct {
	db *gorm.DB
}

func NewIntegrityChecker(db *gorm.DB) *IntegrityChecker {
	return &IntegrityChecker{db: db}
}

func (ic *IntegrityChecker) CheckExecutionIntegrity(ctx context.Context, execID string) (bool, string) {
	if ic.db == nil {
		return false, "DB indisponível"
	}
	var exec model.Execution
	if err := ic.db.First(&exec, "id = ?", execID).Error; err != nil {
		return false, "Execução não encontrada"
	}

	// NOVO: Busca a versão do workflow para verificar se tem nodes no Snapshot
	var wv model.WorkflowVersion
	if err := ic.db.Where("workflow_id = ? AND version = ?", exec.WorkflowID, exec.Version).First(&wv).Error; err != nil {
		return false, "Versão do workflow não encontrada"
	}

	var snapshot model.WorkflowSnapshot
	json.Unmarshal(wv.Snapshot, &snapshot)

	if len(snapshot.Nodes) == 0 {
		return false, "Workflow não tem nodes no snapshot"
	}

	if exec.Status == "SUCCESS" || exec.Status == "FAILED" || exec.Status == "CANCELLED" {
		return false, "Execução já está num estado final"
	}

	return true, "OK"
}

func (ic *IntegrityChecker) RepairOrphanedExecutions(ctx context.Context) {
	if ic.db == nil {
		return
	}
	threshold := time.Now().Add(-10 * time.Minute)

	var orphaned []model.Execution
	ic.db.Where("status = ? AND started_at < ?", "RUNNING", threshold).
		Find(&orphaned)

	for _, exec := range orphaned {
		now := time.Now()
		errMsg := "Execução interrompida - recuperação automática falhou"
		ic.db.Model(&exec).Updates(map[string]any{
			"status":       "FAILED",
			"error":        errMsg,
			"completed_at": now,
		})
		log.Printf("Integrity: execução %s marcada como falhada (órfã)", exec.ID)
	}
}
```

---

## `backend/internal/orchestrator/pool.go`

```go
package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	goredis "github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

type Job struct {
	ExecutionID    string
	WorkflowID     string
	UserID         uint
	WorkspaceID    string
	Version        int
	InitialContext map[string]any
	ExecOptions    ExecutionOptions
	IsFreshJob     bool
}

type WorkerPool struct {
	db      *gorm.DB
	engine  *Engine
	wsHub   *realtime.Hub
	workers int
	quit    chan bool
	wg      sync.WaitGroup
}

func NewWorkerPool(workers int, db *gorm.DB, engine *Engine, wsHub *realtime.Hub) *WorkerPool {
	return &WorkerPool{
		db:      db,
		engine:  engine,
		wsHub:   wsHub,
		workers: workers,
		quit:    make(chan bool),
	}
}

func (p *WorkerPool) Start() {
	ctx := context.Background()

	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-p.quit:
				return
			case <-ticker.C:
				redis.RequeueStaleProcessingJobs(ctx, 5*time.Minute)
			}
		}
	}()

	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	log.Printf("Worker pool iniciada: %d workers a consumir da fila Redis", p.workers)
}

func (p *WorkerPool) Stop() {
	close(p.quit)
	p.wg.Wait()
	log.Println("Worker pool parada")
}

func (p *WorkerPool) Submit(job Job) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	redisJob := redis.Job{
		ExecutionID:    job.ExecutionID,
		WorkflowID:     job.WorkflowID,
		UserID:         job.UserID,
		WorkspaceID:    job.WorkspaceID,
		Version:        job.Version,
		InitialContext: job.InitialContext,
		IsFreshJob:     job.IsFreshJob,
	}

	if job.ExecOptions.Mode != "" || job.ExecOptions.IsTest {
		optsBytes, _ := json.Marshal(job.ExecOptions)
		redisJob.ExecOptions = optsBytes
	}

	err := redis.EnqueueJob(ctx, redisJob)
	if err != nil {
		log.Printf("WorkerPool: Erro ao submeter job no Redis: %v", err)
		return false
	}
	return true
}

func (p *WorkerPool) Stats() map[string]int {
	ctx := context.Background()
	size := int(redis.QueueSize(ctx))
	return map[string]int{
		"workers":    p.workers,
		"queue_size": -1,
		"queue_used": size,
	}
}

func (p *WorkerPool) worker(id int) {
	defer p.wg.Done()

	for {
		select {
		case <-p.quit:
			log.Printf("Worker %d parando", id)
			return
		default:
		}

		if redis.Client == nil {
			time.Sleep(1 * time.Second)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		job, rawJob, err := redis.DequeueJob(ctx)
		cancel()

		if err != nil || job == nil {
			continue
		}

		p.processJob(job, rawJob)

		ackCtx, ackCancel := context.WithTimeout(context.Background(), 5*time.Second)
		redis.AcknowledgeJob(ackCtx, job.ExecutionID, rawJob)
		ackCancel()
	}
}

func (p *WorkerPool) processJob(job *redis.Job, rawJob string) {
	// CORREÇÃO CRÍTICA: Recover para garantir que um pânico no Engine não mate o worker
	// e deixe a execução presa em RUNNING para sempre.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("WorkerPool: Pânico ao processar job %s: %v", job.ExecutionID, r)
			p.markExecutionFailed(job.ExecutionID, job.UserID, fmt.Sprintf("Erro interno do sistema (panic): %v", r))
		}
	}()

	if p.db == nil || p.engine == nil {
		log.Printf("Worker: DB ou Engine indisponível para processar job %s", job.ExecutionID)
		return
	}

	ctx := context.Background()
	if job.TraceContext != nil {
		carrier := propagation.MapCarrier(job.TraceContext)
		ctx = otel.GetTextMapPropagator().Extract(ctx, carrier)
	}

	tracer := otel.Tracer("autoyetu")
	ctx, span := tracer.Start(ctx, "WorkerPool.processJob", trace.WithAttributes(
		attribute.String("execution_id", job.ExecutionID),
		attribute.String("workflow_id", job.WorkflowID),
	))
	defer span.End()

	// CORREÇÃO CRÍTICA: Sempre verificar se a execução já terminou.
	// Isso previne que jobs re-enfileirados pelo Redis (após crash ou falha de ACK)
	// sejam executados novamente e sobrescrevam o status final no banco de dados.
	var exec model.Execution
	if err := p.db.WithContext(ctx).First(&exec, "id = ?", job.ExecutionID).Error; err == nil {
		if exec.Status == "SUCCESS" || exec.Status == "FAILED" || exec.Status == "CANCELLED" {
			log.Printf("Worker: Job %s já está no estado terminal %s. Ignorando processamento.", job.ExecutionID, exec.Status)
			return
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("Worker: Erro ao verificar status da execução %s: %v", job.ExecutionID, err)
	}

	version := job.Version
	if version == 0 {
		var workflow model.Workflow
		if err := p.db.First(&workflow, "id = ?", job.WorkflowID).Error; err != nil {
			errMsg := "Workflow não encontrado"
			p.markExecutionFailed(job.ExecutionID, job.UserID, errMsg)
			return
		}
		version = workflow.ActiveVersion
		if version == 0 {
			version = workflow.DraftVersion
		}
	}

	var snapshotBytes []byte
	var snapshot model.WorkflowSnapshot

	redisKey := fmt.Sprintf("wf:snapshot:%s:%d", job.WorkflowID, version)
	if redis.Client != nil {
		pipe := redis.Client.Pipeline()
		pipe.ZAdd(ctx, "workflow:processing:times", goredis.Z{
			Score:  float64(time.Now().Unix()),
			Member: job.ExecutionID,
		})
		getCmd := pipe.Get(ctx, redisKey)

		_, _ = pipe.Exec(ctx)

		if getCmd.Err() == nil && len(getCmd.Val()) > 0 {
			snapshotBytes = []byte(getCmd.Val())
			json.Unmarshal(snapshotBytes, &snapshot)
		}
	}

	if len(snapshot.Nodes) == 0 {
		var wv model.WorkflowVersion
		if err := p.db.Where("workflow_id = ? AND version = ?", job.WorkflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
			errMsg := "Versão do workflow não encontrada"
			p.markExecutionFailed(job.ExecutionID, job.UserID, errMsg)
			return
		}
		snapshotBytes = wv.Snapshot
		json.Unmarshal(snapshotBytes, &snapshot)

		if redis.Client != nil {
			redis.Client.Set(ctx, redisKey, snapshotBytes, 1*time.Hour)
		}
	}

	var nodes []NodeData
	for _, n := range snapshot.Nodes {
		nodes = append(nodes, NodeData{ID: n.ID, Type: n.Type, Data: map[string]any(n.Data)})
	}

	var conns []ConnectionData
	for _, c := range snapshot.Connections {
		fp := c.FromOutput
		if fp == "" {
			fp = "main"
		}
		tp := c.ToInput
		if tp == "" {
			tp = "main"
		}
		conns = append(conns, ConnectionData{FromNodeID: c.FromNodeID, FromPort: fp, ToNodeID: c.ToNodeID, ToPort: tp})
	}

	var execOptions ExecutionOptions
	if len(job.ExecOptions) > 0 {
		_ = json.Unmarshal(job.ExecOptions, &execOptions)
	}
	execOptions.IsFreshJob = job.IsFreshJob
	execOptions.Version = version

	wsID := job.WorkspaceID
	if wsID == "" {
		var wf model.Workflow
		p.db.Select("workspace_id").First(&wf, "id = ?", job.WorkflowID)
		wsID = wf.WorkspaceID
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	_, err := p.engine.ExecuteWithOptions(
		ctx, job.WorkflowID, job.ExecutionID, nodes, conns,
		job.UserID, wsID, p.wsHub, job.InitialContext,
		execOptions,
	)

	// CORREÇÃO CRÍTICA: Se o Engine retornar um erro logo de cara (ex: Ciclo detectado,
	// Target node não encontrado, ou "já está a ser processada" por causa de Lock),
	// nós garantimos que a execução é marcada como FAILED no banco de dados.
	if err != nil {
		errMsg := err.Error()
		if !strings.Contains(errMsg, "já está a ser processada") {
			p.markExecutionFailed(job.ExecutionID, job.UserID, errMsg)
		} else {
			// Se já está sendo processada por outro worker, apenas logamos e não fazemos nada.
			log.Printf("Worker: Execução %s já está a ser processada por outro worker. Ignorando.", job.ExecutionID)
		}
	} else {
		// Se não houve erro, verificamos se é um teste para notificar o frontend via WebSocket
		if p.wsHub != nil && execOptions.IsTest {
			var currentExec model.Execution
			if p.db.First(&currentExec, "id = ?", job.ExecutionID).Error == nil {
				if currentExec.Status == "WAITING" || currentExec.Status == "PAUSED" {
					return
				}
			}
			p.wsHub.BroadcastToUser(job.UserID, realtime.Event{Type: "execution-completed", ExecutionID: job.ExecutionID, Status: "success"})
		}
	}
}

// markExecutionFailed é um helper para garantir que o banco de dados seja atualizado
// e o usuário seja notificado caso o job falhe antes mesmo do Engine começar a processar os nodes.
func (p *WorkerPool) markExecutionFailed(execID string, userID uint, errMsg string) {
	if p.db == nil || execID == "" {
		return
	}
	now := time.Now()
	p.db.Model(&model.Execution{}).Where("id = ?", execID).Updates(map[string]any{
		"status":       "FAILED",
		"error":        errMsg,
		"completed_at": &now,
		"updated_at":   now,
	})

	if p.wsHub != nil {
		p.wsHub.BroadcastToUser(userID, realtime.Event{
			Type:        "execution-completed",
			ExecutionID: execID,
			Status:      "failed",
			Message:     errMsg,
		})
	}
}
```

---

## `backend/internal/orchestrator/recovery.go`

```go
package orchestrator

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"gorm.io/gorm"
)

type RecoveryAgent struct {
	db       *gorm.DB
	engine   *Engine
	pool     *WorkerPool
	wsHub    *realtime.Hub
	interval time.Duration
	stopped  bool
}

func NewRecoveryAgent(db *gorm.DB, engine *Engine, pool *WorkerPool, wsHub *realtime.Hub) *RecoveryAgent {
	return &RecoveryAgent{
		db:       db,
		engine:   engine,
		pool:     pool,
		wsHub:    wsHub,
		interval: 30 * time.Second,
	}
}

func (r *RecoveryAgent) Start() {
	go func() {
		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()
		log.Println("Recovery agent iniciado")

		for range ticker.C {
			if r.stopped {
				return
			}
			r.RecoverStuckExecutions()
		}
	}()
}

func (r *RecoveryAgent) Stop() {
	r.stopped = true
}

func (r *RecoveryAgent) RecoverStuckExecutions() {
	if r.db == nil {
		return
	}
	threshold := time.Now().Add(-5 * time.Minute)

	var stuckExecutions []model.Execution
	r.db.Where("status = ? AND started_at < ?", "RUNNING", threshold).
		Find(&stuckExecutions)

	if len(stuckExecutions) == 0 {
		return
	}

	log.Printf("Recovery: encontradas %d execuções interrompidas", len(stuckExecutions))

	for _, exec := range stuckExecutions {
		r.recoverExecution(exec)
	}
}

func (r *RecoveryAgent) recoverExecution(exec model.Execution) {
	ctx := context.Background()
	log.Printf("Recovery: a verificar execução presa %s", exec.ID)

	// NOVO: Se existir um lock no Redis para esta execução, significa que o Worker está ativamente a processá-la.
	// O RecoveryAgent não deve mexer nestes casos (ex: Wait Nodes longos, CALL_WORKFLOW, ou grande volume na fila).
	if redis.Client != nil {
		exists, err := redis.Client.Exists(ctx, "lock:"+exec.ID).Result()
		if err == nil && exists > 0 {
			log.Printf("Recovery: execução %s tem lock ativo no Redis. O Worker está a processar. A ignorar.", exec.ID)
			return
		}
	}

	checker := NewIntegrityChecker(r.db)
	ok, reason := checker.CheckExecutionIntegrity(ctx, exec.ID)
	if !ok {
		log.Printf("Recovery: integridade falhou - %s", reason)
		r.markAsFailed(exec.ID, reason)
		return
	}

	if r.pool == nil || r.engine == nil {
		r.markAsFailed(exec.ID, "Worker pool ou engine indisponível")
		return
	}

	// Em vez de carregar o workflow aqui e passar para o callback,
	// simplesmente re-enfileiramos o job. O WorkerPool (agora via Redis)
	// é quem se encarregará de carregar o workflow e chamar o engine.Execute.
	submitted := r.pool.Submit(Job{
		ExecutionID: exec.ID,
		WorkflowID:  exec.WorkflowID,
		UserID:      exec.UserID,
	})

	if submitted {
		log.Printf("Recovery: execução %s re-submetida para a fila Redis", exec.ID)
	} else {
		r.markAsFailed(exec.ID, "Fila Redis cheia ou indisponível durante recuperação")
	}
}

func (r *RecoveryAgent) markAsFailed(execID, reason string) {
	if r.db == nil {
		return
	}
	now := time.Now()
	r.db.Model(&model.Execution{}).Where("id = ?", execID).Updates(map[string]any{
		"status":       "FAILED",
		"error":        reason,
		"completed_at": now,
		"updated_at":   now,
	})
}
```

---

## `backend/internal/orchestrator/retention.go`

```go
package orchestrator

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"
)

// RetentionService é responsável por limpar dados antigos do banco de dados
// para evitar crescimento infinito e degradação de performance.
type RetentionService struct {
	db            *gorm.DB
	interval      time.Duration
	retentionDays int
	stopped       bool
}

// NewRetentionService cria um novo agente de limpeza.
// O intervalo define com que frequência ele roda (ex: a cada 6 horas).
// retentionDays define a idade máxima dos dados (ex: 14 dias).
func NewRetentionService(db *gorm.DB) *RetentionService {
	return &RetentionService{
		db:            db,
		interval:      6 * time.Hour,
		retentionDays: 14, // Mantém logs e IOs por 14 dias
	}
}

func (r *RetentionService) Start() {
	go func() {
		// Executa uma limpeza logo na inicialização
		r.PurgeOldRecords(context.Background())

		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()

		log.Printf("Retention Service iniciado. Limpeza automática agendada para rodar a cada %v (retendo %d dias de histórico).", r.interval, r.retentionDays)

		for range ticker.C {
			if r.stopped {
				return
			}
			r.PurgeOldRecords(context.Background())
		}
	}()
}

func (r *RetentionService) Stop() {
	r.stopped = true
}

func (r *RetentionService) PurgeOldRecords(ctx context.Context) {
	if r.db == nil {
		return
	}

	threshold := time.Now().AddDate(0, 0, -r.retentionDays)
	log.Printf("Retention: Iniciando limpeza para dados anteriores a %s", threshold.Format("2006-01-02 15:04:05"))

	tables := []string{"step_results", "node_io_data", "execution_logs"}

	for _, table := range tables {
		deletedCount := int64(0)
		// Deleta em lotes de 5000 para não estourar o WAL do Postgres nem causar locks longos
		for {
			result := r.db.WithContext(ctx).
				Table(table).
				Where("created_at < ?", threshold).
				Limit(5000).
				Delete(nil)

			if result.Error != nil {
				log.Printf("Retention: Erro ao limpar %s: %v", table, result.Error)
				break
			}

			if result.RowsAffected == 0 {
				break
			}
			deletedCount += result.RowsAffected
		}
		if deletedCount > 0 {
			log.Printf("Retention: %d linhas removidas da tabela %s.", deletedCount, table)
		}
	}
}
```

---

## `backend/internal/orchestrator/retry.go`

```go
package orchestrator

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/realtime"
)

type RetryConfig struct {
	MaxRetries  int
	InitialWait time.Duration
	MaxWait     time.Duration
	Backoff     float64
}

func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:  3,
		InitialWait: 1 * time.Second,
		MaxWait:     30 * time.Second,
		Backoff:     2.0,
	}
}

type RetryableExecutor struct {
	Executor Executor
	Config   RetryConfig
}

func (r *RetryableExecutor) Execute(ctx context.Context, params ExecutorParams) (WorkflowContext, error) {
	var lastErr error

	for attempt := 0; attempt <= r.Config.MaxRetries; attempt++ {
		if attempt > 0 {
			waitTime := r.Config.InitialWait
			for i := 1; i < attempt; i++ {
				waitTime = time.Duration(float64(waitTime) * r.Config.Backoff)
				if waitTime > r.Config.MaxWait {
					waitTime = r.Config.MaxWait
				}
			}

			log.Printf("Retry %d/%d para node %s, esperando %v", attempt, r.Config.MaxRetries, params.NodeID, waitTime)

			if params.SSEHub != nil {
				params.SSEHub.BroadcastToUser(params.UserID, realtime.Event{
					Type:    "node-retry",
					NodeID:  params.NodeID,
					Step:    fmt.Sprintf("retry_%d", attempt),
					Retry:   attempt,
					Message: fmt.Sprintf("Tentativa %d de %d", attempt, r.Config.MaxRetries),
				})
			}

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(waitTime):
			}
		}

		result, err := r.Executor(ctx, params)
		if err == nil {
			return result, nil
		}

		lastErr = err
		log.Printf("Node %s falhou (tentativa %d/%d): %v", params.NodeID, attempt+1, r.Config.MaxRetries+1, err)
	}

	return nil, fmt.Errorf("falha após %d tentativas: %w", r.Config.MaxRetries+1, lastErr)
}
```

---

## `backend/internal/orchestrator/sandbox/engine.go`

```go
package sandbox

import (
	"context"
	"errors"
	"time"
)

// Erros padronizados
var (
	ErrTimeout        = errors.New("code execution timed out")
	ErrMemoryExceeded = errors.New("memory limit exceeded")
	ErrOutputTooLarge = errors.New("code output exceeds maximum size")
	ErrTooManyItems   = errors.New("code output exceeds maximum item count")
	ErrInvalidReturn  = errors.New("code must return an array or a single object")
	ErrCodeTooLarge   = errors.New("code exceeds maximum size")
	ErrInputTooLarge  = errors.New("input exceeds maximum size")
)

// HTTPRequestFunc é a assinatura da função que o Sandbox vai chamar
// quando o utilizador usar o $http.request() no JavaScript.
// O `config` contém o URL, método, headers, credentialId, etc.
// O `context` contém o contexto atual do workflow.
type HTTPRequestFunc func(ctx context.Context, config map[string]any, context map[string]any) (map[string]any, error)

// ExecOptions define os parâmetros de uma execução.
type ExecOptions struct {
	Code        string
	Input       []map[string]any
	Context     map[string]any
	WorkflowID  string
	ExecutionID string
	NodeID      string
	UserID      uint
	WorkspaceID string
	Timeout     time.Duration
	MemoryLimit int64

	// Ponteiro para a função HTTP nativa do Autoyetu
	NativeHTTPRequest HTTPRequestFunc
}

// ExecutionResult é o resultado padronizado vindo do sandbox.
type ExecutionResult struct {
	Output []map[string]any
	Logs   []string
}

// SandboxEngine é a interface que o Autoyetu usa para rodar código.
type SandboxEngine interface {
	Execute(ctx context.Context, opts ExecOptions) (ExecutionResult, error)
	Close()
	Stats() map[string]int
}

// QuickJSEngine é a implementação da interface SandboxEngine usando buke/quickjs-go.
type QuickJSEngine struct {
	pool *quickjsPool
}

// NewQuickJSEngine cria uma nova instância do motor QuickJS.
// Retorna a interface SandboxEngine para desacoplar o resto do sistema.
func NewQuickJSEngine(cfg PoolConfig) SandboxEngine {
	return &QuickJSEngine{
		pool: newQuickJSPool(cfg),
	}
}

func (e *QuickJSEngine) Execute(ctx context.Context, opts ExecOptions) (ExecutionResult, error) {
	return e.pool.Execute(ctx, opts)
}

func (e *QuickJSEngine) Close() {
	e.pool.Close()
}

func (e *QuickJSEngine) Stats() map[string]int {
	return e.pool.Stats()
}
```

---

## `backend/internal/orchestrator/sandbox/quickjs_pool.go`

```go
package sandbox

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrPoolExhausted = errors.New("sandbox pool exhausted: timeout acquiring VM worker")

// PoolConfig configura o comportamento do pool de runtimes.
type PoolConfig struct {
	Workers        int
	AcquireTimeout time.Duration
	MaxUsesPerVM   int
	QueueSize      int
}

// DefaultPoolConfig retorna configurações seguras e performáticas.
func DefaultPoolConfig(workers int) PoolConfig {
	if workers <= 0 {
		workers = 8
	}
	return PoolConfig{
		Workers:        workers,
		AcquireTimeout: 30 * time.Second,
		MaxUsesPerVM:   50,
		QueueSize:      16,
	}
}

// quickjsPool mantém o conjunto de runtimes QuickJS isolados.
type quickjsPool struct {
	cfg     PoolConfig
	workers chan *quickjsWorker
	wg      sync.WaitGroup
	mu      sync.Mutex
	closed  bool
}

// newQuickJSPool pré-aquece o pool de runtimes.
func newQuickJSPool(cfg PoolConfig) *quickjsPool {
	if cfg.Workers <= 0 {
		cfg = DefaultPoolConfig(8) // Passa 8 como fallback padrão
	}
	p := &quickjsPool{
		cfg:     cfg,
		workers: make(chan *quickjsWorker, cfg.Workers),
	}

	for i := 0; i < cfg.Workers; i++ {
		w, err := newQuickJSWorker(i, cfg.MaxUsesPerVM, cfg.QueueSize)
		if err != nil {
			continue // Pool degradado
		}
		p.workers <- w
		p.wg.Add(1)
		go w.run(&p.wg)
	}

	return p
}

// Execute roda código no sandbox de forma segura.
func (p *quickjsPool) Execute(ctx context.Context, opts ExecOptions) (ExecutionResult, error) {
	select {
	case w := <-p.workers:
		// Em vez de chamar w.execute() diretamente (o que correria na goroutine do Pool),
		// enviamos o trabalho pelo canal para a goroutine dona do worker processar.
		resultChan := make(chan jobResponse, 1)

		w.jobs <- jobRequest{
			opts:   opts,
			ctx:    ctx,
			result: resultChan,
		}

		// Aguardamos a resposta do worker
		res := <-resultChan

		// Lida com a reciclagem ou devolução ao pool
		if w.ShouldBeRecycled() {
			p.replaceWorker(w)
		} else {
			p.workers <- w
		}

		return res.result, res.err

	case <-time.After(p.cfg.AcquireTimeout):
		return ExecutionResult{}, ErrPoolExhausted

	case <-ctx.Done():
		return ExecutionResult{}, ctx.Err()
	}
}

// replaceWorker destrói o worker antigo e cria um novo no lugar.
func (p *quickjsPool) replaceWorker(old *quickjsWorker) {
	old.shutdown()

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	w, err := newQuickJSWorker(old.id, p.cfg.MaxUsesPerVM, p.cfg.QueueSize)
	if err != nil {
		return // Pool degradado temporariamente
	}
	p.workers <- w
	p.wg.Add(1)
	go w.run(&p.wg)
}

// Close encerra todos os runtimes graciosamente.
func (p *quickjsPool) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.mu.Unlock()

	close(p.workers)
	for w := range p.workers {
		w.shutdown()
	}
	p.wg.Wait()
}

// Stats retorna métricas operacionais para monitoramento.
func (p *quickjsPool) Stats() map[string]int {
	return map[string]int{
		"workers_total": p.cfg.Workers,
		"workers_free":  len(p.workers),
	}
}
```

---

## `backend/internal/orchestrator/sandbox/quickjs_worker.go`

```go
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	json "github.com/goccy/go-json"

	"github.com/buke/quickjs-go"
)

const (
	DefaultMemoryLimit  = 256 * 1024 * 1024 // Aumentado para 256MB era 128
	DefaultMaxStackSize = 64 * 1024 * 1024  // Aumentado para 64MB era 8 (resolve o RangeError)
	DefaultTimeout      = 10 * time.Second
	MaxOutputItems      = 5000
	MaxOutputBytes      = 10 * 1024 * 1024
	MaxInputBytes       = 10 * 1024 * 1024
	MaxCodeBytes        = 256 * 1024
)

type quickjsWorker struct {
	id      int
	jobs    chan jobRequest
	uses    int32
	maxUses int
	closed  int32
	mu      sync.Mutex

	currentHTTPFunc HTTPRequestFunc
	currentContext  map[string]any
	currentCtx      context.Context // NOVIDADE: Guardar o contexto do job atual
}

type jobRequest struct {
	opts   ExecOptions
	ctx    context.Context
	result chan jobResponse
}

type jobResponse struct {
	result ExecutionResult
	err    error
}

func newQuickJSWorker(id, maxUses, queueSize int) (*quickjsWorker, error) {
	w := &quickjsWorker{
		id:      id,
		jobs:    make(chan jobRequest, queueSize),
		maxUses: maxUses,
	}
	return w, nil
}

func (w *quickjsWorker) run(wg *sync.WaitGroup) {
	defer wg.Done()

	rt := quickjs.NewRuntime()
	if rt == nil {
		return
	}
	defer rt.Close()

	rt.SetMemoryLimit(uint64(DefaultMemoryLimit))
	rt.SetMaxStackSize(uint64(DefaultMaxStackSize))

	ctx := rt.NewContext()
	if ctx == nil {
		rt.Close()
		return
	}
	defer ctx.Close()

	// Registra a função HTTP Bridge
	httpFn := ctx.NewFunction(func(qctx *quickjs.Context, this *quickjs.Value, args []*quickjs.Value) *quickjs.Value {
		if w.currentHTTPFunc == nil {
			return qctx.NewString(`{"error":"HTTP engine not available in this context"}`)
		}
		if len(args) < 1 {
			return qctx.NewString(`{"error":"missing config JSON"}`)
		}

		var httpConfig map[string]any
		if err := json.Unmarshal([]byte(args[0].ToString()), &httpConfig); err != nil {
			return qctx.NewString(fmt.Sprintf(`{"error":"invalid config: %s"}`, err.Error()))
		}

		// CORREÇÃO: Usar w.currentCtx para permitir cancelamento se o workflow for abortado
		res, err := w.currentHTTPFunc(w.currentCtx, httpConfig, w.currentContext)
		if err != nil {
			return qctx.NewString(fmt.Sprintf(`{"error":"HTTP call failed: %s"}`, err.Error()))
		}

		out, _ := json.Marshal(res)
		return qctx.NewString(string(out))
	})

	if httpFn != nil {
		globals := ctx.Globals()
		if globals != nil {
			globals.Set("__goHTTPRequest", httpFn)
			globals.Free()
		}
	}

	for job := range w.jobs {
		select {
		case <-job.ctx.Done():
			job.result <- jobResponse{err: job.ctx.Err()}
			continue
		default:
		}

		res, err := w.execute(ctx, rt, job.ctx, job.opts)
		job.result <- jobResponse{result: res, err: err}
	}
}

func (w *quickjsWorker) shutdown() {
	if !atomic.CompareAndSwapInt32(&w.closed, 0, 1) {
		return
	}
	close(w.jobs)
}

func (w *quickjsWorker) ShouldBeRecycled() bool {
	return atomic.LoadInt32(&w.uses) >= int32(w.maxUses) ||
		atomic.LoadInt32(&w.closed) == 1
}

func (w *quickjsWorker) execute(ctx *quickjs.Context, rt *quickjs.Runtime, jobCtx context.Context, opts ExecOptions) (ExecutionResult, error) {
	atomic.AddInt32(&w.uses, 1)

	if atomic.LoadInt32(&w.closed) == 1 {
		return ExecutionResult{}, errors.New("worker closed")
	}

	if len(opts.Code) > MaxCodeBytes {
		return ExecutionResult{}, ErrCodeTooLarge
	}
	inputBytes, _ := json.Marshal(opts.Input)
	if len(inputBytes) > MaxInputBytes {
		return ExecutionResult{}, ErrInputTooLarge
	}

	w.mu.Lock()
	w.currentHTTPFunc = opts.NativeHTTPRequest
	w.currentContext = opts.Context
	w.currentCtx = jobCtx // NOVIDADE: Guardar o contexto
	w.mu.Unlock()

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	rt.SetExecuteTimeout(uint64(timeout.Seconds()))

	memLimit := opts.MemoryLimit
	if memLimit <= 0 {
		memLimit = DefaultMemoryLimit
	}
	rt.SetMemoryLimit(uint64(memLimit))

	var logs []string
	var output []map[string]any
	var execErr error

	func() {
		defer func() {
			if r := recover(); r != nil {
				atomic.StoreInt32(&w.closed, 1)
				execErr = fmt.Errorf("sandbox panic (runtime recycled): %v", r)
			}
			w.mu.Lock()
			w.currentHTTPFunc = nil
			w.currentContext = nil
			w.currentCtx = nil // Limpar o contexto
			w.mu.Unlock()
		}()

		contextBytes, _ := json.Marshal(opts.Context)
		wrapper := buildJSWrapper(opts.Code, string(inputBytes), string(contextBytes), opts)

		// CORREÇÃO: EvalAwait(true) diz ao QuickJS para aguardar Promises (async/await)
		val := ctx.Eval(wrapper, quickjs.EvalAwait(true))
		if val == nil {
			execErr = fmt.Errorf("quickjs eval returned nil pointer (context might be closed)")
			return
		}
		defer val.Free()

		if val.IsException() || ctx.HasException() {
			err := ctx.Exception()
			if err != nil {
				execErr = fmt.Errorf("javascript error: %w", err)
			} else {
				execErr = errors.New("javascript error: unknown exception")
			}
			return
		}

		if !val.IsString() {
			execErr = ErrInvalidReturn
			return
		}

		jsonStr := val.ToString()
		if len(jsonStr) > MaxOutputBytes {
			execErr = ErrOutputTooLarge
			return
		}

		var parsed struct {
			Output []map[string]any `json:"output"`
			Logs   []string         `json:"logs"`
			Error  string           `json:"error"`
		}
		if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
			execErr = fmt.Errorf("failed to parse sandbox output: %w (json was: %s)", err, jsonStr)
			return
		}

		if parsed.Error != "" {
			execErr = fmt.Errorf("sandboxed code error: %s", parsed.Error)
			logs = parsed.Logs
			return
		}

		if len(parsed.Output) > MaxOutputItems {
			execErr = ErrTooManyItems
			logs = parsed.Logs
			return
		}

		logs = parsed.Logs
		output = parsed.Output
	}()

	if execErr != nil {
		return ExecutionResult{Logs: logs}, execErr
	}

	return ExecutionResult{
		Output: output,
		Logs:   logs,
	}, nil
}
```

---

## `backend/internal/orchestrator/sandbox/wrapper.go`

```go
package sandbox

import (
	"strconv"
	"strings"
)

// buildJSWrapper cria o código JS que envolve o código do usuário.
func buildJSWrapper(userCode, inputJSON, contextJSON string, opts ExecOptions) string {
	// 1. Escapa as strings JSON para podermos embutir com segurança no JS
	escapedInputJSON := jsEscape(inputJSON)
	escapedContextJSON := jsEscape(contextJSON)

	// 2. Bloqueio básico de palavras perigosas (defesa em profundidade)
	blockList := []string{
		"import(",
		"require(",
		"process.",
		"globalThis.__",
	}
	for _, b := range blockList {
		if strings.Contains(userCode, b) {
			userCode = strings.ReplaceAll(userCode, b, "/*blocked:"+b+"*/")
		}
	}

	// 3. Escapa o código do usuário para ser injetado como string no new Function()
	escapedUserCode := jsEscape(userCode)

	// Calcula o tempo limite em milissegundos para injetar no JS
	timeoutMs := int(opts.Timeout.Milliseconds())

	// 4. Constrói o wrapper (Agora como async function para suportar await)
	return `(async function() {
        "use strict";
        
        // Envolve tudo num try/catch gigante para garantir que devolvemos sempre um JSON válido ao Go
        try {
            // ─── 1. Hidrata dados de entrada (via JSON para isolamento de protótipo) ───
            var __input = JSON.parse("` + escapedInputJSON + `");
            var __context = JSON.parse("` + escapedContextJSON + `");
            var __logs = [];
            var __error = null;

            // ─── 2. Captura de console.log ───
            var console = {
                log:   function() { __logs.push(__formatArgs(arguments)); },
                info:  function() { __logs.push(__formatArgs(arguments)); },
                warn:  function() { __logs.push("[WARN] " + __formatArgs(arguments)); },
                error: function() { __logs.push("[ERROR] " + __formatArgs(arguments)); }
            };
            function __formatArgs(args) {
                var parts = [];
                for (var i = 0; i < args.length; i++) {
                    try {
                        var a = args[i];
                        parts.push(typeof a === "object" ? JSON.stringify(a) : String(a));
                    } catch(e) { parts.push("[unserializable]"); }
                }
                return parts.join(" ");
            }

            // ─── 3. API $input (estilo n8n) ───
            var $input = {
                all:    function() { return __input; },
                first:  function() { return __input.length > 0 ? __input[0] : null; },
                last:   function() { return __input.length > 0 ? __input[__input.length-1] : null; },
                item:   __input.length > 0 ? __input[0] : null,
                length: __input.length
            };

            // ─── 4. Variáveis de Contexto ───
            var $context  = __context;
            var $node     = __context;
            var $workflow = { id: "` + opts.WorkflowID + `" };
            var $execution = { id: "` + opts.ExecutionID + `" };

            // ─── 5. API $http (Chama o node HTTP nativo do Autoyetu) ───
            var $http = {
                request: function(config) {
                    var reqJSON = JSON.stringify(config);
                    var raw = __goHTTPRequest(reqJSON);
                    if (!raw) {
                        throw new Error("HTTP request failed: no response from engine");
                    }
                    var resp = JSON.parse(raw);
                    if (resp.error) {
                        throw new Error("HTTP Engine Error: " + resp.error);
                    }
                    return resp;
                }
            };

            // ─── 6. Helpers ───
            var $now = function() { return new Date().toISOString(); };
            var $uuid = function() {
                return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
                    var r = Math.random() * 16 | 0, v = c === 'x' ? r : (r & 0x3 | 0x8);
                    return v.toString(16);
                });
            };

            // ─── 7. Executa o código do usuário isolado ───
            var __result;
            var __executionTimeoutMs = ` + strconv.Itoa(timeoutMs) + `;
            var __injectedKeys = [];
            
            try {
                // Injeta variáveis de contexto no scope global sem inflar os argumentos da função
                if (__context && typeof __context === "object") {
                    for (var __k in __context) {
                        if (Object.prototype.hasOwnProperty.call(__context, __k) && /^[a-zA-Z_$][a-zA-Z0-9_$]*$/.test(__k)) {
                            try {
                                globalThis[__k] = __context[__k];
                                __injectedKeys.push(__k);
                            } catch(__e) {}
                        }
                    }
                }

                var __paramNames = ["$input", "$context", "$node", "$workflow", "$execution", "console", "$http", "$now", "$uuid"];
                var __paramValues = [$input, $context, $node, $workflow, $execution, console, $http, $now, $uuid];

                var AsyncFunction = Object.getPrototypeOf(async function(){}).constructor;
                var userFn = AsyncFunction.apply(null, __paramNames.concat(["` + escapedUserCode + `"]));
                
                var __timeoutPromise = new Promise(function(resolve, reject) {
                    setTimeout(function() {
                        reject(new Error("Code execution timed out after " + __executionTimeoutMs + "ms (Promise hang detected)"));
                    }, __executionTimeoutMs);
                });

                __result = await Promise.race([
                    userFn.apply(null, __paramValues),
                    __timeoutPromise
                ]);
            } catch(e) {
                __error = (e && e.message) ? e.message : String(e);
                __result = null;
            } finally {
                for (var __i = 0; __i < __injectedKeys.length; __i++) {
                    try {
                        delete globalThis[__injectedKeys[__i]];
                    } catch(__e) {}
                }
            }

            // ─── 8. Normaliza o resultado ───
            var output;
            if (__error) {
                output = [];
            } else if (Array.isArray(__result)) {
                output = __result.map(function(item) {
                    if (item && typeof item === "object" && item.json && typeof item.json === "object") {
                        return item.json; // Suporte ao formato { json: {...} } do n8n
                    }
                    return item;
                });
            } else if (__result && typeof __result === "object") {
                output = [__result];
            } else if (__result === null || __result === undefined) {
                output = []; // Sem return = passa input adiante (tratado no Go)
            } else {
                // Primitivos (string, number, bool) são envelopados
                output = [{ result: __result }];
            }

            // ─── 9. Retorna tudo como uma string JSON ───
            return JSON.stringify({ output: output, logs: __logs, error: __error });
            
        } catch(globalErr) {
            // Se algo catastrófico acontecer no wrapper, apanhamos e devolvemos um erro estruturado
            return JSON.stringify({ 
                output: [], 
                logs: [], 
                error: "Sandbox Wrapper Crash: " + (globalErr && globalErr.message ? globalErr.message : String(globalErr)) 
            });
        }
    })();`
}

// jsEscape escapa uma string para ser embutida em string JS com aspas duplas.
func jsEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}
```

---

## `backend/internal/orchestrator/state_machine.go`

```go
package orchestrator

import (
	"fmt"
	"time"
)

type ExecutionStatus string

const (
	StatusQueued    ExecutionStatus = "QUEUED"
	StatusRunning   ExecutionStatus = "RUNNING"
	StatusPaused    ExecutionStatus = "PAUSED"
	StatusRetrying  ExecutionStatus = "RETRYING"
	StatusSuccess   ExecutionStatus = "SUCCESS"
	StatusFailed    ExecutionStatus = "FAILED"
	StatusCancelled ExecutionStatus = "CANCELLED"
)

var validTransitions = map[ExecutionStatus][]ExecutionStatus{
	StatusQueued:   {StatusRunning, StatusCancelled},
	StatusRunning:  {StatusSuccess, StatusFailed, StatusRetrying, StatusCancelled, StatusPaused},
	StatusPaused:   {StatusRunning, StatusCancelled},
	StatusRetrying: {StatusRunning, StatusFailed, StatusCancelled},
}

func (s ExecutionStatus) IsTerminal() bool {
	return s == StatusSuccess || s == StatusFailed || s == StatusCancelled
}

func (s ExecutionStatus) CanTransitionTo(next ExecutionStatus) bool {
	allowed, ok := validTransitions[s]
	if !ok {
		return false
	}
	for _, valid := range allowed {
		if valid == next {
			return true
		}
	}
	return false
}

type StateMachine struct {
	ExecutionID string
	Status      ExecutionStatus
	RetryCount  int
	MaxRetries  int
	LastError   string
	StartedAt   *time.Time
	UpdatedAt   time.Time
}

func NewStateMachine(executionID string, maxRetries int) *StateMachine {
	now := time.Now()
	return &StateMachine{
		ExecutionID: executionID,
		Status:      StatusQueued,
		MaxRetries:  maxRetries,
		StartedAt:   nil,
		UpdatedAt:   now,
	}
}

func (sm *StateMachine) Transition(next ExecutionStatus, errMsg string) error {
	if !sm.Status.CanTransitionTo(next) {
		return fmt.Errorf("transição inválida: %s -> %s", sm.Status, next)
	}

	now := time.Now()
	sm.Status = next
	sm.UpdatedAt = now

	if next == StatusRunning && sm.StartedAt == nil {
		sm.StartedAt = &now
	}

	if errMsg != "" {
		sm.LastError = errMsg
	}

	if next == StatusRetrying {
		sm.RetryCount++
	}

	return nil
}

func (sm *StateMachine) ShouldRetry() bool {
	return sm.Status == StatusRetrying && sm.RetryCount < sm.MaxRetries
}

func (sm *StateMachine) ToFailed(errMsg string) {
	sm.Status = StatusFailed
	sm.LastError = errMsg
	sm.UpdatedAt = time.Now()
}

func (sm *StateMachine) ToSuccess() {
	sm.Status = StatusSuccess
	sm.UpdatedAt = time.Now()
}

func (sm *StateMachine) ToCancelled() {
	sm.Status = StatusCancelled
	sm.UpdatedAt = time.Now()
}
```

---

## `backend/internal/orchestrator/topo_sort.go`

```go
package orchestrator

import (
	"errors"
	"strings"
)

var ErrCycleDetected = errors.New("ciclo detectado no workflow")

type NodeData struct {
    ID   string         `json:"id"`
    Type string         `json:"type"`
    Data map[string]any `json:"data"`
}

type ConnectionData struct {
    FromNodeID string `json:"from_node_id"`
    FromPort   string `json:"from_port"`   // e.g. "main", "true", "false", "case_0"
    ToNodeID   string `json:"to_node_id"`
    ToPort     string `json:"to_port"`     // e.g. "main"
}

// isTriggerNode retorna true se o tipo do node é um trigger.
func isTriggerNode(nodeType string) bool {
    if strings.HasSuffix(nodeType, "_TRIGGER") || strings.Contains(nodeType, "TRIGGER") {
        return true
    }
    switch nodeType {
    case "MANUAL_TRIGGER", "GOOGLE_FORM_TRIGGER", "STRIPE_TRIGGER",
        "SCHEDULE_TRIGGER", "WEBHOOK_TRIGGER", "EMAIL_TRIGGER",
        "POLLING_TRIGGER", "CRON_TRIGGER":
        return true
    }
    return false
}

// filterReachableNodes mantém apenas os nodes alcançáveis a partir de nodes trigger.
// Dois nodes conectados entre si mas desconectados de qualquer trigger
// são tratados como órfãos e ignorados.
func filterReachableNodes(nodes []NodeData, connections []ConnectionData) []NodeData {
    if len(nodes) == 0 || len(connections) == 0 {
        return nodes
    }

    adjacency := make(map[string][]string)
    inDegree := make(map[string]int)
    nodeSet := make(map[string]bool)

    for _, node := range nodes {
        nodeSet[node.ID] = true
        inDegree[node.ID] = 0
    }

    for _, conn := range connections {
        if nodeSet[conn.FromNodeID] && nodeSet[conn.ToNodeID] {
            adjacency[conn.FromNodeID] = append(adjacency[conn.FromNodeID], conn.ToNodeID)
            inDegree[conn.ToNodeID]++
        }
    }

    // BFS a partir apenas de nodes trigger
    visited := make(map[string]bool)
    var queue []string
    for _, node := range nodes {
        if isTriggerNode(node.Type) {
            queue = append(queue, node.ID)
        }
    }

    for len(queue) > 0 {
        current := queue[0]
        queue = queue[1:]
        if visited[current] {
            continue
        }
        visited[current] = true
        for _, neighbor := range adjacency[current] {
            if !visited[neighbor] {
                queue = append(queue, neighbor)
            }
        }
    }

    var filtered []NodeData
    for _, node := range nodes {
        if visited[node.ID] {
            filtered = append(filtered, node)
        }
    }
    return filtered
}

// TopologicalSort ordena nodes baseado nas connections.
// Nodes órfãos (sem conexões) são ignorados silenciosamente.
// Ciclos envolvendo nodes de LOOP são permitidos (back-edges para LOOP são ignorados na validação).
func TopologicalSort(nodes []NodeData, connections []ConnectionData) ([]NodeData, error) {
    if len(nodes) == 0 {
        return nil, nil
    }

    nodes = filterReachableNodes(nodes, connections)
    if len(nodes) == 0 {
        return nil, nil
    }

    adjacency := make(map[string][]string)
    inDegree := make(map[string]int)
    nodeTypes := make(map[string]string)

    for _, node := range nodes {
        adjacency[node.ID] = []string{}
        inDegree[node.ID] = 0
        nodeTypes[node.ID] = node.Type
    }

    for _, conn := range connections {
        if _, ok := adjacency[conn.FromNodeID]; ok {
            if _, ok2 := adjacency[conn.ToNodeID]; ok2 {
                // Ignora arestas que apontam de volta para um node de LOOP.
                // Isto permite ciclos controlados (loops) passarem na validação
                // topológica, enquanto ainda deteta ciclos acidentais.
                if nodeTypes[conn.ToNodeID] != "LOOP" {
                    adjacency[conn.FromNodeID] = append(adjacency[conn.FromNodeID], conn.ToNodeID)
                    inDegree[conn.ToNodeID]++
                }
            }
        }
    }

    var queue []string
    for _, node := range nodes {
        if inDegree[node.ID] == 0 {
            queue = append(queue, node.ID)
        }
    }

    nodeMap := make(map[string]NodeData)
    for _, node := range nodes {
        nodeMap[node.ID] = node
    }

    var sorted []NodeData
    for len(queue) > 0 {
        current := queue[0]
        queue = queue[1:]
        sorted = append(sorted, nodeMap[current])

        for _, neighbor := range adjacency[current] {
            inDegree[neighbor]--
            if inDegree[neighbor] == 0 {
                queue = append(queue, neighbor)
            }
        }
    }

    if len(sorted) != len(nodes) {
        return nil, ErrCycleDetected
    }

    return sorted, nil
}
```

---

## `backend/internal/realtime/websocket.go`

```go
package realtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"sync"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Event struct {
	Type        string `json:"type"`
	ExecutionID string `json:"executionId,omitempty"`
	NodeID      string `json:"nodeId,omitempty"`
	Status      string `json:"status,omitempty"`
	Step        string `json:"step,omitempty"`
	Retry       int    `json:"retry,omitempty"`
	Message     string `json:"message,omitempty"`
	Output      any    `json:"output,omitempty"`
	Data        any    `json:"data,omitempty"`
}

// Estrutura usada para enviar mensagens via Redis entre processos
type WsRedisPayload struct {
	UserID uint            `json:"user_id"`
	Data   json.RawMessage `json:"data"`
}

type Client struct {
	ID     string
	UserID uint
	Conn   *websocket.Conn
	Send   chan []byte
}

type Hub struct {
	clients     map[*Client]bool
	userClients map[uint]map[*Client]bool
	broadcast   chan []byte
	register    chan *Client
	unregister  chan *Client
	mu          sync.RWMutex
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 30 * time.Second
	maxMessageSize = 512
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func NewHub() *Hub {
	return &Hub{
		clients:     make(map[*Client]bool),
		userClients: make(map[uint]map[*Client]bool), // NOVO
		broadcast:   make(chan []byte, 256),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
	}
}

func (h *Hub) Run() {
	// Inicia um assinante Redis para receber eventos de outros processos (ex: Workers)
	if redis.Client != nil {
		go h.subscribeRedis()
	}

	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			// Adiciona ao índice de usuário
			if h.userClients[client.UserID] == nil {
				h.userClients[client.UserID] = make(map[*Client]bool)
			}
			h.userClients[client.UserID][client] = true
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				// Remove do índice de usuário
				if clients, ok := h.userClients[client.UserID]; ok {
					delete(clients, client)
					if len(clients) == 0 {
						delete(h.userClients, client.UserID)
					}
				}
				close(client.Send)
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			h.localBroadcast(message)
		}
	}
}

// subscribeRedis lê eventos publicados pelos Workers e envia para os clientes WebSocket locais
func (h *Hub) subscribeRedis() {
	pubsub := redis.Client.Subscribe(context.Background(), "ws:events")
	defer pubsub.Close()

	for {
		msg, err := pubsub.ReceiveMessage(context.Background())
		if err != nil {
			time.Sleep(1 * time.Second)
			continue
		}

		var payload WsRedisPayload
		if json.Unmarshal([]byte(msg.Payload), &payload) == nil {
			if payload.UserID == 0 {
				h.localBroadcast(payload.Data)
			} else {
				h.localBroadcastToUser(payload.UserID, payload.Data)
			}
		}
	}
}

func (h *Hub) localBroadcast(data []byte) {
	h.mu.RLock()
	clients := make([]*Client, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mu.RUnlock()

	for _, client := range clients {
		select {
		case client.Send <- data:
		default:
			log.Printf("⚠️ WebSocket buffer cheio, fechando client %s", client.ID)
			h.unregister <- client
		}
	}
}

func (h *Hub) localBroadcastToUser(userID uint, data []byte) {
	h.mu.RLock()
	var targets []*Client
	if clients, ok := h.userClients[userID]; ok {
		targets = make([]*Client, 0, len(clients))
		for client := range clients {
			targets = append(targets, client)
		}
	} else {
		log.Printf("⚠️ Nenhum cliente WebSocket conectado para o user %d para receber o evento", userID)
	}
	h.mu.RUnlock()

	for _, client := range targets {
		select {
		case client.Send <- data:
		default:
			log.Printf("⚠️ WebSocket buffer cheio para user %d", userID)
		}
	}
}

// Broadcast publica no Redis para todos os processos
func (h *Hub) Broadcast(event Event) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	if redis.Client != nil {
		payload, _ := json.Marshal(WsRedisPayload{UserID: 0, Data: data})
		redis.PublishEvent(context.Background(), "ws:events", payload)
		return
	}
	h.broadcast <- data
}

// BroadcastToUser publica no Redis direcionado a um usuário
func (h *Hub) BroadcastToUser(userID uint, event Event) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	if redis.Client != nil {
		payload, _ := json.Marshal(WsRedisPayload{UserID: userID, Data: data})
		redis.PublishEvent(context.Background(), "ws:events", payload)
		return
	}
	h.localBroadcastToUser(userID, data)
}

// HandleWebSocket faz upgrade HTTP→WebSocket, autentica o token e regista o cliente no Hub.
func (h *Hub) HandleWebSocket(c *gin.Context, jwtSecret string) {
	token := c.Query("token")
	if token == "" {
		if cookie, err := c.Request.Cookie("token"); err == nil {
			token = cookie.Value
		}
	}

	if token == "" {
		c.AbortWithStatusJSON(401, gin.H{"error": "não autenticado"})
		return
	}

	claims, err := jwt.ValidateToken(token, jwtSecret)
	if err != nil {
		c.AbortWithStatusJSON(401, gin.H{"error": "token inválido"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &Client{
		ID:     generateID(),
		UserID: claims.UserID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	// IMPORTANTE: usar o channel register para que o Run() adicione ao userClients também
	h.register <- client

	log.Printf("[WS Hub] Cliente %s registado para user %d", client.ID, client.UserID)

	go h.writePump(client)
	go h.readPump(client)
}

func (h *Hub) writePump(client *Client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		h.unregister <- client
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			_ = client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *Hub) readPump(client *Client) {
	defer func() {
		h.unregister <- client
		client.Conn.Close()
	}()

	client.Conn.SetReadLimit(maxMessageSize)
	_ = client.Conn.SetReadDeadline(time.Now().Add(pongWait))
	client.Conn.SetPongHandler(func(string) error {
		_ = client.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, _, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
```

---

## `backend/internal/redis/client.go`

```go
package redis

import (
    "context"
    "fmt"
    "log"
    "time"

    json "github.com/goccy/go-json"

    "github.com/google/uuid"
    goredis "github.com/redis/go-redis/v9"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/propagation"
)

var Client *goredis.Client

func Init(addr string, poolSize int) error {
    if poolSize <= 0 {
        poolSize = 20
    }
    Client = goredis.NewClient(&goredis.Options{
        Addr:     addr,
        PoolSize: poolSize,
    })

    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()

    if err := Client.Ping(ctx).Err(); err != nil {
        log.Printf("Aviso: Conexão com Redis (%s) falhou: %v. Operações de cache/lock Redis ficarão indisponíveis.", addr, err)
        return err
    }
    log.Printf("Conectado ao Redis com sucesso (%s)", addr)
    return nil
}

type Job struct {
    ExecutionID    string            `json:"execution_id"`
    WorkflowID     string            `json:"workflow_id"`
    UserID         uint              `json:"user_id"`
    WorkspaceID    string            `json:"workspace_id"`
    Version        int               `json:"version,omitempty"`
    InitialContext map[string]any    `json:"initial_context,omitempty"`
    TraceContext   map[string]string `json:"trace_context,omitempty"`
    ExecOptions    json.RawMessage   `json:"exec_options,omitempty"`
    IsFreshJob     bool              `json:"is_fresh_job,omitempty"` // NOVO
}

func EnqueueJob(ctx context.Context, job Job) error {
    if Client == nil {
        return fmt.Errorf("redis não inicializado")
    }

    carrier := propagation.MapCarrier{}
    otel.GetTextMapPropagator().Inject(ctx, carrier)
    job.TraceContext = carrier

    data, _ := json.Marshal(job)
    return Client.RPush(ctx, "workflow:jobs", data).Err()
}

func DequeueJob(ctx context.Context) (*Job, string, error) {
    if Client == nil {
        return nil, "", fmt.Errorf("redis não inicializado")
    }

    result, err := Client.BRPopLPush(ctx, "workflow:jobs", "workflow:processing", 2*time.Second).Result()
    if err == goredis.Nil {
        return nil, "", nil
    }
    if err != nil {
        return nil, "", err
    }

    var job Job
    if err := json.Unmarshal([]byte(result), &job); err != nil {
        return nil, "", err
    }
    return &job, result, nil
}

func AcknowledgeJob(ctx context.Context, executionID, rawJob string) error {
    if Client == nil {
        return fmt.Errorf("redis não inicializado")
    }
    pipe := Client.TxPipeline()
    pipe.LRem(ctx, "workflow:processing", 1, rawJob)
    pipe.ZRem(ctx, "workflow:processing:times", executionID)
    _, err := pipe.Exec(ctx)
    return err
}

func MarkJobProcessing(ctx context.Context, executionID string) error {
    if Client == nil {
        return fmt.Errorf("redis não inicializado")
    }
    return Client.ZAdd(ctx, "workflow:processing:times", goredis.Z{
        Score:  float64(time.Now().Unix()),
        Member: executionID,
    }).Err()
}

func RequeueStaleProcessingJobs(ctx context.Context, maxAge time.Duration) {
    if Client == nil {
        return
    }

    cutoff := time.Now().Add(-maxAge).Unix()

    staleJobs, err := Client.ZRangeByScore(ctx, "workflow:processing:times", &goredis.ZRangeBy{
        Min: "-inf",
        Max: fmt.Sprintf("%d", cutoff),
    }).Result()
    if err != nil || len(staleJobs) == 0 {
        return
    }

    for _, execID := range staleJobs {
        Client.ZRem(ctx, "workflow:processing:times", execID)
        log.Printf("Redis: Job %s estava preso no processamento há mais de %v. Marcado para limpeza.", execID, maxAge)
    }
}

func RequeueStaleJobs(ctx context.Context) {
    if Client == nil {
        return
    }
    for {
        val, err := Client.LPop(ctx, "workflow:processing").Result()
        if err == goredis.Nil {
            break
        }
        if err != nil {
            log.Printf("Erro ao limpar workflow:processing: %v", err)
            break
        }
        Client.RPush(ctx, "workflow:jobs", val)
        log.Printf("Recuperado job preso na lista de processamento: %s", val)
    }
}

func QueueSize(ctx context.Context) int64 {
    if Client == nil {
        return 0
    }
    size, _ := Client.LLen(ctx, "workflow:jobs").Result()
    return size
}

func AcquireLock(ctx context.Context, key string, ttl time.Duration) (string, error) {
    if Client == nil {
        return "", nil
    }
    token := uuid.New().String()
    ok, err := Client.SetNX(ctx, "lock:"+key, token, ttl).Result()
    if err != nil {
        return "", err
    }
    if !ok {
        return "", fmt.Errorf("lock já detido")
    }
    return token, nil
}

func ExtendLock(ctx context.Context, key, token string, ttl time.Duration) bool {
    if Client == nil || token == "" {
        return false
    }
    script := `
    if redis.call("get", KEYS[1]) == ARGV[1] then
        return redis.call("pexpire", KEYS[1], ARGV[2])
    else
        return 0
    end
    `
    res, err := Client.Eval(ctx, script, []string{"lock:" + key}, token, int(ttl.Milliseconds())).Result()
    if err != nil || res == nil {
        return false
    }
    return res.(int64) == 1
}

func ReleaseLock(ctx context.Context, key, token string) {
    if Client == nil || token == "" {
        return
    }
    script := `
    if redis.call("get", KEYS[1]) == ARGV[1] then
        return redis.call("del", KEYS[1])
    else
        return 0
    end
    `
    Client.Eval(ctx, script, []string{"lock:" + key}, token)
}

func IncrMetric(ctx context.Context, name string) {
    if Client == nil {
        return
    }
    today := time.Now().Format("2006-01-02")
    key := fmt.Sprintf("metrics:%s:%s", name, today)

    pipe := Client.Pipeline()
    pipe.Incr(ctx, key)
    pipe.Expire(ctx, key, 30*24*time.Hour)
    _, _ = pipe.Exec(ctx)
}

func GetMetric(ctx context.Context, name string) int64 {
    if Client == nil {
        return 0
    }
    today := time.Now().Format("2006-01-02")
    key := fmt.Sprintf("metrics:%s:%s", name, today)
    val, _ := Client.Get(ctx, key).Int64()
    return val
}

func PublishEvent(ctx context.Context, channel string, data []byte) error {
    if Client == nil {
        return fmt.Errorf("redis não inicializado")
    }
    return Client.Publish(ctx, channel, data).Err()
}
```

---

## `backend/internal/scheduler/scheduler.go`

```go
package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

type Scheduler struct {
	db       *gorm.DB
	cron     *cron.Cron
	executor func(ctx context.Context, workflowID string) error
	entryMap map[string]cron.EntryID
}

func NewScheduler(db *gorm.DB, executor func(ctx context.Context, workflowID string) error) *Scheduler {
	parser := cron.NewParser(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	return &Scheduler{
		db:       db,
		cron:     cron.New(cron.WithParser(parser)),
		executor: executor,
		entryMap: make(map[string]cron.EntryID),
	}
}

func (s *Scheduler) Start() {
	if s.db == nil {
		return
	}
	var scheduled []model.ScheduledWorkflow
	s.db.Where("enabled = ?", true).Find(&scheduled)

	for _, sched := range scheduled {
		s.addJob(sched)
	}

	// Agenda verificação de execuções pausadas no Wait Node a cada 15 segundos
	s.cron.AddFunc("@every 15s", func() {
		s.checkWaitingExecutions()
	})

	s.cron.Start()
	log.Printf("Agendador iniciado com %d jobs ativos", len(scheduled))
}

func (s *Scheduler) SyncWorkflowSchedule(workflowID, cronExpr string, enabled bool) error {
	if s.db == nil {
		return gorm.ErrInvalidDB
	}

	// 1. Remove agendamento antigo em memória se existir
	if entryID, ok := s.entryMap[workflowID]; ok {
		s.cron.Remove(entryID)
		delete(s.entryMap, workflowID)
		log.Printf("Scheduler: Removido agendamento em memória antigo para workflow %s", workflowID)
	}

	if !enabled || cronExpr == "" {
		s.db.Where("workflow_id = ?", workflowID).Delete(&model.ScheduledWorkflow{})
		return nil
	}

	// 2. Atualiza ou cria na base de dados
	var sched model.ScheduledWorkflow
	err := s.db.Where("workflow_id = ?", workflowID).First(&sched).Error
	if err == nil {
		sched.CronExpr = cronExpr
		sched.Enabled = enabled
		s.db.Save(&sched)
	} else {
		sched = model.ScheduledWorkflow{
			ID:         uuid.New().String(),
			WorkflowID: workflowID,
			CronExpr:   cronExpr,
			Enabled:    enabled,
			CreatedAt:  time.Now(),
		}
		s.db.Create(&sched)
	}

	// 3. Adiciona imediatamente ao cron runner em memória
	s.addJob(sched)
	log.Printf("Scheduler: Novo agendamento '%s' ativado em memória para workflow %s", cronExpr, workflowID)
	return nil
}

func (s *Scheduler) checkWaitingExecutions() {
	if s.db == nil {
		return
	}
	var waiting []model.Execution
	now := time.Now()
	if err := s.db.Select("id", "workflow_id", "user_id", "version").Where("status = ? AND resume_at <= ?", "WAITING", now).Limit(50).Find(&waiting).Error; err != nil || len(waiting) == 0 {
		return
	}

	for _, exec := range waiting {
		log.Printf("Scheduler: Retomando execução pausada %s (Wait Node concluído)", exec.ID)

		s.db.Model(&exec).Updates(map[string]any{
			"status":          "QUEUED",
			"resume_approved": true,
			"resume_at":       nil,
		})

		if redis.Client != nil {
			redisJob := redis.Job{
				ExecutionID: exec.ID,
				WorkflowID:  exec.WorkflowID,
				UserID:      exec.UserID,
				Version:     exec.Version,
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = redis.EnqueueJob(ctx, redisJob)
			cancel()
		}
	}
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
}

func (s *Scheduler) AddSchedule(workflowID, cronExpr string) (*model.ScheduledWorkflow, error) {
	if err := s.SyncWorkflowSchedule(workflowID, cronExpr, true); err != nil {
		return nil, err
	}
	var sched model.ScheduledWorkflow
	s.db.Where("workflow_id = ?", workflowID).First(&sched)
	return &sched, nil
}

func (s *Scheduler) RemoveSchedule(id string) error {
	if s.db == nil {
		return gorm.ErrInvalidDB
	}
	var sched model.ScheduledWorkflow
	if err := s.db.Where("id = ? OR workflow_id = ?", id, id).First(&sched).Error; err == nil {
		if entryID, ok := s.entryMap[sched.WorkflowID]; ok {
			s.cron.Remove(entryID)
			delete(s.entryMap, sched.WorkflowID)
		}
		s.db.Delete(&sched)
	}
	return nil
}

func (s *Scheduler) addJob(sched model.ScheduledWorkflow) {
	entryID, err := s.cron.AddFunc(sched.CronExpr, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		// NOVO: Tenta adquirir um lock distribuído por 1 minuto.
		// Se outra réplica do Worker já pegou este job, esta instância ignora.
		lockKey := "schedule:" + sched.WorkflowID
		lockToken, err := redis.AcquireLock(ctx, lockKey, 1*time.Minute)
		if err != nil {
			return // Outra instância já está a disparar este workflow
		}
		defer redis.ReleaseLock(ctx, lockKey, lockToken)

		log.Printf("⏰ Scheduler: Executando workflow agendado: %s (%s)", sched.WorkflowID, sched.CronExpr)

		if s.executor != nil {
			if err := s.executor(ctx, sched.WorkflowID); err != nil {
				log.Printf("❌ Scheduler: Erro ao executar workflow agendado %s: %v", sched.WorkflowID, err)
			}
		}

		now := time.Now()
		if s.db != nil {
			s.db.Model(&model.ScheduledWorkflow{}).Where("id = ?", sched.ID).Update("last_run", now)
		}
	})

	if err != nil {
		log.Printf("⚠️ Scheduler: Falha ao adicionar expressão cron '%s' para workflow %s: %v", sched.CronExpr, sched.WorkflowID, err)
		return
	}

	s.entryMap[sched.WorkflowID] = entryID
}

func (s *Scheduler) ListSchedules() []model.ScheduledWorkflow {
	var scheduled []model.ScheduledWorkflow
	if s.db != nil {
		s.db.Find(&scheduled)
	}
	return scheduled
}
```

---

## `backend/pkg/encryption/encryption.go`

```go
package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

var key []byte

func Init(encryptionKey string) error {
	if len(encryptionKey) < 32 {
		return errors.New("ENCRYPTION_KEY deve ter pelo menos 32 caracteres")
	}
	key = []byte(encryptionKey[:32])
	return nil
}

func Encrypt(plaintext string) (string, error) {
	if len(key) < 32 {
		return "", errors.New("chave de encriptação não inicializada")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func Decrypt(ciphertext string) (string, error) {
	if len(key) < 32 {
		return "", errors.New("chave de encriptação não inicializada")
	}
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext muito curto")
	}

	nonce, encryptedData := data[:nonceSize], data[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, encryptedData, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
```

---

## `backend/pkg/jwt/jwt.go`

```go
package jwt

import (
	"errors"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateToken(userID uint, role, secret string) (string, error) {
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de assinatura inválido")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("token inválido")
	}

	return claims, nil
}
```

---

## `backend/pkg/oauthmanager/oauthmanager.go`

```go
package oauthmanager

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

// BuildConfig cria a configuração oauth2 a partir dos dados salvos pelo usuário
func BuildConfig(app *model.OAuthApp, redirectURL string) *oauth2.Config {
	secret, _ := encryption.Decrypt(app.ClientSecret)

	var scopes []string
	if app.Scopes != "" {
		// Divide os escopos por espaço ou vírgula em fatias separadas
		scopes = strings.Fields(strings.ReplaceAll(app.Scopes, ",", " "))
	}

	return &oauth2.Config{
		ClientID:     app.ClientID,
		ClientSecret: secret,
		Scopes:       scopes,
		Endpoint: oauth2.Endpoint{
			AuthURL:  app.AuthURL,
			TokenURL: app.TokenURL,
		},
		RedirectURL: redirectURL,
	}
}

// GetAuthURL gera a URL para o usuário autorizar o aplicativo
func GetAuthURL(app *model.OAuthApp, redirectURL, state string) string {
	config := BuildConfig(app, redirectURL)
	var opts []oauth2.AuthCodeOption

	// Se for o Google, solicita access_type=offline e prompt=consent para obter refresh_token
	if strings.Contains(strings.ToLower(app.AuthURL), "google") {
		opts = append(opts, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	}

	return config.AuthCodeURL(state, opts...)
}

// ExchangeCodeForToken troca o código de autorização pelo Access Token
func ExchangeCodeForToken(app *model.OAuthApp, code, redirectURL string) (*oauth2.Token, error) {
	config := BuildConfig(app, redirectURL)
	token, err := config.Exchange(context.Background(), code)
	if err != nil {
		return nil, fmt.Errorf("falha ao trocar código por token: %w", err)
	}
	return token, nil
}

// GetValidToken garante que o token esteja fresco, renovando se necessário
func GetValidToken(db *gorm.DB, cred *model.Credential) (string, error) {
	// Se não for OAuth2, retorna o valor padrão (API Key/Bearer)
	if cred.Type != "oauth2" || cred.OAuthAppID == nil {
		return encryption.Decrypt(cred.Value)
	}

	// Busca a app OAuth que o usuário cadastrou
	var app model.OAuthApp
	if err := db.Where("id = ?", *cred.OAuthAppID).First(&app).Error; err != nil {
		return "", fmt.Errorf("configuração do app oauth2 não encontrada")
	}

	decryptedAccess, _ := encryption.Decrypt(*cred.AccessToken)

	// Verifica se expirou (com margem de 1 minuto)
	if cred.TokenExpiry != nil && cred.TokenExpiry.Before(time.Now().Add(1*time.Minute)) {
		decryptedRefresh, _ := encryption.Decrypt(*cred.RefreshToken)

		config := BuildConfig(&app, "")
		tokenSource := config.TokenSource(context.Background(), &oauth2.Token{
			AccessToken:  decryptedAccess,
			RefreshToken: decryptedRefresh,
			Expiry:       *cred.TokenExpiry,
		})

		newToken, err := tokenSource.Token()
		if err != nil {
			return "", fmt.Errorf("falha ao renovar token: %w", err)
		}

		// Atualiza no banco os novos tokens
		encNewAccess, _ := encryption.Encrypt(newToken.AccessToken)
		cred.AccessToken = &encNewAccess
		if newToken.RefreshToken != "" {
			encNewRefresh, _ := encryption.Encrypt(newToken.RefreshToken)
			cred.RefreshToken = &encNewRefresh
		}
		cred.TokenExpiry = &newToken.Expiry
		db.Save(cred)

		return newToken.AccessToken, nil
	}

	return decryptedAccess, nil
}
```

---

## `backend/pkg/password/password.go`

```go
package password

import "golang.org/x/crypto/bcrypt"

func Hash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func Compare(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
```

---

## `backend/pkg/template/template.go`

```go
package template

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"text/template"
	"time"

	json "github.com/goccy/go-json"

	"github.com/google/uuid"
)

// NOVO: Cache global para templates parseados
var templateCache sync.Map

var (
	builtins = map[string]bool{
		"if": true, "else": true, "end": true, "range": true, "with": true,
		"index": true, "json": true, "toJSON": true, "fromJSON": true,
		"len": true, "and": true, "or": true,
		"not": true, "eq": true, "ne": true, "lt": true, "le": true,
		"gt": true, "ge": true, "printf": true, "sprintf": true, "get": true,
		"default": true, "upper": true, "lower": true, "title": true,
		"trim": true, "split": true, "replace": true,
		"join": true, "contains": true, "hasPrefix": true, "hasSuffix": true,
		"add": true, "sub": true, "mul": true, "div": true,
		"ternary": true, "date": true, "uuid": true,
		"base64Encode": true, "base64Decode": true, "urlEncode": true,
	}
	exprRegex      = regexp.MustCompile(`\{\{\s*([^\}]+?)\s*\}\}`)
	pathTokenRegex = regexp.MustCompile(`([a-zA-Z_$%][a-zA-Z0-9_$%]*)|\[(\d+)\]`)
	nodeRefRegex   = regexp.MustCompile(`\{\{\s*node\.([0-9a-fA-F\-]{36})\.(.+?)\s*\}\}`)
)

type pathToken struct {
	isIndex bool
	strVal  string
	numVal  int
}

// normalizeNodeRefs converte a sintaxe amigável para UUIDs em uma sintaxe que o text/template do Go entende.
func normalizeNodeRefs(tmpl string) string {
	return nodeRefRegex.ReplaceAllStringFunc(tmpl, func(match string) string {
		sub := nodeRefRegex.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}
		uuid := sub[1]
		path := sub[2]

		if strings.Contains(path, " ") {
			return match
		}

		return fmt.Sprintf(`{{get . "__byNode.%s.%s"}}`, uuid, path)
	})
}

func parsePathTokens(pathStr string) []pathToken {
	matches := pathTokenRegex.FindAllStringSubmatch(pathStr, -1)
	var tokens []pathToken
	for _, m := range matches {
		if m[1] != "" {
			var idx int
			if n, _ := fmt.Sscanf(m[1], "%d", &idx); n == 1 && isOnlyDigits(m[1]) {
				tokens = append(tokens, pathToken{isIndex: true, numVal: idx})
			} else {
				tokens = append(tokens, pathToken{isIndex: false, strVal: m[1]})
			}
		} else if m[2] != "" {
			var idx int
			fmt.Sscanf(m[2], "%d", &idx)
			tokens = append(tokens, pathToken{isIndex: true, numVal: idx})
		}
	}
	return tokens
}

func isOnlyDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return err == nil
}

func normalizeToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	// Literal strings, numbers, booleans, or grouped expressions
	if isNumber(token) ||
		strings.HasPrefix(token, `"`) || strings.HasPrefix(token, `'`) ||
		token == "true" || token == "false" || token == "nil" ||
		strings.HasPrefix(token, "(") {
		return token
	}

	cleanExpr := token
	if strings.HasPrefix(cleanExpr, "$.") {
		cleanExpr = cleanExpr[2:]
	} else if strings.HasPrefix(cleanExpr, "$") && len(cleanExpr) > 1 && cleanExpr[1] != '{' {
		cleanExpr = cleanExpr[1:]
	} else if strings.HasPrefix(cleanExpr, ".") {
		cleanExpr = cleanExpr[1:]
	}

	return fmt.Sprintf(`(get . %q)`, cleanExpr)
}

func convertPathToTemplate(expr string) string {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return ""
	}

	parts := strings.Fields(expr)
	if len(parts) > 0 {
		firstToken := parts[0]
		if builtins[firstToken] {
			var normParts []string
			normParts = append(normParts, firstToken)
			for _, arg := range parts[1:] {
				normParts = append(normParts, normalizeToken(arg))
			}
			return strings.Join(normParts, " ")
		}
	}

	return normalizeToken(expr)
}

// normalizeTemplate garante suporte a JSONPath ($.users.data[0].id) e notação de ponto (my.var)
func normalizeTemplate(tmpl string) string {
	return exprRegex.ReplaceAllStringFunc(tmpl, func(match string) string {
		sub := exprRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		expr := strings.TrimSpace(sub[1])

		converted := convertPathToTemplate(expr)
		return "{{" + converted + "}}"
	})
}

// Render processa um template com os dados do context
func Render(templateStr string, context map[string]any) (string, error) {
	if templateStr == "" {
		return "", nil
	}

	// FASE 2: Normaliza referências explícitas por UUID primeiro
	templateStr = normalizeNodeRefs(templateStr)

	// Normaliza JSONPath e notação de ponto flat
	normalizedStr := normalizeTemplate(templateStr)

	toFloat := func(v any) float64 {
		if v == nil {
			return 0
		}
		switch val := v.(type) {
		case float64:
			return val
		case float32:
			return float64(val)
		case int:
			return float64(val)
		case int64:
			return float64(val)
		case int32:
			return float64(val)
		case string:
			var f float64
			fmt.Sscanf(val, "%f", &f)
			return f
		case bool:
			if val {
				return 1
			}
			return 0
		default:
			// Evita fmt.Sprintf em maps/slices para não causar stack overflow
			// se cair aqui, não é um número, retorna 0
			return 0
		}
	}

	toNumOp := func(a, b any, op string) any {
		fa, fb := toFloat(a), toFloat(b)
		var res float64
		switch op {
		case "+":
			res = fa + fb
		case "-":
			res = fa - fb
		case "*":
			res = fa * fb
		case "/":
			if fb == 0 {
				return 0
			}
			res = fa / fb
		}
		if res == float64(int64(res)) {
			return int64(res)
		}
		return res
	}

	funcMap := template.FuncMap{
		"json": func(v any) string {
			b, _ := json.Marshal(v)
			return string(b)
		},
		"toJSON": func(v any) string {
			b, _ := json.Marshal(v)
			return string(b)
		},
		"fromJSON": func(s string) any {
			var result any
			_ = json.Unmarshal([]byte(s), &result)
			return result
		},
		"upper":   strings.ToUpper,
		"lower":   strings.ToLower,
		"title":   strings.Title,
		"trim":    strings.TrimSpace,
		"split":   strings.Split,
		"replace": strings.ReplaceAll,
		"join": func(sep string, arr any) string {
			switch v := arr.(type) {
			case []string:
				return strings.Join(v, sep)
			case []any:
				parts := make([]string, len(v))
				for i, item := range v {
					parts[i] = fmt.Sprintf("%v", item)
				}
				return strings.Join(parts, sep)
			default:
				return fmt.Sprintf("%v", arr)
			}
		},
		"contains":  strings.Contains,
		"hasPrefix": strings.HasPrefix,
		"hasSuffix": strings.HasSuffix,
		"add":       func(a, b any) any { return toNumOp(a, b, "+") },
		"sub":       func(a, b any) any { return toNumOp(a, b, "-") },
		"mul":       func(a, b any) any { return toNumOp(a, b, "*") },
		"div":       func(a, b any) any { return toNumOp(a, b, "/") },
		"ternary": func(cond bool, a, b any) any {
			if cond {
				return a
			}
			return b
		},
		"date": func(format string) string {
			return time.Now().Format(format)
		},
		"uuid": func() string {
			return uuid.New().String()
		},
		"base64Encode": func(s string) string {
			return base64.StdEncoding.EncodeToString([]byte(s))
		},
		"base64Decode": func(s string) string {
			b, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				return s
			}
			return string(b)
		},
		"urlEncode": url.QueryEscape,
		"default": func(defaultValue, value any) any {
			if value == nil || value == "" {
				return defaultValue
			}
			return value
		},
		"get": func(m any, path string) any {
			tokens := parsePathTokens(path)
			var current any = m
			for _, tok := range tokens {
				if current == nil {
					return ""
				}
				if tok.isIndex {
					if arr, ok := current.([]any); ok && tok.numVal >= 0 && tok.numVal < len(arr) {
						current = arr[tok.numVal]
					} else {
						return ""
					}
				} else {
					if valMap, ok := current.(map[string]any); ok {
						current = valMap[tok.strVal]
					} else if valMapAny, ok := current.(map[any]any); ok {
						current = valMapAny[tok.strVal]
					} else {
						return ""
					}
				}
			}
			if current == nil {
				return ""
			}
			return current
		},
	}

	// Tenta buscar do cache
	var tmpl *template.Template
	if cached, ok := templateCache.Load(normalizedStr); ok {
		tmpl = cached.(*template.Template)
	} else {
		// Se não estiver no cache, faz o parse pesado e guarda
		var err error
		tmpl, err = template.New("expr").Funcs(funcMap).Option("missingkey=zero").Parse(normalizedStr)
		if err != nil {
			return "", fmt.Errorf("template inválido: %w", err)
		}
		templateCache.Store(normalizedStr, tmpl)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, context); err != nil {
		return "", fmt.Errorf("falha ao executar template: %w", err)
	}

	return strings.TrimSpace(buf.String()), nil
}

// ExtractVariables retorna nomes das variáveis disponíveis no nível raiz do context
func ExtractVariables(context map[string]any) []string {
	var vars []string
	if context == nil {
		return vars
	}
	for k := range context {
		vars = append(vars, k)
	}
	return vars
}
```

---

## `backend/pkg/template/template_test.go`

```go
package template

import (
	"testing"
)

func TestRender(t *testing.T) {
	ctx := map[string]any{
		"my": map[string]any{
			"httpResponse": map[string]any{
				"status": 200,
				"data": map[string]any{
					"id":   15,
					"name": "Alice",
				},
			},
		},
		"users": map[string]any{
			"httpResponse": map[string]any{
				"status": 200,
				"data": map[string]any{
					"users": []any{
						map[string]any{"first_name": "Gelson", "id": 101},
						map[string]any{"first_name": "Maria", "id": 102},
					},
				},
			},
		},
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "User syntax without leading dot",
			input:    "https://dummyjson.com/users/{{my.httpResponse.data.id}}",
			expected: "https://dummyjson.com/users/15",
		},
		{
			name:     "User syntax with spaces inside brackets",
			input:    "https://dummyjson.com/users/{{ my.httpResponse.data.id }}",
			expected: "https://dummyjson.com/users/15",
		},
		{
			name:     "Standard Go syntax with leading dot",
			input:    "https://dummyjson.com/users/{{.my.httpResponse.data.id}}",
			expected: "https://dummyjson.com/users/15",
		},
		{
			name:     "JSONPath array index notation with $ prefix",
			input:    "User name: {{ $.users.httpResponse.data.users[0].first_name }}",
			expected: "User name: Gelson",
		},
		{
			name:     "JSONPath array index notation second element ID",
			input:    "ID: {{ users.httpResponse.data.users[1].id }}",
			expected: "ID: 102",
		},
		{
			name:     "Multiple interpolations",
			input:    "Hello {{my.httpResponse.data.name}} with ID {{my.httpResponse.data.id}}",
			expected: "Hello Alice with ID 15",
		},
		{
			name:     "Missing variable or nil path returns empty string without error",
			input:    "https://jsonplaceholder.typicode.com/todos/{{ httpRequestss.httpResponse.data.id }}",
			expected: "https://jsonplaceholder.typicode.com/todos/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Render(tt.input, ctx)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tt.expected {
				t.Errorf("got %q, want %q", result, tt.expected)
			}
		})
	}
}
```

---

## `backend/pkg/tracing/tracing.go`

```go
package tracing

import (
	"context"
	"log"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

// Init inicializa o provedor de tracing global (TracerProvider)
func Init() *sdktrace.TracerProvider {
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint == "" {
		endpoint = "localhost:4318"
	}

	ctx := context.Background()
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(), // Usa HTTP sem TLS para ambiente local
	)
	if err != nil {
		log.Printf("Aviso: Falha ao inicializar exporter do OpenTelemetry: %v. Tracing desativado.", err)
		return nil
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName("autoyetu-backend"),
		),
	)
	if err != nil {
		log.Printf("Aviso: Falha ao criar recurso do OpenTelemetry: %v", err)
		return nil
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	// Registra como provedor global
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})

	log.Printf("OpenTelemetry inicializado. Exportando traces para %s", endpoint)
	return tp
}

// Shutdown garante que os traces sejam enviados antes da aplicação fechar
func Shutdown(tp *sdktrace.TracerProvider) {
	if tp == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := tp.Shutdown(ctx); err != nil {
		log.Printf("Erro ao desligar TracerProvider: %v", err)
	}
}

// StartSpan cria um novo span (intervalo de tempo). Retorna o contexto atualizado e a função para finalizar o span.
func StartSpan(ctx context.Context, name string) (context.Context, func()) {
	tracer := otel.Tracer("autoyetu")
	ctx, span := tracer.Start(ctx, name)
	return ctx, func() {
		span.End()
	}
}
```

---

## `backend/scratch_logs.go`

```go
package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
    dsn := "host=127.0.0.1 user=user password=password dbname=autoyetu port=5433 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
    
    var executions []map[string]any
    db.Raw("SELECT id, status, created_at, workflow_id FROM executions ORDER BY created_at DESC LIMIT 1").Scan(&executions)
    
    if len(executions) == 0 {
        return
    }
    
    workflowID := executions[0]["workflow_id"]
    
    var nodes []map[string]any
    db.Raw("SELECT id, type, name FROM nodes WHERE workflow_id = ?", workflowID).Scan(&nodes)
    
    for _, n := range nodes {
        fmt.Printf("Node: %v (%v) - %v\n", n["id"], n["type"], n["name"])
    }
}
```

---

## `backend/templates/home.html`

```html
<!DOCTYPE html>
<html lang="pt">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Home - Autoyetu</title>
    <script src="https://unpkg.com/htmx.org@1.9.10"></script>
    <script type="module" src="http://localhost:3000/app/@vite/client"></script>
    <script type="module" src="http://localhost:3000/app/src/globals.css"></script>
</head>
<body class="bg-background text-foreground antialiased min-h-screen flex flex-col">
    <nav class="border-b border-border/40 p-4 flex items-center justify-between bg-card text-card-foreground">
        <div class="font-bold text-xl">Autoyetu</div>
        <div class="space-x-4 text-sm font-medium">
            <a href="/" class="hover:text-primary transition-colors">Home</a>
            <a href="http://localhost:3000/app/" class="px-4 py-2 bg-primary text-primary-foreground rounded-md text-sm hover:bg-primary/90 transition-colors inline-block">Ir para a App</a>
        </div>
    </nav>
    <main class="flex-1 flex flex-col items-center justify-center p-8">
        <h1 class="text-5xl font-extrabold tracking-tight mb-4 text-primary">Esta é a Home</h1>
        <p class="text-muted-foreground text-lg mb-8 max-w-2xl text-center">
            Bem-vindo ao Autoyetu SSR. Páginas públicas rápidas renderizadas por Go e interativas com HTMX, partilhando o mesmo Tailwind CSS.
        </p>
    </main>
</body>
</html>
```

---

## `backend/tests/e2e_test.go`

```go
package tests

/*
import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	json "github.com/goccy/go-json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/handler"
	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func getTestDBURL() string {
    if val := os.Getenv("TEST_DATABASE_URL"); val != "" {
        return val
    }
    return "postgres://user:password@127.0.0.1:5434/autoyetu_test?sslmode=disable"
}

func getTestRedisURL() string {
    if val := os.Getenv("TEST_REDIS_URL"); val != "" {
        return val
    }
    return "127.0.0.1:6380"
}

func setupTestDB(t *testing.T) *gorm.DB {
    gin.SetMode(gin.TestMode)
    dbURL := getTestDBURL()

    db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
    if err != nil {
        t.Skipf("Ignorando teste e2e: instância PostgreSQL de teste (%s) não acessível. Certifique-se que os contêineres de teste estão a rodar. Erro: %v", dbURL, err)
        return nil
    }

    _ = db.Migrator().DropTable(
        &model.NodeIOData{},
        &model.ExecutionLog{},
        &orchestrator.StepResult{},
        &model.ScheduledWorkflow{},
        &model.Execution{},
        &model.Node{},
        &model.Connection{},
        &model.Workflow{},
        &model.Credential{},
        &model.User{},
    )

    err = db.AutoMigrate(
        &model.User{},
        &model.Workflow{},
        &model.Node{},
        &model.Connection{},
        &model.Credential{},
        &model.Execution{},
        &model.ExecutionLog{},
        &model.ScheduledWorkflow{},
        &model.NodeIOData{},
        &orchestrator.StepResult{},
    )
    if err != nil {
        t.Fatalf("AutoMigrate falhou em setupTestDB: %v", err)
    }

    return db
}

func setupTestServer(db *gorm.DB) (*gin.Engine, *config.Config, *realtime.Hub, *orchestrator.WorkerPool, *orchestrator.Engine) {
    cfg := config.Load()
    cfg.DatabaseURL = getTestDBURL()
    cfg.RedisURL = getTestRedisURL()

    _ = encryption.Init(cfg.EncryptionKey)
    _ = redis.Init(cfg.RedisURL)

    wsHub := realtime.NewHub()
    go wsHub.Run()

    // CORREÇÃO: Usar o registo oficial de nodes para garantir que o WAIT_APPROVAL e outros existem nos testes
    nodeRegistry := node_definition.NewNodeRegistry()
    node_definition.RegisterBuiltinNodes(nodeRegistry)

    engine := orchestrator.NewEngine(db)
    for nodeType, execFn := range nodeRegistry.AllExecutors() {
        engine.Register(nodeType, execFn)
    }

    pool := orchestrator.NewWorkerPool(5, db, engine, wsHub)
    pool.Start()

    r := gin.New()

    authHandler := handler.NewAuthHandler(db, cfg)
    userHandler := handler.NewUserHandler(db)
    workflowHandler := handler.NewWorkflowHandler(db)
    credentialHandler := handler.NewCredentialHandler(db)
    executionHandler := handler.NewExecutionHandler(db, pool)
    executeHandler := handler.NewExecuteHandler(db, engine, pool, wsHub)
    sched := scheduler.NewScheduler(db, nil)
    scheduleHandler := handler.NewScheduleHandler(sched)
    logHandler := handler.NewLogHandler(db)
    metricsHandler := handler.NewMetricsHandler(db, pool)

    r.POST("/api/auth/register", authHandler.Register)
    r.POST("/api/auth/login", authHandler.Login)
    r.GET("/api/ws", func(c *gin.Context) {
        wsHub.HandleWebSocket(c, cfg.JWTSecret)
    })

    webhookHandler := handler.NewWebhookHandler(db, engine, pool, wsHub)
    r.POST("/api/webhooks/:workflowId", webhookHandler.Trigger)

    auth := r.Group("/api")
    auth.Use(middleware.AuthRequired(cfg.JWTSecret))
    {
        adminUsers := auth.Group("/admin/users")
        adminUsers.Use(middleware.AdminRequired())
        {
            adminUsers.POST("", userHandler.Create)
            adminUsers.GET("", userHandler.List)
            adminUsers.GET("/:id", userHandler.Get)
            adminUsers.PUT("/:id", userHandler.Update)
            adminUsers.DELETE("/:id", userHandler.Delete)
        }

        auth.POST("/workflows", workflowHandler.Create)
        auth.GET("/workflows", workflowHandler.List)
        auth.GET("/workflows/:id", workflowHandler.Get)
        auth.PUT("/workflows/:id", workflowHandler.Update)
        auth.DELETE("/workflows/:id", workflowHandler.Delete)
        auth.POST("/workflows/:id/publish", workflowHandler.Publish)

        auth.POST("/workflows/:id/execute", executeHandler.Execute)
        auth.POST("/workflows/:id/schedule", scheduleHandler.CreateSchedule)

        auth.POST("/credentials", credentialHandler.Create)
        auth.GET("/credentials", credentialHandler.List)
        auth.GET("/credentials/:id", credentialHandler.Get)
        auth.PUT("/credentials/:id", credentialHandler.Update)
        auth.DELETE("/credentials/:id", credentialHandler.Delete)

        auth.GET("/executions", executionHandler.List)
        auth.GET("/executions/:id", executionHandler.Get)
        auth.POST("/executions/:id/resume", executionHandler.Resume)
        auth.GET("/executions/:id/logs", logHandler.GetExecutionLogs)

        auth.GET("/schedules", scheduleHandler.ListSchedules)
        auth.DELETE("/schedules/:id", scheduleHandler.DeleteSchedule)

        auth.GET("/metrics", metricsHandler.GetMetrics)
    }

    return r, cfg, wsHub, pool, engine
}

func createTestUserWithRole(db *gorm.DB, cfg *config.Config, name, email, password, role string) (uint, string) {
    u := model.User{
        Name:         name,
        Email:        email,
        PasswordHash: "$2a$14$abcdefghijklmnopqrstuu",
        Role:         role,
    }
    db.Create(&u)
    token, _ := jwt.GenerateToken(u.ID, u.Role, cfg.JWTSecret)
    return u.ID, token
}

// 1. Auth E2E Test
func TestAuthFlow(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    r, _, _, pool, _ := setupTestServer(db)
    defer pool.Stop()

    email := fmt.Sprintf("test_%d@autoyetu.com", time.Now().UnixNano())

    regBody := fmt.Sprintf(`{"name":"User Test","email":"%s","password":"password123"}`, email)
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(regBody))
    req.Header.Set("Content-Type", "application/json")
    r.ServeHTTP(w, req)

    if w.Code != http.StatusCreated {
        t.Fatalf("Esperado 201 Created em Register, obteve %d: %s", w.Code, w.Body.String())
    }

    var regRes map[string]any
    json.Unmarshal(w.Body.Bytes(), &regRes)
    token, ok := regRes["token"].(string)
    if !ok || token == "" {
        t.Fatalf("Token não retornado no registro")
    }

    loginBody := fmt.Sprintf(`{"email":"%s","password":"password123"}`, email)
    w2 := httptest.NewRecorder()
    req2, _ := http.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(loginBody))
    req2.Header.Set("Content-Type", "application/json")
    r.ServeHTTP(w2, req2)

    if w2.Code != http.StatusOK {
        t.Fatalf("Esperado 200 OK em Login, obteve %d: %s", w2.Code, w2.Body.String())
    }
}

// 2. Credentials AES Encryption E2E Test
func TestCredentialFlow(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    r, _, _, pool, _ := setupTestServer(db)
    defer pool.Stop()

    email := fmt.Sprintf("cred_test_%d@autoyetu.com", time.Now().UnixNano())
    regBody := fmt.Sprintf(`{"name":"Cred User","email":"%s","password":"password123"}`, email)
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(regBody))
    req.Header.Set("Content-Type", "application/json")
    r.ServeHTTP(w, req)

    if w.Code != http.StatusCreated {
        t.Fatalf("Registro falhou em TestCredentialFlow (%d): %s", w.Code, w.Body.String())
    }

    var regRes map[string]any
    json.Unmarshal(w.Body.Bytes(), &regRes)
    token := regRes["token"].(string)

    credReq := `{"name":"OpenAI Key","value":"sk-123456789secret","type":"OPENAI"}`
    w2 := httptest.NewRecorder()
    req2, _ := http.NewRequest("POST", "/api/credentials", bytes.NewBufferString(credReq))
    req2.Header.Set("Content-Type", "application/json")
    req2.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(w2, req2)

    if w2.Code != http.StatusCreated {
        t.Fatalf("Esperado 201 Created em Credential Create, obteve %d: %s", w2.Code, w2.Body.String())
    }

    var credRes map[string]any
    json.Unmarshal(w2.Body.Bytes(), &credRes)
    credID := credRes["id"].(string)
    if credRes["value"] != "***" {
        t.Fatalf("Esperado valor mascarado '***', obteve %v", credRes["value"])
    }

    w3 := httptest.NewRecorder()
    req3, _ := http.NewRequest("GET", "/api/credentials", nil)
    req3.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(w3, req3)

    if w3.Code != http.StatusOK {
        t.Fatalf("Esperado 200 OK em List Credentials, obteve %d", w3.Code)
    }

    w4 := httptest.NewRecorder()
    req4, _ := http.NewRequest("GET", "/api/credentials/"+credID, nil)
    req4.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(w4, req4)

    if w4.Code != http.StatusOK {
        t.Fatalf("Esperado 200 OK em Get Credential, obteve %d", w4.Code)
    }

    var getCredRes map[string]any
    json.Unmarshal(w4.Body.Bytes(), &getCredRes)
    if getCredRes["value"] != "sk-123456789secret" {
        t.Fatalf("Esperado valor desencriptado 'sk-123456789secret', obteve %v", getCredRes["value"])
    }
}

// 3. Topological Sort Unit & Integration Test
func TestTopologicalSort(t *testing.T) {
    nodes := []orchestrator.NodeData{
        {ID: "node-1", Type: "MANUAL_TRIGGER"},
        {ID: "node-2", Type: "HTTP_REQUEST"},
        {ID: "node-3", Type: "HTTP_REQUEST"},
    }
    connections := []orchestrator.ConnectionData{
        {FromNodeID: "node-1", ToNodeID: "node-2"},
        {FromNodeID: "node-2", ToNodeID: "node-3"},
    }

    sorted, err := orchestrator.TopologicalSort(nodes, connections)
    if err != nil {
        t.Fatalf("Ordenação topológica falhou em DAG válido: %v", err)
    }
    if len(sorted) != 3 || sorted[0].ID != "node-1" || sorted[1].ID != "node-2" || sorted[2].ID != "node-3" {
        t.Fatalf("Ordem topológica incorreta: %v", sorted)
    }

    cyclicConnections := []orchestrator.ConnectionData{
        {FromNodeID: "node-1", ToNodeID: "node-2"},
        {FromNodeID: "node-2", ToNodeID: "node-3"},
        {FromNodeID: "node-3", ToNodeID: "node-1"},
    }
    _, errCycle := orchestrator.TopologicalSort(nodes, cyclicConnections)
    if errCycle != orchestrator.ErrCycleDetected {
        t.Fatalf("Esperado ErrCycleDetected, obteve: %v", errCycle)
    }

    loopNodes := []orchestrator.NodeData{
        {ID: "trigger-1", Type: "MANUAL_TRIGGER"},
        {ID: "loop-1", Type: "LOOP"},
        {ID: "http-1", Type: "HTTP_REQUEST"},
    }
    loopConnections := []orchestrator.ConnectionData{
        {FromNodeID: "trigger-1", ToNodeID: "loop-1"},
        {FromNodeID: "loop-1", ToNodeID: "http-1"},
        {FromNodeID: "http-1", ToNodeID: "loop-1"},
    }
    _, errLoop := orchestrator.TopologicalSort(loopNodes, loopConnections)
    if errLoop != nil {
        t.Fatalf("Ciclo intencional com LOOP não deveria falhar: %v", errLoop)
    }

    accidentalLoopNodes := []orchestrator.NodeData{
        {ID: "trigger-1", Type: "MANUAL_TRIGGER"},
        {ID: "loop-1", Type: "LOOP"},
        {ID: "http-1", Type: "HTTP_REQUEST"},
        {ID: "http-2", Type: "HTTP_REQUEST"},
    }
    accidentalLoopConnections := []orchestrator.ConnectionData{
        {FromNodeID: "trigger-1", ToNodeID: "loop-1"},
        {FromNodeID: "loop-1", ToNodeID: "http-1"},
        {FromNodeID: "http-1", ToNodeID: "http-2"},
        {FromNodeID: "http-2", ToNodeID: "http-1"},
    }
    _, errAccidental := orchestrator.TopologicalSort(accidentalLoopNodes, accidentalLoopConnections)
    if errAccidental != orchestrator.ErrCycleDetected {
        t.Fatalf("Esperado ErrCycleDetected para ciclo acidental, obteve: %v", errAccidental)
    }
}

// 4. Workflow Execution & Templating E2E Test
func TestWorkflowExecution(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    r, _, _, pool, _ := setupTestServer(db)
    defer pool.Stop()

    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`{"status":"success","message":"API externa respondeu"}`))
    }))
    defer ts.Close()

    email := fmt.Sprintf("exec_test_%d@autoyetu.com", time.Now().UnixNano())
    regBody := fmt.Sprintf(`{"name":"Exec User","email":"%s","password":"password123"}`, email)
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(regBody))
    req.Header.Set("Content-Type", "application/json")
    r.ServeHTTP(w, req)

    if w.Code != http.StatusCreated {
        t.Fatalf("Registro falhou em TestWorkflowExecution (%d): %s", w.Code, w.Body.String())
    }

    var regRes map[string]any
    json.Unmarshal(w.Body.Bytes(), &regRes)
    token := regRes["token"].(string)

    w2 := httptest.NewRecorder()
    req2, _ := http.NewRequest("POST", "/api/workflows", bytes.NewBufferString(`{"name":"Pipeline de Integração"}`))
    req2.Header.Set("Content-Type", "application/json")
    req2.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(w2, req2)

    var wfRes map[string]any
    json.Unmarshal(w2.Body.Bytes(), &wfRes)
    wfID := wfRes["id"].(string)

    updatePayload := fmt.Sprintf(`{
        "name": "Pipeline de Integração Atualizado",
        "nodes": [
            {
                "id": "11111111-1111-1111-1111-111111111111",
                "name": "Manual Trigger",
                "type": "MANUAL_TRIGGER",
                "position_x": 100,
                "position_y": 100,
                "data": {}
            },
            {
                "id": "22222222-2222-2222-2222-222222222222",
                "name": "HTTP Request Node",
                "type": "HTTP_REQUEST",
                "position_x": 300,
                "position_y": 100,
                "data": {
                    "endpoint": "%s",
                    "method": "GET",
                    "variableName": "apiResult"
                }
            }
        ],
        "connections": [
            {
                "from_node_id": "11111111-1111-1111-1111-111111111111",
                "to_node_id": "22222222-2222-2222-2222-222222222222"
            }
        ]
    }`, ts.URL)

    w3 := httptest.NewRecorder()
    req3, _ := http.NewRequest("PUT", "/api/workflows/"+wfID, bytes.NewBufferString(updatePayload))
    req3.Header.Set("Content-Type", "application/json")
    req3.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(w3, req3)

    if w3.Code != http.StatusOK {
        t.Fatalf("Esperado 200 OK ao atualizar workflow, obteve %d: %s", w3.Code, w3.Body.String())
    }

    w4 := httptest.NewRecorder()
    req4, _ := http.NewRequest("POST", "/api/workflows/"+wfID+"/execute", nil)
    req4.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(w4, req4)

    if w4.Code != http.StatusAccepted {
        t.Fatalf("Esperado 202 Accepted ao executar workflow, obteve %d: %s", w4.Code, w4.Body.String())
    }

    var execRes map[string]any
    json.Unmarshal(w4.Body.Bytes(), &execRes)
    execID := execRes["execution_id"].(string)

    var finalExec model.Execution
    for i := 0; i < 25; i++ {
        time.Sleep(200 * time.Millisecond)
        err := db.First(&finalExec, "id = ?", execID).Error
        if err == nil && (finalExec.Status == "SUCCESS" || finalExec.Status == "FAILED") {
            break
        }
    }

    if finalExec.Status != "SUCCESS" {
        t.Fatalf("Execução do workflow deveria ser SUCCESS, obteve %s (erro: %v)", finalExec.Status, finalExec.Error)
    }
}

// 5. Realtime WebSocket E2E Test
func TestWebSocketRealtime(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    r, _, _, pool, _ := setupTestServer(db)
    defer pool.Stop()

    testServer := httptest.NewServer(r)
    defer testServer.Close()

    email := fmt.Sprintf("ws_test_%d@autoyetu.com", time.Now().UnixNano())
    regBody := fmt.Sprintf(`{"name":"WS User","email":"%s","password":"password123"}`, email)
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/auth/register", bytes.NewBufferString(regBody))
    req.Header.Set("Content-Type", "application/json")
    r.ServeHTTP(w, req)

    if w.Code != http.StatusCreated {
        t.Fatalf("Registro falhou em TestWebSocketRealtime (%d): %s", w.Code, w.Body.String())
    }

    var regRes map[string]any
    json.Unmarshal(w.Body.Bytes(), &regRes)
    token := regRes["token"].(string)

wsURL := "ws" + strings.TrimPrefix(testServer.URL, "http") + "/api/ws"
ws, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
if err != nil {
    t.Fatalf("Falha ao conectar no WebSocket: %v", err)
}
defer ws.Close()

// Envia o token JWT na primeira mensagem para autenticar (conforme nova lógica do backend)
err = ws.WriteMessage(websocket.TextMessage, []byte(token))
if err != nil {
    t.Fatalf("Falha ao enviar token de auth pelo WebSocket: %v", err)
}

_ = ws.SetReadDeadline(time.Now().Add(1 * time.Second))
}

// 6. Cron Scheduler Integration Test
func TestSchedulerFlow(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    sched := scheduler.NewScheduler(db, nil)
    sched.Start()
    defer sched.Stop()

    wfID := "00000000-0000-0000-0000-000000000001"
    item, err := sched.AddSchedule(wfID, "/5 * * * *")
    if err != nil {
        t.Fatalf("Falha ao adicionar agendamento cron: %v", err)
    }

    schedules := sched.ListSchedules()
    if len(schedules) == 0 {
        t.Fatalf("Esperado pelo menos 1 agendamento, obteve 0")
    }

    err = sched.RemoveSchedule(item.ID)
    if err != nil {
        t.Fatalf("Falha ao remover agendamento cron: %v", err)
    }
}

// 7. Step Idempotency Test
func TestStepIdempotency(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    ctx := context.Background()
    mgr := orchestrator.NewIdempotencyManager(db)

    execID := "exec-idempotency-100"
    nodeID := "node-idempotency-200"
    runIndex := 0
    input := map[string]any{"method": "GET", "url": "https://api.test.com"}
    output := map[string]any{"data": "resultado cacheado previamente"}

    err := mgr.SaveStepResult(ctx, execID, nodeID, runIndex, input, output, "success", "")
    if err != nil {
        t.Fatalf("Falha ao salvar resultado de idempotência: %v", err)
    }

    cached, err := mgr.GetStepResult(ctx, execID, nodeID, runIndex, input)
    if err != nil {
        t.Fatalf("Falha ao buscar resultado de idempotência: %v", err)
    }
    if cached == nil {
        t.Fatalf("Esperado resultado cacheado para o step, obteve nil")
    }
    if cached.Status != "success" {
        t.Fatalf("Esperado status 'success' no resultado cacheado, obteve %s", cached.Status)
    }

    runIndex1 := 1
    output1 := map[string]any{"data": "segunda iteração do loop"}
    err = mgr.SaveStepResult(ctx, execID, nodeID, runIndex1, input, output1, "success", "")
    if err != nil {
        t.Fatalf("Falha ao salvar segunda iteração: %v", err)
    }

    cached0, _ := mgr.GetStepResult(ctx, execID, nodeID, runIndex, input)
    cached1, _ := mgr.GetStepResult(ctx, execID, nodeID, runIndex1, input)
    if cached0 == nil || cached1 == nil {
        t.Fatalf("Esperado dois registos distintos para runIndex 0 e 1")
    }

    var out0, out1 map[string]any
    json.Unmarshal(cached0.Output, &out0)
    json.Unmarshal(cached1.Output, &out1)
    if out0["data"] == out1["data"] {
        t.Fatalf("Outputs de runIndex diferentes não devem ser iguais: %v vs %v", out0["data"], out1["data"])
    }

    differentInput := map[string]any{"method": "POST", "url": "https://api.test.com"}
    cachedDiff, _ := mgr.GetStepResult(ctx, execID, nodeID, runIndex, differentInput)
    if cachedDiff != nil {
        t.Fatalf("Esperado nil para input com hash diferente do que foi salvo")
    }

    err = mgr.CleanupStepResults(ctx, execID)
    if err != nil {
        t.Fatalf("Falha ao limpar step results: %v", err)
    }
    cachedAfterCleanup, _ := mgr.GetStepResult(ctx, execID, nodeID, runIndex, input)
    if cachedAfterCleanup != nil {
        t.Fatalf("Esperado nil após cleanup, obteve resultado")
    }
}

// 8. Automatic Recovery & Integrity Checker Test
func TestAutomaticRecoveryAndIntegrity(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    ctx := context.Background()

    testUser := model.User{
        Name:         "Recovery Test User",
        Email:        "recovery_user@autoyetu.com",
        PasswordHash: "hash123",
    }
    db.Create(&testUser)

    wfID := "88888888-8888-8888-8888-888888888888"
    testWf := model.Workflow{
        ID:     wfID,
        Name:   "Orphaned Workflow Test",
        UserID: testUser.ID,
    }
    db.Create(&testWf)

    stuckExecID := "99999999-9999-9999-9999-999999999999"
    fifteenMinsAgo := time.Now().Add(-15 * time.Minute)

    stuckExec := model.Execution{
        ID:         stuckExecID,
        WorkflowID: wfID,
        UserID:     testUser.ID,
        Status:     "RUNNING",
        StartedAt:  fifteenMinsAgo,
    }
    if err := db.Create(&stuckExec).Error; err != nil {
        t.Fatalf("Falha ao criar execução em RUNNING para teste de recovery: %v", err)
    }

    integrity := orchestrator.NewIntegrityChecker(db)
    integrity.RepairOrphanedExecutions(ctx)

    var updatedExec model.Execution
    if err := db.First(&updatedExec, "id = ?", stuckExecID).Error; err != nil {
        t.Fatalf("Execução interrompida não foi encontrada após reparo: %v", err)
    }

    if updatedExec.Status != "FAILED" {
        t.Fatalf("Esperado status FAILED para execução órfã, obteve %s", updatedExec.Status)
    }
    if updatedExec.Error == nil || !strings.Contains(*updatedExec.Error, "interrompida") {
        t.Fatalf("Esperado mensagem de erro de execução interrompida, obteve %v", updatedExec.Error)
    }
}

// 9. Admin User CRUD & Search E2E Test
func TestAdminUserManagementCRUDAndSearch(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    r, cfg, _, pool, _ := setupTestServer(db)
    defer pool.Stop()

    _, adminToken := createTestUserWithRole(db, cfg, "Admin Master", "admin@autoyetu.com", "password", "admin")
    _, userToken := createTestUserWithRole(db, cfg, "Normal User", "user@autoyetu.com", "password", "user")

    wNormal := httptest.NewRecorder()
    reqNormal, _ := http.NewRequest("GET", "/api/admin/users", nil)
    reqNormal.Header.Set("Authorization", "Bearer "+userToken)
    r.ServeHTTP(wNormal, reqNormal)

    if wNormal.Code != http.StatusForbidden {
        t.Fatalf("Esperado 403 Forbidden para utilizador normal em /api/admin/users, obteve %d", wNormal.Code)
    }

    createBody := `{"name":"Novo Utilizador","email":"novo@autoyetu.com","password":"password123","role":"user"}`
    wCreate := httptest.NewRecorder()
    reqCreate, _ := http.NewRequest("POST", "/api/admin/users", bytes.NewBufferString(createBody))
    reqCreate.Header.Set("Content-Type", "application/json")
    reqCreate.Header.Set("Authorization", "Bearer "+adminToken)
    r.ServeHTTP(wCreate, reqCreate)

    if wCreate.Code != http.StatusCreated {
        t.Fatalf("Esperado 201 Created no Admin Create User, obteve %d: %s", wCreate.Code, wCreate.Body.String())
    }

    var createdUser map[string]any
    json.Unmarshal(wCreate.Body.Bytes(), &createdUser)
    newUserID := uint(createdUser["id"].(float64))

    wList := httptest.NewRecorder()
    reqList, _ := http.NewRequest("GET", "/api/admin/users?search=novo&page=1&limit=10", nil)
    reqList.Header.Set("Authorization", "Bearer "+adminToken)
    r.ServeHTTP(wList, reqList)

    if wList.Code != http.StatusOK {
        t.Fatalf("Esperado 200 OK no Admin List Users com pesquisa, obteve %d", wList.Code)
    }

    var listRes map[string]any
    json.Unmarshal(wList.Body.Bytes(), &listRes)
    usersList := listRes["users"].([]any)
    if len(usersList) != 1 {
        t.Fatalf("Esperado 1 utilizador retornado na pesquisa, obteve %d", len(usersList))
    }

    updateBody := `{"name":"Utilizador Atualizado"}`
    wUpdate := httptest.NewRecorder()
    reqUpdate, _ := http.NewRequest("PUT", fmt.Sprintf("/api/admin/users/%d", newUserID), bytes.NewBufferString(updateBody))
    reqUpdate.Header.Set("Content-Type", "application/json")
    reqUpdate.Header.Set("Authorization", "Bearer "+adminToken)
    r.ServeHTTP(wUpdate, reqUpdate)

    if wUpdate.Code != http.StatusOK {
        t.Fatalf("Esperado 200 OK no Admin Update User, obteve %d", wUpdate.Code)
    }

    wDelete := httptest.NewRecorder()
    reqDelete, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/admin/users/%d", newUserID), nil)
    reqDelete.Header.Set("Authorization", "Bearer "+adminToken)
    r.ServeHTTP(wDelete, reqDelete)

    if wDelete.Code != http.StatusOK {
        t.Fatalf("Esperado 200 OK no Admin Delete User, obteve %d", wDelete.Code)
    }
}

// 10. Strict User Ownership Isolation Test
func TestStrictUserIsolation(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    r, cfg, _, pool, _ := setupTestServer(db)
    defer pool.Stop()

    userA_ID, _ := createTestUserWithRole(db, cfg, "User A", "usera@autoyetu.com", "password", "user")
    _, userB_Token := createTestUserWithRole(db, cfg, "User B", "userb@autoyetu.com", "password", "user")

    wfA := model.Workflow{
        ID:     "11111111-aaaa-1111-aaaa-111111111111",
        Name:   "Workflow Privado do User A",
        UserID: userA_ID,
    }
    db.Create(&wfA)

    wGetWf := httptest.NewRecorder()
    reqGetWf, _ := http.NewRequest("GET", "/api/workflows/"+wfA.ID, nil)
    reqGetWf.Header.Set("Authorization", "Bearer "+userB_Token)
    r.ServeHTTP(wGetWf, reqGetWf)

    if wGetWf.Code != http.StatusNotFound {
        t.Fatalf("Esperado 404 Not Found quando User B tenta aceder workflow do User A, obteve %d", wGetWf.Code)
    }

    credA := model.Credential{
        ID:     "22222222-aaaa-2222-aaaa-222222222222",
        Name:   "Chave Privada User A",
        Value:  "encrypted_secret",
        Type:   "BEARER",
        UserID: userA_ID,
    }
    db.Create(&credA)

    wGetCred := httptest.NewRecorder()
    reqGetCred, _ := http.NewRequest("GET", "/api/credentials/"+credA.ID, nil)
    reqGetCred.Header.Set("Authorization", "Bearer "+userB_Token)
    r.ServeHTTP(wGetCred, reqGetCred)

    if wGetCred.Code != http.StatusNotFound {
        t.Fatalf("Esperado 404 Not Found quando User B tenta aceder credencial do User A, obteve %d", wGetCred.Code)
    }

    wListWf := httptest.NewRecorder()
    reqListWf, _ := http.NewRequest("GET", "/api/workflows", nil)
    reqListWf.Header.Set("Authorization", "Bearer "+userB_Token)
    r.ServeHTTP(wListWf, reqListWf)

    var listWfRes map[string]any
    json.Unmarshal(wListWf.Body.Bytes(), &listWfRes)
    wfs := listWfRes["workflows"].([]any)
    if len(wfs) != 0 {
        t.Fatalf("Esperado 0 workflows na lista do User B, obteve %d", len(wfs))
    }
}

// 11. Admin Privacy Boundary Test
func TestAdminPrivacyBoundary(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    r, cfg, _, pool, _ := setupTestServer(db)
    defer pool.Stop()

    userA_ID, _ := createTestUserWithRole(db, cfg, "User A Confidential", "user_confidential@autoyetu.com", "password", "user")
    _, adminToken := createTestUserWithRole(db, cfg, "Admin Privacy", "admin_privacy@autoyetu.com", "password", "admin")

    wfA := model.Workflow{
        ID:     "11111111-aaaa-1111-aaaa-333333333333",
        Name:   "Workflow Confidencial",
        UserID: userA_ID,
    }
    db.Create(&wfA)

    confidentialExec := model.Execution{
        ID:         "33333333-aaaa-3333-aaaa-333333333333",
        WorkflowID: wfA.ID,
        UserID:     userA_ID,
        Status:     "SUCCESS",
        Output:     []byte(`{"confidential_api_token":"sk-secret-payload-12345"}`),
    }
    if err := db.Create(&confidentialExec).Error; err != nil {
        t.Fatalf("Falha ao criar execução confidencial em TestAdminPrivacyBoundary: %v", err)
    }

    wExec := httptest.NewRecorder()
    reqExec, _ := http.NewRequest("GET", "/api/executions/"+confidentialExec.ID, nil)
    reqExec.Header.Set("Authorization", "Bearer "+adminToken)
    r.ServeHTTP(wExec, reqExec)

    if wExec.Code != http.StatusForbidden {
        t.Fatalf("Esperado 403 Forbidden quando Admin tenta visualizar payload confidencial de execução, obteve %d", wExec.Code)
    }

    wMetrics := httptest.NewRecorder()
    reqMetrics, _ := http.NewRequest("GET", "/api/metrics", nil)
    reqMetrics.Header.Set("Authorization", "Bearer "+adminToken)
    r.ServeHTTP(wMetrics, reqMetrics)

    if wMetrics.Code != http.StatusOK {
        t.Fatalf("Esperado 200 OK para Admin em /api/metrics, obteve %d", wMetrics.Code)
    }

    var metricsRes map[string]any
    json.Unmarshal(wMetrics.Body.Bytes(), &metricsRes)
    if metricsRes["role"] != "admin" {
        t.Fatalf("Esperado role 'admin' nas métricas do Admin")
    }
    if _, exists := metricsRes["total_users"]; !exists {
        t.Fatalf("Esperado campo 'total_users' nas métricas do Admin")
    }
}

// 12. Workflow Versioning & Webhook Security E2E Test
func TestWorkflowVersioningAndWebhookSecurity(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    r, cfg, _, pool, _ := setupTestServer(db)
    defer pool.Stop()

    testServer := httptest.NewServer(r)
    defer testServer.Close()

    _, token := createTestUserWithRole(db, cfg, "Version User", "version@autoyetu.com", "password", "user")

    wCreate := httptest.NewRecorder()
    reqCreate, _ := http.NewRequest("POST", "/api/workflows", bytes.NewBufferString(`{"name":"Versioning WF"}`))
    reqCreate.Header.Set("Content-Type", "application/json")
    reqCreate.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wCreate, reqCreate)

    var wfRes map[string]any
    json.Unmarshal(wCreate.Body.Bytes(), &wfRes)
    wfID := wfRes["id"].(string)
    secret := wfRes["webhook_secret"].(string)

    if wfRes["active_version"].(float64) != 0 || wfRes["draft_version"].(float64) != 1 {
        t.Fatalf("Workflow recém-criado deveria ter active_version=0 e draft_version=1")
    }

    wHook1 := httptest.NewRecorder()
    reqHook1, _ := http.NewRequest("POST", "/api/webhooks/"+wfID, bytes.NewBufferString(`{}`))
    r.ServeHTTP(wHook1, reqHook1)
    if wHook1.Code != http.StatusForbidden {
        t.Fatalf("Esperado 403 ao chamar webhook de workflow não publicado, obteve %d", wHook1.Code)
    }

    updatePayload := `{
        "nodes": [
            {"id":"node-1","name":"Trigger","type":"WEBHOOK_TRIGGER","data":{}},
            {"id":"node-2","name":"HTTP","type":"HTTP_REQUEST","data":{"method":"GET","url":"http://test.com"}}
        ],
        "connections": [
            {"from_node_id":"node-1","to_node_id":"node-2"}
        ]
    }`
    wUpdate := httptest.NewRecorder()
    reqUpdate, _ := http.NewRequest("PUT", "/api/workflows/"+wfID, bytes.NewBufferString(updatePayload))
    reqUpdate.Header.Set("Content-Type", "application/json")
    reqUpdate.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wUpdate, reqUpdate)
    if wUpdate.Code != http.StatusOK {
        t.Fatalf("Falha ao atualizar workflow (rascunho): %d %s", wUpdate.Code, wUpdate.Body.String())
    }

    wPub := httptest.NewRecorder()
    reqPub, _ := http.NewRequest("POST", "/api/workflows/"+wfID+"/publish", nil)
    reqPub.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wPub, reqPub)
    if wPub.Code != http.StatusOK {
        t.Fatalf("Falha ao publicar workflow: %d %s", wPub.Code, wPub.Body.String())
    }

    wHook2 := httptest.NewRecorder()
    reqHook2, _ := http.NewRequest("POST", "/api/webhooks/"+wfID, bytes.NewBufferString(`{"data":"test"}`))
    r.ServeHTTP(wHook2, reqHook2)
    if wHook2.Code != http.StatusUnauthorized {
        t.Fatalf("Esperado 401 ao chamar webhook sem assinatura, obteve %d", wHook2.Code)
    }

    payload := []byte(`{"data":"test"}`)
    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write(payload)
    sig := hex.EncodeToString(mac.Sum(nil))

    wHook3 := httptest.NewRecorder()
    reqHook3, _ := http.NewRequest("POST", "/api/webhooks/"+wfID, bytes.NewBuffer(payload))
    reqHook3.Header.Set("X-Autoyetu-Signature", sig)
    r.ServeHTTP(wHook3, reqHook3)

    if wHook3.Code != http.StatusOK {
        t.Fatalf("Esperado 200 OK ao chamar webhook publicado e assinado, obteve %d: %s", wHook3.Code, wHook3.Body.String())
    }

    wUpdate2 := httptest.NewRecorder()
    reqUpdate2, _ := http.NewRequest("PUT", "/api/workflows/"+wfID, bytes.NewBufferString(updatePayload))
    reqUpdate2.Header.Set("Content-Type", "application/json")
    reqUpdate2.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wUpdate2, reqUpdate2)
    if wUpdate2.Code != http.StatusOK {
        t.Fatalf("Falha ao atualizar workflow (novo rascunho): %d %s", wUpdate2.Code, wUpdate2.Body.String())
    }

    var wfUpdated map[string]any
    json.Unmarshal(wUpdate2.Body.Bytes(), &wfUpdated)

    draftVer, okDraft := wfUpdated["draft_version"].(float64)
    activeVer, okActive := wfUpdated["active_version"].(float64)

    if !okDraft || !okActive || draftVer != 2 || activeVer != 1 {
        t.Fatalf("Esperado Draft 2 e Active 1 após editar workflow publicado, obteve Draft %v e Active %v", wfUpdated["draft_version"], wfUpdated["active_version"])
    }
}

// 13. Pause and Resume Workflow E2E Test
func TestPauseAndResumeWorkflow(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    r, cfg, _, pool, _ := setupTestServer(db)
    defer pool.Stop()

    // Servidor de mock para o node HTTP Request não falhar por DNS
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`{"status":"ok"}`))
    }))
    defer ts.Close()

    _, token := createTestUserWithRole(db, cfg, "Pause User", "pause@autoyetu.com", "password", "user")

    wCreate := httptest.NewRecorder()
    reqCreate, _ := http.NewRequest("POST", "/api/workflows", bytes.NewBufferString(`{"name":"Pause WF"}`))
    reqCreate.Header.Set("Content-Type", "application/json")
    reqCreate.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wCreate, reqCreate)

    var wfRes map[string]any
    json.Unmarshal(wCreate.Body.Bytes(), &wfRes)
    wfID := wfRes["id"].(string)

    // O URL do node HTTP agora aponta para o servidor de mock local
    updatePayload := fmt.Sprintf(`{
        "nodes": [
            {"id":"11111111-1111-1111-1111-111111111111","name":"Trigger","type":"MANUAL_TRIGGER","data":{}},
            {"id":"22222222-2222-2222-2222-222222222222","name":"Wait","type":"WAIT_APPROVAL","data":{}},
            {"id":"33333333-3333-3333-3333-333333333333","name":"HTTP","type":"HTTP_REQUEST","data":{"method":"GET","url":"%s"}}
        ],
        "connections": [
            {"from_node_id":"11111111-1111-1111-1111-111111111111","to_node_id":"22222222-2222-2222-2222-222222222222"},
            {"from_node_id":"22222222-2222-2222-2222-222222222222","to_node_id":"33333333-3333-3333-3333-333333333333"}
        ]
    }`, ts.URL)

    wUpdate := httptest.NewRecorder()
    reqUpdate, _ := http.NewRequest("PUT", "/api/workflows/"+wfID, bytes.NewBufferString(updatePayload))
    reqUpdate.Header.Set("Content-Type", "application/json")
    reqUpdate.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wUpdate, reqUpdate)

    wExec := httptest.NewRecorder()
    reqExec, _ := http.NewRequest("POST", "/api/workflows/"+wfID+"/execute", nil)
    reqExec.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wExec, reqExec)

    var execRes map[string]any
    json.Unmarshal(wExec.Body.Bytes(), &execRes)
    execID := execRes["execution_id"].(string)

    var exec model.Execution
    for i := 0; i < 25; i++ {
        time.Sleep(200 * time.Millisecond)
        err := db.First(&exec, "id = ?", execID).Error
        if err == nil && exec.Status == "PAUSED" {
            break
        }
    }
    if exec.Status != "PAUSED" {
        t.Fatalf("Esperado que execução pausasse, obteve status: %s", exec.Status)
    }

    wResume := httptest.NewRecorder()
    reqResume, _ := http.NewRequest("POST", "/api/executions/"+execID+"/resume", nil)
    reqResume.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wResume, reqResume)
    if wResume.Code != http.StatusOK {
        t.Fatalf("Falha ao aprovar execução: %d %s", wResume.Code, wResume.Body.String())
    }

    var finalExec model.Execution
    for i := 0; i < 25; i++ {
        time.Sleep(200 * time.Millisecond)
        err := db.First(&finalExec, "id = ?", execID).Error
        if err == nil && (finalExec.Status == "SUCCESS" || finalExec.Status == "FAILED") {
            break
        }
    }
    if finalExec.Status != "SUCCESS" {
        t.Fatalf("Esperado que execução concluísse com sucesso após resume, obteve: %s (erro: %v)", finalExec.Status, finalExec.Error)
    }
}

// 14. Sub-workflow (Call Workflow) E2E Test
func TestCallWorkflowExecution(t *testing.T) {
    db := setupTestDB(t)
    if db == nil {
        return
    }
    r, cfg, _, pool, _ := setupTestServer(db)
    defer pool.Stop()

    // Servidor de mock que o workflow FILHO vai chamar
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`{"status":"child_success"}`))
    }))
    defer ts.Close()

    _, token := createTestUserWithRole(db, cfg, "Call Wf User", "callwf@autoyetu.com", "password", "user")

    // 1. Criar Workflow FILHO (WF B)
    wCreateChild := httptest.NewRecorder()
    reqCreateChild, _ := http.NewRequest("POST", "/api/workflows", bytes.NewBufferString(`{"name":"Child WF"}`))
    reqCreateChild.Header.Set("Content-Type", "application/json")
    reqCreateChild.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wCreateChild, reqCreateChild)

    var childWfRes map[string]any
    json.Unmarshal(wCreateChild.Body.Bytes(), &childWfRes)
    childWfID := childWfRes["id"].(string)

    childPayload := fmt.Sprintf(`{
        "nodes": [
            {"id":"c-node-1","name":"Trigger","type":"MANUAL_TRIGGER","data":{}},
            {"id":"c-node-2","name":"HTTP","type":"HTTP_REQUEST","data":{"method":"GET","url":"%s"}}
        ],
        "connections": [
            {"from_node_id":"c-node-1","to_node_id":"c-node-2"}
        ]
    }`, ts.URL)

    wUpdChild := httptest.NewRecorder()
    reqUpdChild, _ := http.NewRequest("PUT", "/api/workflows/"+childWfID, bytes.NewBufferString(childPayload))
    reqUpdChild.Header.Set("Content-Type", "application/json")
    reqUpdChild.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wUpdChild, reqUpdChild)
    if wUpdChild.Code != http.StatusOK {
        t.Fatalf("Falha ao atualizar child workflow: %d %s", wUpdChild.Code, wUpdChild.Body.String())
    }

    // 2. Criar Workflow PAI (WF A) que chama o FILHO
    wCreateParent := httptest.NewRecorder()
    reqCreateParent, _ := http.NewRequest("POST", "/api/workflows", bytes.NewBufferString(`{"name":"Parent WF"}`))
    reqCreateParent.Header.Set("Content-Type", "application/json")
    reqCreateParent.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wCreateParent, reqCreateParent)

    var parentWfRes map[string]any
    json.Unmarshal(wCreateParent.Body.Bytes(), &parentWfRes)
    parentWfID := parentWfRes["id"].(string)

    parentPayload := fmt.Sprintf(`{
        "nodes": [
            {"id":"p-node-1","name":"Trigger","type":"MANUAL_TRIGGER","data":{}},
            {"id":"p-node-2","name":"Call Child","type":"CALL_WORKFLOW","data":{"workflowId":"%s"}}
        ],
        "connections": [
            {"from_node_id":"p-node-1","to_node_id":"p-node-2"}
        ]
    }`, childWfID)

    wUpdParent := httptest.NewRecorder()
    reqUpdParent, _ := http.NewRequest("PUT", "/api/workflows/"+parentWfID, bytes.NewBufferString(parentPayload))
    reqUpdParent.Header.Set("Content-Type", "application/json")
    reqUpdParent.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wUpdParent, reqUpdParent)
    if wUpdParent.Code != http.StatusOK {
        t.Fatalf("Falha ao atualizar parent workflow: %d %s", wUpdParent.Code, wUpdParent.Body.String())
    }

    // 3. Executar o PAI
    wExec := httptest.NewRecorder()
    reqExec, _ := http.NewRequest("POST", "/api/workflows/"+parentWfID+"/execute", nil)
    reqExec.Header.Set("Authorization", "Bearer "+token)
    r.ServeHTTP(wExec, reqExec)

    var execRes map[string]any
    json.Unmarshal(wExec.Body.Bytes(), &execRes)
    parentExecID := execRes["execution_id"].(string)

    // 4. Aguardar que o PAI termine (ele vai pausar, o filho corre, e ele retoma)
    var parentExec model.Execution
    for i := 0; i < 40; i++ { // Até 8 segundos
        time.Sleep(200 * time.Millisecond)
        err := db.First(&parentExec, "id = ?", parentExecID).Error
        if err == nil && (parentExec.Status == "SUCCESS" || parentExec.Status == "FAILED") {
            break
        }
    }

    if parentExec.Status != "SUCCESS" {
        t.Fatalf("Esperado que execução do pai concluísse com sucesso, obteve: %s (erro: %v)", parentExec.Status, parentExec.Error)
    }

    // 5. Verificar a execução do FILHO no banco de dados
    var childExec model.Execution
    if err := db.First(&childExec, "parent_execution_id = ?", parentExecID).Error; err != nil {
        t.Fatalf("Execução filha não encontrada para o pai %s: %v", parentExecID, err)
    }

    if childExec.Status != "SUCCESS" {
        t.Fatalf("Esperado que execução filha concluísse com sucesso, obteve: %s", childExec.Status)
    }

    // 6. Verificar se o Output do PAI contém o resultado do FILHO
    var parentOutput map[string]any
    json.Unmarshal(parentExec.Output, &parentOutput)

    // O Filho retorna o seu contexto final, que inclui o mapa "httpRequest"
    httpReqMap, ok := parentOutput["httpRequest"].(map[string]any)
    if !ok {
        t.Fatalf("Esperado que output do pai contivesse o mapa 'httpRequest' do filho, obteve: %v", parentOutput)
    }

    httpResp, ok := httpReqMap["httpResponse"].(map[string]any)
    if !ok {
        t.Fatalf("Esperado que httpRequest contivesse httpResponse, obteve: %v", httpReqMap)
    }

    data, ok := httpResp["data"].(map[string]any)
    if !ok || data["status"] != "child_success" {
        t.Fatalf("Esperado que data.status=child_success, obteve: %v", httpResp["data"])
    }
}*/
```

---

