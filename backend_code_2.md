# Merged Backend Go Files

Total files: 67

---

## `backend/cmd/api/main.go`

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/handler"
	"github.com/gelsoncosta/autoyetu/internal/logger"
	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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

    db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
    if err != nil {
        log.Fatalf("Falha ao conectar ao banco PostgreSQL: %v", err)
    }

    err = db.AutoMigrate(
        &model.User{},
        &model.Workflow{},
        &model.Node{},
        &model.Connection{},
        &model.Credential{},
        &model.OAuthApp{},
        &model.Execution{},
        &model.ExecutionLog{},
        &model.ScheduledWorkflow{},
        &model.NodeIOData{},
        &model.CustomNode{},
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

    if err := redis.Init(cfg.RedisURL); err != nil {
        log.Printf("Aviso: Redis indisponível. Durabilidade cross-processo desativada.")
    }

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

    engine := orchestrator.NewEngine(db)
    for nodeType, execFn := range nodeRegistry.AllExecutors() {
        engine.Register(nodeType, execFn)
    }

    // WorkerPool agora recebe db, engine e wsHub para poder consumir do Redis e executar
    pool := orchestrator.NewWorkerPool(10, db, engine, wsHub)
    pool.Start()
    defer pool.Stop()

    integrity := orchestrator.NewIntegrityChecker(db)
    integrity.RepairOrphanedExecutions(context.Background())

    recovery := orchestrator.NewRecoveryAgent(db, engine, pool, wsHub)
    recovery.Start()
    defer recovery.Stop()
    recovery.RecoverStuckExecutions()

    retention := orchestrator.NewRetentionService(db)
    retention.Start()
    defer retention.Stop()

    sched := scheduler.NewScheduler(db, func(ctx context.Context, workflowID string) error {
        var wf model.Workflow
        if err := db.First(&wf, "id = ?", workflowID).Error; err != nil {
            return err
        }

        execution := model.Execution{
            ID:         uuid.New().String(),
            WorkflowID: workflowID,
            UserID:     wf.UserID,
            Status:     "QUEUED",
            StartedAt:  time.Now(),
        }
        if err := db.Create(&execution).Error; err != nil {
            return err
        }

        if !pool.Submit(orchestrator.Job{
            ExecutionID: execution.ID,
            WorkflowID:  workflowID,
            UserID:      wf.UserID,
        }) {
            return fmt.Errorf("fila cheia ou redis indisponível")
        }
        return nil
    })
    sched.Start()
    defer sched.Stop()

    r := gin.Default()

    r.Use(func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    })

    authHandler := handler.NewAuthHandler(db, cfg)
    userHandler := handler.NewUserHandler(db)
    workflowHandler := handler.NewWorkflowHandler(db)
    credentialHandler := handler.NewCredentialHandler(db)
    executionHandler := handler.NewExecutionHandler(db,pool)
    executeHandler := handler.NewExecuteHandler(db, engine, pool, wsHub)
    scheduleHandler := handler.NewScheduleHandler(sched)
    logHandler := handler.NewLogHandler(db)
    metricsHandler := handler.NewMetricsHandler(db, pool)
    nodeTypesHandler := handler.NewNodeTypesHandler(nodeRegistry)
    suggestionsHandler := handler.NewTemplateSuggestionsHandler(db, nodeRegistry)
    customNodeHandler := handler.NewCustomNodeHandler(db, nodeRegistry, engine)
    oauthHandler := handler.NewOAuthHandler(db, wsHub)


    r.POST("/api/auth/register", authHandler.Register)
    r.POST("/api/auth/login", authHandler.Login)

    webhookHandler := handler.NewWebhookHandler(db, engine, pool, wsHub)
    r.POST("/api/webhooks/:workflowId", webhookHandler.Trigger)

    r.GET("/api/ws", func(c *gin.Context) {
        wsHub.HandleWebSocket(c, cfg.JWTSecret)
    })

    r.GET("/api/node-types", nodeTypesHandler.List)
    r.GET("/api/template-suggestions", suggestionsHandler.GetSuggestions)
    r.GET("/api/node-types/:type", nodeTypesHandler.Get)

    r.GET("/api/oauth/callback", oauthHandler.Callback)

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

        auth.POST("/oauth-apps", oauthHandler.RegisterApp)
        auth.GET("/oauth-apps", oauthHandler.ListApps)
        auth.GET("/oauth-apps/:appId/connect", oauthHandler.Connect)
        auth.PUT("/oauth-apps/:appId", oauthHandler.UpdateApp)
        auth.DELETE("/oauth-apps/:appId", oauthHandler.DeleteApp)

        auth.POST("/custom-nodes", customNodeHandler.Create)
        auth.GET("/custom-nodes", customNodeHandler.List)
        auth.GET("/custom-nodes/:id", customNodeHandler.Get)
        auth.PUT("/custom-nodes/:id", customNodeHandler.Update)
        auth.DELETE("/custom-nodes/:id", customNodeHandler.Delete)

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

## `backend/internal/config/config.go`

```go
package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DatabaseURL   string
	RedisURL      string
	JWTSecret     string
	EncryptionKey string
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
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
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

	c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}
```

---

## `backend/internal/handler/credential.go`

```go
package handler

import (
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
		ID:     uuid.New().String(),
		Name:   req.Name,
		Value:  encryptedValue,
		Type:   req.Type,
		UserID: userID,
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
	id := c.Param("id")

	var cred model.Credential
	if err := h.db.Where("id = ?", id).First(&cred).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
		return
	}

	if cred.UserID != userID {
		if role == "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Administradores não têm acesso às chaves e credenciais confidenciais dos utilizadores."})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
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
	userID := c.GetUint("userID")

	var creds []model.Credential
	h.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&creds)

	for i := range creds {
		creds[i].Value = "***"
	}

	c.JSON(http.StatusOK, gin.H{"credentials": creds})
}

func (h *CredentialHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	id := c.Param("id")

	var cred model.Credential
	if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&cred).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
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
	userID := c.GetUint("userID")
	id := c.Param("id")

	result := h.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Credential{})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "credencial eliminada"})
}
```

---

## `backend/internal/handler/custom_nodes.go`

```go
package handler

import (
	"encoding/json"
	"net/http"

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
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Não autorizado"})
		return
	}

	var input struct {
		Name            string               `json:"name" binding:"required"`
		Type            model.CustomNodeType `json:"type" binding:"required"`
		Descriptor      model.JSON           `json:"descriptor" binding:"required"`
		ExecutionConfig model.JSON           `json:"execution_config" binding:"required"`
		IsPublic        bool                 `json:"is_public"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos", "details": err.Error()})
		return
	}

	customNode := model.CustomNode{
		ID:              uuid.New().String(),
		UserID:          userID.(uint),
		Name:            input.Name,
		Type:            input.Type,
		Descriptor:      input.Descriptor,
		ExecutionConfig: input.ExecutionConfig,
		IsPublic:        input.IsPublic,
	}

	if err := h.db.Create(&customNode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar custom node"})
		return
	}

	// Dynamic registration
	h.registerCustomNode(customNode)

	c.JSON(http.StatusCreated, customNode)
}

func (h *CustomNodeHandler) List(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Não autorizado"})
		return
	}

	var customNodes []model.CustomNode
	// Fetch user's nodes OR public nodes
	if err := h.db.Where("user_id = ? OR is_public = ?", userID.(uint), true).Find(&customNodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao listar custom nodes"})
		return
	}

	c.JSON(http.StatusOK, customNodes)
}

func (h *CustomNodeHandler) Get(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("userID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (user_id = ? OR is_public = ?)", id, userID.(uint), true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	c.JSON(http.StatusOK, customNode)
}

func (h *CustomNodeHandler) Update(c *gin.Context) {
	id := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Não autorizado"})
		return
	}

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND user_id = ?", id, userID.(uint)).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado ou sem permissão"})
		return
	}

	var input struct {
		Name            string               `json:"name"`
		Type            model.CustomNodeType `json:"type"`
		Descriptor      model.JSON           `json:"descriptor"`
		ExecutionConfig model.JSON           `json:"execution_config"`
		IsPublic        bool                 `json:"is_public"`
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
		updates["descriptor"] = input.Descriptor
	}
	if input.ExecutionConfig != nil {
		updates["execution_config"] = input.ExecutionConfig
	}
	updates["is_public"] = input.IsPublic

	if err := h.db.Model(&customNode).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar custom node"})
		return
	}

	// Refresh registration
	h.registerCustomNode(customNode)

	c.JSON(http.StatusOK, customNode)
}

func (h *CustomNodeHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Não autorizado"})
		return
	}

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND user_id = ?", id, userID.(uint)).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado ou sem permissão"})
		return
	}

	if err := h.db.Delete(&customNode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao eliminar custom node"})
		return
	}

	// Unregister dynamically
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
    workflowID := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND user_id = ?", workflowID, userID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    // Por defeito, a execução manual via UI usa o Rascunho (DraftVersion).
    // Se o user passar ?version=active, usa a publicada.
    version := workflow.DraftVersion
    if c.Query("version") == "active" && workflow.ActiveVersion > 0 {
        version = workflow.ActiveVersion
    }

    var nodes []model.Node
    var connections []model.Connection
    h.db.Where("workflow_id = ? AND version = ?", workflowID, version).Find(&nodes)
    h.db.Where("workflow_id = ? AND version = ?", workflowID, version).Find(&connections)

    // Validar se o trigger está conectado a pelo menos um node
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

    execution := model.Execution{
        ID:         uuid.New().String(),
        WorkflowID: workflowID,
        UserID:     userID,
        Version:    version,
        Status:     "QUEUED",
        StartedAt:  time.Now(),
    }
    if err := h.db.Create(&execution).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução"})
        return
    }

    job := orchestrator.Job{
        ExecutionID: execution.ID,
        WorkflowID:  workflowID,
        UserID:      userID,
        Version:     version,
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
            _, err := h.engine.Execute(context.Background(), workflowID, execution.ID, engineNodes, engineConns, userID, h.sseHub)
            if err != nil && h.sseHub != nil {
                h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", Status: "failed"})
            } else if h.sseHub != nil {
                h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", Status: "success"})
            }
        }()
    }

    c.JSON(http.StatusAccepted, gin.H{
        "execution_id": execution.ID,
        "status":       "QUEUED",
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

// List - Lista apenas as execuções do próprio utilizador autenticado
func (h *ExecutionHandler) List(c *gin.Context) {
    userID := c.GetUint("userID")

    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    if page < 1 {
        page = 1
    }
    if limit < 1 || limit > 100 {
        limit = 10
    }
    offset := (page - 1) * limit

    var executions []model.Execution
    h.db.
        Preload("Workflow").
        Where("user_id = ?", userID).
        Order("started_at DESC").
        Limit(limit).
        Offset(offset).
        Find(&executions)

    var total int64
    h.db.
        Model(&model.Execution{}).
        Where("user_id = ?", userID).
        Count(&total)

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
    id := c.Param("id")

    var execution model.Execution
    if err := h.db.
        Preload("Workflow").
        Where("id = ?", id).
        First(&execution).Error; err != nil {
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
    id := c.Param("id")

    var execution model.Execution
    if err := h.db.Where("id = ?", id).First(&execution).Error; err != nil {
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
    })
    if !submitted {
        c.JSON(http.StatusServiceUnavailable, gin.H{"error": "fila Redis cheia ou indisponível"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "execução retomada com sucesso"})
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
	executionID := c.Param("id")

	var execution model.Execution
	if err := h.db.Where("id = ?", executionID).First(&execution).Error; err != nil {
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
	executionID := c.Param("id")
	nodeID := c.Param("nodeId")

	var execution model.Execution
	if err := h.db.Where("id = ?", executionID).First(&execution).Error; err != nil {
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
	ctx := context.Background()

	// Se for Admin: retorna métricas gerais do sistema (sem payloads ou dados confidenciais)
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
		if stats["queue_size"] > 0 {
			load = float64(stats["queue_used"]) / float64(stats["queue_size"]) * 100.0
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
			"load_percentage":    load,
			"total_users":        totalUsers,
			"total_workflows":    totalWorkflows,
			"total_executions":   totalExecutions,
			"nodes_executed":     nodesExecuted,
			"workflows_executed": workflowsExecuted,
		})
		return
	}

	// Se for Utilizador Normal: métricas escopadas apenas ao seu próprio usuário
	var userWorkflows int64
	var userExecutions int64
	var userSuccessExecutions int64
	var userFailedExecutions int64

	if h.db != nil {
		h.db.Model(&model.Workflow{}).Where("user_id = ?", userID).Count(&userWorkflows)
		h.db.Model(&model.Execution{}).Where("user_id = ?", userID).Count(&userExecutions)
		h.db.Model(&model.Execution{}).Where("user_id = ? AND status = ?", userID, "SUCCESS").Count(&userSuccessExecutions)
		h.db.Model(&model.Execution{}).Where("user_id = ? AND status = ?", userID, "FAILED").Count(&userFailedExecutions)
	}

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

// List returns all registered node descriptors grouped by category.
// GET /api/node-types
func (h *NodeTypesHandler) List(c *gin.Context) {
	descriptors := h.registry.AllDescriptors()

	// Group by category for easier frontend consumption
	grouped := make(map[string][]node_definition.NodeDescriptor)
	for _, desc := range descriptors {
		grouped[desc.Category] = append(grouped[desc.Category], desc)
	}

	c.JSON(http.StatusOK, gin.H{
		"nodeTypes": descriptors,
		"grouped":   grouped,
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
        Name:         req.Name,
        ClientID:     req.ClientID,
        ClientSecret: req.ClientSecret, // Será encriptado pelo hook BeforeCreate
        AuthURL:      req.AuthURL,
        TokenURL:     req.TokenURL,
        Scopes:       req.Scopes,
    }

    if err := h.db.Create(&app).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao cadastrar app"})
        return
    }

    app.ClientSecret = "" // Não retornar o secret
    c.JSON(http.StatusCreated, app)
}

// ListApps - Lista as apps OAuth2 do usuário
func (h *OAuthHandler) ListApps(c *gin.Context) {
    userID := c.GetUint("userID")
    var apps []model.OAuthApp
    h.db.Where("user_id = ?", userID).Find(&apps)

    for i := range apps {
        apps[i].ClientSecret = ""
    }
    c.JSON(http.StatusOK, gin.H{"apps": apps})
}

// Connect - Inicia o fluxo OAuth2 retornando a URL de autorização
func (h *OAuthHandler) Connect(c *gin.Context) {
    userID := c.GetUint("userID")
    appID := c.Param("appId")

    var app model.OAuthApp
    if err := h.db.Where("id = ? AND user_id = ?", appID, userID).First(&app).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "App não encontrada"})
        return
    }

    // A URL de callback deve apontar para o nosso backend
    // Em produção, isso viria do config (ex: cfg.BaseURL)
    redirectURL := fmt.Sprintf("http://localhost:8080/api/oauth/callback")
    
    // O state protege contra CSRF e carrega quem iniciou o fluxo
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

    // Extrai o App ID do state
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

    // Salva a credencial OAuth2 no banco
    encAccess, _ := encryption.Encrypt(token.AccessToken)
    encRefresh, _ := encryption.Encrypt(token.RefreshToken)
    expiry := token.Expiry

    cred := model.Credential{
        ID:           uuid.New().String(),
        Name:         fmt.Sprintf("%s OAuth Connection", app.Name),
        UserID:       app.UserID,
        Type:         "oauth2",
        Provider:     app.Name,
        OAuthAppID:   &app.ID,
        AccessToken:  &encAccess,
        RefreshToken: &encRefresh,
        TokenExpiry:  &expiry,
    }

    if err := h.db.Create(&cred).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao salvar credencial"})
        return
    }

    // Avisa o frontend via WebSocket que a conexão foi um sucesso
    if h.wsHub != nil {
        h.wsHub.BroadcastToUser(app.UserID, realtime.Event{
            Type:    "oauth-success",
            Message: fmt.Sprintf("Conectado a %s com sucesso!", app.Name),
            Data:    cred.ID,
        })
    }

    // Fecha o popup no frontend
    c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`
        <script>window.close();</script>
    `))
}

// UpdateApp - Atualiza uma aplicação OAuth2 existente
func (h *OAuthHandler) UpdateApp(c *gin.Context) {
    userID := c.GetUint("userID")
    appID := c.Param("appId")

    var app model.OAuthApp
    if err := h.db.Where("id = ? AND user_id = ?", appID, userID).First(&app).Error; err != nil {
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
    userID := c.GetUint("userID")
    appID := c.Param("appId")

    var app model.OAuthApp
    if err := h.db.Where("id = ? AND user_id = ?", appID, userID).First(&app).Error; err != nil {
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

	"github.com/gin-gonic/gin"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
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
		// Load workflow connections
		var workflow model.Workflow
		if err := h.db.Preload("Nodes").Preload("Connections").First(&workflow, "id = ?", workflowID).Error; err == nil {
			var nodes []orchestrator.NodeData
			for _, n := range workflow.Nodes {
				nodes = append(nodes, orchestrator.NodeData{ID: n.ID, Type: n.Type, Data: n.Data})
			}
			var conns []orchestrator.ConnectionData
			for _, c := range workflow.Connections {
				conns = append(conns, orchestrator.ConnectionData{
					FromNodeID: c.FromNodeID,
					ToNodeID:   c.ToNodeID,
				})
			}

			// Do a BFS backwards from nodeId to find predecessors
			predecessors := getPredecessors(nodeID, conns)
			
			for _, predID := range predecessors {
				var predNode *model.Node
				for _, n := range workflow.Nodes {
					if n.ID == predID {
						predNode = &n
						break
					}
				}
				if predNode != nil {
					// Check if it's an action node with a variableName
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
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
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

func (h *WebhookHandler) Trigger(c *gin.Context) {
    workflowID := c.Param("workflowId")

    var workflow model.Workflow
    if err := h.db.Where("id = ?", workflowID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    if workflow.ActiveVersion == 0 {
        c.JSON(http.StatusForbidden, gin.H{"error": "workflow não está publicado"})
        return
    }

    c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)
    
    body, err := io.ReadAll(c.Request.Body)
    if err != nil {
        c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload excede o limite máximo de 10MB"})
        return
    }
    defer c.Request.Body.Close()

    if workflow.WebhookSecret != "" {
        sig := c.GetHeader("X-Autoyetu-Signature")
        if sig == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "header X-Autoyetu-Signature em falta"})
            return
        }

        mac := hmac.New(sha256.New, []byte(workflow.WebhookSecret))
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
        UserID:     workflow.UserID,
        Version:    workflow.ActiveVersion,
        Status:     "QUEUED",
        StartedAt:  time.Now(),
    }
    if err := h.db.Create(&execution).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução"})
        return
    }

    webhookData := map[string]any{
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
            UserID:         workflow.UserID,
            Version:        workflow.ActiveVersion,
            InitialContext: webhookData,
        })
        if !submitted {
            c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
            return
        }
    } else {
        // Fallback em memória se o pool não existir
        var nodes []orchestrator.NodeData
        var connections []orchestrator.ConnectionData
        // Em modo fallback, não carregamos os nodes aqui porque o engine não está a ser chamado pelo pool.
        // Apenas passamos o contexto inicial.
        go func() {
            _, err := h.engine.ExecuteWithInitialContext(context.Background(), workflowID, execution.ID, nodes, connections, workflow.UserID, h.wsHub, webhookData)
            if err != nil {
                h.wsHub.BroadcastToUser(workflow.UserID, realtime.Event{Type: "execution-completed", Status: "failed"})
                return
            }
            h.wsHub.BroadcastToUser(workflow.UserID, realtime.Event{Type: "execution-completed", Status: "success"})
        }()
    }

    c.JSON(http.StatusOK, gin.H{
        "message":      "webhook recebido, execução iniciada",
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
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WorkflowHandler struct {
    db *gorm.DB
}

func NewWorkflowHandler(db *gorm.DB) *WorkflowHandler {
    return &WorkflowHandler{db: db}
}

func (h *WorkflowHandler) Create(c *gin.Context) {
    userID := c.GetUint("userID")

    var req struct {
        Name string `json:"name" binding:"required,min=2,max=255"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    workflow := model.Workflow{
        ID:            uuid.New().String(),
        Name:          req.Name,
        UserID:        userID,
        WebhookSecret: uuid.New().String(),
        ActiveVersion: 0,
        DraftVersion:  1,
    }

    if err := h.db.Create(&workflow).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar workflow"})
        return
    }

    c.JSON(http.StatusCreated, workflow)
}

func (h *WorkflowHandler) List(c *gin.Context) {
    userID := c.GetUint("userID")

    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    search := strings.TrimSpace(c.Query("search"))

    if page < 1 {
        page = 1
    }
    if limit < 1 || limit > 100 {
        limit = 10
    }
    offset := (page - 1) * limit

    query := h.db.Model(&model.Workflow{}).Where("user_id = ?", userID)

    if search != "" {
        searchTerm := "%" + strings.ToLower(search) + "%"
        query = query.Where("LOWER(name) LIKE ?", searchTerm)
    }

    var total int64
    query.Count(&total)

    var workflows []model.Workflow
    query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&workflows)

    for i := range workflows {
        h.db.Where("workflow_id = ? AND version = ?", workflows[i].ID, workflows[i].DraftVersion).Find(&workflows[i].Nodes)
        h.db.Where("workflow_id = ? AND version = ?", workflows[i].ID, workflows[i].DraftVersion).Find(&workflows[i].Connections)
    }

    c.JSON(http.StatusOK, gin.H{
        "workflows":  workflows,
        "page":       page,
        "limit":      limit,
        "total":      total,
        "totalPages": (total + int64(limit) - 1) / int64(limit),
    })
}


func (h *WorkflowHandler) Get(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    version := workflow.DraftVersion
    if c.Query("version") == "active" && workflow.ActiveVersion > 0 {
        version = workflow.ActiveVersion
    }

    h.db.Where("workflow_id = ? AND version = ?", id, version).Find(&workflow.Nodes)
    h.db.Where("workflow_id = ? AND version = ?", id, version).Find(&workflow.Connections)

    c.JSON(http.StatusOK, workflow)
}

func (h *WorkflowHandler) Update(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    var req struct {
        Name          *string            `json:"name"`
        WebhookSecret *string            `json:"webhook_secret"`
        Nodes         []model.Node       `json:"nodes"`
        Connections   []model.Connection `json:"connections"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    tx := h.db.Begin()

    // Mapeamento de IDs antigos para novos (se criarmos nova versão de rascunho)
    nodeIDMap := make(map[string]string)

    // Se o rascunho for igual à versão publicada, criamos uma nova versão de rascunho
    if workflow.ActiveVersion > 0 && workflow.ActiveVersion == workflow.DraftVersion {
        newDraft := workflow.DraftVersion + 1

        var existingNodes []model.Node
        tx.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Find(&existingNodes)
        
        var newNodes []model.Node
        for _, n := range existingNodes {
            oldID := n.ID
            newID := uuid.New().String()
            nodeIDMap[oldID] = newID
            
            n.ID = newID
            n.Version = newDraft
            n.CreatedAt = time.Now()
            n.UpdatedAt = time.Now()
            newNodes = append(newNodes, n)
        }
        if len(newNodes) > 0 {
            if err := tx.Create(&newNodes).Error; err != nil {
                tx.Rollback()
                c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao clonar nodes para novo rascunho"})
                return
            }
        }

        var existingConns []model.Connection
        tx.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Find(&existingConns)
        
        var newConns []model.Connection
        for _, c := range existingConns {
            c.ID = uuid.New().String()
            c.Version = newDraft
            // Mapear os IDs das conexões para os novos IDs dos nodes clonados
            if newFromID, ok := nodeIDMap[c.FromNodeID]; ok {
                c.FromNodeID = newFromID
            }
            if newToID, ok := nodeIDMap[c.ToNodeID]; ok {
                c.ToNodeID = newToID
            }
            newConns = append(newConns, c)
        }
        if len(newConns) > 0 {
            if err := tx.Create(&newConns).Error; err != nil {
                tx.Rollback()
                c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao clonar conexões para novo rascunho"})
                return
            }
        }

        workflow.DraftVersion = newDraft
    }

    if req.Name != nil {
        workflow.Name = *req.Name
    }
    if req.WebhookSecret != nil && *req.WebhookSecret != "" {
        workflow.WebhookSecret = *req.WebhookSecret
    }

    if err := tx.Save(&workflow).Error; err != nil {
        tx.Rollback()
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao actualizar workflow"})
        return
    }

    if req.Nodes != nil {
        tx.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Delete(&model.Connection{})
        // Deleta os nodes anteriores da versão de rascunho
        tx.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Delete(&model.Node{})

        // Verifica IDs de versões publicadas para evitar colisão de PK
        var activeNodeIDs []string
        tx.Model(&model.Node{}).Where("workflow_id = ? AND version != ?", id, workflow.DraftVersion).Pluck("id", &activeNodeIDs)
        activeIDMap := make(map[string]bool)
        for _, activeID := range activeNodeIDs {
            activeIDMap[activeID] = true
        }

        for i := range req.Nodes {
            oldID := req.Nodes[i].ID
            newID := oldID
            if newID == "" || activeIDMap[newID] {
                newID = uuid.New().String()
            }
            if oldID != "" && oldID != newID {
                nodeIDMap[oldID] = newID
            }
            
            req.Nodes[i].ID = newID
            req.Nodes[i].WorkflowID = id
            req.Nodes[i].Version = workflow.DraftVersion
        }
        if len(req.Nodes) > 0 {
            if err := tx.Create(&req.Nodes).Error; err != nil {
                tx.Rollback()
                c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao salvar nodes"})
                return
            }
        }

        for i := range req.Connections {
            // Atualiza os IDs das conexões para os novos IDs dos nodes
            if newFromID, ok := nodeIDMap[req.Connections[i].FromNodeID]; ok {
                req.Connections[i].FromNodeID = newFromID
            }
            if newToID, ok := nodeIDMap[req.Connections[i].ToNodeID]; ok {
                req.Connections[i].ToNodeID = newToID
            }

            req.Connections[i].ID = uuid.New().String()
            req.Connections[i].WorkflowID = id
            req.Connections[i].Version = workflow.DraftVersion
        }
        if len(req.Connections) > 0 {
            if err := tx.Create(&req.Connections).Error; err != nil {
                tx.Rollback()
                c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao salvar conexões"})
                return
            }
        }
    }

    tx.Commit()

    h.db.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Find(&workflow.Nodes)
    h.db.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Find(&workflow.Connections)
    c.JSON(http.StatusOK, workflow)
}

// Publish - Promove o rascunho atual a versão publicada
func (h *WorkflowHandler) Publish(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    workflow.ActiveVersion = workflow.DraftVersion
    if err := h.db.Save(&workflow).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao publicar workflow"})
        return
    }

    // Sincroniza agendamentos automáticos dos triggers (POLLING_TRIGGER / CRON_TRIGGER)
    syncWorkflowSchedules(h.db, &workflow)

    c.JSON(http.StatusOK, gin.H{"message": "workflow publicado com sucesso", "active_version": workflow.ActiveVersion})
}

func syncWorkflowSchedules(db *gorm.DB, workflow *model.Workflow) {
    if workflow.ActiveVersion == 0 {
        return
    }

    var nodes []model.Node
    if err := db.Where("workflow_id = ? AND version = ?", workflow.ID, workflow.ActiveVersion).Find(&nodes).Error; err != nil {
        return
    }

    var cronExpr string
    for _, node := range nodes {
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

    if cronExpr != "" {
        var existing model.ScheduledWorkflow
        err := db.Where("workflow_id = ?", workflow.ID).First(&existing).Error
        if err == nil {
            existing.CronExpr = cronExpr
            existing.Enabled = true
            db.Save(&existing)
        } else {
            sched := model.ScheduledWorkflow{
                ID:         uuid.New().String(),
                WorkflowID: workflow.ID,
                CronExpr:   cronExpr,
                Enabled:    true,
                CreatedAt:  time.Now(),
            }
            db.Create(&sched)
        }
    }
}

func (h *WorkflowHandler) Delete(c *gin.Context) {
    userID := c.GetUint("userID")
    id := c.Param("id")

    var workflow model.Workflow
    if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&workflow).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
        return
    }

    h.db.Where("execution_id IN (SELECT id FROM executions WHERE workflow_id = ?)", id).Delete(&model.ExecutionLog{})
    h.db.Where("workflow_id = ?", id).Delete(&model.Execution{})
    h.db.Where("workflow_id = ?", id).Delete(&model.ScheduledWorkflow{})
    h.db.Delete(&workflow)

    c.JSON(http.StatusOK, gin.H{"message": "workflow eliminado"})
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

## `backend/internal/model/credential.go`

```go
package model

import "time"

type Credential struct {
    ID        string    `json:"id" gorm:"type:uuid;primaryKey"`
    Name      string    `json:"name" gorm:"size:255;not null"`
    Value     string    `json:"value,omitempty" gorm:"type:text"` // Usado para api_key/bearer
    Type      string    `json:"type" gorm:"size:50;not null"`    // 'api_key', 'bearer', 'oauth2'
    UserID    uint      `json:"user_id" gorm:"not null"`
    User      User      `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`

    // Relacionamento OAuth2
    OAuthAppID *string  `json:"oauth_app_id,omitempty" gorm:"type:uuid"`
    OAuthApp   *OAuthApp `json:"oauth_app,omitempty" gorm:"foreignKey:OAuthAppID;constraint:OnDelete:SET NULL"`

    // Tokens OAuth2 (Encriptados via handler/service)
    AccessToken  *string    `json:"-" gorm:"type:text"`
    RefreshToken *string    `json:"-" gorm:"type:text"`
    TokenExpiry  *time.Time `json:"token_expiry,omitempty"`
    Provider     string     `json:"provider,omitempty" gorm:"size:50"`

    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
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

// CustomNodeType defines whether a custom node is based on HTTP integration or an expression script.
type CustomNodeType string

const (
	CustomNodeHTTP CustomNodeType = "HTTP"
	CustomNodeExpr CustomNodeType = "EXPR"
)

// CustomNode represents a user-created, no-code node definition.
type CustomNode struct {
	ID              string         `json:"id" gorm:"type:uuid;primaryKey"`
	UserID          uint           `json:"user_id" gorm:"not null"`
	Name            string         `json:"name" gorm:"type:varchar(255);not null"`
	Type            CustomNodeType `json:"type" gorm:"type:varchar(50);not null"`
	Descriptor      JSON           `json:"descriptor" gorm:"type:jsonb;not null"`
	ExecutionConfig JSON           `json:"execution_config" gorm:"type:jsonb;not null"`
	IsPublic        bool           `json:"is_public" gorm:"default:false"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`

	// Optional relations
	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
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
    ID             string         `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID     string         `json:"workflow_id" gorm:"type:uuid;not null"`
    Workflow       Workflow       `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
    UserID         uint           `json:"user_id" gorm:"not null"`
    Version        int            `json:"version" gorm:"default:0"`
    Status         string         `json:"status" gorm:"size:20;default:QUEUED"`
    Error          *string        `json:"error,omitempty" gorm:"type:text"`
    Output         datatypes.JSON `json:"output,omitempty" gorm:"type:jsonb"`
    StartedAt      time.Time      `json:"started_at"`
    CompletedAt    *time.Time     `json:"completed_at,omitempty"`
    
    // Human-in-the-loop
    PausedNodeID   string         `json:"paused_node_id,omitempty" gorm:"size:255"`
    ResumeApproved bool           `json:"resume_approved" gorm:"default:false"`

    // Sub-workflows (Call Workflow) - Usamos ponteiros (*string) para que possam ser NULL na base de dados
    ParentExecutionID *string `json:"parent_execution_id,omitempty" gorm:"type:uuid;index"`
    ParentWorkflowID  *string `json:"parent_workflow_id,omitempty" gorm:"type:uuid"`
    ParentNodeID      string  `json:"parent_node_id,omitempty" gorm:"size:255"`
    ChildExecutionID  *string `json:"child_execution_id,omitempty" gorm:"type:uuid"`

    InngestEventID string         `json:"event_id,omitempty" gorm:"size:255"`
    CreatedAt      time.Time      `json:"created_at"`
    UpdatedAt      time.Time      `json:"updated_at"`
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
    CreatedAt    time.Time  `json:"created_at"`
}

type NodeIOData struct {
    ID          string         `json:"id" gorm:"type:uuid;primaryKey"`
    ExecutionID string         `json:"execution_id" gorm:"index;not null"`
    Execution   Execution      `json:"-" gorm:"foreignKey:ExecutionID;constraint:OnDelete:CASCADE"`
    NodeID      string         `json:"node_id" gorm:"index;not null"`
    RunIndex    int            `json:"run_index" gorm:"default:0"`
    InputData   JSON           `json:"input_data,omitempty" gorm:"type:jsonb"`
    OutputData  JSON           `json:"output_data,omitempty" gorm:"type:jsonb"`
    CreatedAt   time.Time      `json:"created_at"`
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
    User         User      `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
    Name         string    `json:"name" gorm:"size:255;not null"` // Ex: "Minha App do Notion"
    
    ClientID     string    `json:"client_id" gorm:"type:text;not null"`
    ClientSecret string    `json:"client_secret,omitempty" gorm:"type:text;not null"` // Encriptado no hook BeforeCreate/BeforeUpdate
    
    AuthURL      string    `json:"auth_url" gorm:"type:text;not null"`
    TokenURL     string    `json:"token_url" gorm:"type:text;not null"`
    Scopes       string    `json:"scopes" gorm:"type:text"` // Ex: "read:posts write:posts"
    
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

// BeforeCreate hook para encriptar o ClientSecret antes de salvar no banco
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

## `backend/internal/model/workflow.go`

```go
package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// User - Utilizador do sistema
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

// Workflow - Um fluxo de automação
type Workflow struct {
    ID            string       `json:"id" gorm:"type:uuid;primaryKey"`
    Name          string       `json:"name" gorm:"size:255;not null"`
    UserID        uint         `json:"user_id" gorm:"not null"`
    User          User         `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
    Nodes         []Node       `json:"nodes" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
    Connections   []Connection `json:"connections" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
    WebhookSecret string       `json:"webhook_secret,omitempty" gorm:"type:varchar(255)"`
    
    // Versionamento
    ActiveVersion int `json:"active_version" gorm:"default:0"` // 0 significa não publicado
    DraftVersion  int `json:"draft_version" gorm:"default:1"`
    
    CreatedAt     time.Time    `json:"created_at"`
    UpdatedAt     time.Time    `json:"updated_at"`
}

// Node - Um step dentro do workflow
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
    Version      int         `json:"version" gorm:"default:0"` // A que versão do workflow pertence
    CreatedAt    time.Time   `json:"created_at"`
    UpdatedAt    time.Time   `json:"updated_at"`
}

// Custom UnmarshalJSON para suportar tanto position_x/position_y quanto objeto position {x, y}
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

// Custom MarshalJSON para serializar tanto position_x/position_y quanto objeto position {x, y}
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

// Connection - Conexão entre dois nodes
type Connection struct {
    ID         string    `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID string    `json:"workflow_id" gorm:"type:uuid;not null"`
    FromNodeID string    `json:"from_node_id" gorm:"type:uuid;not null"`
    ToNodeID   string    `json:"to_node_id" gorm:"type:uuid;not null"`
    FromOutput string    `json:"from_output" gorm:"default:main"`
    ToInput    string    `json:"to_input" gorm:"default:main"`
    Version    int       `json:"version" gorm:"default:0"` // A que versão do workflow pertence
    CreatedAt  time.Time `json:"created_at"`
}

// JSON - Tipo customizado para campos JSON no Gorm
type JSON map[string]any

// Scan - Implementa a interface sql.Scanner para ler do banco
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

// Value - Implementa a interface driver.Valuer para salvar no banco
func (j JSON) Value() (driver.Value, error) {
    if j == nil {
        return "{}", nil
    }
    return json.Marshal(j)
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

    // ── Actions ───────────────────────────────────────────────
    reg.Register(HTTPRequestDescriptor, executors.HTTPRequest)

    // ── Flow ──────────────────────────────────────────────────
    reg.Register(IfNodeDescriptor, executors.IfExecutor)
    reg.Register(SwitchNodeDescriptor, executors.SwitchExecutor)
    reg.Register(LoopNodeDescriptor, executors.LoopExecutor)
    reg.Register(SplitNodeDescriptor, executors.SplitExecutor)
    reg.Register(MergeNodeDescriptor, executors.MergeExecutor)
    reg.Register(WaitApprovalDescriptor, executors.WaitApprovalExecutor)
    reg.Register(CallWorkflowDescriptor, executors.CallWorkflowExecutor) // Novo node

    // ── Coming Soon ───────────────────────────────────────────
    reg.RegisterComingSoon(GeminiDescriptor)
    reg.RegisterComingSoon(DiscordDescriptor)
    reg.RegisterComingSoon(SlackDescriptor)
    reg.RegisterComingSoon(GoogleFormTriggerDescriptor)
}

// ─── MANUAL TRIGGER ───────────────────────────────────────────

var ManualTriggerDescriptor = NodeDescriptor{
    Type:        "MANUAL_TRIGGER",
    DisplayName: "Manual Trigger",
    Description: "Runs the flow on clicking a button. Good for getting started quickly.",
    Icon:        "mouse-pointer",
    Category:    "trigger",
    Version:     1,
    Inputs:      []PortDef{},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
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
    Type:        "WEBHOOK_TRIGGER",
    DisplayName: "Webhook",
    Description: "Runs the flow when a webhook is received (POST request).",
    Icon:        "webhook",
    Category:    "trigger",
    Version:     1,
    Inputs:      []PortDef{},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
    Properties: []NodeProperty{
        {
            DisplayName: "Node Name",
            Name:        "name",
            Type:        "string",
            Default:     "Webhook Trigger",
            Placeholder: "e.g. Receive Order",
            Description: "Custom name for this webhook node",
        },
    },
}

// ─── POLLING TRIGGER ──────────────────────────────────────────

var PollingTriggerDescriptor = NodeDescriptor{
    Type:        "POLLING_TRIGGER",
    DisplayName: "Polling Trigger",
    Description: "Checks an API for new items on a schedule and triggers the workflow only for new data using Redis deduplication.",
    Icon:        "refresh-cw",
    Category:    "trigger",
    Version:     1,
    Inputs:      []PortDef{},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
    Credentials: []CredentialRef{{Name: "httpAuth", Required: false}},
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
    Type:        "CRON_TRIGGER",
    DisplayName: "Schedule Trigger (Cron)",
    Description: "Triggers the workflow automatically on a specified time interval or cron schedule.",
    Icon:        "clock",
    Category:    "trigger",
    Version:     1,
    Inputs:      []PortDef{},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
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
    Type:        "HTTP_REQUEST",
    DisplayName: "HTTP Request",
    Description: "Makes an HTTP request to any URL. Supports headers, query parameters, body, auth, and advanced options.",
    Icon:        "globe",
    Category:    "action",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}, {Name: "error", Type: "main"}},
    Credentials: []CredentialRef{{Name: "httpAuth", Required: false}},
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
        // ── Settings (execution behavior) ────────────────────────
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
    },
}

// ─── FLOW NODES ───────────────────────────────────────────────

var IfNodeDescriptor = NodeDescriptor{
    Type:        "IF",
    DisplayName: "If / Else",
    Description: "Branches the workflow based on a condition.",
    Icon:        "git-branch",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "true", Type: "main"}, {Name: "false", Type: "main"}},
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
            Description: "Example: `{{ .myApi.httpResponse.status }} == 200`",
            DisplayOptions: &DisplayRule{
                Show: map[string][]any{"mode": {"expression"}},
            },
        },
        {
            DisplayName: "Rules",
            Name:        "rules",
            Type:        "collection",
            Description: "Define rules in JSON array format for now: [{\"field\": \".x\", \"operator\": \"eq\", \"value\": \"10\"}]",
            DisplayOptions: &DisplayRule{
                Show: map[string][]any{"mode": {"rules"}},
            },
        },
    },
}

var SwitchNodeDescriptor = NodeDescriptor{
    Type:        "SWITCH",
    DisplayName: "Switch",
    Description: "Routes the workflow into one of many branches based on a value.",
    Icon:        "git-commit",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "case_0", Type: "main"}, {Name: "case_1", Type: "main"}, {Name: "default", Type: "main"}},
    Properties: []NodeProperty{
        {
            DisplayName: "Switch Value",
            Name:        "switchValue",
            Type:        "string",
            Description: "The value to evaluate (e.g. `{{ .myApi.httpResponse.data.status }}`)",
        },
        {
            DisplayName: "Cases",
            Name:        "cases",
            Type:        "json",
            Default:     []map[string]string{{"value": "success"}, {"value": "error"}},
            Description: "Array of cases: `[{\"value\": \"success\"}, {\"value\": \"error\"}]`",
        },
    },
}

var LoopNodeDescriptor = NodeDescriptor{
    Type:        "LOOP",
    DisplayName: "Loop Over Items",
    Description: "Executes a branch for each item in an array.",
    Icon:        "repeat",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "loop", Type: "main"}, {Name: "done", Type: "main"}},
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
    Type:        "SPLIT",
    DisplayName: "Parallel Split",
    Description: "Executes all connected outgoing branches in parallel.",
    Icon:        "git-merge",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "branch_0", Type: "main"}, {Name: "branch_1", Type: "main"}, {Name: "branch_2", Type: "main"}},
    Properties:  []NodeProperty{},
}

var MergeNodeDescriptor = NodeDescriptor{
    Type:        "MERGE",
    DisplayName: "Merge",
    Description: "Waits for multiple branches to complete and merges their outputs.",
    Icon:        "git-pull-request",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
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

var WaitApprovalDescriptor = NodeDescriptor{
    Type:        "WAIT_APPROVAL",
    DisplayName: "Wait for Approval",
    Description: "Pauses the workflow until manually approved via API.",
    Icon:        "pause-circle",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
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

var CallWorkflowDescriptor = NodeDescriptor{
    Type:        "CALL_WORKFLOW",
    DisplayName: "Call Workflow",
    Description: "Executes another workflow asynchronously and returns its output.",
    Icon:        "workflow",
    Category:    "flow",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}, {Name: "error", Type: "main"}},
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

// ─── COMING SOON NODES ────────────────────────────────────────

var GeminiDescriptor = NodeDescriptor{
    Type:        "GEMINI",
    DisplayName: "Gemini",
    Description: "Uses Google Gemini to generate text",
    Icon:        "/logos/gemini.svg",
    Category:    "action",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
    Properties:  []NodeProperty{},
    ComingSoon:  true,
}

var DiscordDescriptor = NodeDescriptor{
    Type:        "DISCORD",
    DisplayName: "Discord",
    Description: "Send a message to Discord",
    Icon:        "/logos/discord.svg",
    Category:    "action",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
    Properties:  []NodeProperty{},
    ComingSoon:  true,
}

var SlackDescriptor = NodeDescriptor{
    Type:        "SLACK",
    DisplayName: "Slack",
    Description: "Send a message to Slack",
    Icon:        "/logos/slack.svg",
    Category:    "action",
    Version:     1,
    Inputs:      []PortDef{{Name: "main", Type: "main"}},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
    Properties:  []NodeProperty{},
    ComingSoon:  true,
}

var GoogleFormTriggerDescriptor = NodeDescriptor{
    Type:        "GOOGLE_FORM_TRIGGER",
    DisplayName: "Google Form",
    Description: "Runs the flow when a Google Form is submitted",
    Icon:        "/logos/googleform.svg",
    Category:    "trigger",
    Version:     1,
    Inputs:      []PortDef{},
    Outputs:     []PortDef{{Name: "main", Type: "main"}},
    Properties:  []NodeProperty{},
    ComingSoon:  true,
}
```

---

## `backend/internal/node_definition/node_descriptor.go`

```go
package node_definition

// NodeDescriptor defines a node type declaratively — its UI, inputs, outputs, and configurable properties.
// This is the single source of truth for both backend validation and frontend rendering.
type NodeDescriptor struct {
	Type        string          `json:"type"`                  // e.g. "HTTP_REQUEST"
	DisplayName string          `json:"displayName"`           // e.g. "HTTP Request"
	Description string          `json:"description"`           // Human-readable description
	Icon        string          `json:"icon"`                  // Lucide icon name or path to SVG
	Category    string          `json:"category"`              // "trigger" | "action" | "transform"
	Version     int             `json:"version"`               // Node version for migrations
	Inputs      []PortDef       `json:"inputs"`                // Input connection ports
	Outputs     []PortDef       `json:"outputs"`               // Output connection ports
	Credentials []CredentialRef `json:"credentials,omitempty"` // Accepted credential types
	Properties  []NodeProperty  `json:"properties"`            // Configurable fields
	Defaults    map[string]any  `json:"defaults,omitempty"`    // Default data values
	ComingSoon  bool            `json:"comingSoon,omitempty"`  // Nodes shown but not yet functional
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
}

// UnregisterCustom removes a custom node type.
func (r *NodeRegistry) UnregisterCustom(nodeType string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.descriptors, nodeType)
	delete(r.executors, nodeType)
}

// GetDescriptor returns the descriptor for a node type.
func (r *NodeRegistry) GetDescriptor(nodeType string) (NodeDescriptor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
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
	for _, desc := range r.descriptors {
		result = append(result, desc)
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

// DescriptorsByCategory groups descriptors by category.
func (r *NodeRegistry) DescriptorsByCategory() map[string][]NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string][]NodeDescriptor)
	for _, desc := range r.descriptors {
		result[desc.Category] = append(result[desc.Category], desc)
	}
	return result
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
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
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
    Context        WorkflowContext
    WorkflowID     string
    SSEHub         *realtime.Hub
    DB             *gorm.DB
    CircuitBreaker *CircuitBreakerManager
}

type Engine struct {
    db        *gorm.DB
    executors map[string]Executor
    cb        *CircuitBreakerManager
}

func NewEngine(db *gorm.DB) *Engine {
    return &Engine{
        db:        db,
        executors: make(map[string]Executor),
        cb:        NewCircuitBreakerManager(),
    }
}

func (e *Engine) Register(nodeType string, executor Executor) {
    e.executors[nodeType] = executor
}

func (e *Engine) Unregister(nodeType string) {
    delete(e.executors, nodeType)
}

func (e *Engine) writeLog(execID string, node NodeData, stepOrder int, runIndex int, status, level, message string, startedAt time.Time) *model.ExecutionLog {
    if e.db == nil || execID == "" {
        return nil
    }

    nodeName := ""
    if name, ok := node.Data["name"]; ok {
        if nameStr, ok := name.(string); ok {
            nodeName = nameStr
        }
    }

    logEntry := model.ExecutionLog{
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
    e.db.Create(&logEntry)
    return &logEntry
}

func (e *Engine) updateLog(logID string, status, level, message string, durationMs int64, details any, errorMessage string) {
    if e.db == nil || logID == "" {
        return
    }
    now := time.Now()
    updates := map[string]any{
        "status":       status,
        "level":        level,
        "message":      message,
        "duration_ms":  durationMs,
        "completed_at": &now,
    }
    if errorMessage != "" {
        updates["error_message"] = errorMessage
    }
    if details != nil {
        detailsJSON, _ := json.Marshal(details)
        updates["details"] = datatypes.JSON(detailsJSON)
    }
    e.db.Model(&model.ExecutionLog{}).Where("id = ?", logID).Updates(updates)
}

func (e *Engine) updateExecutionState(execID string, status ExecutionStatus, errMsg *string, output []byte) {
    if e.db == nil || execID == "" {
        return
    }
    updates := map[string]any{
        "status":     string(status),
        "updated_at": time.Now(),
    }
    if status.IsTerminal() {
        now := time.Now()
        updates["completed_at"] = &now
    }
    if errMsg != nil {
        updates["error"] = *errMsg
    }
    if output != nil {
        updates["output"] = datatypes.JSON(output)
    }

    e.db.Model(&model.Execution{}).Where("id = ?", execID).Updates(updates)
}

func collectInputItems(nodeID string, connections []ConnectionData, nodeOutputs map[string]map[string]any) []map[string]any {
    var inputItems []map[string]any
    for _, conn := range connections {
        if conn.ToNodeID == nodeID {
            if output, ok := nodeOutputs[conn.FromNodeID]; ok {
                inputItems = append(inputItems, output)
            }
        }
    }
    return inputItems
}

func (e *Engine) persistNodeIO(execID, nodeID string, runIndex int, inputItems []map[string]any, outputData map[string]any) {
    if e.db == nil || execID == "" {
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

    e.db.Create(&ioData)
}

type ExecTask struct {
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
    sseHub *realtime.Hub,
) (WorkflowContext, error) {
    return e.ExecuteWithInitialContext(ctx, workflowID, execID, nodes, connections, userID, sseHub, nil)
}

func (e *Engine) ExecuteWithInitialContext(
    ctx context.Context,
    workflowID string,
    execID string,
    nodes []NodeData,
    connections []ConnectionData,
    userID uint,
    sseHub *realtime.Hub,
    initialContext WorkflowContext,
) (WorkflowContext, error) {

    if _, err := TopologicalSort(nodes, connections); err != nil {
        return nil, fmt.Errorf("ciclo acidental detectado no workflow: %w", err)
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
        e.updateExecutionState(execID, sm.Status, nil, nil)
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

    // Carregar a execução atual para saber se estamos a retomar de um Pause/Sub-workflow
    var currentExec model.Execution
    if execID != "" {
        e.db.First(&currentExec, "id = ?", execID)
    }

    wfContext := make(WorkflowContext)
    if initialContext != nil {
        for k, v := range initialContext {
            wfContext[k] = v
        }
    }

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

    if len(triggerNodes) == 0 {
        for _, n := range nodes {
            if inDegree[n.ID] == 0 {
                triggerNodes = append(triggerNodes, n.ID)
            }
        }
        if len(triggerNodes) == 0 && len(nodes) > 0 {
            triggerNodes = append(triggerNodes, nodes[0].ID)
        }
    }

    var wg sync.WaitGroup
    queue := make(chan ExecTask, 10000)

    for _, t := range triggerNodes {
        wg.Add(1)
        queue <- ExecTask{NodeID: t, StepOrder: 1}
    }

    var engineErr error
    var hasFailedNode bool
    var hasPausedNode bool
    var errMu sync.Mutex
    var contextMu sync.Mutex

    nodeOutputs := make(map[string]map[string]any)
    nodeRuns := make(map[string]int)
    idempotencyMgr := NewIdempotencyManager(e.db)

    workerCount := 10
    for i := 0; i < workerCount; i++ {
        go func() {
            defer func() {
                if r := recover(); r != nil {
                    errMu.Lock()
                    if engineErr == nil {
                        engineErr = fmt.Errorf("pânico interno no node: %v", r)
                    }
                    errMu.Unlock()
                    log.Printf("Engine Worker Recovery: %v", r)
                    wg.Done()
                }
            }()

            for task := range queue {
                
                select {
                case <-ctx.Done():
                    errMu.Lock()
                    if engineErr == nil {
                        engineErr = ctx.Err()
                    }
                    errMu.Unlock()
                    wg.Done()
                    continue
                default:
                }

                node := nodeMap[task.NodeID]

                contextMu.Lock()
                runIndex := nodeRuns[task.NodeID]
                nodeRuns[task.NodeID]++

                inputItems := collectInputItems(task.NodeID, connections, nodeOutputs)

                execContext := make(WorkflowContext)
                for k, v := range wfContext {
                    execContext[k] = v
                }
                execContext["self"] = node.Data
                execContext["$runIndex"] = runIndex
                execContext["$executionID"] = execID
                
                if currentExec.ResumeApproved {
                    execContext["$resumeApproved"] = true
                }
                if currentExec.ChildExecutionID != nil && *currentExec.ChildExecutionID != "" {
                    execContext["$childExecutionID"] = *currentExec.ChildExecutionID
                }
                
                contextMu.Unlock()

                startedAt := time.Now()

                executorFn, ok := e.executors[node.Type]
                if !ok {
                    wg.Done()
                    continue
                }

                if sseHub != nil {
                    sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", NodeID: node.ID, Status: "loading"})
                    if len(inputItems) > 0 {
                        sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-input", NodeID: node.ID, Data: inputItems})
                    }
                }

                logEntry := e.writeLog(execID, node, task.StepOrder, runIndex, "running", "info", fmt.Sprintf("A executar node %s (Run %d)", node.Type, runIndex), startedAt)

                var newContext map[string]any
                var execErr error
                duration := int64(0)
                fromCache := false

                if execID != "" {
                    cached, cacheErr := idempotencyMgr.GetStepResult(ctx, execID, node.ID, runIndex, inputItems)
                    if cacheErr == nil && cached != nil && cached.Status == "success" {
                        var cachedOutput map[string]any
                        if jsonErr := json.Unmarshal(cached.Output, &cachedOutput); jsonErr == nil {
                            newContext = cachedOutput
                            duration = time.Since(startedAt).Milliseconds()
                            fromCache = true
                        }
                    }
                }

                if !fromCache {
                    nodeTraceCtx, nodeSpan := tracer.Start(ctx, fmt.Sprintf("Node: %s", node.Type), trace.WithAttributes(
                        attribute.String("node_id", node.ID),
                        attribute.String("node_type", node.Type),
                        attribute.Int("run_index", runIndex),
                    ))

                    params := ExecutorParams{
                        NodeID:         node.ID,
                        NodeType:       node.Type,
                        Data:           node.Data,
                        InputItems:     inputItems,
                        UserID:         userID,
                        Context:        execContext,
                        WorkflowID:     workflowID,
                        SSEHub:         sseHub,
                        DB:             e.db,
                        CircuitBreaker: e.cb,
                    }

                    timeoutMs := int64(getFloat(node.Data, "timeout", 30000))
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
                    } else if node.Type == "LOOP" || node.Type == "IF" || node.Type == "SWITCH" || node.Type == "SPLIT" || node.Type == "MERGE" || node.Type == "WAIT_APPROVAL" || node.Type == "CALL_WORKFLOW" {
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

                    if newContext != nil {
                        delete(newContext, "self")
                        delete(newContext, "$runIndex")
                        delete(newContext, "$executionID")
                        delete(newContext, "$resumeApproved")
                        delete(newContext, "$childExecutionID")
                        delete(newContext, "__callStack")
                    }

                    if execErr != nil {
                        if logEntry != nil {
                            e.updateLog(logEntry.ID, "error", "error", fmt.Sprintf("Falha: %s", execErr.Error()), duration, nil, execErr.Error())
                        }
                        if sseHub != nil {
                            sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", NodeID: node.ID, Status: "error"})
                        }

                        errOutput := make(WorkflowContext)
                        for k, v := range params.Context {
                            errOutput[k] = v
                        }
                        errOutput["error"] = true
                        errOutput["errorMessage"] = execErr.Error()

                        contextMu.Lock()
                        nodeOutputs[node.ID] = errOutput
                        for k, v := range errOutput {
                            if k != "__activePorts" && k != "__parallel" {
                                wfContext[k] = v
                            }
                        }

                        var hasErrorBranch bool
                        for _, conn := range connections {
                            if conn.FromNodeID == node.ID && conn.FromPort == "error" {
                                hasErrorBranch = true
                                wg.Add(1)
                                queue <- ExecTask{NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID}
                            }
                        }

                        if !hasErrorBranch && getBool(node.Data, "continueOnFail") {
                            for _, conn := range connections {
                                if conn.FromNodeID == node.ID && (conn.FromPort == "main" || conn.FromPort == "") {
                                    hasErrorBranch = true
                                    wg.Add(1)
                                    queue <- ExecTask{NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID}
                                }
                            }
                        }
                        contextMu.Unlock()

                        if !hasErrorBranch {
                            errMu.Lock()
                            hasFailedNode = true
                            errMu.Unlock()

                            if execID != "" {
                                _ = idempotencyMgr.SaveStepResult(ctx, execID, node.ID, runIndex, inputItems, nil, "error", execErr.Error())
                            }
                        } else {
                            if execID != "" {
                                _ = idempotencyMgr.SaveStepResult(ctx, execID, node.ID, runIndex, inputItems, errOutput, "error_handled", execErr.Error())
                            }
                        }

                        wg.Done()
                        continue
                    }

                    if execID != "" {
                        _ = idempotencyMgr.SaveStepResult(ctx, execID, node.ID, runIndex, inputItems, newContext, "success", "")
                    }
                }

                if newContext["__pause"] == true {
                    if logEntry != nil {
                        e.updateLog(logEntry.ID, "paused", "info", "Aguardando aprovação/manual resume ou sub-workflow", duration, nil, "")
                    }
                    if sseHub != nil {
                        sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", NodeID: node.ID, Status: "paused"})
                    }
                    if execID != "" {
                        _ = idempotencyMgr.SaveStepResult(ctx, execID, node.ID, runIndex, inputItems, newContext, "paused", "")
                        e.db.Model(&model.Execution{}).Where("id = ?", execID).Updates(map[string]any{
                            "status":          string(StatusPaused),
                            "paused_node_id":  node.ID,
                            "resume_approved": false,
                        })
                    }
                    errMu.Lock()
                    hasPausedNode = true
                    errMu.Unlock()
                    wg.Done()
                    continue
                }

                redis.IncrMetric(ctx, "nodes:executed")

                activePorts := []string{"main"}
                if apRaw, ok := newContext["__activePorts"]; ok {
                    if ap, ok := apRaw.([]string); ok {
                        activePorts = ap
                    }
                } else if newContext["__parallel"] == true {
                    activePorts = nil
                }

                contextMu.Lock()
                for k, v := range newContext {
                    if k != "__activePorts" && k != "__parallel" && k != "__pause" {
                        wfContext[k] = v
                    }
                }
                delete(wfContext, "__activePorts")
                delete(wfContext, "__parallel")
                delete(wfContext, "__pause")
                nodeOutputs[node.ID] = newContext

                for _, conn := range connections {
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
                            wg.Add(1)
                            queue <- ExecTask{NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID}
                        }
                    }
                }
                contextMu.Unlock()

                e.persistNodeIO(execID, node.ID, runIndex, inputItems, newContext)

                if logEntry != nil {
                    if fromCache {
                        e.updateLog(logEntry.ID, "success", "info",
                            fmt.Sprintf("Node recuperado do cache idempotente (Run %d) — execução saltada", runIndex),
                            duration, newContext, "")
                    } else {
                        e.updateLog(logEntry.ID, "success", "success", "Node executado", duration, newContext, "")
                    }
                }

                if sseHub != nil {
                    sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", NodeID: node.ID, Status: "success"})
                    sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-output", NodeID: node.ID, Data: newContext})
                }

                wg.Done()
            }
        }()
    }

    wg.Wait()
    close(queue)

    // Função helper para retomar o pai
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
                    Version:     parentExec.Version,
                })
            }
        }
    }

    if engineErr != nil {
        sm.ToFailed(engineErr.Error())
        e.updateExecutionState(execID, sm.Status, &sm.LastError, nil)
        if execID != "" {
            _ = idempotencyMgr.CleanupStepResults(ctx, execID)
        }
        resumeParent()
        return nil, engineErr
    }

    if hasPausedNode {
        return wfContext, nil
    }

    if hasFailedNode {
        errMsg := "Workflow concluído com falhas em um ou mais nodes"
        sm.ToFailed(errMsg)
        e.updateExecutionState(execID, sm.Status, &errMsg, nil)
        if execID != "" {
            _ = idempotencyMgr.CleanupStepResults(ctx, execID)
        }
        resumeParent()
        return nil, fmt.Errorf(errMsg)
    }

    sm.ToSuccess()
    outputBytes, _ := json.Marshal(wfContext)
    e.updateExecutionState(execID, sm.Status, nil, outputBytes)

    if execID != "" {
        _ = idempotencyMgr.CleanupStepResults(ctx, execID)
    }
    redis.IncrMetric(ctx, "workflows:executed")

    resumeParent()

    return wfContext, nil
}

// Helpers locais para ler node.Data com segurança no engine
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

## `backend/internal/orchestrator/executors/call_workflow.go`

```go
package executors

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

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
                return childOutput, nil
            }
            return orchestrator.WorkflowContext{}, nil
        } else {
            errMsg := "child workflow falhou"
            if childExec.Error != nil {
                errMsg = *childExec.Error
            }
            return nil, fmt.Errorf(errMsg)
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
        if k != "self" && k != "$runIndex" && k != "$executionID" && k != "$resumeApproved" && k != "$childExecutionID" && k != "__callStack" {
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
	data := params.Data
	varName := getStr(data, "variableName", "schedule")
	now := time.Now().Format(time.RFC3339)

	return orchestrator.WorkflowContext{
		"__activePorts":  []string{"main"},
		"timestamp":      now,
		"execution_type": "scheduled",
		varName: map[string]any{
			"timestamp":      now,
			"execution_type": "scheduled",
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/custom_http.go`

```go
package executors

import (
	"context"
	"encoding/json"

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

		// Defer to the standard robust HTTP request executor
		return HTTPRequest(ctx, params)
	}
}
```

---

## `backend/internal/orchestrator/executors/expr_transform.go`

```go
package executors

import (
	"context"
	"encoding/json"
	"fmt"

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

## `backend/internal/orchestrator/executors/http_request.go`

```go
package executors

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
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

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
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
        if err := params.DB.Where("id = ? AND user_id = ?", credentialID, params.UserID).First(&cred).Error; err == nil {
            
            if cred.Type == "oauth2" {
                // ── Fluxo OAuth2 ──
                // Chama o gerenciador que valida a expiração e usa o refresh_token se necessário
                token, err := oauthmanager.GetValidToken(params.DB, params.UserID, credentialID)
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

        // ── Render URL template ──────────────────────────────────
        renderedURL, err := template.Render(rawURL, params.Context)
        if err != nil {
            return nil, fmt.Errorf("failed to render URL template '%s': %w", rawURL, err)
        }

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
            if authType == "bearer" {
                req.Header.Set("Authorization", "Bearer "+decryptedCred)
            } else if authType == "basic" {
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
            }
        }

        // ── HTTP Client ──────────────────────────────────────────
        transport := &http.Transport{}
        if ignoreSslErrors {
            transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec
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

        if resp.StatusCode >= 400 && continueOnFail {
            httpResponse["error"] = true
        } else if resp.StatusCode >= 400 {
            return nil, fmt.Errorf("HTTP %d: %s ao chamar URL %s\n\n[Body Enviado]:\n%s\n\n[Resposta da API]:\n%s", resp.StatusCode, resp.Status, renderedURL, finalRenderedBody, string(respBody))
        }

        lastHttpResponse = httpResponse

        // ── Pagination Aggregation & Next Token ──────────────────
        if paginationStrategy == "cursor" && tokenPath != "" {
            if arr, ok := responseData.([]any); ok {
                allData = append(allData, arr...)
            } else {
                allData = append(allData, responseData)
            }

            jsonBytes, _ := json.Marshal(responseData)
            tokenRes := gjson.GetBytes(jsonBytes, tokenPath)
            if !tokenRes.Exists() || tokenRes.String() == "" {
                break
            }
            if currentPage >= maxPages {
                break
            }

            params.Context["$paginationToken"] = tokenRes.String()
            currentPage++
        } else {
            break
        }
    }

    if paginationStrategy == "cursor" && tokenPath != "" {
        lastHttpResponse["data"] = allData
    }

    result := map[string]any{
        "httpResponse": lastHttpResponse,
    }

    newContext := make(orchestrator.WorkflowContext)
    for k, v := range params.Context {
        newContext[k] = v
    }
    delete(newContext, "$paginationToken")
    newContext[variableName] = result

    return newContext, nil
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
                val := getStr(obj, "value", "")
                if k != "" {
                    pairs = append(pairs, keyValuePair{Key: k, Value: val})
                }
            }
        }
    }

    if obj, ok := v.(map[string]any); ok {
        for k, val := range obj {
            pairs = append(pairs, keyValuePair{Key: k, Value: fmt.Sprintf("%v", val)})
        }
    }

    return pairs
}

func buildErrorResult(ctx orchestrator.WorkflowContext, variableName string, err error) orchestrator.WorkflowContext {
    result := map[string]any{
        "httpResponse": map[string]any{
            "status":     0,
            "statusText": "Error",
            "data":       nil,
            "error":      true,
            "message":    err.Error(),
        },
    }
    newContext := make(orchestrator.WorkflowContext)
    for k, v := range ctx {
        newContext[k] = v
    }
    newContext[variableName] = result
    return newContext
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
	"strings"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// IfExecutor evaluates a condition and signals which output port should be activated.
// Returns "__activePorts": ["true"] or ["false"] to tell the engine which branch to take.
func IfExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	mode := getStr(data, "mode", "expression") // "expression" or "rules"

	var conditionResult bool

	switch mode {
	case "expression":
		condExpr := getStr(data, "condition", "")
		condExpr = strings.TrimSpace(condExpr)
		
		// If the user wrapped the condition in backticks (e.g. from a copy-paste or markdown habit), strip them.
		if strings.HasPrefix(condExpr, "`") && strings.HasSuffix(condExpr, "`") && len(condExpr) >= 2 {
			condExpr = condExpr[1 : len(condExpr)-1]
		}

		if condExpr == "" {
			return nil, fmt.Errorf("IF node: condition expression is empty")
		}

		// Render any template variables in the condition
		rendered, err := template.Render(condExpr, params.Context)
		if err != nil {
			return nil, fmt.Errorf("IF node: failed to render condition: %w", err)
		}

		// Evaluate with expr-lang
		env := map[string]any{
			"$context": params.Context,
		}
		// Also flatten context keys into env for easier access
		for k, v := range params.Context {
			env[k] = v
		}

		program, err := expr.Compile(rendered, expr.Env(env))
		if err != nil {
			return nil, fmt.Errorf("IF node: failed to compile condition '%s': %w", rendered, err)
		}

		output, err := expr.Run(program, env)
		if err != nil {
			return nil, fmt.Errorf("IF node: failed to evaluate condition: %w", err)
		}

		conditionResult = isTruthy(output)

	case "rules":
		// Rule-based: all rules must pass (AND logic)
		rulesRaw, ok := data["rules"]
		if !ok {
			return nil, fmt.Errorf("IF node: no rules defined")
		}
		rules, ok := rulesRaw.([]any)
		if !ok {
			return nil, fmt.Errorf("IF node: rules must be an array")
		}

		conditionResult = true
		for _, ruleRaw := range rules {
			rule, ok := ruleRaw.(map[string]any)
			if !ok {
				continue
			}
			field := getStr(rule, "field", "")
			operator := getStr(rule, "operator", "eq")
			value := getStr(rule, "value", "")

			// Render field path to get actual value
			renderedField, _ := template.Render("{{"+field+"}}", params.Context)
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

// evaluateRule compares two string values using the given operator.
func evaluateRule(fieldValue, operator, compareValue string) bool {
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
	default:
		return fieldValue == compareValue
	}
}

// isTruthy evaluates the truthiness of any value.
func isTruthy(val any) bool {
	if val == nil {
		return false
	}
	switch v := val.(type) {
	case bool:
		return v
	case int:
		return v != 0
	case int64:
		return v != 0
	case float64:
		return v != 0
	case string:
		return v != "" && v != "false" && v != "0"
	case []any:
		return len(v) > 0
	case map[string]any:
		return len(v) > 0
	default:
		return true
	}
}
```

---

## `backend/internal/orchestrator/executors/loop_node.go`

```go
package executors

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/tidwall/gjson"
)

func LoopExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
    data := params.Data
    stateKey := "__loopState_" + params.NodeID

    var state map[string]any
    if existingState, ok := params.Context[stateKey].(map[string]any); ok {
        state = existingState
    } else {
        inputPath := getStr(data, "inputPath", "")
        if inputPath == "" {
            return nil, fmt.Errorf("LOOP node: inputPath is empty")
        }

        contextJSON, _ := json.Marshal(params.Context)

        inputPath = strings.TrimSpace(inputPath)
        inputPath = strings.TrimPrefix(inputPath, "{{")
        inputPath = strings.TrimSuffix(inputPath, "}}")
        inputPath = strings.TrimSpace(inputPath)
        inputPath = strings.TrimPrefix(inputPath, "$.")
        inputPath = strings.TrimPrefix(inputPath, "$")

        result := gjson.GetBytes(contextJSON, inputPath)
        if !result.IsArray() {
            if result.Type == gjson.String {
                parsed := gjson.Parse(result.String())
                if parsed.IsArray() {
                    result = parsed
                } else {
                    return nil, fmt.Errorf("LOOP node: data at path '%s' is not an array (type: %s, value: %v)", inputPath, result.Type.String(), result.Value())
                }
            } else {
                return nil, fmt.Errorf("LOOP node: data at path '%s' is not an array (type: %s)", inputPath, result.Type.String())
            }
        }

        items := result.Array()
        
        // ── Limite de Iterações ────────────────────────────────
        // Protege contra arrays gigantes que pudessem encher a memória ou a fila
        maxIterations := int(getFloat(data, "maxIterations", 1000))
        if maxIterations <= 0 {
            maxIterations = 1000 // Fallback seguro
        }
        if len(items) > maxIterations {
            return nil, fmt.Errorf("LOOP node: array de entrada tem %d itens, mas o limite máximo de iterações é %d", len(items), maxIterations)
        }

        var parsedItems []any
        for _, item := range items {
            parsedItems = append(parsedItems, item.Value())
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

    if index < len(itemsRaw) {
        item := itemsRaw[index]
        state["index"] = index + 1
        return orchestrator.WorkflowContext{
            "__activePorts": []string{"loop"},
            "item":          item,
            "index":         index,
            stateKey:        state,
        }, nil
    }

    return orchestrator.WorkflowContext{
        "__activePorts": []string{"done"},
        "items":         itemsRaw,
        stateKey:        state,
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

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// MergeExecutor combines outputs from multiple incoming branches.
func MergeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	strategy := getStr(data, "combinationStrategy", "append")

	var mergedResult []any

	if strategy == "append" {
		// Just append all input items into an array
		for _, item := range params.InputItems {
			mergedResult = append(mergedResult, item)
		}
	} else if strategy == "merge" {
		// Merge objects (shallow merge)
		mergedObj := make(map[string]any)
		for _, item := range params.InputItems {
			for k, v := range item {
				mergedObj[k] = v
			}
		}
		mergedResult = append(mergedResult, mergedObj)
	} else if strategy == "first" {
		if len(params.InputItems) > 0 {
			mergedResult = append(mergedResult, params.InputItems[0])
		}
	}

	return orchestrator.WorkflowContext{
		"merged": mergedResult,
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/polling_trigger.go`

```go
package executors

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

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
	itemsPath := getStr(data, "itemsPath", "@this")
	idPath := getStr(data, "idPath", "id")
	varName := getStr(data, "variableName", "polling")

	httpDataRaw, ok := httpResult[varName]
	if !ok {
		// Tenta fallback com "httpRequest" se o variableName original foi substituído
		httpDataRaw, ok = httpResult["httpRequest"]
	}

	if !ok {
		return nil, fmt.Errorf("http response not found in context for variable '%s'", varName)
	}

	httpData, ok := httpDataRaw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid http response format")
	}

	httpResp, ok := httpData["httpResponse"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("httpResponse object not found")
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
		"polling_items": newItems,
		"count":         len(newItems),
		varName: map[string]any{
			"polling_items": newItems,
			"count":         len(newItems),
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
	"encoding/json"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// SwitchExecutor evaluates a single value against multiple cases.
// Returns "__activePorts": ["case_0"] or ["default"].
func SwitchExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	var switchValue string
	if switchValRaw, ok := data["switchValue"]; ok {
		if switchStr, isStr := switchValRaw.(string); isStr {
			var err error
			switchValue, err = template.Render(switchStr, params.Context)
			if err != nil {
				return nil, fmt.Errorf("SWITCH node: failed to render switchValue: %w", err)
			}
		} else {
			switchValue = fmt.Sprintf("%v", switchValRaw)
		}
	}

	casesRaw, ok := data["cases"]
	if !ok {
		// Fallback to default if no cases
		return orchestrator.WorkflowContext{"__activePorts": []string{"default"}, "switchValue": switchValue}, nil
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
			var err error
			caseVal, err = template.Render(caseStr, params.Context)
			if err != nil {
				continue // Skip failing renders for cases
			}
		} else {
			caseVal = fmt.Sprintf("%v", caseValRaw)
		}

		if switchValue == caseVal {
			// Found a match
			portName := fmt.Sprintf("case_%d", i)
			return orchestrator.WorkflowContext{
				"__activePorts": []string{portName},
				"switchValue":   switchValue,
				"matchedCase":   caseVal,
			}, nil
		}
	}

	// No matches, go to default
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"default"},
		"switchValue":   switchValue,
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
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// StepResult regista o resultado de uma execução individual de um node.
// A chave primária inclui runIndex para que iterações de LOOP não se sobrescrevam.
type StepResult struct {
    ID           string `gorm:"primaryKey"`
    ExecutionID  string `gorm:"index:idx_exec_node_run"`
    NodeID       string `gorm:"index:idx_exec_node_run"`
    RunIndex     int    `gorm:"index:idx_exec_node_run"`
    StepHash     string `gorm:"index"` // hash dos inputItems — garante que inputs diferentes não colidem
    Output       []byte `gorm:"type:jsonb"`
    Status       string
    ErrorMessage string
    CreatedAt    time.Time
}

type IdempotencyManager struct {
    db *gorm.DB
}

func NewIdempotencyManager(db *gorm.DB) *IdempotencyManager {
    if db != nil {
        _ = db.AutoMigrate(&StepResult{})
    }
    return &IdempotencyManager{db: db}
}

// GetStepResult procura um resultado previamente salvo para a combinação
// (executionID, nodeID, runIndex, inputHash). Retorna nil se não encontrar.
//
// Isto é chamado pelo engine.Execute ANTES de executar o node. Se encontrar
// um resultado "success", o engine salta a execução e reutiliza o output
// cached — prevenindo efeitos colaterais duplicados (enviar email, cobrar
// cartão, criar recurso via POST) durante recovery.
func (m *IdempotencyManager) GetStepResult(ctx context.Context, executionID, nodeID string, runIndex int, input any) (*StepResult, error) {
    if m.db == nil {
        return nil, nil
    }
    hash := computeHash(input)

    var result StepResult
    err := m.db.Where("execution_id = ? AND node_id = ? AND run_index = ? AND step_hash = ?",
        executionID, nodeID, runIndex, hash).First(&result).Error

    if err == gorm.ErrRecordNotFound {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &result, nil
}

// SaveStepResult persiste o resultado de uma execução de node.
// O ID inclui runIndex: fmt.Sprintf("%s-%s-%d", execID, nodeID, runIndex)
// para que um node de LOOP que corre 10 vezes tenha 10 registos distintos.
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

    return m.db.Save(&result).Error
}

// CleanupStepResults remove todos os StepResults de uma execução concluída.
// Chamado após o workflow terminar com sucesso (não há necessidade de recovery).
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

	var workflow model.Workflow
	if err := ic.db.First(&workflow, "id = ?", exec.WorkflowID).Error; err != nil {
		return false, "Workflow associado não existe"
	}

	var nodeCount int64
	ic.db.Model(&model.Node{}).Where("workflow_id = ?", exec.WorkflowID).Count(&nodeCount)
	if nodeCount == 0 {
		return false, "Workflow não tem nodes"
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
	"log"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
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
    Version        int
    InitialContext map[string]any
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
    redis.RequeueStaleJobs(ctx)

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
        Version:        job.Version,
        InitialContext: job.InitialContext,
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
        "queue_size": 10000,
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

        log.Printf("Worker %d processando execution %s", id, job.ExecutionID)
        p.processJob(job)

        ackCtx, ackCancel := context.WithTimeout(context.Background(), 5*time.Second)
        redis.AcknowledgeJob(ackCtx, rawJob)
        ackCancel()

        log.Printf("Worker %d concluiu execution %s", id, job.ExecutionID)
    }
}

func (p *WorkerPool) processJob(job *redis.Job) {
    if p.db == nil || p.engine == nil {
        log.Printf("Worker: DB ou Engine indisponível para processar job %s", job.ExecutionID)
        return
    }

    // 1. Restaura o contexto do Trace a partir do mapa que veio do Redis
    ctx := context.Background()
    if job.TraceContext != nil {
        carrier := propagation.MapCarrier(job.TraceContext)
        ctx = otel.GetTextMapPropagator().Extract(ctx, carrier)
    }

    // Cria um span principal para a execução no Worker
    tracer := otel.Tracer("autoyetu")
    ctx, span := tracer.Start(ctx, "WorkerPool.processJob", trace.WithAttributes(
        attribute.String("execution_id", job.ExecutionID),
        attribute.String("workflow_id", job.WorkflowID),
    ))
    defer span.End()

    // Proteção contra reviver jobs já concluídos
    var exec model.Execution
    if err := p.db.WithContext(ctx).First(&exec, "id = ?", job.ExecutionID).Error; err == nil {
        if exec.Status == "SUCCESS" || exec.Status == "FAILED" || exec.Status == "CANCELLED" {
            log.Printf("Worker: execução %s já está num estado terminal (%s). A ignorar e fazer Ack.", job.ExecutionID, exec.Status)
            return
        }
    }

    var workflow model.Workflow
    if err := p.db.First(&workflow, "id = ?", job.WorkflowID).Error; err != nil {
        log.Printf("Worker: workflow %s não encontrado - %v", job.WorkflowID, err)
        // Mesmo em caso de falha de lookup, avisamos o frontend
        if p.wsHub != nil {
            p.wsHub.BroadcastToUser(job.UserID, realtime.Event{
                Type:    "execution-completed",
                Status:  "failed",
                Message: "Workflow não encontrado",
            })
        }
        return
    }

    version := job.Version
    if version == 0 {
        version = workflow.ActiveVersion
        if version == 0 {
            version = workflow.DraftVersion
        }
    }

    var dbNodes []model.Node
    p.db.Where("workflow_id = ? AND version = ?", workflow.ID, version).Find(&dbNodes)

    var nodes []NodeData
    for _, n := range dbNodes {
        nodes = append(nodes, NodeData{ID: n.ID, Type: n.Type, Data: map[string]any(n.Data)})
    }

    var dbConns []model.Connection
    p.db.Where("workflow_id = ? AND version = ?", workflow.ID, version).Find(&dbConns)

    var conns []ConnectionData
    for _, c := range dbConns {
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

    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
    defer cancel()

    _, err := p.engine.ExecuteWithInitialContext(ctx, workflow.ID, job.ExecutionID, nodes, conns, job.UserID, p.wsHub, job.InitialContext)
    
    // 🔴 CORREÇÃO PRINCIPAL: Avisar o frontend que a execução terminou
    if p.wsHub != nil {
        if err != nil {
            log.Printf("Worker: falha ao executar workflow %s (exec %s): %v", workflow.ID, job.ExecutionID, err)
            p.wsHub.BroadcastToUser(job.UserID, realtime.Event{
                Type:    "execution-completed",
                Status:  "failed",
                Message: err.Error(),
            })
        } else {
            p.wsHub.BroadcastToUser(job.UserID, realtime.Event{
                Type:   "execution-completed",
                Status: "success",
            })
        }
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
    log.Printf("Recovery: a recuperar execução %s", exec.ID)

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

	"github.com/gelsoncosta/autoyetu/internal/model"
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

    // Calcula a data limite
    threshold := time.Now().AddDate(0, 0, -r.retentionDays)
    log.Printf("Retention: Iniciando limpeza para dados anteriores a %s", threshold.Format("2006-01-02 15:04:05"))

    // 1. Limpar StepResults (Cache de Idempotência)
    // Esta tabela cresce muito rápido pois salva o input/output de cada node.
    if res := r.db.WithContext(ctx).Where("created_at < ?", threshold).Delete(&StepResult{}); res.Error != nil {
        log.Printf("Retention: Erro ao limpar StepResults: %v", res.Error)
    } else if res.RowsAffected > 0 {
        log.Printf("Retention: %d StepResults antigos removidos.", res.RowsAffected)
    }

    // 2. Limpar NodeIOData (Inputs/Outputs pesados de cada execução)
    // Contém os JSONs grandes com os dados que passaram pelos nodes.
    if res := r.db.WithContext(ctx).Where("created_at < ?", threshold).Delete(&model.NodeIOData{}); res.Error != nil {
        log.Printf("Retention: Erro ao limpar NodeIOData: %v", res.Error)
    } else if res.RowsAffected > 0 {
        log.Printf("Retention: %d NodeIOData antigos removidos.", res.RowsAffected)
    }

    // 3. Limpar ExecutionLogs (Logs detalhados de execução)
    if res := r.db.WithContext(ctx).Where("created_at < ?", threshold).Delete(&model.ExecutionLog{}); res.Error != nil {
        log.Printf("Retention: Erro ao limpar ExecutionLogs: %v", res.Error)
    } else if res.RowsAffected > 0 {
        log.Printf("Retention: %d ExecutionLogs antigos removidos.", res.RowsAffected)
    }

    // Nota: Não estamos limpando a tabela 'Executions' principal ainda.
    // É bom manter o histórico de que um workflow rodou (mesmo que limpemos os inputs/outputs pesados)
    // para que o usuário possa ver o histórico no painel. Se no futuro a tabela 'Executions' 
    // também ficar gigante, podemos adicionar uma política para deletar execuções com mais de 90 dias.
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

import "errors"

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
    switch nodeType {
    case "MANUAL_TRIGGER", "GOOGLE_FORM_TRIGGER", "STRIPE_TRIGGER",
        "SCHEDULE_TRIGGER", "WEBHOOK_TRIGGER", "EMAIL_TRIGGER":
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
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Event struct {
    Type    string `json:"type"`
    NodeID  string `json:"nodeId,omitempty"`
    Status  string `json:"status,omitempty"`
    Step    string `json:"step,omitempty"`
    Retry   int    `json:"retry,omitempty"`
    Message string `json:"message,omitempty"`
    Output  any    `json:"output,omitempty"`
    Data    any    `json:"data,omitempty"`
}

type Client struct {
    ID     string
    UserID uint
    Conn   *websocket.Conn
    Send   chan []byte
}

type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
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
        clients:    make(map[*Client]bool),
        broadcast:  make(chan []byte, 256),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client] = true
            h.mu.Unlock()
            log.Printf("WebSocket client conectado via canal: %s (user: %d)", client.ID, client.UserID)

        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.Send)
            }
            h.mu.Unlock()
            log.Printf("WebSocket client desconectado: %s", client.ID)

        case message := <-h.broadcast:
            h.mu.RLock()
            for client := range h.clients {
                select {
                case client.Send <- message:
                default:
                    log.Printf("⚠️ Buffer cheio no broadcast global, desconectando cliente lento: %s", client.ID)
                    close(client.Send)
                    delete(h.clients, client)
                }
            }
            h.mu.RUnlock()
        }
    }
}

func (h *Hub) Broadcast(event Event) {
    data, err := json.Marshal(event)
    if err != nil {
        log.Printf("Erro ao serializar evento WebSocket: %v", err)
        return
    }
    h.broadcast <- data
}

func (h *Hub) BroadcastToUser(userID uint, event Event) {
    data, err := json.Marshal(event)
    if err != nil {
        return
    }
    h.mu.RLock()
    defer h.mu.RUnlock()

    clientCount := 0
    for client := range h.clients {
        if client.UserID == userID {
            clientCount++
            select {
            case client.Send <- data:
                // Evento enviado com sucesso para o canal do cliente
            default:
                log.Printf("⚠️ WebSocket buffer cheio para user %d, evento %s descartado", userID, event.Type)
            }
        }
    }
    if clientCount == 0 {
        log.Printf("⚠️ Nenhum cliente WebSocket conectado para o user %d para receber o evento %s", userID, event.Type)
    }
}

func (h *Hub) HandleWebSocket(c *gin.Context, jwtSecret string) {
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        log.Printf("Erro ao fazer upgrade WebSocket: %v", err)
        return
    }

    _ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
    _, message, err := conn.ReadMessage()
    if err != nil {
        log.Printf("Erro ao ler mensagem de auth do WebSocket: %v", err)
        conn.Close()
        return
    }

    token := string(message)
    claims, err := jwt.ValidateToken(token, jwtSecret)
    if err != nil {
        log.Printf("Token JWT inválido no WebSocket: %v", err)
        _ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "token inválido"))
        conn.Close()
        return
    }

    client := &Client{
        ID:     generateID(),
        UserID: claims.UserID,
        Conn:   conn,
        Send:   make(chan []byte, 256),
    }

    // REGISTRO SÍNCRONO
    h.mu.Lock()
    h.clients[client] = true
    h.mu.Unlock()
    log.Printf("WebSocket client conectado e registrado sincronamente: %s (user: %d)", client.ID, client.UserID)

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
    
    // CORREÇÃO: time.Now().Add(pongWait) em vez de apenas pongWait
    _ = client.Conn.SetReadDeadline(time.Now().Add(pongWait))
    
    client.Conn.SetPongHandler(func(string) error {
        _ = client.Conn.SetReadDeadline(time.Now().Add(pongWait))
        return nil
    })

    for {
        _, _, err := client.Conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
                log.Printf("WebSocket erro de leitura: %v", err)
            }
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
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

var Client *goredis.Client

func Init(addr string) error {
    Client = goredis.NewClient(&goredis.Options{
        Addr:     addr,
        PoolSize: 20,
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

// === FILA DE JOBS ===

type Job struct {
    ExecutionID    string            `json:"execution_id"`
    WorkflowID     string            `json:"workflow_id"`
    UserID         uint              `json:"user_id"`
    Version        int               `json:"version,omitempty"`
    InitialContext map[string]any    `json:"initial_context,omitempty"`
    TraceContext   map[string]string `json:"trace_context,omitempty"`
}

func EnqueueJob(ctx context.Context, job Job) error {
    if Client == nil {
        return fmt.Errorf("redis não inicializado")
    }

    // Injeta o contexto do trace atual no mapa para enviar pelo Redis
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

func AcknowledgeJob(ctx context.Context, rawJob string) error {
    if Client == nil {
        return fmt.Errorf("redis não inicializado")
    }
    return Client.LRem(ctx, "workflow:processing", 1, rawJob).Err()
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

// === LOCK COM HEARTBEAT ===

// AcquireLock adquire um lock distribuído e retorna um token único.
// Se o Redis estiver em baixo (Client == nil), retorna um token vazio e nil erro,
// permitindo que o sistema degradado continue (sem proteção contra concorrência, mas a funcionar).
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

// === METRICAS ===

func IncrMetric(ctx context.Context, name string) {
    if Client == nil {
        return
    }
    today := time.Now().Format("2006-01-02")
    key := fmt.Sprintf("metrics:%s:%s", name, today)
    Client.Incr(ctx, key)
    Client.Expire(ctx, key, 30*24*time.Hour)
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
	return &Scheduler{
		db:       db,
		cron:     cron.New(),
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

	s.cron.Start()
	log.Printf("Agendador iniciado com %d jobs", len(scheduled))
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
}

func (s *Scheduler) AddSchedule(workflowID, cronExpr string) (*model.ScheduledWorkflow, error) {
	if s.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	sched := model.ScheduledWorkflow{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		CronExpr:   cronExpr,
		Enabled:    true,
		CreatedAt:  time.Now(),
	}

	if err := s.db.Create(&sched).Error; err != nil {
		return nil, err
	}

	s.addJob(sched)
	return &sched, nil
}

func (s *Scheduler) RemoveSchedule(id string) error {
	if s.db == nil {
		return gorm.ErrInvalidDB
	}
	if entryID, ok := s.entryMap[id]; ok {
		s.cron.Remove(entryID)
		delete(s.entryMap, id)
	}
	return s.db.Where("id = ?", id).Delete(&model.ScheduledWorkflow{}).Error
}

func (s *Scheduler) addJob(sched model.ScheduledWorkflow) {
	entryID, err := s.cron.AddFunc(sched.CronExpr, func() {
		log.Printf("Executando workflow agendado: %s", sched.WorkflowID)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		if s.executor != nil {
			if err := s.executor(ctx, sched.WorkflowID); err != nil {
				log.Printf("Erro ao executar workflow agendado %s: %v", sched.WorkflowID, err)
			}
		}

		now := time.Now()
		if s.db != nil {
			s.db.Model(&sched).Updates(map[string]any{
				"last_run": now,
			})
		}
	})

	if err == nil {
		s.entryMap[sched.ID] = entryID
	}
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
func GetValidToken(db *gorm.DB, userID uint, credentialID string) (string, error) {
    var cred model.Credential
    if err := db.Where("id = ? AND user_id = ?", credentialID, userID).First(&cred).Error; err != nil {
        return "", fmt.Errorf("credencial não encontrada")
    }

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
        db.Save(&cred)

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
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"text/template"
	"time"

	"github.com/google/uuid"
)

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
)

type pathToken struct {
	isIndex bool
	strVal  string
	numVal  int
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

func convertPathToTemplate(expr string) string {
	expr = strings.TrimSpace(expr)

	if expr == "" {
		return ""
	}

	parts := strings.Fields(expr)
	if len(parts) > 0 {
		firstToken := parts[0]
		if builtins[firstToken] {
			return expr
		}
	}

	cleanExpr := expr
	if strings.HasPrefix(cleanExpr, "$.") {
		cleanExpr = cleanExpr[2:]
	} else if strings.HasPrefix(cleanExpr, "$") && len(cleanExpr) > 1 && cleanExpr[1] != '{' {
		cleanExpr = cleanExpr[1:]
	} else if strings.HasPrefix(cleanExpr, ".") {
		cleanExpr = cleanExpr[1:]
	}

	if !strings.ContainsAny(cleanExpr, ".[") {
		return "." + cleanExpr
	}

	tokens := parsePathTokens(cleanExpr)
	if len(tokens) == 0 {
		return "." + cleanExpr
	}

	var buf strings.Builder
	buf.WriteString("index .")
	for _, tok := range tokens {
		if tok.isIndex {
			buf.WriteString(fmt.Sprintf(" %d", tok.numVal))
		} else {
			buf.WriteString(fmt.Sprintf(" %q", tok.strVal))
		}
	}

	return buf.String()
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

	normalizedStr := normalizeTemplate(templateStr)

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
		"add": func(a, b float64) float64 { return a + b },
		"sub": func(a, b float64) float64 { return a - b },
		"mul": func(a, b float64) float64 { return a * b },
		"div": func(a, b float64) float64 {
			if b == 0 {
				return 0
			}
			return a / b
		},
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
			parts := strings.Split(path, ".")
			var current any = m
			for _, part := range parts {
				if part == "" {
					continue
				}
				if valMap, ok := current.(map[string]any); ok {
					current = valMap[part]
				} else if valMapAny, ok := current.(map[any]any); ok {
					current = valMapAny[part]
				} else {
					return nil
				}
			}
			return current
		},
	}

	tmpl, err := template.New("expr").Funcs(funcMap).Option("missingkey=zero").Parse(normalizedStr)
	if err != nil {
		return "", fmt.Errorf("template inválido: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, context); err != nil {
		return "", fmt.Errorf("falha ao executar template: %w", err)
	}

	return buf.String(), nil
}

// ExtractVariables retorna nomes das variáveis disponíveis no nível raiz do context
func ExtractVariables(context map[string]any) []string {
	var vars []string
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

## `backend/tests/e2e_test.go`

```go
package tests

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
    item, err := sched.AddSchedule(wfID, "*/5 * * * *")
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
}
```

---

