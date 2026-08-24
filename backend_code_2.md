# Merged Backend Files

Total files: 158

---

## `backend/cmd/api/main.go`

```go
package main

import (
	"log"

	"github.com/gelsoncosta/autoyetu/internal/app"
	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/logger"
	"github.com/gelsoncosta/autoyetu/internal/server"
	"github.com/gelsoncosta/autoyetu/pkg/tracing"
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
	log.Printf("Autoyetu API iniciando na porta %s...", cfg.Port)

	components, cleanup, err := app.Bootstrap(cfg, false)
	if err != nil {
		log.Fatalf("Erro fatal ao inicializar aplicação: %v", err)
	}
	defer cleanup()

	r := server.SetupRouter(components)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Erro ao executar servidor HTTP: %v", err)
	}
}
```

---

## `backend/cmd/seed/main.go`

```go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/password"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	log.Printf("Iniciando processo de seeding na base de dados: %s", cfg.DatabaseURL)

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
	}

	// 1. AutoMigrate de todos os modelos
	log.Println("Executando AutoMigrate das tabelas do sistema...")
	err = db.AutoMigrate(
		&model.User{},
		&model.Workspace{},
		&model.WorkspaceMember{},
		&model.Folder{},
		&model.Credential{},
		&model.CustomNode{},
		&model.CustomNodeVersion{},
		&model.Workflow{},
		&model.WorkflowVersion{},
		&model.Node{},
		&model.Connection{},
		&model.Execution{},
		&model.ExecutionLog{},
		&model.NodeIOData{},
	)
	if err != nil {
		log.Fatalf("Erro ao executar AutoMigrate: %v", err)
	}

	// 2. Seeding do Utilizador Administrador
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

	if err := db.Where("email = ?", adminEmail).First(&adminUser).Error; err == gorm.ErrRecordNotFound {
		if err := db.Create(&adminUser).Error; err != nil {
			log.Fatalf("Erro ao criar utilizador Admin: %v", err)
		}
		log.Printf("✔ Admin criado: %s (ID: %d)", adminEmail, adminUser.ID)
	} else {
		adminUser.Name = "Administrador do Sistema"
		adminUser.Role = "admin"
		adminUser.PasswordHash = adminHash
		db.Save(&adminUser)
		log.Printf("✔ Admin atualizado: %s (ID: %d)", adminEmail, adminUser.ID)
	}

	// 3. Seeding de 5 Utilizadores Normais
	log.Println("Semeando utilizadores de teste...")
	var testUsers []model.User
	for i := 1; i <= 5; i++ {
		email := fmt.Sprintf("user%d@autoyetu.com", i)
		pass := "password123"
		userHash, _ := password.Hash(pass)

		u := model.User{
			Name:         fmt.Sprintf("Utilizador Teste %d", i),
			Email:        email,
			PasswordHash: userHash,
			Role:         "user",
		}

		if err := db.Where("email = ?", email).First(&u).Error; err == gorm.ErrRecordNotFound {
			db.Create(&u)
			log.Printf("  - Criado utilizador: %s", email)
		}
		testUsers = append(testUsers, u)
	}

	// 4. Workspace Principal do Admin
	log.Println("Semeando Workspace Principal...")
	var workspace model.Workspace
	if err := db.Where("owner_id = ?", adminUser.ID).First(&workspace).Error; err == gorm.ErrRecordNotFound {
		workspace = model.Workspace{
			ID:      uuid.New().String(),
			Name:    "Workspace Principal",
			Type:    "personal",
			OwnerID: adminUser.ID,
		}
		if err := db.Create(&workspace).Error; err != nil {
			log.Fatalf("Erro ao criar Workspace principal: %v", err)
		}
		log.Printf("✔ Workspace criado: %s (%s)", workspace.Name, workspace.ID)
	} else {
		log.Printf("✔ Workspace existente reutilizado: %s (%s)", workspace.Name, workspace.ID)
	}

	// Membro no Workspace
	var member model.WorkspaceMember
	if err := db.Where("workspace_id = ? AND user_id = ?", workspace.ID, adminUser.ID).First(&member).Error; err == gorm.ErrRecordNotFound {
		member = model.WorkspaceMember{
			ID:          uuid.New().String(),
			WorkspaceID: workspace.ID,
			UserID:      adminUser.ID,
			Role:        "admin",
			JoinedAt:    time.Now(),
		}
		db.Create(&member)
	}

	// 5. Pastas do Workspace
	log.Println("Semeando Pastas de Organização...")
	foldersData := []string{"Automações de Vendas", "Integrações ERP", "Notificações & Alertas"}
	var folders []model.Folder
	for _, folderName := range foldersData {
		var f model.Folder
		if err := db.Where("workspace_id = ? AND name = ?", workspace.ID, folderName).First(&f).Error; err == gorm.ErrRecordNotFound {
			f = model.Folder{
				ID:          uuid.New().String(),
				WorkspaceID: workspace.ID,
				Name:        folderName,
			}
			db.Create(&f)
			log.Printf("  - Pasta criada: %s", folderName)
		}
		folders = append(folders, f)
	}

	// 6. Credenciais de Exemplo
	log.Println("Semeando Credenciais de Exemplo...")
	credentialsData := []struct {
		Name string
		Type string
		Val  string
	}{
		{Name: "OpenWeather API Key", Type: "header_auth", Val: "sk_live_openweather_123456"},
		{Name: "Slack Webhook Bot Token", Type: "bearer_auth", Val: "xoxb-slack-bot-token-987654"},
	}
	var credentials []model.Credential
	for _, cData := range credentialsData {
		var cred model.Credential
		if err := db.Where("workspace_id = ? AND name = ?", workspace.ID, cData.Name).First(&cred).Error; err == gorm.ErrRecordNotFound {
			cred = model.Credential{
				ID:              uuid.New().String(),
				WorkspaceID:     workspace.ID,
				CreatedByUserID: adminUser.ID,
				Name:            cData.Name,
				Type:            cData.Type,
				Value:           cData.Val,
			}
			db.Create(&cred)
			log.Printf("  - Credencial criada: %s", cData.Name)
		}
		credentials = append(credentials, cred)
	}

	// 7. Custom Nodes
	log.Println("Semeando Custom Nodes...")
	customNodesData := []struct {
		Name          string
		Type          model.CustomNodeType
		IntegrationID string
		GroupID       string
		Descriptor    map[string]any
		ExecConfig    map[string]any
	}{
		{
			Name:          "Validador NIF Angola",
			Type:          model.CustomNodeExpr,
			IntegrationID: "custom_validators",
			GroupID:       "custom_logic",
			Descriptor: map[string]any{
				"displayName":    "Validador NIF AO",
				"description":    "Valida se um NIF individual ou empresarial de Angola é válido.",
				"icon":           "shield-check",
				"category":       "flow",
				"rootCategoryID": "custom",
				"integrationID":  "custom_validators",
				"groupID":        "custom_logic",
				"inputs":         []map[string]any{{"name": "main", "type": "main"}},
				"outputs":        []map[string]any{{"name": "valid", "type": "main"}, {"name": "invalid", "type": "main"}},
				"properties": []map[string]any{
					{"name": "nif", "displayName": "NIF", "type": "string", "placeholder": "5000123456", "required": true},
				},
			},
			ExecConfig: map[string]any{
				"expression": `typeof nif === 'string' && (nif.length === 10 || nif.length === 14)`,
			},
		},
		{
			Name:          "Conversor Moeda AOA / USD",
			Type:          model.CustomNodeExpr,
			IntegrationID: "custom_finance",
			GroupID:       "custom_logic",
			Descriptor: map[string]any{
				"displayName":    "Conversor AOA/USD",
				"description":    "Converte montantes em Kwanza para Dólar Norte-Americano com taxa de referência.",
				"icon":           "dollar-sign",
				"category":       "flow",
				"rootCategoryID": "custom",
				"integrationID":  "custom_finance",
				"groupID":        "custom_logic",
				"inputs":         []map[string]any{{"name": "main", "type": "main"}},
				"outputs":        []map[string]any{{"name": "main", "type": "main"}},
				"properties": []map[string]any{
					{"name": "amountAOA", "displayName": "Montante (AOA)", "type": "number", "default": 1000},
					{"name": "exchangeRate", "displayName": "Taxa de Câmbio (AOA/USD)", "type": "number", "default": 930},
				},
			},
			ExecConfig: map[string]any{
				"expression": `Number(amountAOA) / Number(exchangeRate || 930)`,
			},
		},
		{
			Name:          "Enviar Notificação Push SMS",
			Type:          model.CustomNodeHTTP,
			IntegrationID: "custom_messaging",
			GroupID:       "custom_actions",
			Descriptor: map[string]any{
				"displayName":    "SMS Gateway AO",
				"description":    "Dispara uma mensagem SMS via API de Gateway local.",
				"icon":           "message-square",
				"category":       "flow",
				"rootCategoryID": "custom",
				"integrationID":  "custom_messaging",
				"groupID":        "custom_actions",
				"inputs":         []map[string]any{{"name": "main", "type": "main"}},
				"outputs":        []map[string]any{{"name": "main", "type": "main"}},
				"properties": []map[string]any{
					{"name": "phone", "displayName": "Número Telefone", "type": "string", "placeholder": "+244923000000"},
					{"name": "message", "displayName": "Mensagem", "type": "string", "placeholder": "A sua encomenda foi enviada!"},
				},
			},
			ExecConfig: map[string]any{
				"url":    "https://api.sms-gateway.ao/v1/send",
				"method": "POST",
				"body":   `{"to": "{{phone}}", "text": "{{message}}"}`,
			},
		},
	}

	for _, cnData := range customNodesData {
		descJSON, _ := json.Marshal(cnData.Descriptor)
		execJSON, _ := json.Marshal(cnData.ExecConfig)

		var cn model.CustomNode
		if err := db.Where("workspace_id = ? AND name = ?", workspace.ID, cnData.Name).First(&cn).Error; err == gorm.ErrRecordNotFound {
			cn = model.CustomNode{
				ID:              uuid.New().String(),
				UserID:          adminUser.ID,
				WorkspaceID:     workspace.ID,
				Name:            cnData.Name,
				Type:            cnData.Type,
				Descriptor:      model.JSON(cnData.Descriptor),
				ExecutionConfig: model.JSON(cnData.ExecConfig),
				ActiveVersion:   1,
				DraftVersion:    1,
				IntegrationID:   cnData.IntegrationID,
				GroupID:         cnData.GroupID,
			}
			db.Create(&cn)

			// Versão Publicada 1
			cnv := model.CustomNodeVersion{
				ID:              uuid.New().String(),
				CustomNodeID:    cn.ID,
				Version:         1,
				Status:          model.CustomNodeVersionPublished,
				Name:            cnData.Name,
				Description:     fmt.Sprintf("Versão inicial de %s", cnData.Name),
				Descriptor:      model.JSON(cnData.Descriptor),
				ExecutionConfig: model.JSON(cnData.ExecConfig),
				AuthorID:        adminUser.ID,
			}
			db.Create(&cnv)
			log.Printf("  - Custom Node criado & publicado: %s", cnData.Name)
		} else {
			cn.Descriptor = model.JSON(cnData.Descriptor)
			cn.ExecutionConfig = model.JSON(cnData.ExecConfig)
			cn.ActiveVersion = 1
			cn.IntegrationID = cnData.IntegrationID
			cn.GroupID = cnData.GroupID
			db.Save(&cn)

			_ = descJSON
			_ = execJSON
		}
	}

	// 8. Workflows de Exemplo
	log.Println("Semeando Workflows de Exemplo...")
	folderID := folders[0].ID
	workflowsData := []struct {
		Name        string
		FolderID    *string
		Nodes       []model.Node
		Connections []model.Connection
	}{
		{
			Name:     "Processamento de Encomendas Webhook",
			FolderID: &folderID,
			Nodes: []model.Node{
				{
					ID:        "node-trigger-1",
					Name:      "Receber Pedido Webhook",
					Type:      "WEBHOOK_TRIGGER",
					PositionX: 100,
					PositionY: 200,
					Data: model.JSON{
						"webhookPath":      "order-received",
						"requireSignature": false,
					},
				},
				{
					ID:        "node-code-1",
					Name:      "Calcular Desconto",
					Type:      "CODE",
					PositionX: 450,
					PositionY: 200,
					Data: model.JSON{
						"code": `// Calcula desconto de 10% para compras superiores a 50.000 AOA
const total = items.reduce((acc, item) => acc + (item.price || 0), 0);
return { total, discount: total > 50000 ? total * 0.10 : 0 };`,
					},
				},
				{
					ID:        "node-respond-1",
					Name:      "Responder ao Webhook",
					Type:      "RESPOND_TO_WEBHOOK",
					PositionX: 800,
					PositionY: 200,
					Data: model.JSON{
						"statusCode": 200,
						"body":       `{ "status": "success", "total": {{node-code-1.total}}, "discount": {{node-code-1.discount}} }`,
					},
				},
			},
			Connections: []model.Connection{
				{
					ID:         uuid.New().String(),
					FromNodeID: "node-trigger-1",
					ToNodeID:   "node-code-1",
					FromOutput: "main",
					ToInput:    "main",
				},
				{
					ID:         uuid.New().String(),
					FromNodeID: "node-code-1",
					ToNodeID:   "node-respond-1",
					FromOutput: "main",
					ToInput:    "main",
				},
			},
		},
		{
			Name:     "Sincronização Diária de Clientes",
			FolderID: nil,
			Nodes: []model.Node{
				{
					ID:        "node-schedule-1",
					Name:      "Agendamento Diário (09:00)",
					Type:      "CRON_TRIGGER",
					PositionX: 100,
					PositionY: 200,
					Data: model.JSON{
						"cron": "0 9 * * *",
					},
				},
				{
					ID:        "node-http-1",
					Name:      "Buscar Clientes CRM",
					Type:      "HTTP_REQUEST",
					PositionX: 450,
					PositionY: 200,
					Data: model.JSON{
						"url":    "https://jsonplaceholder.typicode.com/users",
						"method": "GET",
					},
				},
			},
			Connections: []model.Connection{
				{
					ID:         uuid.New().String(),
					FromNodeID: "node-schedule-1",
					ToNodeID:   "node-http-1",
					FromOutput: "main",
					ToInput:    "main",
				},
			},
		},
	}

	var createdWorkflows []model.Workflow
	for _, wfData := range workflowsData {
		var wf model.Workflow
		if err := db.Where("workspace_id = ? AND name = ?", workspace.ID, wfData.Name).First(&wf).Error; err == gorm.ErrRecordNotFound {
			wf = model.Workflow{
				ID:              uuid.New().String(),
				Name:            wfData.Name,
				WorkspaceID:     workspace.ID,
				CreatedByUserID: adminUser.ID,
				FolderID:        wfData.FolderID,
				WebhookSecret:   uuid.New().String(),
				ActiveVersion:   1,
				DraftVersion:    1,
			}
			db.Create(&wf)

			// Snapshot
			for i := range wfData.Nodes {
				wfData.Nodes[i].WorkflowID = wf.ID
			}
			for i := range wfData.Connections {
				wfData.Connections[i].WorkflowID = wf.ID
			}

			snapshotStruct := model.WorkflowSnapshot{
				Nodes:       wfData.Nodes,
				Connections: wfData.Connections,
			}
			snapBytes, _ := json.Marshal(snapshotStruct)

			wv := model.WorkflowVersion{
				ID:         uuid.New().String(),
				WorkflowID: wf.ID,
				Version:    1,
				AuthorID:   adminUser.ID,
				Message:    "Versão inicial semeada",
				Snapshot:   datatypes.JSON(snapBytes),
			}
			db.Create(&wv)

			log.Printf("  - Workflow criado & publicado: %s", wfData.Name)
			createdWorkflows = append(createdWorkflows, wf)
		} else {
			createdWorkflows = append(createdWorkflows, wf)
		}
	}

	// 9. Histórico de Execuções de Teste
	log.Println("Semeando Execuções de Teste...")
	if len(createdWorkflows) > 0 {
		targetWF := createdWorkflows[0]

		execsData := []struct {
			Status     string
			DurationMs int64
			Error      *string
			OffsetMin  int
		}{
			{Status: "SUCCESS", DurationMs: 320, Error: nil, OffsetMin: 5},
			{Status: "SUCCESS", DurationMs: 410, Error: nil, OffsetMin: 25},
			{Status: "FAILED", DurationMs: 1150, Error: stringPtr("Timeout na ligação ao servidor HTTP remoto"), OffsetMin: 60},
			{Status: "RUNNING", DurationMs: 0, Error: nil, OffsetMin: 1},
		}

		for idx, exInfo := range execsData {
			startTime := time.Now().Add(time.Duration(-exInfo.OffsetMin) * time.Minute)
			var endTime *time.Time
			if exInfo.Status != "RUNNING" {
				t := startTime.Add(time.Duration(exInfo.DurationMs) * time.Millisecond)
				endTime = &t
			}

			ex := model.Execution{
				ID:          uuid.New().String(),
				WorkflowID:  targetWF.ID,
				UserID:      adminUser.ID,
				Version:     1,
				Status:      exInfo.Status,
				Error:       exInfo.Error,
				StartedAt:   startTime,
				CompletedAt: endTime,
				DurationMs:  exInfo.DurationMs,
			}

			if err := db.Where("id = ?", ex.ID).First(&model.Execution{}).Error; err == gorm.ErrRecordNotFound {
				db.Create(&ex)

				// Log de execução
				logEntry := model.ExecutionLog{
					ID:           uuid.New().String(),
					ExecutionID:  ex.ID,
					NodeID:       "node-trigger-1",
					NodeType:     "WEBHOOK_TRIGGER",
					NodeName:     "Receber Pedido Webhook",
					StepOrder:    1,
					Status:       exInfo.Status,
					Level:        "INFO",
					Message:      fmt.Sprintf("Execução #%d terminada com estado %s", idx+1, exInfo.Status),
					DurationMs:   exInfo.DurationMs,
					StartedAt:    startTime,
					CompletedAt:  endTime,
				}
				db.Create(&logEntry)
			}
		}
		log.Println("  - Execuções de exemplo registradas com sucesso.")
	}

	log.Println("\n=========================================================")
	log.Println("   SEEDING CONCLUÍDO COM SUCESSO!")
	log.Println("=========================================================")
	log.Printf(" Admin:     %s (Senha: %s)", adminEmail, adminPass)
	log.Printf(" Workspace: %s", workspace.Name)
	log.Printf(" Workflows: %d semeados", len(workflowsData))
	log.Printf(" CustomNodes: %d semeados", len(customNodesData))
	log.Println("=========================================================")
}

func stringPtr(s string) *string {
	return &s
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

	"github.com/gelsoncosta/autoyetu/internal/app"
	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/logger"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/tracing"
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

	components, cleanup, err := app.Bootstrap(cfg, true)
	if err != nil {
		log.Fatalf("Erro fatal ao inicializar worker: %v", err)
	}
	defer cleanup()

	// Hot-reload de nós customizados via Redis PubSub
	go func() {
		pubsub := redis.SubscribeCustomNodeUpdates(context.Background())
		if pubsub == nil {
			log.Println("Aviso: Redis PubSub indisponível. Hot-reload de custom nodes desativado.")
			return
		}
		defer pubsub.Close()

		ch := pubsub.Channel()
		for msg := range ch {
			var event struct {
				Action     string           `json:"action"`
				CustomNode model.CustomNode `json:"custom_node"`
			}
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				continue
			}

			var desc node_definition.NodeDescriptor
			b, _ := json.Marshal(event.CustomNode.Descriptor)
			_ = json.Unmarshal(b, &desc)
			nodeType := desc.Type
			if nodeType == "" {
				nodeType = string(event.CustomNode.Type)
			}

			components.NodeRegistry.UnregisterCustom(nodeType)
			components.Engine.InvalidateCustomNode(nodeType)
			log.Printf("[Hot-Reload] Custom node %s atualizado no Worker.", nodeType)
		}
	}()

	components.WorkerPool.Start()

	integrity := orchestrator.NewIntegrityChecker(components.DB)
	integrity.RepairOrphanedExecutions(context.Background())

	recovery := orchestrator.NewRecoveryAgent(components.DB, components.Engine, components.WorkerPool, components.WsHub)
	recovery.Start()
	defer recovery.Stop()
	recovery.RecoverStuckExecutions()

	retention := orchestrator.NewRetentionService(components.DB)
	retention.Start()
	defer retention.Stop()

	log.Println("Worker pronto para processar jobs.")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Sinal de desligamento recebido. Aguardando término dos workers...")

	done := make(chan struct{})
	go func() {
		components.WorkerPool.Stop()
		close(done)
	}()

	select {
	case <-done:
		log.Println("Worker parado graciosamente.")
	case <-time.After(30 * time.Second):
		log.Println("Timeout atingido. Encerramento forçado.")
	}
}
```

---

## `backend/internal/app/app.go`

```go
package app

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/integrations"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

// Components holds all core infrastructure and application singletons
type Components struct {
	Config       *config.Config
	DB           *gorm.DB
	WsHub        *realtime.Hub
	NodeRegistry *node_definition.NodeRegistry
	Engine       *orchestrator.Engine
	WorkerPool   *orchestrator.WorkerPool
	Scheduler    *scheduler.Scheduler
}

// Bootstrap initializes the database, redis, sandboxes, engine, and registries
func Bootstrap(cfg *config.Config, isWorker bool) (*Components, func(), error) {
	// 1. Database connection & pooling
	gormCfg := &gorm.Config{
		Logger:      gormLogger.Default.LogMode(gormLogger.Silent),
		PrepareStmt: cfg.DBPrepareStmt,
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), gormCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("falha ao conectar ao banco PostgreSQL: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("falha ao obter sql.DB do GORM: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.DBConnMaxLifetimeHrs) * time.Hour)

	log.Printf("Pool do Postgres configurado: MaxOpen=%d, MaxIdle=%d, Lifetime=%dh",
		cfg.DBMaxOpenConns, cfg.DBMaxIdleConns, cfg.DBConnMaxLifetimeHrs)

	// 2. Migrations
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
		&model.ChatMessage{},
		&model.VectorDocument{},
		&orchestrator.StepResult{},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("falha ao executar AutoMigrate: %w", err)
	}

	// 3. Encryption & Redis
	if err := encryption.Init(cfg.EncryptionKey); err != nil {
		return nil, nil, fmt.Errorf("falha ao inicializar chave de encriptação: %w", err)
	}

	if err := redis.Init(cfg.RedisURL, cfg.RedisPoolSize); err != nil {
		log.Printf("Aviso: Redis indisponível. Durabilidade cross-processo desativada.")
	}

	// 4. QuickJS Sandbox pool
	executors.InitCodeSandboxPool(sandbox.DefaultPoolConfig(cfg.SandboxPoolSize))

	// 5. Realtime Hub
	wsHub := realtime.NewHub()
	go wsHub.Run()

	// 6. Node Registry & Native Integrations
	nodeRegistry := node_definition.NewNodeRegistry()
	integrations.RegisterAll(nodeRegistry)

	// 7. Orchestrator Engine
	engine := orchestrator.NewEngine(db, cfg.MaxNodeRunsLogged, cfg.MaxNodeOutputsRetained)
	engine.SetCustomExecutorFactory(func(cnType model.CustomNodeType, config []byte) orchestrator.Executor {
		sType := strings.ToUpper(strings.TrimSpace(string(cnType)))
		switch sType {
		case "CODE":
			return executors.NewCustomCodeExecutor(config)
		case "EXPR":
			return executors.NewExprTransformExecutor(config)
		case "WEBHOOK":
			return executors.NewCustomWebhookTriggerExecutor(config)
		case "POLLING":
			return executors.NewCustomPollingTriggerExecutor(config)
		default:
			return executors.NewCustomHTTPExecutor(config)
		}
	})

	for nodeType, execFn := range nodeRegistry.AllExecutors() {
		engine.Register(nodeType, execFn)
	}

	engine.GetAsyncLogger().Start()

	// 8. Worker Pool
	var pool *orchestrator.WorkerPool
	if isWorker {
		pool = orchestrator.NewWorkerPool(cfg.WorkerPoolSize, db, engine, wsHub)
	} else {
		pool = orchestrator.NewWorkerPool(0, nil, nil, wsHub)
	}

	// 9. Scheduler (only for API / primary instance)
	var sched *scheduler.Scheduler
	if !isWorker {
		sched = scheduler.NewScheduler(db, func(ctx context.Context, workflowID string) error {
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
	}

	components := &Components{
		Config:       cfg,
		DB:           db,
		WsHub:        wsHub,
		NodeRegistry: nodeRegistry,
		Engine:       engine,
		WorkerPool:   pool,
		Scheduler:    sched,
	}

	cleanup := func() {
		log.Println("Encerrando componentes do Autoyetu...")
		if sched != nil {
			sched.Stop()
		}
		if pool != nil && isWorker {
			pool.Stop()
		}
		engine.GetAsyncLogger().Stop()
		executors.ShutdownCodeSandboxPool()
	}

	return components, cleanup, nil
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

	// Configurações de Concorrência
	WorkerPoolSize       int // Workers externos consumindo a fila Redis
	SandboxPoolSize      int // VMs QuickJS para o Node CODE

	MaxNodeRunsLogged int
	MaxNodeOutputsRetained int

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

		WorkerPoolSize:       getEnvInt("WORKER_POOL_SIZE", 10),
		SandboxPoolSize:      getEnvInt("SANDBOX_POOL_SIZE", 8),

		MaxNodeRunsLogged:      getEnvInt("MAX_NODE_RUNS_LOGGED", 500),
		MaxNodeOutputsRetained: getEnvInt("ENGINE_MAX_NODE_OUTPUTS_RETAINED", 50),

		RedisPoolSize: getEnvInt("REDIS_POOL_SIZE", 25),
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
	"github.com/gelsoncosta/autoyetu/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		authService: service.NewAuthService(db, cfg.JWTSecret),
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

	user, token, err := h.authService.Register(service.RegisterInput{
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

	c.SetCookie("token", token, 3600*24, "/", "", false, true)
	c.JSON(http.StatusCreated, gin.H{"token": token, "user": user})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, token, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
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

	user, err := h.authService.GetUserByID(userID.(uint))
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

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "sessão terminada"})
}

func (h *AuthHandler) WsToken(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "não autorizado"})
		return
	}

	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)
	if roleStr == "" {
		roleStr = "user"
	}

	token, err := h.authService.GenerateWsToken(userID.(uint), roleStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar ws token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":    token,
		"ws_token": token,
	})
}
```

---

## `backend/internal/handler/binary.go`

```go
package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BinaryHandler struct {
	db *gorm.DB
}

func NewBinaryHandler(db *gorm.DB) *BinaryHandler {
	return &BinaryHandler{db: db}
}

// DownloadBinary serves a binary file belonging to an execution.
// Supports both direct stream preview (images, pdfs, audio, video) and forced download (?download=true).
func (h *BinaryHandler) DownloadBinary(c *gin.Context) {
	executionID := c.Param("id")
	fileID := c.Param("fileId")
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")

	if executionID == "" || fileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Execution ID and File ID are required"})
		return
	}

	// 1. Verify access to the execution & workspace
	var execution model.Execution
	query := h.db.Joins("JOIN workflows ON workflows.id = executions.workflow_id").Where("executions.id = ?", executionID)
	if userRole != "admin" || (workspaceID != "system" && workspaceID != "") {
		query = query.Where("workflows.workspace_id = ?", workspaceID)
	}

	if err := query.First(&execution).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Execution not found or access denied"})
		return
	}

	// 2. Build expected storage path and retrieve file from adapter
	storagePath := filepath.ToSlash(filepath.Join(executionID, fileID+".bin"))
	adapter := storage.GetDefaultAdapter()
	if adapter == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Storage adapter not configured"})
		return
	}

	// If local filesystem path is available, use http.ServeFile for automatic Range requests & caching
	if localPath, ok := adapter.GetFilePath(storagePath); ok {
		if _, err := os.Stat(localPath); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Binary file not found on disk"})
			return
		}

		fileName := c.DefaultQuery("filename", fileID)
		if !strings.Contains(fileName, ".") {
			fileName += ".bin"
		}

		mimeType := c.DefaultQuery("mime", "application/octet-stream")
		isDownload := c.DefaultQuery("download", "false") == "true"

		c.Header("Content-Type", mimeType)
		if isDownload {
			c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
		} else {
			c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, fileName))
		}

		http.ServeFile(c.Writer, c.Request, localPath)
		return
	}

	// Fallback streaming via StorageAdapter.Read
	stream, err := adapter.Read(c.Request.Context(), storagePath)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Binary blob not found"})
		return
	}
	defer stream.Close()

	fileName := c.DefaultQuery("filename", fileID)
	mimeType := c.DefaultQuery("mime", "application/octet-stream")
	isDownload := c.DefaultQuery("download", "false") == "true"

	c.Header("Content-Type", mimeType)
	if isDownload {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	} else {
		c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, fileName))
	}

	buf := make([]byte, 64*1024)
	_, _ = io.CopyBuffer(c.Writer, stream, buf)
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
    userRole, _ := c.Get("userRole")
    showArchived := c.Query("archived") == "true"

    var creds []model.Credential
    var query *gorm.DB
    if userRole == "admin" && (workspaceID == "system" || workspaceID == "") {
        query = h.db.Model(&model.Credential{})
    } else {
        query = h.db.Where("workspace_id = ?", workspaceID)
    }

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
            Where("workflow_versions.snapshot::text ILIKE ?", searchPattern).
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
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/redis"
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
	h := &CustomNodeHandler{db: db, registry: registry, engine: engine}
	h.LoadAllCustomNodes()
	return h
}

func (h *CustomNodeHandler) LoadAllCustomNodes() {
	var customNodes []model.CustomNode
	if err := h.db.Unscoped().Find(&customNodes).Error; err == nil {
		for _, cn := range customNodes {
			if cn.DeletedAt.Valid {
				h.registerCustomNodeExecutorOnly(cn)
			} else {
				h.registerCustomNode(cn)
			}
		}
	}
}

func (h *CustomNodeHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	isAdmin := userRole == "admin"

	var input struct {
		Name            string               `json:"name" binding:"required"`
		Type            model.CustomNodeType `json:"type" binding:"required"`
		Descriptor      model.JSON           `json:"descriptor" binding:"required"`
		ExecutionConfig model.JSON           `json:"execution_config" binding:"required"`
		IntegrationID   string               `json:"integration_id"`
		GroupID         string               `json:"group_id"`
		FolderID        *string              `json:"folder_id"`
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
	if isAdmin {
		if desc.IsTrigger && !strings.Contains(targetType, "TRIGGER") {
			targetType += "_TRIGGER"
		}
		if targetType == "" || targetType == "CUSTOM_MY_NODE" || targetType == "CUSTOM_NODE" || h.registry.IsBuiltin(targetType) {
			slug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(input.Name, "_"))
			if slug == "" {
				slug = "NODE"
			}
			shortID := strings.ToUpper(uuid.New().String()[:8])
			targetType = fmt.Sprintf("NATIVE_%s_%s", slug, shortID)
		} else if !strings.HasPrefix(targetType, "NATIVE_") {
			targetType = "NATIVE_" + strings.ToUpper(strings.ReplaceAll(targetType, " ", "_"))
		}
		if _, isBuiltin := h.registry.GetDescriptor(targetType); isBuiltin {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Identificador já em uso por outro nó do sistema"})
			return
		}
		desc.Type = targetType
		desc.IsCustom = false
		if desc.RootCategoryID == "" {
			desc.RootCategoryID = "action"
		}
	} else {
		if targetType == "" || targetType == "CUSTOM_MY_NODE" || targetType == "CUSTOM_NODE" || h.registry.IsBuiltin(targetType) {
			slug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(input.Name, "_"))
			if slug == "" {
				slug = "NODE"
			}
			shortID := strings.ToUpper(uuid.New().String()[:8])
			targetType = fmt.Sprintf("CUSTOM_%s_%s", slug, shortID)
		} else if !strings.HasPrefix(targetType, "CUSTOM_") {
			targetType = "CUSTOM_" + strings.ToUpper(strings.ReplaceAll(targetType, " ", "_"))
		}

		if _, isBuiltin := h.registry.GetDescriptor(strings.TrimPrefix(targetType, "CUSTOM_")); isBuiltin {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Identificador reservado por nós nativos do sistema"})
			return
		}
		desc.Type = targetType
		desc.IsCustom = true
		desc.RootCategoryID = "custom"
	}

	ensureCustomNodeProperties(&desc, input.Name)

	bDescUpdated, _ := json.Marshal(desc)
	var mapDesc model.JSON
	_ = json.Unmarshal(bDescUpdated, &mapDesc)

	customNode := model.CustomNode{
		ID:              uuid.New().String(),
		UserID:          userID,
		WorkspaceID:     workspaceID,
		FolderID:        input.FolderID,
		Name:            input.Name,
		Type:            input.Type,
		Descriptor:      mapDesc,
		ExecutionConfig: input.ExecutionConfig,
		IntegrationID:   input.IntegrationID,
		GroupID:         input.GroupID,
		DraftVersion:    1,
		ActiveVersion:   0,
		IsNative:        isAdmin,
	}
	h.publishNodeChange("upsert", customNode)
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
	userRole, _ := c.Get("userRole")
	folderID := c.Query("folder_id")

	var query *gorm.DB
	if userRole == "admin" {
		query = h.db.Model(&model.CustomNode{})
	} else {
		query = h.db.Where("workspace_id = ? AND is_native = ?", workspaceID, false)
	}

	if folderID == "root" || folderID == "null" {
		query = query.Where("folder_id IS NULL")
	} else if folderID != "" && folderID != "all" {
		query = query.Where("folder_id = ?", folderID)
	}

	var customNodes []model.CustomNode
	if err := query.Find(&customNodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao listar custom nodes"})
		return
	}

	c.JSON(http.StatusOK, customNodes)
}

func (h *CustomNodeHandler) Get(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	c.JSON(http.StatusOK, customNode)
}

func (h *CustomNodeHandler) ListVersions(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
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
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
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

	// Atualizar a propriedade "version" dentro do descritor JSON
	var descObj map[string]interface{}
	if b, err := json.Marshal(customNode.Descriptor); err == nil {
		_ = json.Unmarshal(b, &descObj)
		descObj["version"] = newVersionNum
		if tStr, ok := descObj["type"].(string); ok && tStr != "" {
			customNode.Type = model.CustomNodeType(tStr)
		}
		bUpdated, _ := json.Marshal(descObj)
		var mapDesc model.JSON
		_ = json.Unmarshal(bUpdated, &mapDesc)
		customNode.Descriptor = mapDesc
	}

	customNode.ActiveVersion = newVersionNum
	customNode.DraftVersion = newVersionNum + 1

	if err := tx.Model(&customNode).Updates(map[string]interface{}{
		"active_version": customNode.ActiveVersion,
		"draft_version":  customNode.DraftVersion,
		"descriptor":     customNode.Descriptor,
		"type":           customNode.Type,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar versão ativa do nó"})
		return
	}

	tx.Commit()
	h.registerCustomNode(customNode)
	h.publishNodeChange("upsert", customNode)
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
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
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
	h.publishNodeChange("upsert", customNode)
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
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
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
	h.publishNodeChange("upsert", customNode)
	c.JSON(http.StatusOK, gin.H{
		"message":     fmt.Sprintf("Versão %d definida como publicada", verNum),
		"custom_node": customNode,
	})
}

func (h *CustomNodeHandler) GetPublishedVersionDescriptors(c *gin.Context) {
	nodeType := c.Param("type")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	query := h.db.Where("(type = ? OR id::text = ? OR descriptor->>'type' = ?) AND (workspace_id = ? OR is_native = ?)", nodeType, nodeType, nodeType, workspaceID, true)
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
	userRole, _ := c.Get("userRole")
	isAdmin := userRole == "admin"

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado ou sem permissão"})
		return
	}

	if customNode.IsNative && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Apenas administradores podem atualizar nós nativos do sistema"})
		return
	}

	var input struct {
		Name            string               `json:"name"`
		Type            model.CustomNodeType `json:"type"`
		Descriptor      model.JSON           `json:"descriptor"`
		ExecutionConfig model.JSON           `json:"execution_config"`
		FolderID        *string              `json:"folder_id"`
		IntegrationID   string               `json:"integration_id"`
		GroupID         string               `json:"group_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos", "details": err.Error()})
		return
	}

	updates := map[string]interface{}{}
	if input.FolderID != nil {
		updates["folder_id"] = input.FolderID
	}
	if input.Name != "" {
		updates["name"] = input.Name
	}
	if input.Type != "" {
		updates["type"] = input.Type
	}
	if input.IntegrationID != "" {
		updates["integration_id"] = input.IntegrationID
	}
	if input.GroupID != "" {
		updates["group_id"] = input.GroupID
	}

	if input.Descriptor != nil {
		var desc node_definition.NodeDescriptor
		if bDesc, err := json.Marshal(input.Descriptor); err == nil {
			_ = json.Unmarshal(bDesc, &desc)
			if desc.Type == "" || desc.Type == "CUSTOM_MY_NODE" || desc.Type == "CUSTOM_NODE" || h.registry.IsBuiltin(desc.Type) {
				if customNode.Type != "" && !h.registry.IsBuiltin(string(customNode.Type)) {
					desc.Type = string(customNode.Type)
				} else {
					slug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(customNode.Name, "_"))
					if slug == "" {
						slug = "NODE"
					}
					shortID := customNode.ID
					if len(shortID) >= 8 {
						shortID = shortID[:8]
					}
					if customNode.IsNative {
						desc.Type = fmt.Sprintf("NATIVE_%s_%s", slug, shortID)
					} else {
						desc.Type = fmt.Sprintf("CUSTOM_%s_%s", slug, shortID)
					}
				}
			}
			if desc.IsTrigger && !strings.Contains(desc.Type, "TRIGGER") {
				desc.Type += "_TRIGGER"
			}
			if customNode.IsNative {
				if !strings.HasPrefix(desc.Type, "NATIVE_") && desc.Type != "" {
					desc.Type = "NATIVE_" + desc.Type
				}
				desc.IsCustom = false
				if desc.RootCategoryID == "" {
					desc.RootCategoryID = "action"
				}
			} else {
				if !strings.HasPrefix(desc.Type, "CUSTOM_") && desc.Type != "" {
					desc.Type = "CUSTOM_" + desc.Type
				}
				desc.IsCustom = true
				if desc.RootCategoryID == "" {
					desc.RootCategoryID = "custom"
				}
			}
			if input.IntegrationID != "" {
				desc.IntegrationID = input.IntegrationID
			}
			if input.GroupID != "" {
				desc.GroupID = input.GroupID
			}
			ensureCustomNodeProperties(&desc, customNode.Name)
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
	// Recarregar o custom node atualizado da BD
	if err := h.db.Where("id = ?", id).First(&customNode).Error; err != nil {
		fmt.Printf("[DEBUG Update] Falha ao recarregar custom node %s: %v\n", id, err)
	}
	fmt.Printf("[DEBUG Update] Node recarregado: Name=%s, Type=%s, Descriptor keys=%v\n", customNode.Name, customNode.Type, func() []string {
		keys := []string{}
		if customNode.Descriptor != nil {
			for k := range customNode.Descriptor {
				keys = append(keys, k)
			}
		}
		return keys
	}())
	h.registerCustomNode(customNode)
	h.publishNodeChange("upsert", customNode)
	c.JSON(http.StatusOK, customNode)
}

type ExportCustomNodesPackage struct {
	Version         string             `json:"version"`
	ExportedAt      time.Time          `json:"exported_at"`
	SourceWorkspace string             `json:"source_workspace_id"`
	Folders         []model.Folder     `json:"folders"`
	CustomNodes     []model.CustomNode `json:"custom_nodes"`
}

func (h *CustomNodeHandler) Export(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	folderID := c.Query("folder_id")

	var folders []model.Folder
	var customNodes []model.CustomNode

	if folderID == "" || folderID == "all" {
		h.db.Where("workspace_id = ? AND type = ?", workspaceID, "CUSTOM_NODE").Find(&folders)
		h.db.Where("workspace_id = ?", workspaceID).Find(&customNodes)
	} else {
		targetFolderIDs := h.collectSubfolderIDs(workspaceID, folderID)
		h.db.Where("workspace_id = ? AND type = ? AND id IN ?", workspaceID, "CUSTOM_NODE", targetFolderIDs).Find(&folders)
		h.db.Where("workspace_id = ? AND folder_id IN ?", workspaceID, targetFolderIDs).Find(&customNodes)
	}

	pkg := ExportCustomNodesPackage{
		Version:         "1.0",
		ExportedAt:      time.Now(),
		SourceWorkspace: workspaceID,
		Folders:         folders,
		CustomNodes:     customNodes,
	}

	c.JSON(http.StatusOK, pkg)
}

func (h *CustomNodeHandler) collectSubfolderIDs(workspaceID string, rootFolderID string) []string {
	ids := []string{rootFolderID}
	var children []model.Folder
	h.db.Where("workspace_id = ? AND type = ? AND parent_folder_id = ?", workspaceID, "CUSTOM_NODE", rootFolderID).Find(&children)
	for _, child := range children {
		ids = append(ids, h.collectSubfolderIDs(workspaceID, child.ID)...)
	}
	return ids
}

// publishNodeChange notifica o worker para fazer hot-reload
func (h *CustomNodeHandler) publishNodeChange(action string, cn model.CustomNode) {
	if redis.Client == nil {
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"action":      action, // "upsert" ou "delete"
		"custom_node": cn,
	})
	redis.PublishCustomNodeUpdate(context.Background(), payload)
}

type ImportCustomNodesInput struct {
	ConflictStrategy string                   `json:"conflict_strategy"` // "KEEP_BOTH" | "OVERWRITE" | "SKIP"
	TargetFolderID   *string                  `json:"target_folder_id"`
	Package          ExportCustomNodesPackage `json:"package"`
}

type ImportCustomNodesResult struct {
	ImportedCount    int `json:"imported_count"`
	OverwrittenCount int `json:"overwritten_count"`
	SkippedCount     int `json:"skipped_count"`
	CopiesCreated    int `json:"copies_created"`
}

func (h *CustomNodeHandler) Import(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	isAdmin := userRole == "admin"

	var input ImportCustomNodesInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pacote ou parâmetros de importação inválidos", "details": err.Error()})
		return
	}

	if input.ConflictStrategy == "" {
		input.ConflictStrategy = "KEEP_BOTH"
	}

	folderIDMap := make(map[string]string)
	for _, pkgFolder := range input.Package.Folders {
		newFolderID := uuid.New().String()
		folderIDMap[pkgFolder.ID] = newFolderID
	}

	for _, pkgFolder := range input.Package.Folders {
		newFolderID := folderIDMap[pkgFolder.ID]
		var parentID *string
		if pkgFolder.ParentFolderID != nil && folderIDMap[*pkgFolder.ParentFolderID] != "" {
			pID := folderIDMap[*pkgFolder.ParentFolderID]
			parentID = &pID
		} else {
			parentID = input.TargetFolderID
		}

		newFolder := model.Folder{
			ID:             newFolderID,
			WorkspaceID:    workspaceID,
			ParentFolderID: parentID,
			Name:           pkgFolder.Name,
			Type:           "CUSTOM_NODE",
		}
		var existingFolder model.Folder
		if parentID == nil {
			if err := h.db.Where("workspace_id = ? AND type = ? AND parent_folder_id IS NULL AND name = ?", workspaceID, "CUSTOM_NODE", pkgFolder.Name).First(&existingFolder).Error; err == nil {
				folderIDMap[pkgFolder.ID] = existingFolder.ID
			} else {
				h.db.Create(&newFolder)
			}
		} else {
			if err := h.db.Where("workspace_id = ? AND type = ? AND parent_folder_id = ? AND name = ?", workspaceID, "CUSTOM_NODE", *parentID, pkgFolder.Name).First(&existingFolder).Error; err == nil {
				folderIDMap[pkgFolder.ID] = existingFolder.ID
			} else {
				h.db.Create(&newFolder)
			}
		}
	}

	result := ImportCustomNodesResult{}

	for _, pkgCn := range input.Package.CustomNodes {
		var mappedFolderID *string
		if pkgCn.FolderID != nil && folderIDMap[*pkgCn.FolderID] != "" {
			fID := folderIDMap[*pkgCn.FolderID]
			mappedFolderID = &fID
		} else {
			mappedFolderID = input.TargetFolderID
		}

		var existingCn model.CustomNode
		var desc node_definition.NodeDescriptor
		b, _ := json.Marshal(pkgCn.Descriptor)
		_ = json.Unmarshal(b, &desc)
		nodeType := desc.Type
		if nodeType == "" {
			nodeType = string(pkgCn.Type)
		}

		if isAdmin {
			nodeType = strings.TrimPrefix(nodeType, "CUSTOM_")
			desc.Type = nodeType
			desc.IsCustom = false
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "action"
			}
		} else {
			if !strings.HasPrefix(nodeType, "CUSTOM_") {
				nodeType = "CUSTOM_" + strings.ToUpper(strings.ReplaceAll(nodeType, " ", "_"))
			}
			desc.Type = nodeType
			desc.IsCustom = true
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "custom"
			}
		}

		bUpdatedDesc, _ := json.Marshal(desc)
		var mapDesc model.JSON
		_ = json.Unmarshal(bUpdatedDesc, &mapDesc)
		pkgCn.Descriptor = mapDesc
		pkgCn.Type = model.CustomNodeType(nodeType)

		var err error
		if isAdmin {
			err = h.db.Where("(is_native = ? OR workspace_id = ?) AND (name = ? OR type = ?)", true, workspaceID, pkgCn.Name, nodeType).First(&existingCn).Error
		} else {
			err = h.db.Where("workspace_id = ? AND (name = ? OR type = ?)", workspaceID, pkgCn.Name, nodeType).First(&existingCn).Error
		}
		if err == nil {
			switch input.ConflictStrategy {
			case "SKIP":
				result.SkippedCount++
				continue

			case "OVERWRITE":
				existingCn.Descriptor = pkgCn.Descriptor
				existingCn.ExecutionConfig = pkgCn.ExecutionConfig
				existingCn.IntegrationID = pkgCn.IntegrationID
				existingCn.GroupID = pkgCn.GroupID
				if mappedFolderID != nil {
					existingCn.FolderID = mappedFolderID
				}
				h.db.Save(&existingCn)
				h.registerCustomNode(existingCn)
				result.OverwrittenCount++

			case "KEEP_BOTH":
				fallthrough
			default:
				newName := fmt.Sprintf("%s (Cópia)", pkgCn.Name)
				newSlug := fmt.Sprintf("CUSTOM_%s_%s", strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(pkgCn.Name, "_")), strings.ToUpper(uuid.New().String()[:6]))
				desc.Type = newSlug
				desc.DisplayName = newName
				desc.IsCustom = true
				bUpdated, _ := json.Marshal(desc)
				var mapDescCopy model.JSON
				_ = json.Unmarshal(bUpdated, &mapDescCopy)

				newCn := model.CustomNode{
					ID:              uuid.New().String(),
					UserID:          userID,
					WorkspaceID:     workspaceID,
					FolderID:        mappedFolderID,
					Name:            newName,
					Type:            model.CustomNodeType(desc.Type),
					Descriptor:      mapDescCopy,
					ExecutionConfig: pkgCn.ExecutionConfig,
					IntegrationID:   pkgCn.IntegrationID,
					GroupID:         pkgCn.GroupID,
					ActiveVersion:   1,
					DraftVersion:    1,
					IsNative:        isAdmin,
				}
				h.db.Create(&newCn)
				pubVer := model.CustomNodeVersion{
					CustomNodeID:    newCn.ID,
					Version:         1,
					Status:          model.CustomNodeVersionPublished,
					Name:            newCn.Name,
					Descriptor:      newCn.Descriptor,
					ExecutionConfig: newCn.ExecutionConfig,
					AuthorID:        userID,
				}
				h.db.Create(&pubVer)
				h.registerCustomNode(newCn)
				result.CopiesCreated++
			}
		} else {
			newCn := model.CustomNode{
				ID:              uuid.New().String(),
				UserID:          userID,
				WorkspaceID:     workspaceID,
				FolderID:        mappedFolderID,
				Name:            pkgCn.Name,
				Type:            pkgCn.Type,
				Descriptor:      pkgCn.Descriptor,
				ExecutionConfig: pkgCn.ExecutionConfig,
				IntegrationID:   pkgCn.IntegrationID,
				GroupID:         pkgCn.GroupID,
				ActiveVersion:   1,
				DraftVersion:    1,
				IsNative:        isAdmin,
			}
			h.db.Create(&newCn)
			pubVer := model.CustomNodeVersion{
				CustomNodeID:    newCn.ID,
				Version:         1,
				Status:          model.CustomNodeVersionPublished,
				Name:            newCn.Name,
				Descriptor:      newCn.Descriptor,
				ExecutionConfig: newCn.ExecutionConfig,
				AuthorID:        userID,
			}
			h.db.Create(&pubVer)
			h.registerCustomNode(newCn)
			result.ImportedCount++
		}
	}

	c.JSON(http.StatusOK, result)
}

func (h *CustomNodeHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	isAdmin := userRole == "admin"

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado ou sem permissão"})
		return
	}

	if customNode.IsNative && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Apenas administradores podem eliminar nós nativos do sistema"})
		return
	}

	var desc node_definition.NodeDescriptor
	b, _ := json.Marshal(customNode.Descriptor)
	_ = json.Unmarshal(b, &desc)
	nodeType := desc.Type
	if nodeType == "" {
		nodeType = string(customNode.Type)
	}

	// Smart Delete Check:
	// Verifica se este tipo de Custom Node está a ser usado em algum snapshot de workflow neste workspace
	var usageCount int64
	if nodeType != "" {
		h.db.Model(&model.WorkflowVersion{}).
			Joins("JOIN workflows ON workflows.id = workflow_versions.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID).
			Where("workflow_versions.snapshot->'nodes' @> ?", fmt.Sprintf(`[{"type": "%s"}]`, nodeType)).
			Count(&usageCount)
	}

	isSoftDelete := usageCount > 0

	if isSoftDelete {
		// SOFT DELETE: O node é arquivado.
		// O executor DEVE FICAR na memória do Engine para não quebrar os workflows publicados que o usam!
		if err := h.db.Delete(&customNode).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao desativar custom node"})
			return
		}
		if nodeType != "" {
			h.registry.UnregisterCustom(nodeType)
		}
	} else {
		// HARD DELETE: O node não está em uso. Pode ser apagado da BD e da memória.
		if err := h.db.Unscoped().Delete(&customNode).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao eliminar custom node"})
			return
		}
		_ = h.db.Unscoped().Where("custom_node_id = ?", customNode.ID).Delete(&model.CustomNodeVersion{})

		if h.engine != nil && nodeType != "" {
			h.engine.Unregister(nodeType)
		}
		if nodeType != "" {
			h.registry.UnregisterCustom(nodeType)
		}
	}

	// Notifica o Worker.
	// Se foi Soft Delete, o Worker precisa de saber que o node foi "atualizado" (marcado como apagado na BD)
	// para o esconder da UI do Node Selector, mas o Worker NÃO deve remover o executor do Engine.
	h.publishNodeChange("soft_delete", customNode)

	deleteMode := "hard"
	if isSoftDelete {
		deleteMode = "soft"
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Custom node eliminado com sucesso",
		"delete_mode": deleteMode,
	})
}

func (h *CustomNodeHandler) registerCustomNodeExecutorOnly(cn model.CustomNode) {
	var desc node_definition.NodeDescriptor
	b, _ := json.Marshal(cn.Descriptor)
	_ = json.Unmarshal(b, &desc)

	targetType := desc.Type
	if targetType == "" {
		targetType = string(cn.Type)
	}
	if !cn.IsNative && !strings.HasPrefix(targetType, "CUSTOM_") && targetType != "" {
		targetType = "CUSTOM_" + targetType
	}

	bConfig, _ := json.Marshal(cn.ExecutionConfig)
	var exec orchestrator.Executor
	if cn.Type == model.CustomNodeExpr {
		exec = executors.NewExprTransformExecutor(bConfig)
	} else if cn.Type == model.CustomNodeCode {
		exec = executors.NewCustomCodeExecutor(bConfig)
	} else {
		exec = executors.NewCustomHTTPExecutor(bConfig)
	}
	if h.engine != nil && targetType != "" {
		h.engine.Register(targetType, exec)
	}
}

func (h *CustomNodeHandler) registerCustomNode(cn model.CustomNode) {
	var desc node_definition.NodeDescriptor
	b, _ := json.Marshal(cn.Descriptor)
	_ = json.Unmarshal(b, &desc)

	if cn.Name != "" {
		desc.DisplayName = cn.Name
	}
	if cn.ActiveVersion > 0 {
		desc.Version = cn.ActiveVersion
	}

	if !cn.IsNative {
		if !strings.HasPrefix(desc.Type, "CUSTOM_") && desc.Type != "" {
			desc.Type = "CUSTOM_" + desc.Type
		}
		desc.IsCustom = true
		desc.WorkspaceID = cn.WorkspaceID
		if desc.RootCategoryID == "" {
			desc.RootCategoryID = "custom"
		}
	} else {
		desc.IsCustom = false
		desc.WorkspaceID = ""
		if desc.RootCategoryID == "" {
			desc.RootCategoryID = "action"
		}
	}

	if desc.IntegrationID == "" || desc.IntegrationID == "custom" || desc.IntegrationID == "custom_integration" {
		desc.IntegrationID = cn.IntegrationID
		if desc.IntegrationID == "" || desc.IntegrationID == "custom_integration" || desc.IntegrationID == "custom" {
			slug := strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9_]+`).ReplaceAllString(cn.Name, "_"))
			if cn.IsNative {
				desc.IntegrationID = slug
			} else {
				desc.IntegrationID = "custom_" + slug
			}
		}
	}
	if desc.GroupID == "" {
		desc.GroupID = cn.GroupID
		if desc.GroupID == "" {
			if cn.IsNative {
				desc.GroupID = desc.IntegrationID + "_actions"
			} else {
				desc.GroupID = desc.IntegrationID + "_custom_actions"
			}
		}
	}
	bConfig, _ := json.Marshal(cn.ExecutionConfig)
	exec := buildExecutor(cn.Type, bConfig)
	if cn.ActiveVersion > 0 {
		h.registry.RegisterCustom(desc, exec)
	} else {
		h.registry.UnregisterCustom(desc.Type)
	}
	if h.engine != nil {
		h.engine.InvalidateCustomNode(desc.Type)
	}

	// Regista todas as versões publicadas com os seus respetivos executores
	var pubVersions []model.CustomNodeVersion
	h.db.Where("custom_node_id = ? AND status = ?", cn.ID, model.CustomNodeVersionPublished).Find(&pubVersions)
	for _, pv := range pubVersions {
		var pDesc node_definition.NodeDescriptor
		pb, _ := json.Marshal(pv.Descriptor)
		_ = json.Unmarshal(pb, &pDesc)
		pDesc.Version = pv.Version

		pDesc.Type = desc.Type
		pDesc.IsCustom = !cn.IsNative
		pDesc.WorkspaceID = cn.WorkspaceID

		pvConfig, _ := json.Marshal(pv.ExecutionConfig)
		pvExec := buildExecutor(cn.Type, pvConfig)

		h.registry.RegisterCustom(pDesc, pvExec)
		if h.engine != nil && pDesc.Type != "" {
			versionKey := fmt.Sprintf("%s:v%d", pDesc.Type, pv.Version)
			h.engine.Register(versionKey, pvExec)
		}
	}
}

// Substitua a função buildExecutor por esta:
func buildExecutor(cnType model.CustomNodeType, config []byte) orchestrator.Executor {
	sType := strings.ToUpper(strings.TrimSpace(string(cnType)))
	switch sType {
	case "CODE":
		return executors.NewCustomCodeExecutor(config)
	case "EXPR":
		return executors.NewExprTransformExecutor(config)
	case "WEBHOOK":
		return executors.NewCustomWebhookTriggerExecutor(config)
	case "POLLING":
		return executors.NewCustomPollingTriggerExecutor(config)
	default:
		return executors.NewCustomHTTPExecutor(config)
	}
}

func ensureCustomNodeProperties(desc *node_definition.NodeDescriptor, nodeName string) {
	if desc == nil {
		return
	}
	hasVarName := false
	for _, p := range desc.Properties {
		if p.Name == "variableName" {
			hasVarName = true
			break
		}
	}
	if !hasVarName {
		varNameDefault := toCamelCase(nodeName)
		if varNameDefault == "" {
			varNameDefault = "customNode"
		}
		varNameProp := node_definition.NodeProperty{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     varNameDefault,
			Placeholder: "e.g. " + varNameDefault,
			Description: fmt.Sprintf("Reference output in context: {{%s.property}}", varNameDefault),
		}
		desc.Properties = append([]node_definition.NodeProperty{varNameProp}, desc.Properties...)
	}
}

func toCamelCase(str string) string {
	if str == "" {
		return ""
	}
	words := regexp.MustCompile(`[^a-zA-Z0-9]+`).Split(str, -1)
	var res strings.Builder
	for _, w := range words {
		if w == "" {
			continue
		}
		wLower := strings.ToLower(w)
		if res.Len() == 0 {
			res.WriteString(wLower)
		} else {
			res.WriteString(strings.ToUpper(wLower[:1]) + wLower[1:])
		}
	}
	return res.String()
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
		PinnedData map[string]any `json:"pinnedData"`
		InputData  map[string]any `json:"inputData"`
	}
	execOptions.PinnedData = make(map[string]orchestrator.WorkflowContext)
	if err := c.ShouldBindJSON(&body); err == nil {
		if body.PinnedData != nil {
			for k, v := range body.PinnedData {
				if parsed, ok := orchestrator.ParsePinnedData(v); ok {
					execOptions.PinnedData[k] = parsed
				}
			}
		}
	}

	// Adicionar pinnedData dos próprios nós do snapshot
	for _, node := range nodes {
		if pinned, ok := node.Data["pinnedData"]; ok && pinned != nil {
			if _, exists := execOptions.PinnedData[node.ID]; !exists {
				if parsed, ok := orchestrator.ParsePinnedData(pinned); ok {
					execOptions.PinnedData[node.ID] = parsed
				}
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
	initialCtx := map[string]any{"__isTest": isTest}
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

	// NOVO: Se for um teste do editor, corre em memória para latência zero e bypass do Redis.
	if execOptions.IsTest && h.engine != nil {
		go func() {
			// Prepara os nodes e connections no formato do motor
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

			_, err := h.engine.ExecuteWithOptions(
				context.Background(),
				workflowID,
				execution.ID,
				engineNodes,
				engineConns,
				userID,
				workspaceID,
				h.sseHub, // Passa o Hub local para atualização WebSocket direta e instantânea
				initialCtx,
				execOptions,
			)

			if err != nil && h.sseHub != nil {
				h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "failed"})
			} else if h.sseHub != nil {
				h.sseHub.BroadcastToUser(userID, realtime.Event{Type: "execution-completed", ExecutionID: execution.ID, Status: "success"})
			}
		}()

		c.JSON(http.StatusAccepted, gin.H{
			"execution_id": execution.ID,
			"status":       "RUNNING",
			"mode":         execOptions.Mode,
			"target_node":  execOptions.TargetNodeID,
		})
		return
	}

	// MODO PRODUÇÃO (Vai para a fila do Redis)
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
	userRole, _ := c.Get("userRole")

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

	var query *gorm.DB
	var countQuery *gorm.DB

	if userRole == "admin" && (workspaceID == "system" || workspaceID == "") {
		query = h.db.
			Preload("Workflow").
			Joins("JOIN workflows ON workflows.id = executions.workflow_id")
		countQuery = h.db.
			Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id")
	} else {
		query = h.db.
			Preload("Workflow").
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID)
		countQuery = h.db.
			Model(&model.Execution{}).
			Joins("JOIN workflows ON workflows.id = executions.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID)
	}

	if status != "" && status != "all" {
		query = query.Where("executions.status = ?", status)
		countQuery = countQuery.Where("executions.status = ?", status)
	}

	var executions []model.Execution
	query.
		Order("started_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&executions)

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

// List - Retorna as pastas. Pode filtrar por parent_folder_id, raiz, ou todas (all=true) e tipo (WORKFLOW | CUSTOM_NODE)
func (h *FolderHandler) List(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    parentID := c.Query("parent_id")
    all := c.Query("all") == "true"
    folderType := c.Query("type")
    if folderType == "" {
        folderType = "WORKFLOW"
    }

    userRole, _ := c.Get("userRole")
    var folders []model.Folder
    var query *gorm.DB
    if userRole == "admin" && folderType == "CUSTOM_NODE" {
        query = h.db.Model(&model.Folder{})
    } else {
        query = h.db.Where("workspace_id = ?", workspaceID)
    }

    if folderType != "all" {
        query = query.Where("type = ?", folderType)
    }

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
        Type           string  `json:"type"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    folderType := req.Type
    if folderType == "" {
        folderType = "WORKFLOW"
    }

    // Se veio parent_id, garantir que pertence ao mesmo workspace
    if req.ParentFolderID != nil {
        var parent model.Folder
        if err := h.db.Where("id = ? AND workspace_id = ?", *req.ParentFolderID, workspaceID).First(&parent).Error; err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Pasta pai inválida"})
            return
        }
    }

    // Verificar duplicação de nome no mesmo nível e tipo
    var count int64
    if req.ParentFolderID != nil {
        h.db.Model(&model.Folder{}).Where("workspace_id = ? AND type = ? AND parent_folder_id = ? AND LOWER(name) = LOWER(?)", workspaceID, folderType, *req.ParentFolderID, req.Name).Count(&count)
    } else {
        h.db.Model(&model.Folder{}).Where("workspace_id = ? AND type = ? AND parent_folder_id IS NULL AND LOWER(name) = LOWER(?)", workspaceID, folderType, req.Name).Count(&count)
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
        Type:           folderType,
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

// Delete - Elimina a pasta (Workflows e Custom Nodes dentro voltam à raiz)
func (h *FolderHandler) Delete(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    // Desvincular workflows da pasta antes de apagar
    h.db.Model(&model.Workflow{}).Where("folder_id = ? AND workspace_id = ?", id, workspaceID).Update("folder_id", nil)

    // Desvincular custom nodes da pasta antes de apagar
    h.db.Model(&model.CustomNode{}).Where("folder_id = ? AND workspace_id = ?", id, workspaceID).Update("folder_id", nil)

    // Desvincular subpastas da pasta antes de apagar
    h.db.Model(&model.Folder{}).Where("parent_folder_id = ? AND workspace_id = ?", id, workspaceID).Update("parent_folder_id", nil)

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
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NodeTypesHandler serves node type descriptors to the frontend.
type NodeTypesHandler struct {
	registry *node_definition.NodeRegistry
	db       *gorm.DB
}

func NewNodeTypesHandler(registry *node_definition.NodeRegistry, db *gorm.DB) *NodeTypesHandler {
	return &NodeTypesHandler{registry: registry, db: db}
}

// getActiveCustomNodeDescriptors queries active CustomNode records directly from PostgreSQL.
func (h *NodeTypesHandler) getActiveCustomNodeDescriptors(workspaceID string) []node_definition.NodeDescriptor {
	if h.db == nil {
		return nil
	}

	var customNodes []model.CustomNode
	query := h.db.Where("active_version > 0")
	if workspaceID != "" {
		query = query.Where("workspace_id = ? OR is_native = ?", workspaceID, true)
	}
	if err := query.Find(&customNodes).Error; err != nil {
		return nil
	}

	result := make([]node_definition.NodeDescriptor, 0, len(customNodes))
	for _, cn := range customNodes {
		var desc node_definition.NodeDescriptor
		if b, err := json.Marshal(cn.Descriptor); err == nil {
			_ = json.Unmarshal(b, &desc)
		}
		if cn.Name != "" {
			desc.DisplayName = cn.Name
		}
		if cn.ActiveVersion > 0 {
			desc.Version = cn.ActiveVersion
		}
		if desc.Type == "" || h.registry.IsBuiltin(desc.Type) {
			cleanSlug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(cn.Name, "_"))
			if cleanSlug == "" {
				cleanSlug = "NODE"
			}
			shortID := cn.ID
			if len(shortID) >= 8 {
				shortID = shortID[:8]
			}
			if cn.IsNative {
				desc.Type = fmt.Sprintf("NATIVE_%s_%s", cleanSlug, shortID)
			} else {
				desc.Type = fmt.Sprintf("CUSTOM_%s_%s", cleanSlug, shortID)
			}
		}
		if !cn.IsNative {
			if !strings.HasPrefix(desc.Type, "CUSTOM_") && desc.Type != "" {
				desc.Type = "CUSTOM_" + desc.Type
			}
			desc.IsCustom = true
			desc.WorkspaceID = cn.WorkspaceID
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "custom"
			}
		} else {
			if !strings.HasPrefix(desc.Type, "NATIVE_") && desc.Type != "" {
				desc.Type = "NATIVE_" + desc.Type
			}
			desc.IsCustom = false
			desc.WorkspaceID = ""
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "action"
			}
		}
		if cn.IntegrationID != "" {
			desc.IntegrationID = cn.IntegrationID
		}
		if cn.GroupID != "" {
			desc.GroupID = cn.GroupID
		}

		if desc.IntegrationID == "" || desc.IntegrationID == "custom" || desc.IntegrationID == "custom_integration" {
			slug := strings.ToLower(regexp.MustCompile(`[^a-zA-Z0-9_]+`).ReplaceAllString(cn.Name, "_"))
			if cn.IsNative {
				desc.IntegrationID = slug
			} else {
				desc.IntegrationID = "custom_" + slug
			}
		}
		if desc.GroupID == "" {
			if cn.IsNative {
				desc.GroupID = desc.IntegrationID + "_actions"
			} else {
				desc.GroupID = desc.IntegrationID + "_custom_actions"
			}
		}
		result = append(result, desc)
	}
	return result
}

// getAllDescriptors combines static built-in descriptors with live PostgreSQL custom node descriptors.
func (h *NodeTypesHandler) getAllDescriptors(workspaceID string) []node_definition.NodeDescriptor {
	builtins := h.registry.BuiltinDescriptors()
	customs := h.getActiveCustomNodeDescriptors(workspaceID)

	seenType := make(map[string]bool)
	seenName := make(map[string]bool)
	combined := make([]node_definition.NodeDescriptor, 0, len(builtins)+len(customs))

	for _, d := range builtins {
		key := strings.ToLower(d.Type)
		nameKey := strings.ToLower(strings.TrimSpace(d.DisplayName))
		if !seenType[key] {
			seenType[key] = true
			if nameKey != "" {
				seenName[nameKey] = true
			}
			combined = append(combined, d)
		}
	}
	for _, d := range customs {
		key := strings.ToLower(d.Type)
		nameKey := strings.ToLower(strings.TrimSpace(d.DisplayName))
		if !seenType[key] && (nameKey == "" || !seenName[nameKey]) {
			seenType[key] = true
			if nameKey != "" {
				seenName[nameKey] = true
			}
			combined = append(combined, d)
		}
	}
	return combined
}

// List returns all registered and active custom node descriptors.
// GET /api/node-types
func (h *NodeTypesHandler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	search := strings.ToLower(strings.TrimSpace(c.Query("search")))
	flat := c.Query("flat") == "true"

	descriptors := h.getAllDescriptors(workspaceID)

	// 1. Modo Busca (Search)
	if search != "" {
		var results []node_definition.NodeDescriptor
		for _, d := range descriptors {
			nameMatch := strings.Contains(strings.ToLower(d.DisplayName), search)
			descMatch := strings.Contains(strings.ToLower(d.Description), search)
			typeMatch := strings.Contains(strings.ToLower(d.Type), search)
			tagMatch := false
			for _, tag := range d.Tags {
				if strings.Contains(strings.ToLower(tag), search) {
					tagMatch = true
					break
				}
			}
			if nameMatch || descMatch || typeMatch || tagMatch {
				results = append(results, d)
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"nodeTypes": results,
			"total":     len(results),
		})
		return
	}

	// 2. Modo Lista Plana (Flat)
	if flat {
		c.JSON(http.StatusOK, gin.H{
			"nodeTypes": descriptors,
		})
		return
	}

	// 3. Modo Padrão: Retorna a árvore hierárquica completa (4 níveis)
	tree := node_definition.BuildHierarchyTreeFromDescriptors(descriptors, workspaceID)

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
	workspaceID := c.GetString("workspaceID")

	if desc, ok := h.registry.GetDescriptor(nodeType); ok {
		c.JSON(http.StatusOK, desc)
		return
	}

	customs := h.getActiveCustomNodeDescriptors(workspaceID)
	for _, desc := range customs {
		if desc.Type == nodeType {
			c.JSON(http.StatusOK, desc)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "node type not found"})
}

// ListIntegrations returns only the available integrations (Level 1),
// grouped by their Root Category (Level 0).
// GET /api/node-types/integrations
func (h *NodeTypesHandler) ListIntegrations(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	descriptors := h.getAllDescriptors(workspaceID)
	tree := node_definition.BuildHierarchyTreeFromDescriptors(descriptors, workspaceID)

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
	workspaceID := c.GetString("workspaceID")
	descriptors := h.getAllDescriptors(workspaceID)
	tree := node_definition.BuildHierarchyTreeFromDescriptors(descriptors, workspaceID)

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

// GetResourceOptions carrega opções dinâmicas de APIs externas (ex: labels do Gmail, drafts, etc.)
// GET /api/node-types/resources?type=gmail_labels&credentialId=123
func (h *NodeTypesHandler) GetResourceOptions(c *gin.Context) {
	resourceType := c.Query("type")
	credentialID := c.Query("credentialId")
	workspaceID := c.GetString("workspaceID")

	if resourceType == "" || credentialID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "type e credentialId são obrigatórios"})
		return
	}

	// 1. Buscar credencial na BD (com isolamento por workspace)
	var cred model.Credential
	if err := h.db.Where("id = ? AND workspace_id = ?", credentialID, workspaceID).First(&cred).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Credencial não encontrada"})
		return
	}

	// 2. Buscar o fetcher registrado no ResourceRegistry
	fetcher, ok := node_definition.GetResourceFetcher(resourceType)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Recurso dinâmico não suportado"})
		return
	}

	// 3. Coletar todos os query params para passar ao fetcher (ex: spreadsheetId, sheetName)
	params := make(map[string]any)
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			params[k] = v[0]
		}
	}

	// 4. Executar a busca na API externa
	options, err := fetcher(c.Request.Context(), h.db, &cred, params)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("Erro ao buscar recursos: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"options": options})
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
	"strconv"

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
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	result := h.scheduler.ListPaginated(workspaceID, roleStr, page, limit)

	c.JSON(http.StatusOK, gin.H{
		"schedules":  result.Schedules,
		"page":       result.Page,
		"limit":      result.Limit,
		"total":      result.Total,
		"totalPages": result.TotalPages,
	})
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
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/service"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WebhookHandler struct {
	webhookService *service.WebhookService
	db             *gorm.DB
}

func NewWebhookHandler(webhookService *service.WebhookService, db *gorm.DB) *WebhookHandler {
	return &WebhookHandler{
		webhookService: webhookService,
		db:             db,
	}
}

func (h *WebhookHandler) Trigger(c *gin.Context) {
	workflowID := c.Param("workflowId")
	webhookPath := c.Param("webhookPath")

	wfCfg, err := h.webhookService.GetWebhookConfig(c.Request.Context(), workflowID)
	if err != nil {
		if strings.Contains(err.Error(), "não encontrado") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "não está publicado") {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	startNodeID := ""
	if webhookPath != "" {
		nodeID, found := wfCfg.WebhookPaths[webhookPath]
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Nenhum node de Webhook Trigger com o path '" + webhookPath + "' encontrado neste workflow."})
			return
		}
		startNodeID = nodeID
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload excede o limite máximo de 10MB"})
		return
	}
	defer c.Request.Body.Close()

	var activeSettings service.WebhookNodeSettings
	if startNodeID != "" {
		if s, ok := wfCfg.NodesSettings[startNodeID]; ok {
			activeSettings = s
		}
	} else {
		for _, s := range wfCfg.NodesSettings {
			activeSettings = s
			startNodeID = s.NodeID
			break
		}
	}

	expectedMethod := activeSettings.HTTPMethod
	if expectedMethod == "" {
		expectedMethod = "POST"
	}
	if expectedMethod != "ALL" && expectedMethod != "ANY" {
		if !strings.EqualFold(expectedMethod, c.Request.Method) {
			c.JSON(http.StatusMethodNotAllowed, gin.H{"error": fmt.Sprintf("método HTTP '%s' não suportado por este webhook (esperado: %s)", c.Request.Method, expectedMethod)})
			return
		}
	}

	authUser, authPass, _ := c.Request.BasicAuth()
	if err := h.webhookService.VerifyAuthentication(c.Request.Header, c.Request.Method, authUser, authPass, activeSettings, body, wfCfg.WebhookSecret); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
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

	execOpts := orchestrator.ExecutionOptions{
		PersistenceMode: "redis_only",
		IsFreshJob:      true,
		StartNodeID:     startNodeID,
	}

	job := orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         wfCfg.UserID,
		WorkspaceID:    wfCfg.WorkspaceID,
		Version:        wfCfg.ActiveVersion,
		InitialContext: webhookData,
		ExecOptions:    execOpts,
		IsFreshJob:     true,
	}

	isStreaming := activeSettings.RespondMode == "streaming"
	if isStreaming && redis.Client != nil {
		h.streamSSEResponse(c, execution.ID, job)
		return
	}

	waitForResponse := (activeSettings.RespondMode == "respondNode" && wfCfg.HasRespondNode) || activeSettings.RespondMode == "lastNode"

	if waitForResponse && redis.Client != nil {
		syncCtx, syncCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer syncCancel()

		channel := fmt.Sprintf("webhook:response:%s", execution.ID)
		pubsub := redis.Client.Subscribe(syncCtx, channel)
		defer pubsub.Close()

		if _, err := pubsub.Receive(syncCtx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar subscrição Redis"})
			return
		}

		if !h.webhookService.SubmitWebhookJob(job) {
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

			h.dispatchWebhookResponse(c, respData, activeSettings.ResponseCode)
			return

		case <-syncCtx.Done():
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "workflow execution timed out waiting for response"})
			return
		}
	}

	if !h.webhookService.SubmitWebhookJob(job) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
		return
	}

	respCode := activeSettings.ResponseCode
	if respCode <= 0 {
		respCode = http.StatusOK
	}
	respMsg := activeSettings.ResponseMessage
	if respMsg == "" {
		respMsg = "Workflow got started"
	}

	c.JSON(respCode, gin.H{
		"message":      respMsg,
		"execution_id": execution.ID,
	})
}

func (h *WebhookHandler) TriggerTest(c *gin.Context) {
	workflowID := c.Param("workflowId")
	webhookPath := c.Param("webhookPath")

	var workflow model.Workflow
	if err := h.db.Where("id = ?", workflowID).First(&workflow).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workflow não encontrado"})
		return
	}

	version := workflow.DraftVersion
	var wv model.WorkflowVersion
	if err := h.db.Where("workflow_id = ? AND version = ?", workflowID, version).Order("created_at DESC").First(&wv).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "versão draft do workflow não encontrada"})
		return
	}

	var snapshot model.WorkflowSnapshot
	if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
		log.Printf("Erro ao decodificar snapshot no TriggerTest: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar o workflow"})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "payload excede o limite máximo de 10MB"})
		return
	}
	defer c.Request.Body.Close()

	paths, _, settings, _, hasRespondNode := h.webhookService.ExtractWebhookConfig(snapshot.Nodes)

	startNodeID := ""
	if webhookPath != "" {
		nodeID, found := paths[webhookPath]
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Nenhum node de Webhook Trigger com o path '" + webhookPath + "' encontrado neste draft."})
			return
		}
		startNodeID = nodeID
	}

	var activeSettings service.WebhookNodeSettings
	if startNodeID != "" {
		if s, ok := settings[startNodeID]; ok {
			activeSettings = s
		}
	} else {
		for _, s := range settings {
			activeSettings = s
			startNodeID = s.NodeID
			break
		}
	}

	expectedMethod := activeSettings.HTTPMethod
	if expectedMethod == "" {
		expectedMethod = "POST"
	}
	if expectedMethod != "ALL" && expectedMethod != "ANY" {
		if !strings.EqualFold(expectedMethod, c.Request.Method) {
			c.JSON(http.StatusMethodNotAllowed, gin.H{"error": fmt.Sprintf("Método HTTP '%s' não permitido. Esperado: %s", c.Request.Method, expectedMethod)})
			return
		}
	}

	authUser, authPass, _ := c.Request.BasicAuth()
	if err := h.webhookService.VerifyAuthentication(c.Request.Header, c.Request.Method, authUser, authPass, activeSettings, body, workflow.WebhookSecret); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	execution := model.Execution{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		UserID:     workflow.CreatedByUserID,
		Version:    version,
		Status:     "QUEUED",
		StartedAt:  time.Now(),
	}

	webhookData := map[string]any{
		"__isTest": true,
		"webhook": map[string]any{
			"method":  c.Request.Method,
			"headers": c.Request.Header,
			"body":    parseBody(body, c.GetHeader("Content-Type")),
			"path":    c.Request.URL.Path,
		},
	}

	job := orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         workflow.CreatedByUserID,
		WorkspaceID:    workflow.WorkspaceID,
		Version:        version,
		InitialContext: webhookData,
		IsFreshJob:     true,
		ExecOptions: orchestrator.ExecutionOptions{
			StartNodeID:     startNodeID,
			PersistenceMode: "redis_only",
			IsTest:          true,
		},
	}

	isStreaming := activeSettings.RespondMode == "streaming"
	if isStreaming && redis.Client != nil {
		h.streamSSEResponse(c, execution.ID, job)
		return
	}

	waitForResponse := (activeSettings.RespondMode == "respondNode" && hasRespondNode) || activeSettings.RespondMode == "lastNode"

	if waitForResponse && redis.Client != nil {
		syncCtx, syncCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer syncCancel()

		channel := fmt.Sprintf("webhook:response:%s", execution.ID)
		pubsub := redis.Client.Subscribe(syncCtx, channel)
		defer pubsub.Close()

		if _, err := pubsub.Receive(syncCtx); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar subscrição Redis"})
			return
		}

		if !h.webhookService.SubmitWebhookJob(job) {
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

			h.dispatchWebhookResponse(c, respData, activeSettings.ResponseCode)
			return

		case <-syncCtx.Done():
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": "workflow execution timed out waiting for response"})
			return
		}
	}

	if !h.webhookService.SubmitWebhookJob(job) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
		return
	}

	respCode := activeSettings.ResponseCode
	if respCode <= 0 {
		respCode = http.StatusOK
	}
	respMsg := activeSettings.ResponseMessage
	if respMsg == "" {
		respMsg = "Workflow got started (test mode)"
	}

	c.JSON(respCode, gin.H{
		"message":      respMsg,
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
	if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
		log.Printf("Erro ao decodificar snapshot no handleTestWebhook: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar o workflow"})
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao registrar execução de teste"})
		return
	}

	webhookData := map[string]any{
		"__isTest": true,
		"webhook": map[string]any{
			"method":  c.Request.Method,
			"headers": c.Request.Header,
			"body":    parseBody(body, c.GetHeader("Content-Type")),
			"path":    c.Request.URL.Path,
		},
	}
	if !h.webhookService.SubmitWebhookJob(orchestrator.Job{
		ExecutionID:    execution.ID,
		WorkflowID:     workflowID,
		UserID:         userID,
		WorkspaceID:    workspaceID,
		Version:        version,
		InitialContext: webhookData,
		IsFreshJob:     true,
		ExecOptions: orchestrator.ExecutionOptions{
			PersistenceMode: "redis_only",
			IsTest:          true,
		},
	}) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sistema ocupado, fila Redis cheia ou indisponível"})
		return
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

func (h *WebhookHandler) streamSSEResponse(c *gin.Context, executionID string, job orchestrator.Job) {
	c.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Writer.Header().Set("Cache-Control", "no-cache, no-transform")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Flush()

	streamCtx, streamCancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer streamCancel()

	channel := fmt.Sprintf("execution:stream:%s", executionID)
	pubsub := redis.Client.Subscribe(streamCtx, channel)
	defer pubsub.Close()

	if _, err := pubsub.Receive(streamCtx); err != nil {
		fmt.Fprintf(c.Writer, "event: error\ndata: {\"error\": \"falha ao subscrever stream de eventos\"}\n\n")
		c.Writer.Flush()
		return
	}

	job.ExecOptions.Streaming = true
	if !h.webhookService.SubmitWebhookJob(job) {
		fmt.Fprintf(c.Writer, "event: error\ndata: {\"error\": \"sistema ocupado, fila Redis cheia ou indisponível\"}\n\n")
		c.Writer.Flush()
		return
	}

	flusher, _ := c.Writer.(http.Flusher)

	for {
		select {
		case msg, ok := <-pubsub.Channel():
			if !ok {
				return
			}
			var chunk orchestrator.StreamChunk
			if err := json.Unmarshal([]byte(msg.Payload), &chunk); err == nil {
				fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", chunk.Type, msg.Payload)
				if flusher != nil {
					flusher.Flush()
				}
				if chunk.Type == orchestrator.ChunkTypeDone {
					return
				}
			} else {
				fmt.Fprintf(c.Writer, "event: message\ndata: %s\n\n", msg.Payload)
				if flusher != nil {
					flusher.Flush()
				}
			}
		case <-streamCtx.Done():
			fmt.Fprintf(c.Writer, "event: error\ndata: {\"error\": \"stream execution timed out\"}\n\n")
			if flusher != nil {
				flusher.Flush()
			}
			return
		case <-c.Request.Context().Done():
			// Client disconnected early
			return
		}
	}
}

func (h *WebhookHandler) dispatchWebhookResponse(c *gin.Context, respData map[string]any, defaultStatusCode int) {
	statusCode := defaultStatusCode
	if sc, ok := respData["statusCode"].(float64); ok && sc > 0 {
		statusCode = int(sc)
	}
	if statusCode < 200 || statusCode > 599 {
		statusCode = 200
	}

	respType, _ := respData["responseType"].(string)

	// 1. Binary Stream Response
	if respType == "binary" {
		storagePath, _ := respData["storagePath"].(string)
		mimeType, _ := respData["mimeType"].(string)
		fileName, _ := respData["fileName"].(string)
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}

		c.Header("Content-Type", mimeType)
		if fileName != "" {
			c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, fileName))
		}

		// Apply custom headers
		if hdrs, ok := respData["headers"].([]any); ok {
			for _, hVal := range hdrs {
				if hm, ok := hVal.(map[string]any); ok {
					k, _ := hm["name"].(string)
					v, _ := hm["value"].(string)
					if k != "" {
						c.Header(k, v)
					}
				}
			}
		}

		adapter := storage.GetDefaultAdapter()
		if adapter != nil {
			if localPath, ok := adapter.GetFilePath(storagePath); ok {
				c.Status(statusCode)
				http.ServeFile(c.Writer, c.Request, localPath)
				return
			}
			stream, err := adapter.Read(c.Request.Context(), storagePath)
			if err == nil {
				defer stream.Close()
				buf := make([]byte, 64*1024)
				c.Status(statusCode)
				_, _ = io.CopyBuffer(c.Writer, stream, buf)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "binary file not found in storage"})
		return
	}

	// 2. Redirect Response
	if respType == "redirect" {
		redirectUrl, _ := respData["redirectUrl"].(string)
		if redirectUrl != "" {
			c.Redirect(statusCode, redirectUrl)
			return
		}
	}

	// 3. Standard Text / JSON Response
	bodyStr, _ := respData["body"].(string)
	contentType := "application/json; charset=utf-8"
	if ct, ok := respData["contentType"].(string); ok && ct != "" {
		contentType = ct
	}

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

	c.Data(statusCode, contentType, []byte(bodyStr))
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

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/service"
	"github.com/gin-gonic/gin"
)

type WorkflowHandler struct {
	workflowService *service.WorkflowService
}

func NewWorkflowHandler(workflowService *service.WorkflowService) *WorkflowHandler {
	return &WorkflowHandler{
		workflowService: workflowService,
	}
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

	workflow, err := h.workflowService.Create(service.CreateWorkflowInput{
		Name:        req.Name,
		FolderID:    req.FolderID,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, workflow)
}

func (h *WorkflowHandler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := strings.TrimSpace(c.Query("search"))
	folderID := c.Query("folder_id")
	all := c.Query("all") == "true" || folderID == "all" || folderID == "*"

	workflows, total, folderPaths, err := h.workflowService.List(workspaceID, roleStr, page, limit, search, folderID, all)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao listar workflows"})
		return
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
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)
	id := c.Param("id")

	workflow, err := h.workflowService.Get(id, workspaceID, roleStr, c.Query("version"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, workflow)
}

func (h *WorkflowHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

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

	workflow, warnings, err := h.workflowService.Update(id, workspaceID, userID, req.Name, req.WebhookSecret, req.FolderID, req.Nodes, req.Connections)
	if err != nil {
		if strings.Contains(err.Error(), "não encontrado") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if strings.Contains(err.Error(), "prefixo reservado") || strings.Contains(err.Error(), "palavra reservada") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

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

	workflow, err := h.workflowService.Publish(id, workspaceID, req.Version)
	if err != nil {
		if strings.Contains(err.Error(), "não encontrado") || strings.Contains(err.Error(), "não encontrada") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "workflow publicado com sucesso",
		"workflow": workflow,
	})
}

func (h *WorkflowHandler) Delete(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	if err := h.workflowService.Delete(id, workspaceID); err != nil {
		if strings.Contains(err.Error(), "não encontrado") {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "workflow removido com sucesso"})
}

func (h *WorkflowHandler) ListVersions(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	versions, err := h.workflowService.ListVersions(id, workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"versions": versions})
}

func (h *WorkflowHandler) RestoreVersion(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")
	versionID := c.Param("versionId")

	workflow, err := h.workflowService.RestoreVersion(id, workspaceID, versionID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Versão restaurada com sucesso no rascunho",
		"workflow": workflow,
	})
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
	"log"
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
			log.Printf("Rate limit fallback (Redis indisponível): %v", err)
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
        userRole, _ := c.Get("userRole")
        workspaceID := c.GetHeader("X-Workspace-ID")

        if userRole == "admin" {
            if workspaceID == "" {
                var ws model.Workspace
                if err := db.Where("owner_id = ? AND type = ?", userID, "personal").First(&ws).Error; err == nil {
                    workspaceID = ws.ID
                } else if err := db.Where("owner_id = ?", userID).First(&ws).Error; err == nil {
                    workspaceID = ws.ID
                } else if err := db.First(&ws).Error; err == nil {
                    workspaceID = ws.ID
                } else {
                    workspaceID = "system"
                }
            }
            c.Set("workspaceID", workspaceID)
            c.Set("workspaceRole", "admin")
            c.Next()
            return
        }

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

## `backend/internal/model/chat_message.go`

```go
package model

import (
	"time"

	"gorm.io/datatypes"
)

// ChatMessage represents a single message in an AI conversation thread or session.
type ChatMessage struct {
	ID         string         `json:"id" gorm:"type:uuid;primaryKey"`
	SessionID  string         `json:"session_id" gorm:"size:255;index:idx_chat_session_created;not null"`
	UserID     uint           `json:"user_id" gorm:"index"`
	WorkflowID string         `json:"workflow_id" gorm:"size:255;index"`
	Role       string         `json:"role" gorm:"size:50;not null"` // "user", "assistant", "system"
	Content    string         `json:"content" gorm:"type:text;not null"`
	Metadata   datatypes.JSON `json:"metadata,omitempty" gorm:"type:jsonb"`
	CreatedAt  time.Time      `json:"created_at" gorm:"index:idx_chat_session_created"`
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

	"gorm.io/gorm"
)

type CustomNodeType string

const (
	CustomNodeHTTP    CustomNodeType = "HTTP"
	CustomNodeExpr    CustomNodeType = "EXPR"
	CustomNodeCode    CustomNodeType = "CODE"
	CustomNodeWebhook CustomNodeType = "WEBHOOK"
	CustomNodePolling CustomNodeType = "POLLING"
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
	IntegrationID string  `json:"integration_id" gorm:"type:varchar(100);index"` // ex: "custom_http_my_api"
	GroupID       string  `json:"group_id" gorm:"type:varchar(100)"`             // ex: "custom_actions"
	FolderID      *string `json:"folder_id,omitempty" gorm:"type:uuid;index"`
	IsNative      bool    `json:"is_native" gorm:"default:false"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
	User      *User          `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Folder    *Folder        `json:"folder,omitempty" gorm:"foreignKey:FolderID"`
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
    Type          string    `json:"type" gorm:"size:50;default:'WORKFLOW';index"`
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
	ID         string     `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID string     `json:"workflow_id" gorm:"type:uuid;not null"`
	CronExpr   string     `json:"cron_expr" gorm:"size:100;not null"`
	Enabled    bool       `json:"enabled" gorm:"default:true"`
	LastRun    *time.Time `json:"last_run,omitempty"`
	NextRun    *time.Time `json:"next_run,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`

	// Associação para preload do workflow
	Workflow *Workflow `json:"workflow,omitempty" gorm:"foreignKey:WorkflowID;constraint:OnDelete:CASCADE"`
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

## `backend/internal/model/vector_document.go`

```go
package model

import (
	"time"

	"gorm.io/datatypes"
)

// VectorDocument stores chunked text content along with its dense vector embedding for semantic search.
type VectorDocument struct {
	ID         string         `json:"id" gorm:"type:uuid;primaryKey"`
	Collection string         `json:"collection" gorm:"size:255;index:idx_vector_coll_user;not null"`
	UserID     uint           `json:"user_id" gorm:"index:idx_vector_coll_user"`
	WorkflowID string         `json:"workflow_id" gorm:"size:255;index"`
	Content    string         `json:"content" gorm:"type:text;not null"`
	Embedding  datatypes.JSON `json:"embedding" gorm:"type:jsonb;not null"` // Array of float64
	Metadata   datatypes.JSON `json:"metadata,omitempty" gorm:"type:jsonb"`
	CreatedAt  time.Time      `json:"created_at"`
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
	reg.Register(MergeNodeDescriptor, executors.MergeExecutor)
	reg.Register(EditFieldsNodeDescriptor, executors.EditFieldsExecutor)
	reg.Register(FilterNodeDescriptor, executors.FilterExecutor)
	reg.Register(AggregateNodeDescriptor, executors.AggregateExecutor)
	reg.Register(SortNodeDescriptor, executors.SortExecutor)
	reg.Register(LimitNodeDescriptor, executors.LimitExecutor)
	reg.Register(RemoveDuplicatesNodeDescriptor, executors.RemoveDuplicatesExecutor)
	reg.Register(DateTimeNodeDescriptor, executors.DateTimeExecutor)
	// ── Code Node (Sandbox) ────────────────────────────────────
	RegisterCodeNode(reg)
	// ── Data Aggregation ──────────────────────────────────────
	RegisterCollectNode(reg)
	// ── Human Review ──────────────────────────────────────────
	reg.Register(WaitApprovalDescriptor, executors.WaitApprovalExecutor)

	// ── Coming Soon Integrations ──────────────────────────────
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
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "manualTrigger",
			Placeholder: "e.g. manualTrigger",
			Description: "Reference in context: {{manualTrigger.timestamp}}",
		},
	},
}

// ─── WEBHOOK TRIGGER ──────────────────────────────────────────

var WebhookTriggerDescriptor = NodeDescriptor{
	Type:           "WEBHOOK_TRIGGER",
	DisplayName:    "Webhook",
	Description:    "Runs the flow when a webhook is received (HTTP request with Auth & Respond options).",
	Icon:           "webhook",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "webhook_trigger",
	GroupID:        "webhook_trigger",
	Version:        4,
	IsTrigger:      true,
	TriggerType:    "webhook",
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
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "webhook",
			Placeholder: "e.g. webhook",
			Description: "Use this name to reference the webhook payload in other nodes: {{webhook.body}} or {{webhook.query}}",
		},
		{
			DisplayName: "HTTP Method",
			Name:        "httpMethod",
			Type:        "options",
			Default:     "POST",
			Description: "The HTTP method to listen for.",
			Group:       "setting",
			Options: []OptionValue{
				{Name: "POST", Value: "POST"},
				{Name: "GET", Value: "GET"},
				{Name: "PUT", Value: "PUT"},
				{Name: "DELETE", Value: "DELETE"},
				{Name: "PATCH", Value: "PATCH"},
				{Name: "HEAD", Value: "HEAD"},
				{Name: "ALL", Value: "ALL"},
			},
		},
		{
			DisplayName: "Webhook Path (Optional)",
			Name:        "webhookPath",
			Type:        "string",
			Placeholder: "e.g. my-custom-endpoint",
			Description: "Custom path for this webhook URL (e.g., /api/webhooks/{id}/my-custom-endpoint). If empty, the system uses the default URL.",
			Group:       "setting",
		},
		{
			DisplayName: "Authentication",
			Name:        "authentication",
			Type:        "options",
			Default:     "none",
			Description: "Require authentication for any service calling your webhook URL.",
			Group:       "setting",
			Options: []OptionValue{
				{Name: "None", Value: "none"},
				{Name: "Basic Auth", Value: "basicAuth"},
				{Name: "Header Auth", Value: "headerAuth"},
				{Name: "JWT Auth", Value: "jwtAuth"},
			},
		},
		{
			DisplayName: "Basic Auth User",
			Name:        "basicAuthUser",
			Type:        "string",
			Placeholder: "e.g. admin",
			Description: "Username required for HTTP Basic Authentication.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"authentication": {"basicAuth"}},
			},
		},
		{
			DisplayName: "Basic Auth Password",
			Name:        "basicAuthPassword",
			Type:        "string",
			Placeholder: "e.g. secretpassword",
			Description: "Password required for HTTP Basic Authentication.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"authentication": {"basicAuth"}},
			},
		},
		{
			DisplayName: "Header Name",
			Name:        "headerAuthName",
			Type:        "string",
			Default:     "X-API-Key",
			Placeholder: "e.g. X-API-Key, Authorization, or X-Telegram-Bot-Api-Secret-Token",
			Description: "Name of the HTTP header to check.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"authentication": {"headerAuth"}},
			},
		},
		{
			DisplayName: "Header Value",
			Name:        "headerAuthValue",
			Type:        "string",
			Placeholder: "e.g. your-secret-token",
			Description: "Expected secret value in the header.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"authentication": {"headerAuth"}},
			},
		},
		{
			DisplayName: "JWT Secret Key",
			Name:        "jwtSecret",
			Type:        "string",
			Placeholder: "e.g. your-256-bit-secret",
			Description: "Secret key used to verify the incoming Bearer JWT token.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"authentication": {"jwtAuth"}},
			},
		},
		{
			DisplayName: "Respond",
			Name:        "respondMode",
			Type:        "options",
			Default:     "immediately",
			Description: "When and how the webhook node responds to the caller.",
			Group:       "setting",
			Options: []OptionValue{
				{Name: "Immediately", Value: "immediately"},
				{Name: "When Last Node Finishes", Value: "lastNode"},
				{Name: "Using 'Respond to Webhook' Node", Value: "respondNode"},
				{Name: "Streaming (Server-Sent Events / LLM Tokens)", Value: "streaming"},
			},
		},
		{
			DisplayName: "Response Code",
			Name:        "responseCode",
			Type:        "number",
			Default:     200,
			Description: "HTTP status code to return.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"respondMode": {"immediately", "lastNode"}},
			},
		},
		{
			DisplayName: "Response Message",
			Name:        "responseData",
			Type:        "string",
			Default:     "Workflow got started",
			Description: "Message returned in the response payload when responding immediately.",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"respondMode": {"immediately"}},
			},
		},
		{
			DisplayName: "Require Signature (HMAC)",
			Name:        "requireSignature",
			Type:        "boolean",
			Default:     false,
			Description: "If true, requests must include the X-Autoyetu-Signature header matching the workflow's Webhook Secret.",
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
				{Name: "Binary File", Value: "binary"},
				{Name: "Raw / Custom", Value: "raw"},
			},
			Description: "The format of the request body",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendBody": {true}},
			},
		},
		{
			DisplayName: "Binary Property to Send",
			Name:        "binaryPropertyToSend",
			Type:        "string",
			Default:     "data",
			Placeholder: "e.g. data or invoice",
			Description: "The $binary property to send as the request body (e.g. data)",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendBody": {true}, "contentType": {"binary"}},
			},
		},
		{
			DisplayName: "Body",
			Name:        "body",
			Type:        "json",
			Description: "Request body content. Use {{variables}} for dynamic values.",
			Placeholder: `{"key": "value"}`,
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"sendBody": {true}, "contentType": {"json", "form-urlencoded", "raw"}},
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
				{Name: "File / Binary ($binary)", Value: "binary"},
			},
			Description: "How to parse the response body. Selecting 'File / Binary' streams the response directly to storage without RAM overhead.",
			Group:       "setting",
		},
		{
			DisplayName: "Binary Output Property",
			Name:        "binaryPropertyName",
			Type:        "string",
			Default:     "data",
			Placeholder: "e.g. data or invoice",
			Description: "The property under $binary where the file metadata will be placed (accessible as {{node.$binary.data}})",
			Group:       "setting",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"responseFormat": {"binary"}},
			},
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

var GoogleFormTriggerDescriptor = NodeDescriptor{
	Type:           "GOOGLE_FORM_TRIGGER",
	DisplayName:    "Form Submitted",
	Description:    "Runs the flow when a Google Form is submitted",
	Icon:           "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-forms/default.svg",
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
	"ai": {
		ID: "ai", DisplayName: "AI", Icon: "bot", Order: 0,
	},
	"triggers": {
		ID: "triggers", DisplayName: "Triggers", Icon: "zap", Order: 1,
	},
	"app_trigger": {
		ID: "app_trigger", DisplayName: "App Triggers", Icon: "zap", Order: 2,
	},
	"core": {
		ID: "core", DisplayName: "Core", Icon: "cpu", Order: 3,
	},
	"action": {
		ID: "action", DisplayName: "Actions", Icon: "box", Order: 4,
	},
	"data_transformation": {
		ID: "data_transformation", DisplayName: "Data Transformation", Icon: "shuffle", Order: 5,
	},
	"human_review": {
		ID: "human_review", DisplayName: "Human Review", Icon: "user-check", Order: 6,
	},
	"custom": {
		ID: "custom", DisplayName: "Custom Nodes", Icon: "sparkles", Order: 7,
	},
}

// === CATÁLOGO NÍVEL 1 (Integrações) ===
// Adicionado o campo RootCategoryID em cada uma
var IntegrationsCatalog = map[string]Integration{
	// AI (Categoria Zero)
	"ai_agent":         {ID: "ai_agent", RootCategoryID: "ai", DisplayName: "Agents", Icon: "bot", Color: "#8B5CF6", Order: 0},
	"ai_models":        {ID: "ai_models", RootCategoryID: "ai", DisplayName: "Language Models", Icon: "sparkles", Color: "#8B5CF6", Order: 1},
	"ai_tools":         {ID: "ai_tools", RootCategoryID: "ai", DisplayName: "Tools", Icon: "wrench", Color: "#F59E0B", Order: 2},
	"ai_memory":        {ID: "ai_memory", RootCategoryID: "ai", DisplayName: "Memory", Icon: "database", Color: "#3B82F6", Order: 3},
	"ai_embeddings":    {ID: "ai_embeddings", RootCategoryID: "ai", DisplayName: "Embeddings", Icon: "sparkles", Color: "#10B981", Order: 4},
	"ai_vector_stores": {ID: "ai_vector_stores", RootCategoryID: "ai", DisplayName: "Vector Stores", Icon: "database", Color: "#06B6D4", Order: 5},
	"ai_documents":     {ID: "ai_documents", RootCategoryID: "ai", DisplayName: "Document Loaders", Icon: "file-text", Color: "#EC4899", Order: 6},

	// Triggers
	"webhook_trigger": {ID: "webhook_trigger", RootCategoryID: "triggers", DisplayName: "Webhook", Icon: "webhook", Color: "#F59E0B", Order: 0},
	"schedule":        {ID: "schedule", RootCategoryID: "triggers", DisplayName: "Schedule", Icon: "clock", Color: "#F59E0B", Order: 1},
	"polling":         {ID: "polling", RootCategoryID: "triggers", DisplayName: "Polling", Icon: "refresh-cw", Color: "#F59E0B", Order: 2},

	// App Triggers
	"google_gmail_trigger": {ID: "google_gmail_trigger", RootCategoryID: "app_trigger", DisplayName: "Google Gmail", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gmail-2026/default.svg", Color: "#EA4335", Order: 0},
	"shopify_trigger":      {ID: "shopify_trigger", RootCategoryID: "app_trigger", DisplayName: "Shopify Trigger", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/shopify/default.svg", Color: "#95BF47", Order: 1},
	"appypay_trigger":      {ID: "appypay_trigger", RootCategoryID: "app_trigger", DisplayName: "AppyPay Trigger", Icon: "https://images.squarespace-cdn.com/content/v1/655c8b45c20c8d668149b530/7038b369-81e2-4df7-ad45-0859e4feb9d8/favicon.ico", Color: "#0066CC", Order: 2},

	// Core
	"http_request":     {ID: "http_request", RootCategoryID: "core", DisplayName: "HTTP Request", Icon: "globe", Color: "#3B82F6", Order: 0},
	"manual":           {ID: "manual", RootCategoryID: "core", DisplayName: "Manual Trigger", Icon: "mouse-pointer", Color: "#6B7280", Order: 1},
	"core_flow":        {ID: "core_flow", RootCategoryID: "core", DisplayName: "Core Flow", Icon: "git-branch", Color: "#3B82F6", Order: 2},
	"core_subroutines": {ID: "core_subroutines", RootCategoryID: "core", DisplayName: "Core Subroutines", Icon: "workflow", Color: "#3B82F6", Order: 3},



	// Actions (Integrações de IA, APIs, etc)
	"google_gmail": {
		ID: "google_gmail", RootCategoryID: "action", DisplayName: "Google Gmail", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gmail-2026/default.svg", Color: "#EA4335", Order: 9,
	},
	"angola_api": {
		ID: "angola_api", RootCategoryID: "action", DisplayName: "Angola API", Icon: "https://flagcdn.com/ao.svg", Color: "#DC2626", Order: 10,
	},
	"kamba_sms": {
		ID: "kamba_sms", RootCategoryID: "action", DisplayName: "KambaSMS", Icon: "https://kambasms.ao/apple-touch-icon.png", Color: "#F59E0B", Order: 11,
	},
	"shopify": {
		ID: "shopify", RootCategoryID: "action", DisplayName: "Shopify", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/shopify/default.svg", Color: "#95BF47", Order: 12,
	},
	"appypay": {
		ID: "appypay", RootCategoryID: "action", DisplayName: "AppyPay", Icon: "https://images.squarespace-cdn.com/content/v1/655c8b45c20c8d668149b530/7038b369-81e2-4df7-ad45-0859e4feb9d8/favicon.ico", Color: "#0066CC", Order: 13,
	},
	"openai": {
		ID: "openai", RootCategoryID: "action", DisplayName: "OpenAI", Icon: "/logos/openai.svg", Color: "#10A37F", Order: 14, IsComingSoon: true,
	},

	// Data Transformation
	"data_transform_items":   {ID: "data_transform_items", RootCategoryID: "data_transformation", DisplayName: "Add or Remove Items", Icon: "filter", Color: "#8B5CF6", Order: 0},
	"data_transform_combine": {ID: "data_transform_combine", RootCategoryID: "data_transformation", DisplayName: "Combine Data", Icon: "git-merge", Color: "#8B5CF6", Order: 1},
	"data_transform_ops":     {ID: "data_transform_ops", RootCategoryID: "data_transformation", DisplayName: "Data Operations & Math", Icon: "calculator", Color: "#8B5CF6", Order: 2},

	// Human Review
	"approvals": {ID: "approvals", RootCategoryID: "human_review", DisplayName: "Approvals", Icon: "user-check", Color: "#EC4899", Order: 0},
}


// === CATÁLOGO NÍVEL 2 (Action Groups) ===
var ActionGroupsCatalog = map[string]ActionGroup{
	// Gmail Trigger Group (em App Triggers)
	"gmail_triggers": {ID: "gmail_triggers", IntegrationID: "google_gmail_trigger", DisplayName: "Gmail Trigger", Icon: "zap", Order: 0},

	// Shopify Trigger Group (em App Triggers)
	"shopify_triggers": {ID: "shopify_triggers", IntegrationID: "shopify_trigger", DisplayName: "Shopify Triggers", Icon: "zap", Order: 0},

	// AppyPay Trigger Group (em App Triggers)
	"appypay_triggers": {ID: "appypay_triggers", IntegrationID: "appypay_trigger", DisplayName: "AppyPay Triggers", Icon: "zap", Order: 0},

	// Gmail Action Groups por Recurso (Message, Draft, Attachment, Label, Thread)
	"gmail_messages":    {ID: "gmail_messages", IntegrationID: "google_gmail", DisplayName: "Message", Icon: "mail", Order: 0},
	"gmail_drafts":      {ID: "gmail_drafts", IntegrationID: "google_gmail", DisplayName: "Draft", Icon: "file-text", Order: 1},
	"gmail_attachments": {ID: "gmail_attachments", IntegrationID: "google_gmail", DisplayName: "Attachment", Icon: "paperclip", Order: 2},
	"gmail_labels":      {ID: "gmail_labels", IntegrationID: "google_gmail", DisplayName: "Label", Icon: "tag", Order: 3},
	"gmail_threads":     {ID: "gmail_threads", IntegrationID: "google_gmail", DisplayName: "Thread", Icon: "message-square", Order: 4},
	"gmail_actions":     {ID: "gmail_actions", IntegrationID: "google_gmail", DisplayName: "Actions", Icon: "mail", Order: 5},

	// Angola API Groups (Validação, Finanças/BNA, Geografia/Divisão Territorial)
	"angola_validation": {ID: "angola_validation", IntegrationID: "angola_api", DisplayName: "Validação de Documentos", Icon: "check-circle", Order: 0},
	"angola_finance":    {ID: "angola_finance", IntegrationID: "angola_api", DisplayName: "Finanças & Câmbio BNA", Icon: "dollar-sign", Order: 1},
	"angola_geography":  {ID: "angola_geography", IntegrationID: "angola_api", DisplayName: "Geografia & Localidades", Icon: "map-pin", Order: 2},

	// KambaSMS Groups
	"kamba_messages": {ID: "kamba_messages", IntegrationID: "kamba_sms", DisplayName: "Mensagens & SMS", Icon: "message-square", Order: 0},

	// Shopify Action Groups
	"shopify_orders":   {ID: "shopify_orders", IntegrationID: "shopify", DisplayName: "Orders", Icon: "shopping-bag", Order: 0},
	"shopify_products": {ID: "shopify_products", IntegrationID: "shopify", DisplayName: "Products", Icon: "box", Order: 1},

	// AppyPay Action Groups
	"appypay_mcx":        {ID: "appypay_mcx", IntegrationID: "appypay", DisplayName: "Multicaixa Express & QR", Icon: "smartphone", Order: 0},
	"appypay_ref":        {ID: "appypay_ref", IntegrationID: "appypay", DisplayName: "Referências Multicaixa", Icon: "file-text", Order: 1},
	"appypay_unitel":     {ID: "appypay_unitel", IntegrationID: "appypay", DisplayName: "Unitel Money", Icon: "credit-card", Order: 2},
	"appypay_management": {ID: "appypay_management", IntegrationID: "appypay", DisplayName: "Gestão & Estornos", Icon: "sliders", Order: 3},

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

// SetIntegrationIcon dynamically updates the icon for an integration in the catalog.
func SetIntegrationIcon(integrationID, icon string) {
	if icon == "" {
		return
	}
	if integ, ok := IntegrationsCatalog[integrationID]; ok {
		integ.Icon = icon
		IntegrationsCatalog[integrationID] = integ
	}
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
	Icon:           "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/javascript/default.svg",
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

## `backend/internal/node_definition/collect_node.go`

```go
package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

var CollectNodeDescriptor = NodeDescriptor{
	Type:           "COLLECT",
	DisplayName:    "Collect / Accumulate",
	Description:    "Accumulates values from incoming items across multiple runs (e.g., inside a Loop). Outputs an array of all collected items.",
	Icon:           "plus-circle",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_combine",
	GroupID:        "combine_actions",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Placeholder: "e.g. Collect Order Items",
			Description: "Custom name for this node",
		},
		{
			DisplayName: "Variable Name (Output)",
			Name:        "variableName",
			Type:        "string",
			Default:     "collected",
			Description: "Name to store the final array in the context (e.g. use {{collected}} in next nodes).",
		},
		{
			DisplayName: "Field to Collect (Optional)",
			Name:        "fieldToCollect",
			Type:        "string",
			Placeholder: "e.g. id or httpResponse.data",
			Description: "JSONPath to extract a specific field from the incoming item. If empty, collects the entire item.",
		},
	},
}

func RegisterCollectNode(reg *NodeRegistry) {
	reg.Register(CollectNodeDescriptor, executors.CollectExecutor)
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
	WorkspaceID      string          `json:"workspaceId,omitempty"` // Workspace ID for custom node isolation

	// NOVOS CAMPOS PARA TRIGGERS DINÂMICOS
	IsTrigger   bool   `json:"isTrigger,omitempty"`
	TriggerType string `json:"triggerType,omitempty"`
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

	// NOVO CAMPO PARA RECURSOS DINÂMICOS
	LoadOptions *LoadOptions `json:"loadOptions,omitempty"`
}

// LoadOptions diz ao frontend como e onde buscar as opções dinâmicas
type LoadOptions struct {
	ResourceType string            `json:"resourceType"`          // ex: "gmail_labels", "gmail_drafts"
	DependsOn    map[string]string `json:"dependsOn,omitempty"` // ex: {"credentialId": "credentialId"}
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

// AIDescriptionProperty defines the standardized property for AI Agent tool context/instruction.
var AIDescriptionProperty = NodeProperty{
	DisplayName: "Instruções para o Agente de IA (Tool Context)",
	Name:        "aiDescription",
	Type:        "string",
	TypeOptions: map[string]any{"rows": 3},
	Placeholder: "Ex: Use esta ferramenta para enviar a notificação após o pedido ser pago...",
	Description: "Instruções específicas para o Agente de IA entender quando e como acionar este nó. O Agente tem acesso tanto à capacidade técnica padrão do nó quanto a estas instruções.",
	Group:       "setting",
}

// AIToolMetadata representa os metadados semânticos completos da Tool para o Agente de IA.
type AIToolMetadata struct {
	Type            string `json:"type"`
	DisplayName     string `json:"displayName"`
	BaseDescription string `json:"baseDescription"`       // Descrição técnica padrão do nó
	UserContext     string `json:"userContext,omitempty"` // Instruções e contexto específicos do usuário
	FullPrompt      string `json:"fullPrompt"`            // Prompt completo formatado para LLMs / AI Agents
}

// GetAIToolMetadata constrói os metadados enriquecidos para consumo direto por AI Agents.
func (d NodeDescriptor) GetAIToolMetadata(data map[string]any) AIToolMetadata {
	userCtx := ""
	if data != nil {
		if customDesc, ok := data["aiDescription"].(string); ok {
			userCtx = customDesc
		}
	}

	fullPrompt := d.Description
	if userCtx != "" {
		if d.Description != "" {
			fullPrompt = "Capacidade Padrão: " + d.Description + "\nInstruções do Workflow: " + userCtx
		} else {
			fullPrompt = userCtx
		}
	}

	return AIToolMetadata{
		Type:            d.Type,
		DisplayName:     d.DisplayName,
		BaseDescription: d.Description,
		UserContext:     userCtx,
		FullPrompt:      fullPrompt,
	}
}

// GetEffectiveToolDescription retorna o texto de prompt completo consolidando a descrição padrão e o contexto do usuário.
func (d NodeDescriptor) GetEffectiveToolDescription(data map[string]any) string {
	return d.GetAIToolMetadata(data).FullPrompt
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
	mu           sync.RWMutex
	descriptors  map[string]NodeDescriptor
	executors    map[string]orchestrator.Executor
	builtinTypes map[string]bool
}

var (
	globalRegistry   *NodeRegistry
	globalRegistryMu sync.RWMutex
)

// SetGlobalRegistry sets the singleton global node registry
func SetGlobalRegistry(r *NodeRegistry) {
	globalRegistryMu.Lock()
	defer globalRegistryMu.Unlock()
	globalRegistry = r
}

// GetGlobalExecutor retrieves the registered executor for any node type globally
func GetGlobalExecutor(nodeType string) (orchestrator.Executor, bool) {
	globalRegistryMu.RLock()
	defer globalRegistryMu.RUnlock()
	if globalRegistry == nil {
		return nil, false
	}
	return globalRegistry.GetExecutor(nodeType)
}

// NewNodeRegistry creates a new empty registry.
func NewNodeRegistry() *NodeRegistry {
	r := &NodeRegistry{
		descriptors:  make(map[string]NodeDescriptor),
		executors:    make(map[string]orchestrator.Executor),
		builtinTypes: make(map[string]bool),
	}
	SetGlobalRegistry(r)
	return r
}

// injectStandardAIProperties garante que todo nó tenha a propriedade padrão de contexto/instrução para AI Agents.
func injectStandardAIProperties(desc *NodeDescriptor) {
	for _, prop := range desc.Properties {
		if prop.Name == "aiDescription" {
			return
		}
	}
	desc.Properties = append(desc.Properties, AIDescriptionProperty)
}

// Register adds a node type with its descriptor and executor.
// Panics if the type is already registered (catches bugs at startup).
func (r *NodeRegistry) Register(desc NodeDescriptor, exec orchestrator.Executor) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.descriptors[desc.Type]; exists {
		panic(fmt.Sprintf("node type %q already registered", desc.Type))
	}
	injectStandardAIProperties(&desc)
	r.descriptors[desc.Type] = desc
	r.builtinTypes[desc.Type] = true
	if exec != nil {
		r.executors[desc.Type] = exec
	}
}

// RegisterComingSoon registers a descriptor without an executor (for "Coming Soon" nodes).
func (r *NodeRegistry) RegisterComingSoon(desc NodeDescriptor) {
	desc.ComingSoon = true
	injectStandardAIProperties(&desc)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.descriptors[desc.Type] = desc
	r.builtinTypes[desc.Type] = true
}

// RegisterCustom registers or updates a custom node type dynamically.
func (r *NodeRegistry) RegisterCustom(desc NodeDescriptor, exec orchestrator.Executor) {
	injectStandardAIProperties(&desc)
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
func isDescriptorAllowedForWorkspace(desc NodeDescriptor, targetWorkspaceID string) bool {
	if !desc.IsCustom && !strings.HasPrefix(desc.Type, "CUSTOM_") {
		return true
	}
	if targetWorkspaceID == "" {
		return true
	}
	return desc.WorkspaceID == targetWorkspaceID
}

// AllDescriptors returns all registered descriptors (for the API endpoint).
func (r *NodeRegistry) AllDescriptors() []NodeDescriptor {
	return r.AllDescriptorsForWorkspace("")
}

// AllDescriptorsForWorkspace returns descriptors accessible in a specific workspace.
func (r *NodeRegistry) AllDescriptorsForWorkspace(workspaceID string) []NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]NodeDescriptor, 0, len(r.descriptors))
	for key, desc := range r.descriptors {
		if !strings.Contains(key, ":v") && isDescriptorAllowedForWorkspace(desc, workspaceID) {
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

// BuiltinDescriptors returns only non-custom, built-in descriptors registered in memory.
func (r *NodeRegistry) BuiltinDescriptors() []NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]NodeDescriptor, 0, len(r.builtinTypes))
	for typeKey := range r.builtinTypes {
		if desc, ok := r.descriptors[typeKey]; ok {
			result = append(result, desc)
		}
	}
	return result
}

// IsBuiltin returns true if nodeType is a compiled built-in system node.
func (r *NodeRegistry) IsBuiltin(nodeType string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.builtinTypes[nodeType]
}

// BuildHierarchyTreeFromDescriptors builds a 4-level HierarchyTree from any slice of descriptors.
func BuildHierarchyTreeFromDescriptors(descriptors []NodeDescriptor, workspaceID string) HierarchyTree {
	tree := make(map[string]map[string]map[string][]NodeDescriptor)

	for _, desc := range descriptors {
		if !isDescriptorAllowedForWorkspace(desc, workspaceID) {
			continue
		}
		rootID := desc.RootCategoryID
		if desc.IsCustom {
			if rootID == "" {
				rootID = "custom"
			}
		}
		if rootID == "" {
			rootID = "action"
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

			if integ.Icon == "" {
				for _, gNodes := range groups {
					for _, n := range gNodes {
						if n.Icon != "" {
							integ.Icon = n.Icon
							break
						}
					}
					if integ.Icon != "" {
						break
					}
				}
			}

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

// GetHierarchyTree constrói a árvore completa de 4 níveis para o frontend (sem filtro de workspace).
func (r *NodeRegistry) GetHierarchyTree() HierarchyTree {
	return r.GetHierarchyTreeForWorkspace("")
}

// GetHierarchyTreeForWorkspace constrói a árvore completa filtrando os custom nodes pelo workspaceID.
func (r *NodeRegistry) GetHierarchyTreeForWorkspace(workspaceID string) HierarchyTree {
	return BuildHierarchyTreeFromDescriptors(r.AllDescriptorsForWorkspace(workspaceID), workspaceID)
}

// SearchNodes permite buscar nodes por texto (para o autocomplete do frontend).
func (r *NodeRegistry) SearchNodes(query string) []NodeDescriptor {
	return r.SearchNodesForWorkspace(query, "")
}

// SearchNodesForWorkspace permite buscar nodes filtrados por workspace.
func (r *NodeRegistry) SearchNodesForWorkspace(query string, workspaceID string) []NodeDescriptor {
	r.mu.RLock()
	defer r.mu.RUnlock()

	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return r.AllDescriptorsForWorkspace(workspaceID)
	}

	var results []NodeDescriptor
	for key, desc := range r.descriptors {
		if strings.Contains(key, ":v") {
			continue
		}
		if !isDescriptorAllowedForWorkspace(desc, workspaceID) {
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

## `backend/internal/node_definition/resource_registry.go`

```go
package node_definition

import (
	"context"
	"sync"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"gorm.io/gorm"
)

// ResourceFetcher é a função que busca opções dinâmicas na API externa
type ResourceFetcher func(ctx context.Context, db *gorm.DB, credential *model.Credential, params map[string]any) ([]OptionValue, error)

var resourceRegistry = struct {
	mu       sync.RWMutex
	fetchers map[string]ResourceFetcher
}{
	fetchers: make(map[string]ResourceFetcher),
}

// RegisterResourceFetcher registra uma função de busca para um tipo de recurso
func RegisterResourceFetcher(resourceType string, fetcher ResourceFetcher) {
	resourceRegistry.mu.Lock()
	defer resourceRegistry.mu.Unlock()
	resourceRegistry.fetchers[resourceType] = fetcher
}

// GetResourceFetcher obtém a função de busca
func GetResourceFetcher(resourceType string) (ResourceFetcher, bool) {
	resourceRegistry.mu.RLock()
	defer resourceRegistry.mu.RUnlock()
	fetcher, ok := resourceRegistry.fetchers[resourceType]
	return fetcher, ok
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
	Description:    "Sends a custom HTTP response (JSON, Text, Binary File, or Redirect) to the original webhook caller and optionally continues workflow execution in the background.",
	Icon:           "corner-up-left",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        2,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}}, // Permite continuar tarefas em background após responder
	Properties: []NodeProperty{
		{
			DisplayName: "Respond With",
			Name:        "respondWith",
			Type:        "options",
			Default:     "firstItem",
			Description: "What data to send in the HTTP response body.",
			Options: []OptionValue{
				{Name: "First Incoming Item JSON", Value: "firstItem", Description: "Responde com o primeiro item JSON recebido como entrada."},
				{Name: "All Incoming Items JSON", Value: "allItems", Description: "Responde com o array completo de itens de entrada."},
				{Name: "Custom (JSON / Text / HTML)", Value: "custom", Description: "Corpo de resposta personalizado com suporte a templates."},
				{Name: "Binary File ($binary)", Value: "binary", Description: "Devolve um arquivo binário do workflow diretamente como stream HTTP."},
				{Name: "Redirect (301 / 302)", Value: "redirect", Description: "Redireciona a requisição HTTP para outra URL."},
			},
		},
		{
			DisplayName: "Status Code",
			Name:        "statusCode",
			Type:        "number",
			Default:     float64(200),
			Description: "HTTP status code to return (e.g. 200, 201, 302, 400, 404, 500).",
		},
		{
			DisplayName: "Response Body",
			Name:        "body",
			Type:        "json",
			Default:     `{ "message": "Success" }`,
			Description: "The custom body to send back. Use {{ }} for expressions and variables.",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"respondWith": {"custom"}},
			},
		},
		{
			DisplayName: "Binary Property Name",
			Name:        "binaryPropertyName",
			Type:        "string",
			Default:     "data",
			Placeholder: "e.g. data or documento",
			Description: "The name of the binary property in $binary to send (e.g. $binary.data).",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"respondWith": {"binary"}},
			},
		},
		{
			DisplayName: "Redirect URL",
			Name:        "redirectUrl",
			Type:        "string",
			Placeholder: "https://example.com/thank-you",
			Description: "The destination URL for HTTP redirection.",
			DisplayOptions: &DisplayRule{
				Show: map[string][]any{"respondWith": {"redirect"}},
			},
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
			if len(batch) > 0 {
				al.insertLogBatch(batch)
			}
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
			if len(batch) > 0 {
				al.insertIOBatch(batch)
			}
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
			if len(batch) > 0 {
				al.insertStepBatch(batch)
			}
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
            return true // Permite um único pedido de teste
        }
        return false
    }
    if cb.state == StateHalfOpen {
        // Já existe um pedido de teste em andamento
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

## `backend/internal/orchestrator/core/ai/ai_agent/agent.go`

```go
package ai_agent

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)


const (
	agentIconDefault = "bot"
)

// -----------------------------------------------------------------------------
// Descriptor for AI Agent
// -----------------------------------------------------------------------------

func GetAIAgentDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_AGENT",
		DisplayName:    "AI Agent",
		Description:    "Agente autônomo de inteligência artificial com ciclo de raciocínio e execução dinâmica de ferramentas (Tools).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_agent",
		GroupID:        "agents",
		Tags:           []string{"ai", "agent", "llm", "tools", "react", "openai", "gemini", "nvidia"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "model", Type: "ai_languageModel"},
			{Name: "tools", Type: "ai_tool"},
			{Name: "memory", Type: "ai_memory"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "System Instructions / Persona",
				Name:        "systemMessage",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Default:     "Você é um assistente autônomo inteligente e prestativo. Use as ferramentas disponíveis para responder às solicitações dos usuários com precisão.",
				Description: "Diretrizes e personalidade do agente.",
			},
			{
				DisplayName: "User Prompt / Message",
				Name:        "userPrompt",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Default:     "{{ $json.text || $json.message || $json.body || $json.prompt }}",
				Placeholder: "e.g. Analise os dados de vendas e envie um resumo para o Telegram...",
				Description: "Mensagem ou comando que o agente irá processar.",
			},
			{
				DisplayName: "Max Iterations",
				Name:        "maxIterations",
				Type:        "number",
				Default:     10,
				Description: "Número máximo de passos de raciocínio e chamadas a ferramentas por execução.",
			},
			{
				DisplayName: "Return Intermediate Steps",
				Name:        "returnIntermediateSteps",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, inclui o histórico detalhado de ferramentas chamadas na saída do nó.",
			},
			{
				DisplayName: "Timeout (Segundos)",
				Name:        "timeout",
				Type:        "number",
				Default:     300,
				Description: "Tempo limite em segundos para todo o ciclo de raciocínio do AI Agent (padrão: 300s / 5min).",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "aiAgent",
				Placeholder: "e.g. aiAgent",
				Description: "Referencie a resposta deste nó em nós subsequentes: {{aiAgent.output}}",
			},
		},
	}
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getBool(data map[string]any, key string, def bool) bool {
	if v, ok := data[key].(bool); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_agent/register.go`

```go
package ai_agent

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers the AI Agent node into the central registry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = agentIconDefault
	}

	r.Register(GetAIAgentDescriptor(icon), ExecuteAIAgent)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_agent/runtime.go`

```go
package ai_agent

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// ToolDefinition defines the metadata and execution spec of an agent tool
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Type        string         `json:"type"` // "custom", "code", "http", "workflow", "retriever", "action"
	TargetNode  string         `json:"targetNodeType,omitempty"`
	Code        string         `json:"code,omitempty"`
	URL         string         `json:"url,omitempty"`
	Method      string         `json:"method,omitempty"`
	Headers     string         `json:"headers,omitempty"`
	QueryParams string         `json:"queryParams,omitempty"`
	Body        string         `json:"body,omitempty"`
	WorkflowID  string         `json:"workflowId,omitempty"`
	NodeData    map[string]any `json:"nodeData,omitempty"`
}

type IntermediateStep struct {
	Iteration int    `json:"iteration"`
	Tool      string `json:"tool"`
	Input     any    `json:"input"`
	Output    any    `json:"output"`
	Timestamp string `json:"timestamp"`
}

// ChatTurn represents a single conversational turn in history
type ChatTurn struct {
	Role    string `json:"role"` // "user" or "assistant"
	Content string `json:"content"`
}

// ExecuteAIAgent is the main executor function for AI_AGENT
func ExecuteAIAgent(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	// 0. Set execution timeout from node property (default: 300s / 5min)
	timeoutSec := int(getFloat(params.Data, "timeout", 300))
	if timeoutSec <= 0 {
		timeoutSec = 300
	}
	agentCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	systemPrompt, _ := template.Render(getString(params.Data, "systemMessage", "Você é um assistente autônomo inteligente e prestativo."), params.Context)
	userPromptTpl := getString(params.Data, "userPrompt", "{{ $json.text || $json.message || $json.prompt }}")
	userPrompt, _ := template.Render(userPromptTpl, params.Context)
	maxIterations := int(getFloat(params.Data, "maxIterations", 10))
	if maxIterations <= 0 {
		maxIterations = 10
	}
	returnSteps := getBool(params.Data, "returnIntermediateSteps", true)

	if userPrompt == "" {
		if rawText, ok := params.Context["text"].(string); ok && rawText != "" {
			userPrompt = rawText
		} else if rawPrompt, ok := params.Context["prompt"].(string); ok && rawPrompt != "" {
			userPrompt = rawPrompt
		} else if rawMsg, ok := params.Context["message"].(string); ok && rawMsg != "" {
			userPrompt = rawMsg
		}
	}

	if userPrompt == "" {
		userPrompt = "Olá! Como posso ajudar você hoje?"
	}

	// 1. Resolve connected AI Model
	modelConfig := resolveConnectedModel(params)
	if modelConfig == nil {
		return nil, fmt.Errorf("nenhum nó de modelo de linguagem (OpenAI, Gemini ou NVIDIA) está conectado à porta 'model' do AI Agent")
	}

	// 2. Resolve connected Tools
	tools := resolveConnectedTools(params)

	// 3. Resolve connected Memory & Load History
	memoryDef := resolveConnectedMemory(params)
	var chatHistory []ChatTurn
	if memoryDef != nil {
		chatHistory = loadChatHistory(agentCtx, memoryDef, params)
	}

	log.Printf("[AI Agent] [%s] Starting execution | Model: %v | MaxIterations: %d | Tools: %d | Prompt: %q", params.NodeID, modelConfig["model"], maxIterations, len(tools), userPrompt)

	// 4. Execute the Autonomous Reasoning Loop with History
	finalAnswer, completed, steps, usageStats, loopErr := runAgentLoop(agentCtx, modelConfig, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)

	log.Printf("[AI Agent] [%s] Completed execution in %d iterations | Success: %v", params.NodeID, len(steps)+1, completed)

	// 5. Save Current Turn to Memory ONLY if completed successfully
	if memoryDef != nil && finalAnswer != "" && loopErr == nil && completed {
		saveChatTurn(context.Background(), memoryDef, userPrompt, finalAnswer, params)
	}

	result := map[string]any{
		"output":          finalAnswer,
		"text":            finalAnswer,
		"iterations":      len(steps) + 1,
		"model":           modelConfig["model"],
		"provider":        modelConfig["provider"],
		"historyIncluded": len(chatHistory),
		"usage":           usageStats,
	}

	if returnSteps {
		result["intermediateSteps"] = steps
	}

	if loopErr != nil {
		result["error"] = loopErr.Error()
		result["success"] = false
		return orchestrator.WorkflowContext(result), loopErr
	}

	if !completed {
		result["error"] = "Limite de iterações atingido sem resposta conclusiva"
		result["success"] = false
		return orchestrator.WorkflowContext(result), fmt.Errorf("limite de iterações atingido sem resposta final")
	}

	result["success"] = true
	return orchestrator.WorkflowContext(result), nil
}

// resolveConnectedMemory checks if a memory definition was passed from sub-nodes
func resolveConnectedMemory(params orchestrator.ExecutorParams) map[string]any {
	if m, ok := params.Context["ai_memory_definition"].(map[string]any); ok && m != nil {
		return m
	}
	for _, item := range params.InputItems {
		if m, ok := item["ai_memory_definition"].(map[string]any); ok && m != nil {
			return m
		}
	}
	return nil
}

// resolveConnectedModel checks if a model config was passed in context or params
func resolveConnectedModel(params orchestrator.ExecutorParams) map[string]any {
	if m, ok := params.Context["ai_model"].(map[string]any); ok && m != nil {
		return m
	}
	for _, item := range params.InputItems {
		if m, ok := item["ai_model"].(map[string]any); ok && m != nil {
			return m
		}
	}
	return nil
}

// resolveConnectedTools collects all tool definitions passed from connected tool sub-nodes or action nodes
func resolveConnectedTools(params orchestrator.ExecutorParams) []ToolDefinition {
	var tools []ToolDefinition

	addTool := func(raw map[string]any) {
		if tDef, ok := raw["ai_tool_definition"].(map[string]any); ok && tDef != nil {
			name, _ := tDef["name"].(string)
			desc, _ := tDef["description"].(string)
			tType, _ := tDef["type"].(string)
			if name != "" {
				targetNode, _ := tDef["targetNodeType"].(string)
				code, _ := tDef["code"].(string)
				urlStr, _ := tDef["url"].(string)
				method, _ := tDef["method"].(string)
				headers, _ := tDef["headers"].(string)
				queryParams, _ := tDef["queryParams"].(string)
				body, _ := tDef["body"].(string)
				wfID, _ := tDef["workflowId"].(string)
				nodeData, _ := tDef["nodeData"].(map[string]any)

				tools = append(tools, ToolDefinition{
					Name:        name,
					Description: desc,
					Type:        tType,
					TargetNode:  targetNode,
					Code:        code,
					URL:         urlStr,
					Method:      method,
					Headers:     headers,
					QueryParams: queryParams,
					Body:        body,
					WorkflowID:  wfID,
					NodeData:    nodeData,
				})
			}
		} else if isTool, ok := raw["isTool"].(bool); ok && isTool {
			nodeName, _ := raw["name"].(string)
			if nodeName == "" {
				nodeName = "action_tool"
			}
			sanitizedName := sanitizeToolName(nodeName)
			desc := fmt.Sprintf("Executes the '%s' integration action autonomously.", nodeName)

			tools = append(tools, ToolDefinition{
				Name:        sanitizedName,
				Description: desc,
				Type:        "action",
				TargetNode:  nodeName,
				NodeData:    raw,
			})
		}
	}

	if params.Context != nil {
		addTool(params.Context)
	}
	for _, item := range params.InputItems {
		addTool(item)
	}

	return tools
}

// runAgentLoop executes the multi-turn function calling cycle
func runAgentLoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	provider, _ := modelCfg["provider"].(string)

	switch provider {
	case "gemini":
		return runGeminiLoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	case "anthropic":
		return "", false, nil, nil, fmt.Errorf("o provedor Anthropic (Claude) foi descontinuado. Por favor, conecte um modelo OpenAI, Gemini, NVIDIA ou compatível na porta 'model'")
	case "openai", "nvidia", "custom_openai":
		return runOpenAILoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	default:
		return runOpenAILoop(ctx, modelCfg, systemPrompt, userPrompt, chatHistory, tools, maxIterations, params)
	}
}

func sanitizeToolName(name string) string {
	var sb strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			sb.WriteRune(r)
		} else if r == ' ' || r == '.' || r == '/' || r == '(' || r == ')' || r == ':' {
			sb.WriteRune('_')
		}
	}
	res := strings.Trim(sb.String(), "_")
	for strings.Contains(res, "__") {
		res = strings.ReplaceAll(res, "__", "_")
	}
	if len(res) > 64 {
		res = res[:64]
	}
	if res == "" {
		return "tool_func"
	}
	return res
}

func truncateToolOutput(raw string, maxRunes int) string {
	runes := []rune(raw)
	if len(runes) <= maxRunes {
		return raw
	}
	return string(runes[:maxRunes]) + "\n... [output truncado]"
}

// -----------------------------------------------------------------------------
// OpenAI Function Calling Loop (OpenAI, NVIDIA, Local/Custom Models)
// -----------------------------------------------------------------------------

func runOpenAILoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	apiKey, _ := modelCfg["apiKey"].(string)
	modelName, _ := modelCfg["model"].(string)
	temperature, _ := modelCfg["temperature"].(float64)
	baseURL, _ := modelCfg["baseUrl"].(string)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	effectiveSystemPrompt := systemPrompt
	if len(tools) > 0 {
		effectiveSystemPrompt += "\n\nVocê tem acesso a ferramentas/funções especializadas. Quando a solicitação do usuário exigir execução de código, envio de emails, consultas HTTP ou ações externas, execute a ferramenta correspondente."
	}

	messages := []map[string]any{
		{"role": "system", "content": effectiveSystemPrompt},
	}
	for _, turn := range chatHistory {
		messages = append(messages, map[string]any{
			"role":    turn.Role,
			"content": turn.Content,
		})
	}
	messages = append(messages, map[string]any{
		"role":    "user",
		"content": userPrompt,
	})

	openAITools := make([]map[string]any, 0, len(tools))
	for _, t := range tools {
		sanitizedName := sanitizeToolName(t.Name)
		var props map[string]any
		var reqFields []string

		if t.Type == "code" {
			props = map[string]any{
				"code": map[string]any{
					"type":        "string",
					"description": "O código JavaScript a ser executado. O script DEVE conter 'return' com o resultado final (ex: 'const arr = []; for(let i=1; i<=10; i++) { arr.push({ texto: \"sucesso\", numero: i }); } return arr;').",
				},
				"args": map[string]any{
					"type":        "object",
					"description": "Objeto JSON opcional com parâmetros de entrada para o script.",
				},
			}
			reqFields = []string{"code"}
		} else if strings.Contains(strings.ToLower(t.TargetNode), "email") || strings.Contains(strings.ToLower(t.Name), "email") || strings.Contains(strings.ToLower(t.TargetNode), "gmail") || strings.Contains(strings.ToLower(t.Name), "gmail") {
			props = map[string]any{
				"to": map[string]any{
					"type":        "string",
					"description": "Endereço de email do destinatário (ex: usuario@email.com).",
				},
				"subject": map[string]any{
					"type":        "string",
					"description": "Assunto do email.",
				},
				"message": map[string]any{
					"type":        "string",
					"description": "Corpo ou conteúdo da mensagem do email em texto ou HTML.",
				},
			}
			reqFields = []string{"to", "subject", "message"}
		} else if strings.Contains(strings.ToLower(t.TargetNode), "telegram") || strings.Contains(strings.ToLower(t.TargetNode), "whatsapp") {
			props = map[string]any{
				"to": map[string]any{
					"type":        "string",
					"description": "Chat ID ou número do destinatário.",
				},
				"message": map[string]any{
					"type":        "string",
					"description": "Texto da mensagem.",
				},
			}
			reqFields = []string{"to", "message"}
		} else if t.Type == "http" {
			props = map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "Termo de busca ou parâmetro para a requisição HTTP.",
				},
				"input": map[string]any{
					"type":        "object",
					"description": "Parâmetros adicionais para a requisição HTTP.",
				},
			}
		} else {
			props = map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "Parâmetro principal para a ferramenta.",
				},
				"to": map[string]any{
					"type":        "string",
					"description": "Destinatário (se aplicável).",
				},
				"subject": map[string]any{
					"type":        "string",
					"description": "Assunto (se aplicável).",
				},
				"message": map[string]any{
					"type":        "string",
					"description": "Mensagem (se aplicável).",
				},
				"input": map[string]any{
					"type":        "object",
					"description": "Dados estruturados em JSON.",
				},
			}
		}

		paramsObj := map[string]any{
			"type":       "object",
			"properties": props,
		}
		if len(reqFields) > 0 {
			paramsObj["required"] = reqFields
		}

		openAITools = append(openAITools, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        sanitizedName,
				"description": t.Description,
				"parameters":  paramsObj,
			},
		})
	}

	var steps []IntermediateStep
	usageStats := map[string]any{
		"promptTokens":     0,
		"completionTokens": 0,
		"totalTokens":      0,
	}

	client := &http.Client{Timeout: 60 * time.Second}
	endpoint := strings.TrimRight(baseURL, "/") + "/chat/completions"

	for i := 0; i < maxIterations; i++ {
		select {
		case <-ctx.Done():
			return "Tempo limite de execução atingido pelo AI Agent.", false, steps, usageStats, ctx.Err()
		default:
		}

		log.Printf("[AI Agent] [Loop %d/%d] Requesting reasoning from model '%s'...", i+1, maxIterations, modelName)

		maxTokens := 2048
		if mt, ok := modelCfg["maxTokens"].(int); ok && mt > 0 {
			maxTokens = mt
		} else if mtF, ok := modelCfg["maxTokens"].(float64); ok && mtF > 0 {
			maxTokens = int(mtF)
		}

		reqBody := map[string]any{
			"model":       modelName,
			"messages":    messages,
			"temperature": temperature,
			"max_tokens":  maxTokens,
			"stream":      false,
		}
		if len(openAITools) > 0 {
			reqBody["tools"] = openAITools
			reqBody["tool_choice"] = "auto"
			reqBody["parallel_tool_calls"] = false
		}

		reqJSON, err := json.Marshal(reqBody)
		if err != nil {
			return "", false, steps, usageStats, err
		}

		var resp *http.Response
		var respBytes []byte
		var reqErr error

		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return "", false, steps, usageStats, ctx.Err()
				case <-time.After(time.Duration(attempt*1500) * time.Millisecond):
				}
			}

			httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(reqJSON))
			if err != nil {
				return "", false, steps, usageStats, err
			}
			httpReq.Header.Set("Content-Type", "application/json")
			httpReq.Header.Set("Accept", "application/json")
			httpReq.Header.Set("User-Agent", "Autoyetu-Agent/1.0")
			if apiKey != "" {
				httpReq.Header.Set("Authorization", "Bearer "+apiKey)
			}

			if rawHeaders, ok := modelCfg["customHeaders"].(string); ok && strings.TrimSpace(rawHeaders) != "" {
				var hdrMap map[string]string
				if err := json.Unmarshal([]byte(rawHeaders), &hdrMap); err == nil {
					for hk, hv := range hdrMap {
						if !strings.EqualFold(hk, "authorization") {
							httpReq.Header.Set(hk, hv)
						}
					}
				}
			}

			resp, reqErr = client.Do(httpReq)
			if reqErr != nil {
				log.Printf("[AI Agent] [Loop %d] Attempt %d to model '%s' failed: %v", i+1, attempt+1, modelName, reqErr)
				continue
			}

			respBytes, _ = io.ReadAll(resp.Body)
			resp.Body.Close()

			if resp.StatusCode == 503 || resp.StatusCode == 429 {
				log.Printf("[AI Agent] [Loop %d] Server returned %d. Retrying...", i+1, resp.StatusCode)
				continue
			}
			break
		}

		if reqErr != nil {
			if strings.Contains(reqErr.Error(), "context deadline exceeded") || strings.Contains(reqErr.Error(), "Client.Timeout") {
				return "", false, steps, usageStats, fmt.Errorf("o servidor do modelo '%s' demorou para responder (timeout). Recomendamos usar 'meta/llama-3.3-70b-instruct' que possui alocação de GPUs dedicadas de alta velocidade", modelName)
			}
			return "", false, steps, usageStats, fmt.Errorf("falha ao chamar a API do modelo: %w", reqErr)
		}
		if resp != nil && resp.StatusCode >= 400 {
			errStr := string(respBytes)
			if strings.Contains(errStr, "DEGRADED function cannot be invoked") {
				return "", false, steps, usageStats, fmt.Errorf("o modelo '%s' está temporariamente em manutenção ou indisponível no cluster da NVIDIA (DEGRADED function). Altere para 'meta/llama-3.3-70b-instruct' ou conecte o Google Gemini", modelName)
			}
			if strings.Contains(errStr, "Not found for account") {
				return "", false, steps, usageStats, fmt.Errorf("o modelo '%s' requer permissões especiais de conta na NVIDIA NIM. Por favor, utilize os modelos da família Meta Llama (como 'meta/llama-3.3-70b-instruct' ou 'meta/llama-3.1-70b-instruct') que estão liberados para todas as contas", modelName)
			}
			return "", false, steps, usageStats, fmt.Errorf("erro da API do modelo (%d): %s", resp.StatusCode, errStr)
		}

		var openAIResp struct {
			Choices []struct {
				FinishReason string `json:"finish_reason"`
				Message      struct {
					Role      string `json:"role"`
					Content   string `json:"content"`
					ToolCalls []struct {
						ID       string `json:"id"`
						Type     string `json:"type"`
						Function struct {
							Name      string `json:"name"`
							Arguments string `json:"arguments"`
						} `json:"function"`
					} `json:"tool_calls"`
				} `json:"message"`
			} `json:"choices"`
			Usage struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
				TotalTokens      int `json:"total_tokens"`
			} `json:"usage"`
		}

		if err := json.Unmarshal(respBytes, &openAIResp); err != nil {
			return "", false, steps, usageStats, fmt.Errorf("erro ao decodificar resposta da OpenAI: %w", err)
		}

		if openAIResp.Usage.TotalTokens > 0 {
			usageStats["promptTokens"] = usageStats["promptTokens"].(int) + openAIResp.Usage.PromptTokens
			usageStats["completionTokens"] = usageStats["completionTokens"].(int) + openAIResp.Usage.CompletionTokens
			usageStats["totalTokens"] = usageStats["totalTokens"].(int) + openAIResp.Usage.TotalTokens
		}

		if len(openAIResp.Choices) == 0 {
			return "", false, steps, usageStats, fmt.Errorf("OpenAI retornou choices vazio")
		}

		choice := openAIResp.Choices[0]
		msg := choice.Message

		toolCallsToRun := msg.ToolCalls
		if len(toolCallsToRun) == 0 {
			// Fallback para modelos (como Llama 3.1 no NVIDIA NIM ou Ollama) que geram tool calls como texto JSON
			syntheticCalls := extractTextToolCalls(msg.Content, tools)
			if len(syntheticCalls) > 0 {
				toolCallsToRun = syntheticCalls
			} else {
				log.Printf("[AI Agent] [Loop %d] Final response generated: %s", i+1, msg.Content)
				return msg.Content, true, steps, usageStats, nil
			}
		}

		if len(toolCallsToRun) > 1 && (strings.Contains(strings.ToLower(baseURL), "nvidia") || strings.Contains(strings.ToLower(modelName), "llama") || strings.Contains(strings.ToLower(modelName), "mistral")) {
			toolCallsToRun = toolCallsToRun[:1]
		}

		messages = append(messages, map[string]any{
			"role":       "assistant",
			"content":    msg.Content,
			"tool_calls": toolCallsToRun,
		})

		for _, tc := range toolCallsToRun {
			log.Printf("[AI Agent] [Loop %d] Invoking tool '%s' with args: %s", i+1, tc.Function.Name, tc.Function.Arguments)
			toolResult, execErr := executeToolByName(ctx, tc.Function.Name, tc.Function.Arguments, tools, params)

			resultStr := ""
			if execErr != nil {
				resultStr = fmt.Sprintf("Erro ao executar ferramenta %s: %v", tc.Function.Name, execErr)
				log.Printf("[AI Agent] [Loop %d] Tool '%s' returned error: %v", i+1, tc.Function.Name, execErr)
			} else {
				rb, _ := json.Marshal(toolResult)
				resultStr = string(rb)
				log.Printf("[AI Agent] [Loop %d] Tool '%s' finished -> Output: %s", i+1, tc.Function.Name, resultStr)
			}

			// Trunca resultados grandes de forma segura contra corte de runes UTF-8
			resultStr = truncateToolOutput(resultStr, 8192)

			steps = append(steps, IntermediateStep{
				Iteration: i + 1,
				Tool:      tc.Function.Name,
				Input:     tc.Function.Arguments,
				Output:    toolResult,
				Timestamp: time.Now().Format(time.RFC3339),
			})

			messages = append(messages, map[string]any{
				"role":         "tool",
				"tool_call_id": tc.ID,
				"name":         tc.Function.Name,
				"content":      resultStr,
			})
		}
	}

	return "Limite de iterações atingido sem resposta final.", false, steps, usageStats, nil
}

// -----------------------------------------------------------------------------
// Google Gemini Function Calling Loop (Usando Headers e SystemInstruction)
// -----------------------------------------------------------------------------

func runGeminiLoop(
	ctx context.Context,
	modelCfg map[string]any,
	systemPrompt, userPrompt string,
	chatHistory []ChatTurn,
	tools []ToolDefinition,
	maxIterations int,
	params orchestrator.ExecutorParams,
) (string, bool, []IntermediateStep, map[string]any, error) {
	apiKey, _ := modelCfg["apiKey"].(string)
	modelName, _ := modelCfg["model"].(string)
	if modelName == "" {
		modelName = "gemini-2.0-flash"
	}

	client := &http.Client{Timeout: 90 * time.Second}
	urlStr := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", modelName)

	var steps []IntermediateStep
	usageStats := map[string]any{
		"promptTokens":     0,
		"completionTokens": 0,
		"totalTokens":      0,
	}

	contents := make([]map[string]any, 0, len(chatHistory)+1)
	for _, turn := range chatHistory {
		role := "user"
		if turn.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{
			"role": role,
			"parts": []any{
				map[string]any{"text": turn.Content},
			},
		})
	}
	contents = append(contents, map[string]any{
		"role": "user",
		"parts": []any{
			map[string]any{"text": userPrompt},
		},
	})

	for i := 0; i < maxIterations; i++ {
		select {
		case <-ctx.Done():
			return "Tempo limite de execução atingido pelo AI Agent.", false, steps, usageStats, ctx.Err()
		default:
		}

		log.Printf("[AI Agent] [Gemini Loop %d/%d] Requesting reasoning from model '%s'...", i+1, maxIterations, modelName)

		reqBody := map[string]any{
			"contents": contents,
		}

		if systemPrompt != "" {
			reqBody["systemInstruction"] = map[string]any{
				"parts": []any{
					map[string]any{"text": systemPrompt},
				},
			}
		}

		if len(tools) > 0 {
			var funcDecls []map[string]any
			for _, t := range tools {
				sanitizedName := sanitizeToolName(t.Name)
				funcDecls = append(funcDecls, map[string]any{
					"name":        sanitizedName,
					"description": t.Description,
					"parameters": map[string]any{
						"type": "OBJECT",
						"properties": map[string]any{
							"query": map[string]any{
								"type":        "STRING",
								"description": "Texto ou parâmetro de consulta para a ferramenta.",
							},
						},
					},
				})
			}
			reqBody["tools"] = []map[string]any{
				{"function_declarations": funcDecls},
			}
		}

		reqJSON, err := json.Marshal(reqBody)
		if err != nil {
			return "", false, steps, usageStats, err
		}

		var resp *http.Response
		var respBytes []byte
		var reqErr error

		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return "", false, steps, usageStats, ctx.Err()
				case <-time.After(time.Duration(attempt*1500) * time.Millisecond):
				}
			}

			httpReq, err := http.NewRequestWithContext(ctx, "POST", urlStr, bytes.NewReader(reqJSON))
			if err != nil {
				return "", false, steps, usageStats, err
			}
			httpReq.Header.Set("Content-Type", "application/json")
			httpReq.Header.Set("x-goog-api-key", apiKey)
			httpReq.Header.Set("User-Agent", "Autoyetu-Agent/1.0")

			resp, reqErr = client.Do(httpReq)
			if reqErr != nil {
				continue
			}

			respBytes, _ = io.ReadAll(resp.Body)
			resp.Body.Close()

			if resp.StatusCode == 503 || resp.StatusCode == 429 {
				continue
			}
			break
		}

		if reqErr != nil {
			return "", false, steps, usageStats, fmt.Errorf("falha ao chamar Gemini API: %w", reqErr)
		}
		if resp != nil && resp.StatusCode >= 400 {
			return "", false, steps, usageStats, fmt.Errorf("erro da Gemini API (%d): %s", resp.StatusCode, string(respBytes))
		}

		var geminiResp struct {
			Candidates []struct {
				Content struct {
					Role  string `json:"role"`
					Parts []struct {
						Text         string `json:"text"`
						FunctionCall *struct {
							Name string         `json:"name"`
							Args map[string]any `json:"args"`
						} `json:"functionCall"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
			UsageMetadata struct {
				PromptTokenCount     int `json:"promptTokenCount"`
				CandidatesTokenCount int `json:"candidatesTokenCount"`
				TotalTokenCount      int `json:"totalTokenCount"`
			} `json:"usageMetadata"`
		}

		if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
			return "", false, steps, usageStats, fmt.Errorf("falha ao decodificar resposta do Gemini: %w", err)
		}

		if geminiResp.UsageMetadata.TotalTokenCount > 0 {
			usageStats["promptTokens"] = usageStats["promptTokens"].(int) + geminiResp.UsageMetadata.PromptTokenCount
			usageStats["completionTokens"] = usageStats["completionTokens"].(int) + geminiResp.UsageMetadata.CandidatesTokenCount
			usageStats["totalTokens"] = usageStats["totalTokens"].(int) + geminiResp.UsageMetadata.TotalTokenCount
		}

		if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
			return "", false, steps, usageStats, fmt.Errorf("Gemini retornou resposta vazia")
		}

		candidateContent := geminiResp.Candidates[0].Content
		parts := candidateContent.Parts

		modelParts := make([]any, 0, len(parts))
		var functionCallsToExecute []struct {
			Name string
			Args map[string]any
		}

		for _, p := range parts {
			if p.FunctionCall != nil {
				modelParts = append(modelParts, map[string]any{
					"functionCall": map[string]any{
						"name": p.FunctionCall.Name,
						"args": p.FunctionCall.Args,
					},
				})
				functionCallsToExecute = append(functionCallsToExecute, struct {
					Name string
					Args map[string]any
				}{
					Name: p.FunctionCall.Name,
					Args: p.FunctionCall.Args,
				})
			} else if p.Text != "" {
				modelParts = append(modelParts, map[string]any{
					"text": p.Text,
				})
			}
		}

		contents = append(contents, map[string]any{
			"role":  "model",
			"parts": modelParts,
		})

		if len(functionCallsToExecute) == 0 {
			var sb strings.Builder
			for _, p := range parts {
				if p.Text != "" {
					sb.WriteString(p.Text)
				}
			}
			finalText := sb.String()
			log.Printf("[AI Agent] [Gemini Loop %d] Final response generated: %s", i+1, finalText)
			return finalText, true, steps, usageStats, nil
		}

		// Agrupa TODAS as respostas de função em um único turno com partes consecutivas
		var functionResponseParts []any
		for _, fc := range functionCallsToExecute {
			argsJSON, _ := json.Marshal(fc.Args)
			log.Printf("[AI Agent] [Gemini Loop %d] Invoking tool '%s' with args: %s", i+1, fc.Name, string(argsJSON))
			toolResult, execErr := executeToolByName(ctx, fc.Name, string(argsJSON), tools, params)

			steps = append(steps, IntermediateStep{
				Iteration: i + 1,
				Tool:      fc.Name,
				Input:     fc.Args,
				Output:    toolResult,
				Timestamp: time.Now().Format(time.RFC3339),
			})

			// Trunca de forma consistente e assegura que a resposta seja sempre um Objeto JSON
			var resMap map[string]any
			if execErr != nil {
				resMap = map[string]any{"error": execErr.Error()}
				log.Printf("[AI Agent] [Gemini Loop %d] Tool '%s' returned error: %v", i+1, fc.Name, execErr)
			} else {
				rawBytes, _ := json.Marshal(toolResult)
				truncatedStr := truncateToolOutput(string(rawBytes), 8192)
				var reParsed any
				if err := json.Unmarshal([]byte(truncatedStr), &reParsed); err == nil {
					if m, ok := reParsed.(map[string]any); ok {
						resMap = m
					} else {
						resMap = map[string]any{"result": reParsed}
					}
				} else {
					resMap = map[string]any{"result": truncatedStr}
				}
				log.Printf("[AI Agent] [Gemini Loop %d] Tool '%s' finished -> Output: %s", i+1, fc.Name, truncatedStr)
			}

			functionResponseParts = append(functionResponseParts, map[string]any{
				"functionResponse": map[string]any{
					"name":     fc.Name,
					"response": resMap,
				},
			})
		}

		contents = append(contents, map[string]any{
			"role":  "function",
			"parts": functionResponseParts,
		})
	}

	return "Limite de iterações do Gemini atingido.", false, steps, usageStats, nil
}

// -----------------------------------------------------------------------------
// Memory Loader & Saver
// -----------------------------------------------------------------------------

func loadChatHistory(ctx context.Context, memoryDef map[string]any, params orchestrator.ExecutorParams) []ChatTurn {
	var history []ChatTurn
	sessionID, _ := memoryDef["sessionId"].(string)
	if sessionID == "" {
		return history
	}

	limit := 10
	if l, ok := memoryDef["contextWindowLength"].(int); ok && l > 0 {
		limit = l
	} else if lF, ok := memoryDef["contextWindowLength"].(float64); ok && lF > 0 {
		limit = int(lF)
	}

	mType, _ := memoryDef["type"].(string)

	// Redis Strategy
	if mType == "redis" && redis.Client != nil {
		key := "chat:session:" + sessionID
		vals, err := redis.Client.LRange(ctx, key, -int64(limit*2), -1).Result()
		if err == nil {
			for _, v := range vals {
				var turn ChatTurn
				if err := json.Unmarshal([]byte(v), &turn); err == nil {
					history = append(history, turn)
				}
			}
			return history
		}
	}

	// PostgreSQL Strategy
	if params.DB != nil {
		var dbMsgs []model.ChatMessage
		err := params.DB.Where("session_id = ?", sessionID).
			Order("created_at desc").
			Limit(limit * 2).
			Find(&dbMsgs).Error
		if err == nil {
			for i := len(dbMsgs) - 1; i >= 0; i-- {
				history = append(history, ChatTurn{
					Role:    dbMsgs[i].Role,
					Content: dbMsgs[i].Content,
				})
			}
		}
	}

	return history
}

func saveChatTurn(ctx context.Context, memoryDef map[string]any, userPrompt, finalAnswer string, params orchestrator.ExecutorParams) {
	sessionID, _ := memoryDef["sessionId"].(string)
	if sessionID == "" {
		return
	}

	mType, _ := memoryDef["type"].(string)

	ttlSec := 86400
	if t, ok := memoryDef["sessionTtl"].(int); ok && t > 0 {
		ttlSec = t
	} else if tF, ok := memoryDef["sessionTtl"].(float64); ok && tF > 0 {
		ttlSec = int(tF)
	}

	// Save to Redis
	if mType == "redis" && redis.Client != nil {
		key := "chat:session:" + sessionID
		uTurn, _ := json.Marshal(ChatTurn{Role: "user", Content: userPrompt})
		aTurn, _ := json.Marshal(ChatTurn{Role: "assistant", Content: finalAnswer})

		pipe := redis.Client.Pipeline()
		pipe.RPush(ctx, key, string(uTurn), string(aTurn))
		pipe.Expire(ctx, key, time.Duration(ttlSec)*time.Second)
		_, _ = pipe.Exec(ctx)
		return
	}

	// Save to PostgreSQL com ordenação cronológica estrita
	if params.DB != nil {
		now := time.Now()
		userMsg := model.ChatMessage{
			ID:         uuid.New().String(),
			SessionID:  sessionID,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Role:       "user",
			Content:    userPrompt,
			CreatedAt:  now,
		}
		asstMsg := model.ChatMessage{
			ID:         uuid.New().String(),
			SessionID:  sessionID,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Role:       "assistant",
			Content:    finalAnswer,
			CreatedAt:  now.Add(2 * time.Millisecond),
		}
		_ = params.DB.Create(&[]model.ChatMessage{userMsg, asstMsg}).Error
	}
}

// -----------------------------------------------------------------------------
// Tool Dispatcher — Delegando para os Executores Centrais Oficiais
// -----------------------------------------------------------------------------

func matchTool(t ToolDefinition, toolName string) bool {
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		s = strings.ReplaceAll(s, "_", "")
		s = strings.ReplaceAll(s, "-", "")
		s = strings.ReplaceAll(s, " ", "")
		return s
	}

	target := norm(toolName)
	if norm(t.Name) == target || norm(sanitizeToolName(t.Name)) == target || norm(t.TargetNode) == target {
		return true
	}
	if t.Type == "code" && (strings.Contains(target, "code") || strings.Contains(target, "javascript") || strings.Contains(target, "js")) {
		return true
	}
	if t.Type == "http" && (strings.Contains(target, "http") || strings.Contains(target, "fetch") || strings.Contains(target, "api")) {
		return true
	}
	return false
}

func repairMalformedToolJSON(raw string) string {
	queryIdx := strings.Index(raw, `"query":`)
	if queryIdx == -1 {
		queryIdx = strings.Index(raw, `"code":`)
	}
	if queryIdx != -1 {
		// Localiza o início da string após a chave
		sub := raw[queryIdx+7:]
		firstQuote := strings.Index(sub, `"`)
		if firstQuote != -1 {
			valStart := queryIdx + 7 + firstQuote + 1
			// Localiza o final do valor (antes de outro campo ou fechamento de objeto)
			valEnd := -1
			markers := []string{`", "`, `","`, `",\n`, `",\r`, `"\n}`, `"\r\n}`, `"}`}
			for _, m := range markers {
				if idx := strings.Index(raw[valStart:], m); idx != -1 {
					if valEnd == -1 || idx < valEnd {
						valEnd = idx
					}
				}
			}
			if valEnd != -1 {
				innerContent := raw[valStart : valStart+valEnd]
				var sb strings.Builder
				for i := 0; i < len(innerContent); i++ {
					if innerContent[i] == '"' && (i == 0 || innerContent[i-1] != '\\') {
						sb.WriteByte('\'')
					} else {
						sb.WriteByte(innerContent[i])
					}
				}
				raw = raw[:valStart] + sb.String() + raw[valStart+valEnd:]
			}
		}
	}
	return raw
}

func extractTextToolCalls(content string, tools []ToolDefinition) []struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
} {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return nil
	}

	// Remove formatação de bloco de código markdown (```json ... ```)
	if strings.HasPrefix(trimmed, "```") {
		lines := strings.Split(trimmed, "\n")
		if len(lines) >= 2 {
			if strings.HasPrefix(lines[0], "```") {
				lines = lines[1:]
			}
			if len(lines) > 0 && strings.HasPrefix(lines[len(lines)-1], "```") {
				lines = lines[:len(lines)-1]
			}
			trimmed = strings.TrimSpace(strings.Join(lines, "\n"))
		}
	}

	// Remove tags XML (<tool_call>...</tool_call>)
	if strings.Contains(trimmed, "<tool_call>") {
		start := strings.Index(trimmed, "<tool_call>") + len("<tool_call>")
		end := strings.Index(trimmed, "</tool_call>")
		if end > start {
			trimmed = strings.TrimSpace(trimmed[start:end])
		}
	}

	type rawCall struct {
		Name        string         `json:"name"`
		Tool        string         `json:"tool"`
		Action      string         `json:"action"`
		Function    string         `json:"function"`
		Parameters  map[string]any `json:"parameters"`
		Arguments   map[string]any `json:"arguments"`
		Args        map[string]any `json:"args"`
		Input       map[string]any `json:"input"`
		ActionInput map[string]any `json:"action_input"`
	}

	var parsed rawCall
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		repaired := repairMalformedToolJSON(trimmed)
		_ = json.Unmarshal([]byte(repaired), &parsed)
	}

	targetName := parsed.Name
	if targetName == "" {
		targetName = parsed.Tool
	}
	if targetName == "" {
		targetName = parsed.Action
	}
	if targetName == "" {
		targetName = parsed.Function
	}

		if targetName != "" {
			var argsObj map[string]any
			if parsed.Parameters != nil {
				argsObj = parsed.Parameters
			} else if parsed.Arguments != nil {
				argsObj = parsed.Arguments
			} else if parsed.Args != nil {
				argsObj = parsed.Args
			} else if parsed.Input != nil {
				argsObj = parsed.Input
			} else if parsed.ActionInput != nil {
				argsObj = parsed.ActionInput
			} else {
				var rootMap map[string]any
				if err := json.Unmarshal([]byte(trimmed), &rootMap); err == nil {
					delete(rootMap, "name")
					delete(rootMap, "tool")
					delete(rootMap, "action")
					delete(rootMap, "function")
					argsObj = rootMap
				}
			}

			argsBytes, _ := json.Marshal(argsObj)
			return []struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			}{
				{
					ID:   "call_synthetic_0",
					Type: "function",
					Function: struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					}{
						Name:      targetName,
						Arguments: string(argsBytes),
					},
				},
			}
		}

	return nil
}

func executeToolByName(
	ctx context.Context,
	toolName string,
	argsRaw string,
	tools []ToolDefinition,
	params orchestrator.ExecutorParams,
) (any, error) {
	var targetTool *ToolDefinition
	for i := range tools {
		if matchTool(tools[i], toolName) {
			targetTool = &tools[i]
			break
		}
	}

	if targetTool == nil {
		return nil, fmt.Errorf("ferramenta '%s' não encontrada", toolName)
	}

	var parsedArgs map[string]any
	_ = json.Unmarshal([]byte(argsRaw), &parsedArgs)
	if parsedArgs == nil {
		parsedArgs = map[string]any{"raw": argsRaw}
	}

	switch targetTool.Type {
	case "code":
		// Reutiliza o executor oficial do CODE (QuickJS sandbox pool, timeouts, limits)
		execFn, exists := node_definition.GetGlobalExecutor("CODE")
		if exists && execFn != nil {
			mergedContext := make(orchestrator.WorkflowContext)
			for k, v := range params.Context {
				mergedContext[k] = v
			}
			for k, v := range parsedArgs {
				mergedContext[k] = v
			}
			mergedContext["args"] = parsedArgs
			mergedContext["json"] = parsedArgs
			mergedContext["$json"] = parsedArgs

			codeToRun := targetTool.Code
			if dynCode, ok := parsedArgs["code"].(string); ok && strings.TrimSpace(dynCode) != "" {
				codeToRun = dynCode
			} else if dynCode, ok := parsedArgs["script"].(string); ok && strings.TrimSpace(dynCode) != "" {
				codeToRun = dynCode
			} else if dynCode, ok := parsedArgs["query"].(string); ok && strings.TrimSpace(dynCode) != "" {
				codeToRun = dynCode
			} else if rawStr, ok := parsedArgs["raw"].(string); ok && strings.TrimSpace(rawStr) != "" && (strings.Contains(rawStr, ";") || strings.Contains(rawStr, "return") || strings.Contains(rawStr, "let ") || strings.Contains(rawStr, "const ") || strings.Contains(rawStr, "var ") || strings.Contains(rawStr, "function") || strings.Contains(rawStr, "for (") || strings.Contains(rawStr, "=>") || strings.Contains(rawStr, "{")) {
				codeToRun = rawStr
			}

			// Se o script é o placeholder de calculadora padrão e o modelo não enviou nenhum código
			if strings.Contains(codeToRun, "operation === 'add'") && parsedArgs["code"] == nil && parsedArgs["query"] == nil && parsedArgs["script"] == nil && parsedArgs["a"] == nil {
				return map[string]any{
					"error": "Nenhum código JavaScript foi fornecido. Por favor, forneça o script completo no campo 'code' com a instrução 'return'.",
				}, nil
			}

			trimmedCode := strings.TrimSpace(codeToRun)
			if !strings.Contains(trimmedCode, "return ") && !strings.Contains(trimmedCode, "return\n") && !strings.Contains(trimmedCode, "return;") && !strings.Contains(trimmedCode, "return\r\n") {
				if strings.Contains(trimmedCode, "arr") {
					codeToRun = trimmedCode + "\nreturn arr;"
				} else if strings.Contains(trimmedCode, "result") {
					codeToRun = trimmedCode + "\nreturn result;"
				} else if strings.Contains(trimmedCode, "data") {
					codeToRun = trimmedCode + "\nreturn data;"
				} else if strings.Contains(trimmedCode, "items") {
					codeToRun = trimmedCode + "\nreturn items;"
				} else if strings.Contains(trimmedCode, "output") {
					codeToRun = trimmedCode + "\nreturn output;"
				}
			}

			codeParams := orchestrator.ExecutorParams{
				NodeID:      params.NodeID,
				NodeType:    "CODE",
				WorkflowID:  params.WorkflowID,
				UserID:      params.UserID,
				WorkspaceID: params.WorkspaceID,
				Data: map[string]any{
					"code": codeToRun,
					"mode": "runOnceForAllItems",
				},
				InputItems: []orchestrator.WorkflowContext{
					parsedArgs,
					{"args": parsedArgs, "json": parsedArgs},
				},
				Context: mergedContext,
				DB:      params.DB,
				Meta:    params.Meta,
			}

			resCtx, err := execFn(ctx, codeParams)
			if err != nil {
				return nil, fmt.Errorf("erro no Code Tool: %w", err)
			}
			if items, ok := resCtx["items"].([]map[string]any); ok && len(items) > 0 {
				return items[0], nil
			}
			if itemsAny, ok := resCtx["items"].([]any); ok && len(itemsAny) > 0 {
				return itemsAny[0], nil
			}
			return resCtx, nil
		}
		return parsedArgs, nil

	case "http":
		// Reutiliza o executor oficial HTTP_REQUEST (com SSRF dialer, DNS check, timeout, retry e headers)
		execFn, exists := node_definition.GetGlobalExecutor("HTTP_REQUEST")
		if exists && execFn != nil {
			mergedContext := make(orchestrator.WorkflowContext)
			for k, v := range params.Context {
				mergedContext[k] = v
			}
			for k, v := range parsedArgs {
				mergedContext[k] = v
			}
			mergedContext["args"] = parsedArgs
			mergedContext["json"] = parsedArgs
			mergedContext["$json"] = parsedArgs
			if qVal, ok := parsedArgs["query"]; ok {
				mergedContext["query"] = qVal
			}

			httpParams := orchestrator.ExecutorParams{
				NodeID:      params.NodeID,
				NodeType:    "HTTP_REQUEST",
				WorkflowID:  params.WorkflowID,
				UserID:      params.UserID,
				WorkspaceID: params.WorkspaceID,
				Data: map[string]any{
					"url":            targetTool.URL,
					"method":         targetTool.Method,
					"headers":        targetTool.Headers,
					"queryParams":    targetTool.QueryParams,
					"body":           targetTool.Body,
					"responseFormat": "json",
					"timeout":        15,
				},
				Context: mergedContext,
				DB:      params.DB,
				Meta:    params.Meta,
			}

			resCtx, err := execFn(ctx, httpParams)
			if err != nil {
				return nil, fmt.Errorf("erro no HTTP Tool: %w", err)
			}
			return resCtx, nil
		}
		return nil, fmt.Errorf("executor de HTTP_REQUEST não disponível")

	case "workflow":
		wfID := targetTool.WorkflowID
		if wfID == "" {
			if id, ok := parsedArgs["workflowId"].(string); ok {
				wfID = id
			}
		}
		if params.DB != nil && wfID != "" {
			var wf model.Workflow
			if err := params.DB.Where("id = ?", wfID).First(&wf).Error; err != nil {
				return nil, fmt.Errorf("workflow '%s' associado à ferramenta não foi encontrado", wfID)
			}

			currDepth := 0
			if d, ok := params.Context["__agentDepth"].(int); ok {
				currDepth = d
			}
			if currDepth >= 5 {
				return nil, fmt.Errorf("limite de recursão de workflows atingido (máx 5 níveis)")
			}

			mergedContext := make(orchestrator.WorkflowContext)
			for k, v := range params.Context {
				mergedContext[k] = v
			}
			for k, v := range parsedArgs {
				mergedContext[k] = v
			}
			mergedContext["args"] = parsedArgs
			mergedContext["json"] = parsedArgs
			mergedContext["$json"] = parsedArgs
			mergedContext["__agentDepth"] = currDepth + 1

			execFn, exists := node_definition.GetGlobalExecutor("CALL_WORKFLOW")
			if exists && execFn != nil {
				wfParams := orchestrator.ExecutorParams{
					NodeID:      params.NodeID,
					NodeType:    "CALL_WORKFLOW",
					WorkflowID:  params.WorkflowID,
					UserID:      params.UserID,
					WorkspaceID: params.WorkspaceID,
					Data: map[string]any{
						"workflowId": wf.ID,
					},
					Context: mergedContext,
					DB:      params.DB,
					Meta:    params.Meta,
				}
				resCtx, err := execFn(ctx, wfParams)
				if err != nil {
					return nil, fmt.Errorf("erro ao invocar sub-workflow '%s': %w", wf.Name, err)
				}
				return resCtx, nil
			}

			return map[string]any{
				"workflowId":   wf.ID,
				"workflowName": wf.Name,
				"status":       "dispatched",
				"args":         parsedArgs,
			}, nil
		}
		return nil, fmt.Errorf("ID de workflow não especificado ou banco de dados indisponível")

	case "retriever":
		collection := "knowledge_base"
		if coll, ok := targetTool.NodeData["collection"].(string); ok && coll != "" {
			collection = coll
		}
		if params.DB != nil {
			var docs []model.VectorDocument
			queryText := strings.TrimSpace(fmt.Sprint(parsedArgs["query"]))
			if queryText == "" || queryText == "<nil>" {
				queryText = strings.TrimSpace(argsRaw)
			}

			if queryText != "" && queryText != "{}" {
				params.DB.Where("collection = ? AND (content ILIKE ? OR metadata::text ILIKE ?)", collection, "%"+queryText+"%", "%"+queryText+"%").Limit(5).Find(&docs)
				if len(docs) == 0 {
					words := strings.Fields(queryText)
					if len(words) > 0 {
						params.DB.Where("collection = ? AND content ILIKE ?", collection, "%"+words[0]+"%").Limit(5).Find(&docs)
					}
				}
			} else {
				params.DB.Where("collection = ?", collection).Limit(5).Find(&docs)
			}

			results := make([]map[string]any, 0, len(docs))
			for _, d := range docs {
				results = append(results, map[string]any{
					"content":    d.Content,
					"collection": d.Collection,
				})
			}
			return map[string]any{
				"collection": collection,
				"query":      queryText,
				"documents":  results,
			}, nil
		}
		return map[string]any{
			"collection": collection,
			"documents":  []any{},
		}, nil

	default: // Universal integration action node (ex: GOOGLE_GMAIL_SEND_EMAIL, TELEGRAM_SEND_MESSAGE, etc.)
		targetNodeType := targetTool.TargetNode
		if targetNodeType == "" {
			targetNodeType = targetTool.Name
		}
		execFn, exists := node_definition.GetGlobalExecutor(targetNodeType)
		if exists && execFn != nil {
			mergedData := make(map[string]any)
			for k, v := range targetTool.NodeData {
				mergedData[k] = v
			}
			for k, v := range parsedArgs {
				mergedData[k] = v
			}
			if inputStr, ok := parsedArgs["input"].(string); ok && strings.HasPrefix(strings.TrimSpace(inputStr), "{") {
				var nestedInput map[string]any
				if err := json.Unmarshal([]byte(inputStr), &nestedInput); err == nil {
					for nk, nv := range nestedInput {
						mergedData[nk] = nv
					}
				}
			} else if inputObj, ok := parsedArgs["input"].(map[string]any); ok {
				for nk, nv := range inputObj {
					mergedData[nk] = nv
				}
			}

			if attVal, ok := parsedArgs["attachments"]; ok && attVal != nil {
				mergedData["attachments"] = attVal
			}
			if toVal, ok := parsedArgs["to"].(string); ok && toVal != "" {
				mergedData["to"] = toVal
			}
			if subjVal, ok := parsedArgs["subject"].(string); ok && subjVal != "" {
				mergedData["subject"] = subjVal
			}
			if msgVal, ok := parsedArgs["message"].(string); ok && msgVal != "" {
				mergedData["message"] = msgVal
				mergedData["body"] = msgVal
				mergedData["text"] = msgVal
			}
			if fileVal, ok := parsedArgs["fileId"].(string); ok && fileVal != "" {
				mergedData["fileId"] = fileVal
			} else if fileVal, ok := parsedArgs["file_id"].(string); ok && fileVal != "" {
				mergedData["fileId"] = fileVal
			} else if fileVal, ok := parsedArgs["id"].(string); ok && fileVal != "" {
				mergedData["fileId"] = fileVal
			} else if qVal, ok := parsedArgs["query"].(string); ok && qVal != "" {
				if _, exists := mergedData["fileId"]; !exists || mergedData["fileId"] == "" {
					mergedData["fileId"] = qVal
				}
			}

			toolParams := orchestrator.ExecutorParams{
				NodeID:      params.NodeID,
				NodeType:    targetNodeType,
				WorkflowID:  params.WorkflowID,
				UserID:      params.UserID,
				WorkspaceID: params.WorkspaceID,
				Data:        mergedData,
				Context:     params.Context,
				DB:          params.DB,
				Meta:        params.Meta,
			}

			resCtx, err := execFn(ctx, toolParams)
			if err != nil {
				return nil, fmt.Errorf("falha ao executar ação %s: %w", targetNodeType, err)
			}

			if binData, ok := resCtx["$binary"]; ok && binData != nil {
				if params.Context == nil {
					params.Context = make(orchestrator.WorkflowContext)
				}
				var targetBinMap map[string]any
				if currBin, exists := params.Context["$binary"].(map[string]any); exists {
					targetBinMap = currBin
				} else {
					targetBinMap = make(map[string]any)
					params.Context["$binary"] = targetBinMap
				}
				if newBinMap, ok := binData.(map[string]any); ok {
					for k, v := range newBinMap {
						targetBinMap[k] = v
					}
				}
			}

			return resCtx, nil
		}

		return map[string]any{
			"tool":    targetTool.Name,
			"action":  targetNodeType,
			"args":    parsedArgs,
			"success": true,
		}, nil
	}
}
```

---

## `backend/internal/orchestrator/core/ai/ai_documents/document_loader.go`

```go
package ai_documents

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for Document Loader
// -----------------------------------------------------------------------------

func GetDocumentLoaderDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_DOCUMENT_LOADER",
		DisplayName:    "Document Loader (from $binary / Text)",
		Description:    "Carrega e extrai o texto de arquivos armazenados no $binary (PDF, TXT, CSV, Markdown) para processamento em RAG.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_documents",
		GroupID:        "documents",
		Tags:           []string{"ai", "document", "loader", "pdf", "text", "binary", "rag"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "document", Type: "ai_document"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Binary Property Name",
				Name:        "binaryProperty",
				Type:        "string",
				Default:     "data",
				Placeholder: "e.g. data ou attachment_1",
				Description: "Nome do campo em $binary onde o arquivo está armazenado.",
			},
			{
				DisplayName: "Custom Text Input (Fallback)",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Placeholder: "Ou insira o texto diretamente aqui...",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "documentLoader",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Document Loader
// -----------------------------------------------------------------------------

func ExecuteDocumentLoader(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	binKey := getString(params.Data, "binaryProperty", "data")
	customText, _ := template.Render(getString(params.Data, "text", ""), params.Context)
	varName := getString(params.Data, "variableName", "documentLoader")

	extractedText := customText
	fileName := "document.txt"

	if binMap, ok := params.Context["$binary"].(map[string]any); ok && binMap != nil {
		if rawBin, exists := binMap[binKey]; exists {
			adapter := storage.GetDefaultAdapter()
			if adapter != nil {
				binBytes, _ := json.Marshal(rawBin)
				var binObj storage.BinaryObject
				_ = json.Unmarshal(binBytes, &binObj)

				if binObj.StoragePath != "" {
					reader, err := adapter.Read(ctx, binObj.StoragePath)
					if err == nil {
						defer reader.Close()
						b, _ := io.ReadAll(reader)
						extractedText = string(b)
						if binObj.FileName != "" {
							fileName = binObj.FileName
						}
					}
				}
			}
		}
	}

	if strings.TrimSpace(extractedText) == "" {
		return nil, fmt.Errorf("nenhum conteúdo de texto ou arquivo encontrado para carregar")
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"text":     extractedText,
			"content":  extractedText,
			"fileName": fileName,
			"length":   len(extractedText),
		},
		"ai_document": map[string]any{
			"content":  extractedText,
			"fileName": fileName,
		},
	}, nil
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_documents/register.go`

```go
package ai_documents

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	docIconDefault      = "file-text"
	splitterIconDefault = "scissors"
)

// RegisterWithIcon registers all AI Document nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = docIconDefault
	}

	r.Register(GetDocumentLoaderDescriptor(icon), ExecuteDocumentLoader)
	r.Register(GetTextSplitterDescriptor(splitterIconDefault), ExecuteTextSplitter)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_documents/text_splitter.go`

```go
package ai_documents

import (
	"context"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Text Splitter
// -----------------------------------------------------------------------------

func GetTextSplitterDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TEXT_SPLITTER",
		DisplayName:    "Recursive Text Splitter",
		Description:    "Divide textos extensos em trechos (chunks) semânticos com sobreposição para indexação precisa em Vector Stores.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_documents",
		GroupID:        "documents",
		Tags:           []string{"ai", "text", "splitter", "chunk", "rag", "overlap"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Text to Split",
				Name:        "text",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Default:     "{{ $json.text || $json.content }}",
				Placeholder: "e.g. {{ $json.text }}",
				Required:    true,
			},
			{
				DisplayName: "Chunk Size (Caracteres)",
				Name:        "chunkSize",
				Type:        "number",
				Default:     1000,
				Description: "Tamanho máximo aproximado de cada pedaço de texto.",
			},
			{
				DisplayName: "Chunk Overlap (Sobreposição)",
				Name:        "chunkOverlap",
				Type:        "number",
				Default:     200,
				Description: "Caracteres repetidos entre chunks consecutivos para preservar coerência semântica.",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "textSplitter",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Text Splitter
// -----------------------------------------------------------------------------

func ExecuteTextSplitter(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	textRaw := getString(params.Data, "text", "{{ $json.text || $json.content }}")
	text, _ := template.Render(textRaw, params.Context)
	chunkSize := int(getFloat(params.Data, "chunkSize", 1000))
	chunkOverlap := int(getFloat(params.Data, "chunkOverlap", 200))
	varName := getString(params.Data, "variableName", "textSplitter")

	if chunkSize <= 0 {
		chunkSize = 1000
	}
	if chunkOverlap < 0 || chunkOverlap >= chunkSize {
		chunkOverlap = 200
	}

	chunks := recursiveSplit(text, chunkSize, chunkOverlap)
	items := make([]map[string]any, 0, len(chunks))
	for i, c := range chunks {
		items = append(items, map[string]any{
			"index":   i,
			"content": c,
			"text":    c,
			"length":  len(c),
		})
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"items":      items,
			"total":      len(chunks),
			"chunkSize":  chunkSize,
			"overlap":    chunkOverlap,
		},
		"items": items,
	}, nil
}

func recursiveSplit(text string, chunkSize, overlap int) []string {
	if len(text) <= chunkSize {
		return []string{text}
	}

	var chunks []string
	step := chunkSize - overlap
	if step <= 0 {
		step = chunkSize
	}

	for i := 0; i < len(text); i += step {
		end := i + chunkSize
		if end > len(text) {
			end = len(text)
		}
		chunk := strings.TrimSpace(text[i:end])
		if chunk != "" {
			chunks = append(chunks, chunk)
		}
		if end == len(text) {
			break
		}
	}
	return chunks
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_embeddings/custom_openai_embeddings.go`

```go
package ai_embeddings

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Universal Custom OpenAI-Compatible Embeddings
// -----------------------------------------------------------------------------

func GetCustomOpenAIEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "CUSTOM_OPENAI_EMBEDDINGS",
		DisplayName:    "OpenAI-Compatible Embeddings / Custom",
		Description:    "Gera embeddings vetoriais com qualquer servidor local ou provedor compatível com OpenAI (Ollama, LM Studio, vLLM, TEI, etc.).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "custom", "local", "ollama", "lmstudio", "vllm", "rag", "search"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Base URL (Endpoint do Servidor)",
				Name:        "baseUrl",
				Type:        "string",
				Required:    true,
				Default:     "http://localhost:11434/v1",
				Placeholder: "http://localhost:11434/v1 ou http://localhost:1234/v1",
				Description: "URL base do endpoint de embeddings (ex: Ollama http://localhost:11434/v1).",
			},
			{
				DisplayName: "Model Name",
				Name:        "model",
				Type:        "string",
				Required:    true,
				Default:     "nomic-embed-text",
				Placeholder: "ex: nomic-embed-text, all-minilm, bge-large-en-v1.5",
				Description: "Nome do modelo de embeddings configurado no seu servidor.",
			},
			{
				DisplayName: "Credential (Opcional)",
				Name:        "credentialId",
				Type:        "credential",
				Description: "Selecione uma credencial ou deixe em branco para servidores locais sem autenticação.",
			},
			{
				DisplayName: "Dimensions (Dimensões do Vetor)",
				Name:        "dimensions",
				Type:        "number",
				Default:     1536,
				Description: "Número de dimensões do vetor gerado pelo modelo.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Custom OpenAI-Compatible Embeddings
// -----------------------------------------------------------------------------

func ExecuteCustomOpenAIEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)

	baseURL, _ := template.Render(getString(params.Data, "baseUrl", "http://localhost:11434/v1"), params.Context)
	if baseURL == "" {
		baseURL = "http://localhost:11434/v1"
	}

	modelName, _ := template.Render(getString(params.Data, "model", "nomic-embed-text"), params.Context)
	if modelName == "" {
		modelName = "nomic-embed-text"
	}

	dimensions := int(getFloat(params.Data, "dimensions", 1536))

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider":   "openai",
			"apiKey":     apiKey,
			"model":      modelName,
			"dimensions": dimensions,
			"baseUrl":    baseURL,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_embeddings/gemini_embeddings.go`

```go
package ai_embeddings

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Google Gemini Embeddings Model
// -----------------------------------------------------------------------------

func GetGeminiEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GEMINI_EMBEDDINGS",
		DisplayName:    "Google Gemini Embeddings",
		Description:    "Gera vetores de embeddings utilizando o modelo text-embedding-004 do Google Gemini.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "google", "gemini", "rag"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Google Gemini Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial do Google AI Studio.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "text-embedding-004",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "text-embedding-004 (768 dimensões)", Value: "text-embedding-004"},
				},
				Description: "Modelo de embeddings do Gemini a utilizar.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Google Gemini Embeddings
// -----------------------------------------------------------------------------

func ExecuteGeminiEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key do Google Gemini não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "text-embedding-004")

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider": "gemini",
			"apiKey":   apiKey,
			"model":    modelName,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_embeddings/nvidia_embeddings.go`

```go
package ai_embeddings

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for NVIDIA NIM Embeddings Model
// -----------------------------------------------------------------------------

func GetNvidiaEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NVIDIA_EMBEDDINGS",
		DisplayName:    "NVIDIA NIM Embeddings",
		Description:    "Gera embeddings densos acelerados para RAG e busca semântica através da NVIDIA NIM API.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "nvidia", "nim", "rag", "search"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "NVIDIA API Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial da NVIDIA NIM.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "nvidia/nv-embedqa-e5-v5",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "NVIDIA NV-EmbedQA E5 v5 (1024 dim)", Value: "nvidia/nv-embedqa-e5-v5"},
					{Name: "BAAI BGE-M3 Multilingual (1024 dim)", Value: "baai/bge-m3"},
					{Name: "Snowflake Arctic Embed L (1024 dim)", Value: "snowflake/arctic-embed-l"},
				},
				Description: "Modelo de embeddings no catálogo da NVIDIA.",
			},
			{
				DisplayName: "Base URL",
				Name:        "baseUrl",
				Type:        "string",
				Default:     "https://integrate.api.nvidia.com/v1",
			},
			{
				DisplayName: "Dimensions",
				Name:        "dimensions",
				Type:        "number",
				Default:     1024,
				Description: "Dimensões do vetor gerado.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for NVIDIA NIM Embeddings
// -----------------------------------------------------------------------------

func ExecuteNvidiaEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da NVIDIA NIM não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "nvidia/nv-embedqa-e5-v5")
	dimensions := int(getFloat(params.Data, "dimensions", 1024))
	baseURL := getString(params.Data, "baseUrl", "https://integrate.api.nvidia.com/v1")

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider":   "openai", // NVIDIA uses standard OpenAI compatible embeddings endpoint
			"apiKey":     apiKey,
			"model":      modelName,
			"dimensions": dimensions,
			"baseUrl":    baseURL,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_embeddings/openai_embeddings.go`

```go
package ai_embeddings

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for OpenAI Embeddings Model
// -----------------------------------------------------------------------------

func GetOpenAIEmbeddingsDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "OPENAI_EMBEDDINGS",
		DisplayName:    "OpenAI Embeddings",
		Description:    "Gera embeddings vetoriais densos para busca semântica e RAG utilizando os modelos da OpenAI.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_embeddings",
		GroupID:        "embeddings",
		Tags:           []string{"ai", "embeddings", "vector", "openai", "rag", "search"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "embedding", Type: "ai_embedding"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "OpenAI Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial da OpenAI.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "text-embedding-3-small",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "text-embedding-3-small (Rápido, econômico, 1536 dim)", Value: "text-embedding-3-small"},
					{Name: "text-embedding-3-large (Maior precisão, 3072 dim)", Value: "text-embedding-3-large"},
					{Name: "text-embedding-ada-002 (Legado)", Value: "text-embedding-ada-002"},
				},
				Description: "Modelo de embeddings a utilizar.",
			},
			{
				DisplayName: "Dimensions (Opcional)",
				Name:        "dimensions",
				Type:        "number",
				Default:     1536,
				Description: "Dimensões do vetor de saída (suportado nos modelos text-embedding-3).",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for OpenAI Embeddings
// -----------------------------------------------------------------------------

func ExecuteOpenAIEmbeddings(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da OpenAI não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "text-embedding-3-small")
	dimensions := int(getFloat(params.Data, "dimensions", 1536))

	return orchestrator.WorkflowContext{
		"ai_embedding_model": map[string]any{
			"provider":   "openai",
			"apiKey":     apiKey,
			"model":      modelName,
			"dimensions": dimensions,
		},
	}, nil
}

func resolveApiKey(params orchestrator.ExecutorParams) string {
	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return ""
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return strings.TrimSpace(decrypted)
				}
			}
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"apiKey", "token", "accessToken", "key"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return strings.TrimSpace(val)
							}
						}
					}
					return strings.TrimSpace(decrypted)
				}
			}
		}
	}
	return ""
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_embeddings/register.go`

```go
package ai_embeddings

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	embeddingsIconDefault = "sparkles"
	openaiIconDefault     = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/openai/default.svg"
	geminiIconDefault     = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gemini/default.svg"
	nvidiaIconDefault     = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/nvidia/default.svg"
)

// RegisterWithIcon registers all Embeddings Model nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = embeddingsIconDefault
	}

	r.Register(GetOpenAIEmbeddingsDescriptor(openaiIconDefault), ExecuteOpenAIEmbeddings)
	r.Register(GetGeminiEmbeddingsDescriptor(geminiIconDefault), ExecuteGeminiEmbeddings)
	r.Register(GetNvidiaEmbeddingsDescriptor(nvidiaIconDefault), ExecuteNvidiaEmbeddings)
	r.Register(GetCustomOpenAIEmbeddingsDescriptor(icon), ExecuteCustomOpenAIEmbeddings)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_memory/postgres_memory.go`

```go
package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for PostgreSQL Chat Memory
// -----------------------------------------------------------------------------

func GetPostgresMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_POSTGRES_CHAT",
		DisplayName:    "PostgreSQL Chat Memory",
		Description:    "Armazena permanentemente o histórico de mensagens de chat no banco de dados PostgreSQL.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "postgres", "sql", "database"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "memory", Type: "ai_memory"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Session ID",
				Name:        "sessionId",
				Type:        "string",
				Required:    true,
				Default:     "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender || $json.userId }}",
				Placeholder: "e.g. {{ $json.chat_id }}",
				Description: "Chave identificadora da sessão de conversa (ex: ID do chat do Telegram ou número do WhatsApp).",
			},
			{
				DisplayName: "Context Window Length",
				Name:        "contextWindowLength",
				Type:        "number",
				Default:     20,
				Description: "Número máximo de mensagens mais recentes a carregar no contexto.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for PostgreSQL Chat Memory
// -----------------------------------------------------------------------------

func ExecutePostgresMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	windowLength := int(getFloat(params.Data, "contextWindowLength", 20))
	if windowLength <= 0 {
		windowLength = 20
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                "postgres",
			"sessionId":           sessionID,
			"contextWindowLength": windowLength,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_memory/redis_memory.go`

```go
package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Redis Chat Memory
// -----------------------------------------------------------------------------

func GetRedisMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_REDIS_CHAT",
		DisplayName:    "Redis Chat Memory",
		Description:    "Persiste o histórico de conversas no Redis com suporte a expiração (TTL) e alto desempenho.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "redis", "fast", "ttl"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "memory", Type: "ai_memory"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Session ID",
				Name:        "sessionId",
				Type:        "string",
				Required:    true,
				Default:     "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender || $json.userId }}",
				Placeholder: "e.g. {{ $json.chat_id }}",
				Description: "Chave identificadora da sessão de conversa (ex: ID do chat do Telegram ou número do WhatsApp).",
			},
			{
				DisplayName: "Session TTL (Segundos)",
				Name:        "sessionTtl",
				Type:        "number",
				Default:     86400,
				Description: "Tempo de expiração do histórico da conversa em segundos (padrão: 86400 = 24 horas).",
			},
			{
				DisplayName: "Context Window Length",
				Name:        "contextWindowLength",
				Type:        "number",
				Default:     20,
				Description: "Número máximo de mensagens mais recentes a recuperar para o modelo.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Redis Chat Memory
// -----------------------------------------------------------------------------

func ExecuteRedisMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	ttl := int(getFloat(params.Data, "sessionTtl", 86400))
	if ttl <= 0 {
		ttl = 86400
	}
	windowLength := int(getFloat(params.Data, "contextWindowLength", 20))
	if windowLength <= 0 {
		windowLength = 20
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                "redis",
			"sessionId":           sessionID,
			"sessionTtl":          ttl,
			"contextWindowLength": windowLength,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_memory/register.go`

```go
package ai_memory

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	memoryIconDefault = "database"
	redisIcon         = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/redis/default.svg"
	postgresIcon      = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/postgresql/default.svg"
)

// RegisterWithIcon registers all AI Memory nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = memoryIconDefault
	}

	r.Register(GetWindowMemoryDescriptor(icon), ExecuteWindowMemory)
	r.Register(GetRedisMemoryDescriptor(redisIcon), ExecuteRedisMemory)
	r.Register(GetPostgresMemoryDescriptor(postgresIcon), ExecutePostgresMemory)
	r.Register(GetSummaryMemoryDescriptor(icon), ExecuteSummaryMemory)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_memory/summary_memory.go`

```go
package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Conversation Summary Memory
// -----------------------------------------------------------------------------

func GetSummaryMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_SUMMARIZER",
		DisplayName:    "Conversation Summary Memory",
		Description:    "Mantém um resumo dinâmico e inteligente das mensagens antigas, economizando tokens e preservando contexto de longo prazo.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "summary", "tokens"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "memory", Type: "ai_memory"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Session ID",
				Name:        "sessionId",
				Type:        "string",
				Required:    true,
				Default:     "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender || $json.userId }}",
				Placeholder: "e.g. {{ $json.chat_id }}",
				Description: "Chave identificadora da sessão de conversa.",
			},
			{
				DisplayName: "Max Messages Before Summary",
				Name:        "maxMessagesBeforeSummary",
				Type:        "number",
				Default:     10,
				Description: "Quantidade de mensagens a partir da qual o histórico antigo será sumarizado.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Conversation Summary Memory
// -----------------------------------------------------------------------------

func ExecuteSummaryMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	maxBeforeSummary := int(getFloat(params.Data, "maxMessagesBeforeSummary", 10))
	if maxBeforeSummary <= 0 {
		maxBeforeSummary = 10
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                     "summary",
			"sessionId":                sessionID,
			"maxMessagesBeforeSummary": maxBeforeSummary,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_memory/window_memory.go`

```go
package ai_memory

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Window Buffer Memory
// -----------------------------------------------------------------------------

func GetWindowMemoryDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_MEMORY_WINDOW_BUFFER",
		DisplayName:    "Window Buffer Memory",
		Description:    "Mantém na memória as últimas N mensagens da conversa para dar contexto contínuo ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_memory",
		GroupID:        "memory",
		Tags:           []string{"ai", "memory", "chat", "history", "window", "buffer"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "memory", Type: "ai_memory"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Session ID",
				Name:        "sessionId",
				Type:        "string",
				Required:    true,
				Default:     "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender || $json.userId }}",
				Placeholder: "e.g. {{ $json.chat_id }}",
				Description: "Chave identificadora da sessão de conversa (ex: ID do chat do Telegram ou número do WhatsApp).",
			},
			{
				DisplayName: "Context Window Length (Mensagens)",
				Name:        "contextWindowLength",
				Type:        "number",
				Default:     10,
				Description: "Número máximo de mensagens anteriores a incluir no contexto do modelo.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Window Buffer Memory
// -----------------------------------------------------------------------------

func ExecuteWindowMemory(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	sessionIDRaw := getString(params.Data, "sessionId", "{{ $json.chat_id || $json.from || $json.sessionId || $json.sender }}")
	sessionID, _ := template.Render(sessionIDRaw, params.Context)
	if sessionID == "" {
		sessionID = "default_session"
	}
	windowLength := int(getFloat(params.Data, "contextWindowLength", 10))
	if windowLength <= 0 {
		windowLength = 10
	}

	return orchestrator.WorkflowContext{
		"ai_memory_definition": map[string]any{
			"type":                "window",
			"sessionId":           sessionID,
			"contextWindowLength": windowLength,
		},
	}, nil
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_models/custom_openai_model.go`

```go
package ai_models

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Universal Custom OpenAI-Compatible Model (LM Studio, Ollama, Groq, OpenRouter, vLLM, DeepSeek, etc.)
// -----------------------------------------------------------------------------

func GetCustomOpenAIChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "CUSTOM_OPENAI_CHAT_MODEL",
		DisplayName:    "OpenAI-Compatible / Custom AI Provider",
		Description:    "Conecte qualquer provedor ou servidor LLM compatível com a API OpenAI (LM Studio, Ollama, OpenRouter, Groq, DeepSeek, vLLM, LocalAI, etc.).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "custom", "local", "lmstudio", "ollama", "openrouter", "groq", "deepseek", "vllm", "openai", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Provider Preset (Preenchimento Rápido)",
				Name:        "preset",
				Type:        "options",
				Default:     "lm_studio",
				Options: []node_definition.OptionValue{
					{Name: "LM Studio (http://localhost:1234/v1)", Value: "lm_studio"},
					{Name: "Ollama (http://localhost:11434/v1)", Value: "ollama"},
					{Name: "LocalAI (http://localhost:8080/v1)", Value: "localai"},
					{Name: "vLLM / TGI (http://localhost:8000/v1)", Value: "vllm"},
					{Name: "OpenRouter (https://openrouter.ai/api/v1)", Value: "openrouter"},
					{Name: "Groq Cloud (https://api.groq.com/openai/v1)", Value: "groq"},
					{Name: "DeepSeek (https://api.deepseek.com/v1)", Value: "deepseek"},
					{Name: "Together AI (https://api.together.xyz/v1)", Value: "together"},
					{Name: "Mistral AI (https://api.mistral.ai/v1)", Value: "mistral"},
					{Name: "Custom URL (Servidor Próprio / IP Remoto)", Value: "custom"},
				},
				Description: "Escolha um preset conhecido ou use uma URL customizada.",
			},
			{
				DisplayName: "Base URL (Endpoint da API)",
				Name:        "baseUrl",
				Type:        "string",
				Required:    true,
				Default:     "http://localhost:1234/v1",
				Placeholder: "http://localhost:1234/v1 ou https://openrouter.ai/api/v1",
				Description: "URL base do servidor (ex: http://localhost:1234/v1 para LM Studio).",
			},
			{
				DisplayName: "Model Name (Identificador do Modelo)",
				Name:        "model",
				Type:        "string",
				Required:    true,
				Default:     "local-model",
				Placeholder: "ex: qwen2.5-coder-32b, meta-llama-3.1-8b, deepseek-chat, llama3.2:latest",
				Description: "Nome ou ID exato do modelo carregado no seu servidor / provedor.",
			},
			{
				DisplayName: "Credential (Opcional)",
				Name:        "credentialId",
				Type:        "credential",
				Description: "Selecione uma credencial salva ou deixe em branco se o servidor for local (LM Studio / Ollama).",
			},
			{
				DisplayName: "Custom Headers (JSON Template Opcional)",
				Name:        "customHeaders",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3, "editor": "json"},
				Placeholder: "{\n  \"HTTP-Referer\": \"https://autoyetu.com\",\n  \"X-Title\": \"Autoyetu Agent\"\n}",
				Description: "Cabeçalhos HTTP adicionais para provedores como OpenRouter.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "Criatividade da resposta (0.0 = preciso, 1.0 = criativo).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens gerados.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Custom OpenAI-Compatible Model
// -----------------------------------------------------------------------------

func ExecuteCustomOpenAIChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)

	preset := getString(params.Data, "preset", "custom")
	baseURL := getString(params.Data, "baseUrl", "")

	if baseURL == "" {
		switch preset {
		case "lm_studio":
			baseURL = "http://localhost:1234/v1"
		case "ollama":
			baseURL = "http://localhost:11434/v1"
		case "localai":
			baseURL = "http://localhost:8080/v1"
		case "vllm":
			baseURL = "http://localhost:8000/v1"
		case "openrouter":
			baseURL = "https://openrouter.ai/api/v1"
		case "groq":
			baseURL = "https://api.groq.com/openai/v1"
		case "deepseek":
			baseURL = "https://api.deepseek.com/v1"
		case "together":
			baseURL = "https://api.together.xyz/v1"
		case "mistral":
			baseURL = "https://api.mistral.ai/v1"
		default:
			baseURL = "http://localhost:1234/v1"
		}
	}

	renderedBaseURL, _ := template.Render(baseURL, params.Context)
	if renderedBaseURL != "" {
		baseURL = renderedBaseURL
	}

	modelName, _ := template.Render(getString(params.Data, "model", "local-model"), params.Context)
	if modelName == "" {
		modelName = "default"
	}

	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))
	customHeaders := getString(params.Data, "customHeaders", "")

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":      "openai", // Uses universal OpenAI chat completions format
			"apiKey":        apiKey,
			"model":         modelName,
			"temperature":   temperature,
			"maxTokens":     maxTokens,
			"baseUrl":       baseURL,
			"customHeaders": customHeaders,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_models/gemini_model.go`

```go
package ai_models

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// -----------------------------------------------------------------------------
// Descriptor for Google Gemini Chat Model
// -----------------------------------------------------------------------------

func GetGeminiChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "GEMINI_CHAT_MODEL",
		DisplayName:    "Google Gemini Chat Model",
		Description:    "Conecta os modelos Google Gemini (Gemini 2.0 Flash, 1.5 Pro) ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "google", "gemini", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Google Gemini Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key do Google AI Studio.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "gemini-2.0-flash",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Gemini 2.0 Flash (Última geração, ultra rápido)", Value: "gemini-2.0-flash"},
					{Name: "Gemini 1.5 Pro (Raciocínio complexo e contexto longo)", Value: "gemini-1.5-pro"},
					{Name: "Gemini 1.5 Flash (Equilibrado e rápido)", Value: "gemini-1.5-flash"},
				},
				Description: "Modelo do Google Gemini a utilizar.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "Criatividade da resposta (0.0 a 1.0).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens gerados.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Google Gemini Chat Model
// -----------------------------------------------------------------------------

func ExecuteGeminiChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key do Google Gemini não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "gemini-2.0-flash")
	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "gemini",
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_models/nvidia_model.go`

```go
package ai_models

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for NVIDIA NIM Chat Model (build.nvidia.com)
// -----------------------------------------------------------------------------

func GetNvidiaChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "NVIDIA_CHAT_MODEL",
		DisplayName:    "NVIDIA NIM Chat Model",
		Description:    "Conecta os modelos de ponta acelerados da NVIDIA NIM (Llama 3.3, DeepSeek R1, Nemotron, Mistral) ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "nvidia", "nim", "llama", "deepseek", "nemotron", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "NVIDIA API Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key da NVIDIA NIM (nvapi-...).",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "meta/llama-3.3-70b-instruct",
				Required:    true,
				Options: []node_definition.OptionValue{
					// Meta Llama Series (100% Públicos e Liberados para todas as contas)
					{Name: "Meta Llama 3.3 70B Instruct [⭐ Recomendado - 100% Liberado]", Value: "meta/llama-3.3-70b-instruct"},
					{Name: "Meta Llama 3.1 70B Instruct [100% Liberado - Suporta Tools]", Value: "meta/llama-3.1-70b-instruct"},
					{Name: "Meta Llama 3.1 8B Instruct [100% Liberado - Ultra Rápido]", Value: "meta/llama-3.1-8b-instruct"},
					{Name: "Meta Llama 3.1 405B Instruct [100% Liberado - Maior Modelo]", Value: "meta/llama-3.1-405b-instruct"},
					{Name: "Meta Llama 3.2 3B Instruct [100% Liberado - Compacto]", Value: "meta/llama-3.2-3b-instruct"},
					{Name: "Meta Llama 3.2 1B Instruct [100% Liberado - Micro]", Value: "meta/llama-3.2-1b-instruct"},

					// NVIDIA Nemotron Series
					{Name: "NVIDIA Llama 3.1 Nemotron 70B Instruct", Value: "nvidia/llama-3.1-nemotron-70b-instruct"},
					{Name: "NVIDIA Llama 3.3 Nemotron Super 49B v1", Value: "nvidia/llama-3.3-nemotron-super-49b-v1"},
					{Name: "NVIDIA Nemotron-4 340B Instruct", Value: "nvidia/nemotron-4-340b-instruct"},

					// Mistral AI (Pode exigir permissões extras na conta NVIDIA)
					{Name: "Mistral Large 2 Instruct (123B) [Requer permissão de conta]", Value: "mistralai/mistral-large-2-instruct"},
					{Name: "Mistral NeMo 12B Instruct [Requer permissão de conta]", Value: "mistralai/mistral-nemo-12b-instruct"},
					{Name: "Mistral 7B Instruct v0.3 [Requer permissão de conta]", Value: "mistralai/mistral-7b-instruct-v0.3"},
					{Name: "Mixtral 8x7B Instruct v0.1 [Requer permissão de conta]", Value: "mistralai/mixtral-8x7b-instruct-v0.1"},
					{Name: "Mixtral 8x22B Instruct v0.1 [Requer permissão de conta]", Value: "mistralai/mixtral-8x22b-instruct-v0.1"},

					// DeepSeek Series
					{Name: "DeepSeek R1 [Raciocínio / Chain of Thought]", Value: "deepseek-ai/deepseek-r1"},
					{Name: "DeepSeek V3 [671B MoE Chat]", Value: "deepseek-ai/deepseek-v3"},

					// Qwen Series
					{Name: "Qwen 2.5 72B Instruct", Value: "qwen/qwen2.5-72b-instruct"},
					{Name: "Qwen 2.5 Coder 32B Instruct", Value: "qwen/qwen2.5-coder-32b-instruct"},
					{Name: "Qwen 2.5 7B Instruct", Value: "qwen/qwen2.5-7b-instruct"},

					// Custom
					{Name: "Modelo Personalizado (Digitar ID do Catálogo build.nvidia.com)", Value: "custom"},
				},
				Description: "Selecione um modelo da NVIDIA NIM. Os modelos Meta Llama são 100% liberados publicamente para qualquer conta NVIDIA.",
			},
			{
				DisplayName: "Custom Model Name",
				Name:        "customModel",
				Type:        "string",
				Placeholder: "ex: meta/llama-3.2-3b-instruct",
				Description: "Nome do identificador do modelo se escolheu 'Modelo Personalizado'.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{
						"model": {"custom"},
					},
				},
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.6,
				Description: "Criatividade da resposta (0.0 = determinístico, 1.0 = criativo).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens na resposta.",
			},
			{
				DisplayName: "Base URL",
				Name:        "baseUrl",
				Type:        "string",
				Default:     "https://integrate.api.nvidia.com/v1",
				Description: "Endpoint da API compatível da NVIDIA NIM.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for NVIDIA NIM Chat Model
// -----------------------------------------------------------------------------

func ExecuteNvidiaChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da NVIDIA NIM não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "meta/llama-3.3-70b-instruct")
	if modelName == "custom" {
		custom := getString(params.Data, "customModel", "")
		if custom != "" {
			modelName = custom
		}
	}

	temperature := getFloat(params.Data, "temperature", 0.6)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", "https://integrate.api.nvidia.com/v1"), params.Context)
	if baseURL == "" {
		baseURL = "https://integrate.api.nvidia.com/v1"
	}

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "openai", // NVIDIA NIM uses 100% standard OpenAI API format
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
			"baseUrl":     baseURL,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_models/openai_model.go`

```go
package ai_models

import (
	"context"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

// -----------------------------------------------------------------------------
// Descriptor for OpenAI Chat Model
// -----------------------------------------------------------------------------

func GetOpenAIChatModelDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "OPENAI_CHAT_MODEL",
		DisplayName:    "OpenAI Chat Model",
		Description:    "Conecta os modelos de linguagem da OpenAI (GPT-4o, GPT-4o-mini, o3-mini) ao AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_models",
		GroupID:        "llm_providers",
		Tags:           []string{"ai", "llm", "openai", "gpt4", "model", "chat"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "model", Type: "ai_languageModel"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "OpenAI Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione a sua credencial com a API Key da OpenAI.",
			},
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "gpt-4o-mini",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "GPT-4o (Mais inteligente e rápido)", Value: "gpt-4o"},
					{Name: "GPT-4o-mini (Econômico e ágil)", Value: "gpt-4o-mini"},
					{Name: "o3-mini (Raciocínio Avançado)", Value: "o3-mini"},
					{Name: "GPT-4 Turbo", Value: "gpt-4-turbo"},
				},
				Description: "Modelo de linguagem da OpenAI a utilizar.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     0.7,
				Description: "Criatividade da resposta (0.0 = preciso e determinístico, 1.0 = criativo).",
			},
			{
				DisplayName: "Max Tokens",
				Name:        "maxTokens",
				Type:        "number",
				Default:     4096,
				Description: "Limite máximo de tokens gerados na resposta.",
			},
			{
				DisplayName: "Base URL (Opcional)",
				Name:        "baseUrl",
				Type:        "string",
				Placeholder: "https://api.openai.com/v1",
				Description: "URL base alternativa (ex: OpenRouter, LM Studio, Azure OpenAI).",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for OpenAI Chat Model
// -----------------------------------------------------------------------------

func ExecuteOpenAIChatModel(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	apiKey := resolveApiKey(params)
	if apiKey == "" {
		return nil, fmt.Errorf("API Key da OpenAI não encontrada na credencial selecionada")
	}

	modelName := getString(params.Data, "model", "gpt-4o-mini")
	temperature := getFloat(params.Data, "temperature", 0.7)
	maxTokens := int(getFloat(params.Data, "maxTokens", 4096))
	baseURL, _ := template.Render(getString(params.Data, "baseUrl", "https://api.openai.com/v1"), params.Context)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	return orchestrator.WorkflowContext{
		"ai_model": map[string]any{
			"provider":    "openai",
			"apiKey":      apiKey,
			"model":       modelName,
			"temperature": temperature,
			"maxTokens":   maxTokens,
			"baseUrl":     baseURL,
		},
	}, nil
}

func resolveApiKey(params orchestrator.ExecutorParams) string {
	credID, ok := params.Data["credentialId"].(string)
	if !ok || credID == "" {
		return ""
	}

	if params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.AccessToken != nil && *cred.AccessToken != "" {
				decrypted, err := encryption.Decrypt(*cred.AccessToken)
				if err == nil && decrypted != "" {
					return strings.TrimSpace(decrypted)
				}
			}
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					var credData map[string]any
					if err := json.Unmarshal([]byte(decrypted), &credData); err == nil {
						for _, k := range []string{"apiKey", "token", "accessToken", "key"} {
							if val, ok := credData[k].(string); ok && val != "" {
								return strings.TrimSpace(val)
							}
						}
					}
					return strings.TrimSpace(decrypted)
				}
			}
		}
	}
	return ""
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_models/register.go`

```go
package ai_models

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	openaiIconDefault   = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/openai/default.svg"
	geminiIconDefault   = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gemini/default.svg"
	nvidiaIconDefault   = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/nvidia/default.svg"
	customAiIconDefault = "cpu"
)

// RegisterWithIcons registers all AI Chat Model nodes (OpenAI, Gemini, Nvidia, Custom/Local)
func RegisterWithIcons(r *node_definition.NodeRegistry, openaiIcon, geminiIcon string) {
	if openaiIcon == "" {
		openaiIcon = openaiIconDefault
	}
	if geminiIcon == "" {
		geminiIcon = geminiIconDefault
	}

	r.Register(GetOpenAIChatModelDescriptor(openaiIcon), ExecuteOpenAIChatModel)
	r.Register(GetGeminiChatModelDescriptor(geminiIcon), ExecuteGeminiChatModel)
	r.Register(GetNvidiaChatModelDescriptor(nvidiaIconDefault), ExecuteNvidiaChatModel)
	r.Register(GetCustomOpenAIChatModelDescriptor(customAiIconDefault), ExecuteCustomOpenAIChatModel)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/code_tool.go`

```go
package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Code / Calculator Tool
// -----------------------------------------------------------------------------

func GetCodeToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_CODE",
		DisplayName:    "Code Tool (JavaScript)",
		Description:    "Permite ao AI Agent executar scripts e transformações personalizadas em JavaScript sob demanda.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "code", "javascript", "script"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Default:     "execute_code",
				Placeholder: "execute_code",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Default:     "Executes a calculation or JavaScript code snippet with the given input arguments.",
			},
			{
				DisplayName: "JavaScript Code",
				Name:        "code",
				Type:        "javascript",
				Required:    true,
				Default:     "// args is provided by the AI Agent\nconst { a, b, operation } = args;\nif (operation === 'add') return a + b;\nif (operation === 'multiply') return a * b;\nreturn { result: a + b };",
				Description: "Script JavaScript executado em sandbox rápida (recebe `args` como parâmetros do LLM).",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Code Tool
// -----------------------------------------------------------------------------

func ExecuteCodeTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "execute_code"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	code := getString(params.Data, "code", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"type":        "code",
			"name":        name,
			"description": desc,
			"code":        code,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/custom_tool.go`

```go
package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Custom Node as Tool
// -----------------------------------------------------------------------------

func GetCustomToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_CUSTOM",
		DisplayName:    "Custom Tool (Node as Tool)",
		Description:    "Disponibiliza qualquer ação ou nó existente do Autoyetu como uma ferramenta acionável pelo AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "custom", "action", "function"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. send_telegram_alert ou fetch_sales_data",
				Description: "Identificador da ferramenta para o modelo de IA (apenas letras, números e underlines).",
			},
			{
				DisplayName: "Tool Description / Instructions",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Placeholder: "Descreva com clareza o que esta ferramenta faz e quando o agente deve usá-la...",
				Description: "Instruções que o LLM lerá para decidir se e quando acionar esta ferramenta.",
			},
			{
				DisplayName: "Target Action Node Type",
				Name:        "targetNodeType",
				Type:        "string",
				Placeholder: "e.g. TELEGRAM_SEND_MESSAGE ou GOOGLE_SHEETS_APPEND_ROW",
				Description: "Tipo do nó do Autoyetu que será executado quando o agente chamar esta ferramenta.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Custom Tool
// -----------------------------------------------------------------------------

func ExecuteCustomTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "custom_tool"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	targetType := getString(params.Data, "targetNodeType", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"type":           "custom",
			"name":           name,
			"description":    desc,
			"targetNodeType": targetType,
			"nodeData":       params.Data,
		},
	}, nil
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/http_tool.go`

```go
package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Dynamic HTTP Tool
// -----------------------------------------------------------------------------

func GetHTTPToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_HTTP",
		DisplayName:    "HTTP Request Tool",
		Description:    "Permite ao AI Agent realizar consultas e chamadas HTTP REST a APIs externas com base em parâmetros gerados pela IA.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "http", "api", "rest", "fetch"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Default:     "fetch_api_data",
				Placeholder: "fetch_api_data",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Default:     "Queries external API endpoint and returns JSON response for the given query parameter.",
			},
			{
				DisplayName: "Base URL / Endpoint Template",
				Name:        "url",
				Type:        "string",
				Required:    true,
				Placeholder: "https://api.example.com/v1/search?q={{ query }}",
				Description: "URL da API. Pode conter variáveis como `{{ query }}` ou `{{ id }}` que o LLM preencherá.",
			},
			{
				DisplayName: "HTTP Method",
				Name:        "method",
				Type:        "options",
				Default:     "GET",
				Options: []node_definition.OptionValue{
					{Name: "GET", Value: "GET"},
					{Name: "POST", Value: "POST"},
					{Name: "PUT", Value: "PUT"},
					{Name: "DELETE", Value: "DELETE"},
					{Name: "PATCH", Value: "PATCH"},
				},
			},
			{
				DisplayName: "Headers (JSON Template)",
				Name:        "headers",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3, "editor": "json"},
				Default:     "{\n  \"Content-Type\": \"application/json\"\n}",
				Description: "Cabeçalhos HTTP opcionais (ex: Authorization). Suporta `{{ variaveis }}`.",
			},
			{
				DisplayName: "Query Parameters (JSON Template)",
				Name:        "queryParams",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2, "editor": "json"},
				Placeholder: "{\n  \"q\": \"{{ query }}\"\n}",
				Description: "Parâmetros de URL adicionais preenchidos dinamicamente pela IA.",
			},
			{
				DisplayName: "Request Body (JSON Template)",
				Name:        "body",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4, "editor": "json"},
				Placeholder: "{\n  \"query\": \"{{ search_query }}\"\n}",
				Description: "Corpo da requisição JSON para métodos POST/PUT/PATCH.",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Dynamic HTTP Tool
// -----------------------------------------------------------------------------

func ExecuteHTTPTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "fetch_api_data"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	urlTemplate := getString(params.Data, "url", "")
	method := getString(params.Data, "method", "GET")
	headers := getString(params.Data, "headers", "")
	queryParams := getString(params.Data, "queryParams", "")
	body := getString(params.Data, "body", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"type":        "http",
			"name":        name,
			"description": desc,
			"url":         urlTemplate,
			"method":      method,
			"headers":     headers,
			"queryParams": queryParams,
			"body":        body,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/register.go`

```go
package ai_tools

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	customToolIconDefault = "wrench"
	jsIconDefault         = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/javascript/default.svg"
	httpIconDefault       = "globe"
	workflowIconDefault   = "workflow"
	retrieverIconDefault  = "search"
)

// RegisterWithIcon registers all AI Tool nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = customToolIconDefault
	}

	r.Register(GetCustomToolDescriptor(icon), ExecuteCustomTool)
	r.Register(GetCodeToolDescriptor(jsIconDefault), ExecuteCodeTool)
	r.Register(GetHTTPToolDescriptor(httpIconDefault), ExecuteHTTPTool)
	r.Register(GetWorkflowToolDescriptor(workflowIconDefault), ExecuteWorkflowTool)
	r.Register(GetVectorRetrieverToolDescriptor(retrieverIconDefault), ExecuteVectorRetrieverTool)
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/vector_retriever_tool.go`

```go
package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Vector Store Retriever Tool
// -----------------------------------------------------------------------------

func GetVectorRetrieverToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_VECTOR_STORE_RETRIEVER",
		DisplayName:    "Vector Store Retriever Tool",
		Description:    "Disponibiliza um banco vetorial ou base de conhecimento como ferramenta de consulta semântica para o AI Agent.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "retriever", "rag", "vector", "search", "knowledge"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "vectorStore", Type: "ai_vectorStore"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Default:     "knowledge_retriever",
				Placeholder: "knowledge_retriever",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Default:     "Retrieves relevant document excerpts and factual knowledge for a given semantic search query.",
			},
			{
				DisplayName: "Collection Name",
				Name:        "collectionName",
				Type:        "string",
				Default:     "knowledge_base",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Vector Store Retriever Tool
// -----------------------------------------------------------------------------

func ExecuteVectorRetrieverTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "knowledge_retriever"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	collection, _ := template.Render(getString(params.Data, "collectionName", "knowledge_base"), params.Context)

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"type":        "retriever",
			"name":        name,
			"description": desc,
			"collection":  collection,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_tools/workflow_tool.go`

```go
package ai_tools

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Sub-Workflow as Tool
// -----------------------------------------------------------------------------

func GetWorkflowToolDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_TOOL_WORKFLOW",
		DisplayName:    "Sub-Workflow as Tool",
		Description:    "Permite ao AI Agent disparar outro workflow completo como uma função e receber seu resultado.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_tools",
		GroupID:        "tools",
		Tags:           []string{"ai", "tool", "workflow", "subworkflow", "call"},
		Version:        1,
		Inputs:         []node_definition.PortDef{},
		Outputs: []node_definition.PortDef{
			{Name: "tool", Type: "ai_tool"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Tool Name",
				Name:        "name",
				Type:        "string",
				Required:    true,
				Placeholder: "execute_approval_flow",
			},
			{
				DisplayName: "Tool Description",
				Name:        "description",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 2},
				Required:    true,
				Placeholder: "Executes the internal approval workflow when a purchase exceeds budget...",
			},
			{
				DisplayName: "Workflow ID",
				Name:        "workflowId",
				Type:        "string",
				Required:    true,
				Placeholder: "UUID do workflow alvo",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Sub-Workflow as Tool
// -----------------------------------------------------------------------------

func ExecuteWorkflowTool(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	name, _ := template.Render(getString(params.Data, "name", "execute_workflow"), params.Context)
	desc, _ := template.Render(getString(params.Data, "description", ""), params.Context)
	wfID := getString(params.Data, "workflowId", "")

	return orchestrator.WorkflowContext{
		"ai_tool_definition": map[string]any{
			"type":        "workflow",
			"name":        name,
			"description": desc,
			"workflowId":  wfID,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_vector_stores/in_memory_store.go`

```go
package ai_vector_stores

import (
	"context"
	"sort"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for In-Memory Vector Store
// -----------------------------------------------------------------------------

func GetInMemoryStoreDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_VECTOR_STORE_IN_MEMORY",
		DisplayName:    "In-Memory Vector Store",
		Description:    "Banco vetorial temporário em memória para análise e busca semântica em documentos dentro do fluxo.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_vector_stores",
		GroupID:        "vector_stores",
		Tags:           []string{"ai", "vector", "memory", "ephemeral", "rag", "search"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "embedding", Type: "ai_embedding"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "vectorStore", Type: "ai_vectorStore"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Search Query",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. {{ $json.text || $json.prompt }}",
			},
			{
				DisplayName: "Top K",
				Name:        "topK",
				Type:        "number",
				Default:     4,
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "inMemoryVectorStore",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for In-Memory Vector Store
// -----------------------------------------------------------------------------

func ExecuteInMemoryStore(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	query, _ := template.Render(getString(params.Data, "query", "{{ $json.text || $json.prompt }}"), params.Context)
	topK := int(getFloat(params.Data, "topK", 4))
	varName := getString(params.Data, "variableName", "inMemoryVectorStore")

	embModel := resolveEmbeddingModel(params)

	var results []map[string]any

	if query != "" && embModel != nil {
		queryVec, err := generateEmbeddingVector(ctx, query, embModel)
		if err == nil {
			type itemWithScore struct {
				content string
				score   float64
			}
			var scored []itemWithScore
			for _, item := range params.InputItems {
				if content, ok := item["content"].(string); ok && content != "" {
					itemVec, err := generateEmbeddingVector(ctx, content, embModel)
					if err == nil {
						sim := cosineSimilarity(queryVec, itemVec)
						scored = append(scored, itemWithScore{content: content, score: sim})
					}
				}
			}

			sort.Slice(scored, func(i, j int) bool {
				return scored[i].score > scored[j].score
			})

			if len(scored) > topK {
				scored = scored[:topK]
			}

			for _, s := range scored {
				results = append(results, map[string]any{
					"content": s.content,
					"score":   s.score,
				})
			}
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"query": query,
			"items": results,
			"count": len(results),
		},
		"ai_vector_store_definition": map[string]any{
			"type": "in_memory",
			"topK": topK,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_vector_stores/pgvector_store.go`

```go
package ai_vector_stores

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// -----------------------------------------------------------------------------
// Descriptor for PostgreSQL / PGVector Vector Store
// -----------------------------------------------------------------------------

func GetPGVectorStoreDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_VECTOR_STORE_PGVECTOR",
		DisplayName:    "PostgreSQL Vector Store (PGVector)",
		Description:    "Armazena e realiza buscas semânticas por similaridade de cosseno em documentos diretamente no PostgreSQL.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_vector_stores",
		GroupID:        "vector_stores",
		Tags:           []string{"ai", "vector", "pgvector", "postgres", "rag", "search", "embeddings"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "embedding", Type: "ai_embedding"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "vectorStore", Type: "ai_vectorStore"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Operation",
				Name:        "operation",
				Type:        "options",
				Default:     "search",
				Required:    true,
				Options: []node_definition.OptionValue{
					{Name: "Search / Retrieve (Busca Semântica)", Value: "search"},
					{Name: "Insert Documents (Indexar Documentos)", Value: "insert"},
				},
				Description: "Selecione se deseja buscar trechos relevantes ou inserir novos documentos.",
			},
			{
				DisplayName: "Collection Name",
				Name:        "collectionName",
				Type:        "string",
				Required:    true,
				Default:     "knowledge_base",
				Placeholder: "e.g. faq, manuals, contracts",
				Description: "Nome da coleção ou partição de documentos.",
			},
			{
				DisplayName: "Search Query",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. {{ $json.text || $json.prompt }}",
				Description: "Texto de consulta para a busca semântica.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"search"}},
				},
			},
			{
				DisplayName: "Top K (Resultados mais próximos)",
				Name:        "topK",
				Type:        "number",
				Default:     4,
				Description: "Quantidade de documentos mais similares a retornar.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"search"}},
				},
			},
			{
				DisplayName: "Document Content to Insert",
				Name:        "documentText",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Placeholder: "e.g. {{ $json.text || $json.content }}",
				Description: "Texto do documento ou chunk a indexar.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"insert"}},
				},
			},
			{
				DisplayName: "Metadata (JSON)",
				Name:        "metadata",
				Type:        "json",
				Placeholder: "{\"source\": \"manual.pdf\", \"page\": 1}",
				Description: "Metadados opcionais associados ao documento.",
				DisplayOptions: &node_definition.DisplayRule{
					Show: map[string][]any{"operation": {"insert"}},
				},
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "vectorStore",
				Placeholder: "e.g. vectorStore",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for PostgreSQL Vector Store
// -----------------------------------------------------------------------------

func ExecutePGVectorStore(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	operation := getString(params.Data, "operation", "search")
	collection, _ := template.Render(getString(params.Data, "collectionName", "knowledge_base"), params.Context)
	varName := getString(params.Data, "variableName", "vectorStore")

	if collection == "" {
		collection = "knowledge_base"
	}

	embModel := resolveEmbeddingModel(params)

	if operation == "insert" {
		docTextRaw := getString(params.Data, "documentText", "{{ $json.text || $json.content }}")
		docText, _ := template.Render(docTextRaw, params.Context)
		if docText == "" {
			return nil, fmt.Errorf("o conteúdo do documento ('documentText') é obrigatório para inserção")
		}

		if embModel == nil {
			return nil, fmt.Errorf("um modelo de Embeddings (OpenAI ou Gemini) precisa estar conectado à porta 'embedding'")
		}

		vec, err := generateEmbeddingVector(ctx, docText, embModel)
		if err != nil {
			return nil, fmt.Errorf("falha ao gerar embedding: %w", err)
		}

		vecJSON, _ := json.Marshal(vec)
		metaJSON := datatypes.JSON([]byte("{}"))
		if metaRaw, ok := params.Data["metadata"]; ok && metaRaw != nil {
			if mb, err := json.Marshal(metaRaw); err == nil {
				metaJSON = datatypes.JSON(mb)
			}
		}

		docRecord := model.VectorDocument{
			ID:         uuid.New().String(),
			Collection: collection,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Content:    docText,
			Embedding:  datatypes.JSON(vecJSON),
			Metadata:   metaJSON,
			CreatedAt:  time.Now(),
		}

		if params.DB != nil {
			if err := params.DB.Create(&docRecord).Error; err != nil {
				return nil, fmt.Errorf("falha ao salvar documento vetorial no banco de dados: %w", err)
			}
		}

		return orchestrator.WorkflowContext{
			varName: map[string]any{
				"id":         docRecord.ID,
				"collection": collection,
				"inserted":   true,
				"dimensions": len(vec),
			},
			"ai_vector_store_definition": map[string]any{
				"type":       "pgvector",
				"collection": collection,
			},
		}, nil
	}

	// Search / Retrieve Mode
	queryRaw := getString(params.Data, "query", "{{ $json.text || $json.prompt }}")
	query, _ := template.Render(queryRaw, params.Context)
	topK := int(getFloat(params.Data, "topK", 4))
	if topK <= 0 {
		topK = 4
	}

	if query == "" {
		if q, ok := params.Context["query"].(string); ok {
			query = q
		} else if p, ok := params.Context["prompt"].(string); ok {
			query = p
		}
	}

	var results []map[string]any

	if query != "" && embModel != nil && params.DB != nil {
		queryVec, err := generateEmbeddingVector(ctx, query, embModel)
		if err == nil {
			var docs []model.VectorDocument
			params.DB.Where("collection = ?", collection).Find(&docs)

			type scoredDoc struct {
				doc   model.VectorDocument
				score float64
			}
			scored := make([]scoredDoc, 0, len(docs))
			for _, d := range docs {
				var docVec []float64
				if err := json.Unmarshal([]byte(d.Embedding), &docVec); err == nil {
					sim := cosineSimilarity(queryVec, docVec)
					scored = append(scored, scoredDoc{doc: d, score: sim})
				}
			}

			sort.Slice(scored, func(i, j int) bool {
				return scored[i].score > scored[j].score
			})

			if len(scored) > topK {
				scored = scored[:topK]
			}

			for _, s := range scored {
				results = append(results, map[string]any{
					"id":         s.doc.ID,
					"content":    s.doc.Content,
					"score":      s.score,
					"collection": s.doc.Collection,
					"metadata":   s.doc.Metadata,
				})
			}
		}
	}

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"collection": collection,
			"query":      query,
			"items":      results,
			"count":      len(results),
		},
		"ai_vector_store_definition": map[string]any{
			"type":       "pgvector",
			"collection": collection,
			"topK":       topK,
		},
	}, nil
}

// resolveEmbeddingModel resolves embedding config from context or input items
func resolveEmbeddingModel(params orchestrator.ExecutorParams) map[string]any {
	if m, ok := params.Context["ai_embedding_model"].(map[string]any); ok && m != nil {
		return m
	}
	for _, item := range params.InputItems {
		if m, ok := item["ai_embedding_model"].(map[string]any); ok && m != nil {
			return m
		}
	}
	return nil
}

// generateEmbeddingVector calls OpenAI or Gemini Embeddings API to produce a []float64 vector
func generateEmbeddingVector(ctx context.Context, text string, embModel map[string]any) ([]float64, error) {
	provider, _ := embModel["provider"].(string)
	apiKey, _ := embModel["apiKey"].(string)
	modelName, _ := embModel["model"].(string)

	client := &http.Client{Timeout: 30 * time.Second}

	if provider == "gemini" {
		if modelName == "" {
			modelName = "text-embedding-004"
		}
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:embedContent?key=%s", modelName, apiKey)
		reqBody := map[string]any{
			"model": "models/" + modelName,
			"content": map[string]any{
				"parts": []any{
					map[string]any{"text": text},
				},
			},
		}
		b, _ := json.Marshal(reqBody)
		httpReq, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
		httpReq.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(httpReq)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		respBytes, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("erro da Gemini Embeddings API (%d): %s", resp.StatusCode, string(respBytes))
		}
		var geminiResp struct {
			Embedding struct {
				Values []float64 `json:"values"`
			} `json:"embedding"`
		}
		if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
			return nil, err
		}
		return geminiResp.Embedding.Values, nil
	}

	// Default: OpenAI
	if modelName == "" {
		modelName = "text-embedding-3-small"
	}
	reqBody := map[string]any{
		"model": modelName,
		"input": text,
	}
	b, _ := json.Marshal(reqBody)
	httpReq, _ := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/embeddings", bytes.NewReader(b))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("erro da OpenAI Embeddings API (%d): %s", resp.StatusCode, string(respBytes))
	}
	var openAIResp struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBytes, &openAIResp); err != nil {
		return nil, err
	}
	if len(openAIResp.Data) == 0 {
		return nil, fmt.Errorf("OpenAI retornou embeddings vazio")
	}
	return openAIResp.Data[0].Embedding, nil
}

// cosineSimilarity computes cosine similarity between two vector slices
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0.0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0.0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
```

---

## `backend/internal/orchestrator/core/ai/ai_vector_stores/pinecone_store.go`

```go
package ai_vector_stores

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// -----------------------------------------------------------------------------
// Descriptor for Pinecone Vector Store
// -----------------------------------------------------------------------------

func GetPineconeStoreDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_VECTOR_STORE_PINECONE",
		DisplayName:    "Pinecone Vector Store",
		Description:    "Conecta ao banco vetorial em nuvem Pinecone para busca semântica em grande escala.",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_vector_stores",
		GroupID:        "vector_stores",
		Tags:           []string{"ai", "vector", "pinecone", "cloud", "rag", "search"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "embedding", Type: "ai_embedding"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "vectorStore", Type: "ai_vectorStore"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "Pinecone Credential",
				Name:        "credentialId",
				Type:        "credential",
				Required:    true,
				Description: "Selecione sua credencial do Pinecone com API Key.",
			},
			{
				DisplayName: "Index Name",
				Name:        "indexName",
				Type:        "string",
				Required:    true,
				Placeholder: "e.g. autoyetu-knowledge",
			},
			{
				DisplayName: "Namespace (Opcional)",
				Name:        "namespace",
				Type:        "string",
				Placeholder: "e.g. prod, staging",
			},
			{
				DisplayName: "Top K",
				Name:        "topK",
				Type:        "number",
				Default:     4,
			},
			{
				DisplayName: "Search Query",
				Name:        "query",
				Type:        "string",
				Placeholder: "e.g. {{ $json.text || $json.prompt }}",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "pinecone",
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Executor for Pinecone Vector Store
// -----------------------------------------------------------------------------

func ExecutePineconeStore(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	indexName, _ := template.Render(getString(params.Data, "indexName", ""), params.Context)
	namespace, _ := template.Render(getString(params.Data, "namespace", ""), params.Context)
	query, _ := template.Render(getString(params.Data, "query", "{{ $json.text || $json.prompt }}"), params.Context)
	topK := int(getFloat(params.Data, "topK", 4))
	varName := getString(params.Data, "variableName", "pinecone")

	return orchestrator.WorkflowContext{
		varName: map[string]any{
			"index":     indexName,
			"namespace": namespace,
			"query":     query,
			"topK":      topK,
		},
		"ai_vector_store_definition": map[string]any{
			"type":      "pinecone",
			"indexName": indexName,
			"namespace": namespace,
			"topK":      topK,
		},
	}, nil
}
```

---

## `backend/internal/orchestrator/core/ai/ai_vector_stores/register.go`

```go
package ai_vector_stores

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

const (
	vectorStoreIconDefault = "database"
	postgresIcon           = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/postgresql/default.svg"
	pineconeIcon           = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/pinecone/mono.svg"
	inMemoryIcon           = "hard-drive"
)

// RegisterWithIcon registers all Vector Store nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	r.Register(GetPGVectorStoreDescriptor(postgresIcon), ExecutePGVectorStore)
	r.Register(GetPineconeStoreDescriptor(pineconeIcon), ExecutePineconeStore)
	r.Register(GetInMemoryStoreDescriptor(inMemoryIcon), ExecuteInMemoryStore)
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
	"strconv"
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

// ExecutionMeta isola os metadados de execução do mapa de dados do usuário,
// prevenindo colisões e garantindo type safety.
type ExecutionMeta struct {
	Self             map[string]any
	RunIndex         int
	ExecutionID      string
	ResumeApproved   bool
	ChildExecutionID string
	CallStack        []string
	IsTest           bool
	Mode             string
}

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
	StreamEmitter  StreamEmitter
	DB             *gorm.DB
	CircuitBreaker *CircuitBreakerManager
	Meta           ExecutionMeta // Metadados isolados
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
	StartNodeID      string                     `json:"start_node_id,omitempty"`
	Streaming        bool                       `json:"streaming,omitempty"`
}

// ParsePinnedData converts any arbitrary JSON value (object, array of objects, JSON string)
// into a standardized WorkflowContext map for mocking node executions.
func ParsePinnedData(raw any) (WorkflowContext, bool) {
	if raw == nil {
		return nil, false
	}
	switch v := raw.(type) {
	case map[string]any:
		if len(v) == 0 {
			return nil, false
		}
		return WorkflowContext(v), true
	case []any:
		if len(v) == 0 {
			return nil, false
		}
		res := make(WorkflowContext)
		res["items"] = v
		res["data"] = v
		// If slice contains map elements, merge top-level properties from first element
		if len(v) > 0 {
			if firstMap, ok := v[0].(map[string]any); ok {
				for k, val := range firstMap {
					if _, exists := res[k]; !exists {
						res[k] = val
					}
				}
			}
		}
		return res, true
	case string:
		str := strings.TrimSpace(v)
		if str == "" || str == "null" {
			return nil, false
		}
		var parsed any
		if err := json.Unmarshal([]byte(str), &parsed); err == nil {
			return ParsePinnedData(parsed)
		}
		return WorkflowContext{"data": str, "value": str}, true
	default:
		bytes, err := json.Marshal(v)
		if err != nil {
			return nil, false
		}
		var parsed any
		if err := json.Unmarshal(bytes, &parsed); err != nil {
			return nil, false
		}
		if parsedMap, ok := parsed.(map[string]any); ok {
			return WorkflowContext(parsedMap), true
		}
		if parsedSlice, ok := parsed.([]any); ok {
			return ParsePinnedData(parsedSlice)
		}
		return nil, false
	}
}

type Engine struct {
	db                     *gorm.DB
	executors              map[string]Executor
	cb                     *CircuitBreakerManager
	asyncLogger            *AsyncLogger
	idempotencyMgr         *IdempotencyManager
	internalWorkerCount    int
	maxNodeRunsLogged      int
	maxNodeOutputsRetained int
	topoCache              sync.Map
	customExecutorFactory  func(cnType model.CustomNodeType, config []byte) Executor
	mu                     sync.RWMutex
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
	streamEmitter  StreamEmitter
	idempotencyMgr *IdempotencyManager

	nodes         []NodeData
	connections   []ConnectionData
	incomingConns map[string][]ConnectionData
	nodeMap       map[string]NodeData

	wfContext          WorkflowContext
	nodeOutputs        map[string]map[string]any
	nodeRuns           map[string]int
	mergeArrivals      map[string]int
	nodeRetentionQueue []string

	engineErr     error
	hasFailedNode bool
	hasPausedNode bool
}

func NewEngine(db *gorm.DB, maxNodeRunsLogged, maxNodeOutputsRetained int) *Engine {
	if maxNodeRunsLogged <= 0 {
		maxNodeRunsLogged = 500
	}
	if maxNodeOutputsRetained <= 0 {
		maxNodeOutputsRetained = 50
	}

	e := &Engine{
		db:                     db,
		executors:              make(map[string]Executor),
		cb:                     NewCircuitBreakerManager(),
		asyncLogger:            NewAsyncLogger(db),
		idempotencyMgr:         NewIdempotencyManager(db),
		maxNodeRunsLogged:      maxNodeRunsLogged,
		maxNodeOutputsRetained: maxNodeOutputsRetained,
	}

	log.Printf("Engine iniciado em modo SEQUENCIAL — execução nó-a-nó determinística")

	return e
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
			inputItems = append(inputItems, output)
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

	if options.PinnedData == nil {
		options.PinnedData = make(map[string]WorkflowContext)
	}
	for _, n := range nodes {
		if pinned, ok := n.Data["pinnedData"]; ok && pinned != nil {
			if _, exists := options.PinnedData[n.ID]; !exists {
				if parsed, ok := ParsePinnedData(pinned); ok {
					options.PinnedData[n.ID] = parsed
				}
			}
		}
	}

	// CORREÇÃO: Removido o cache topoCache. A verificação de ciclo é rápida (O(V+E))
	// e o cache causava bugs onde workflows corrigidos não executavam.
	if _, err := TopologicalSort(nodes, connections); err != nil {
		return nil, fmt.Errorf("ciclo acidental detectado no workflow: %w", err)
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
	if !options.IsFreshJob && execID != "" && e.db != nil {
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
		if options.StartNodeID != "" {
			if _, exists := nodeMap[options.StartNodeID]; exists {
				startNodes = []string{options.StartNodeID}
			} else {
				return nil, fmt.Errorf("start node %s não encontrado no workflow", options.StartNodeID)
			}
		} else if len(triggerNodes) == 0 {
			for _, n := range nodes {
				if inDegree[n.ID] == 0 {
					startNodes = append(startNodes, n.ID)
				}
			}
			if len(startNodes) == 0 && len(nodes) > 0 {
				startNodes = append(startNodes, nodes[0].ID)
			}
		} else {
			_, hasWebhookData := initialContext["webhook"]
			_, hasScheduleData := initialContext["timestamp"]

			for _, tID := range triggerNodes {
				tNode := nodeMap[tID]
				if hasWebhookData && tNode.Type == "WEBHOOK_TRIGGER" {
					startNodes = append(startNodes, tID)
				} else if hasScheduleData && (tNode.Type == "CRON_TRIGGER" || tNode.Type == "POLLING_TRIGGER") {
					startNodes = append(startNodes, tID)
				} else if !hasWebhookData && !hasScheduleData && tNode.Type == "MANUAL_TRIGGER" {
					startNodes = append(startNodes, tID)
				}
			}

			if len(startNodes) == 0 {
				startNodes = append(startNodes, triggerNodes[0])
			}
		}
	}

	var streamEmitter StreamEmitter
	if execID != "" {
		streamEmitter = NewRedisStreamEmitter(execID, userID, sseHub)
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
		streamEmitter:  streamEmitter,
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

	// ═══════════════════════════════════════════════════════
	// FASE 1+2: Despacho sequencial
	// ═══════════════════════════════════════════════════════
	e.runSequential(state, startNodes)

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
		if redis.Client != nil && execID != "" {
			respData := map[string]any{
				"statusCode": 500,
				"body":       fmt.Sprintf(`{"error": "%s"}`, strings.ReplaceAll(state.engineErr.Error(), `"`, `\"`)),
			}
			data, _ := json.Marshal(respData)
			channel := fmt.Sprintf("webhook:response:%s", execID)
			redis.Client.Publish(context.Background(), channel, data)
		}
		go e.updateExecutionState(execID, sm.Status, &sm.LastError, nil, time.Since(workflowStartTime).Milliseconds())
		if execID != "" && options.Mode != "single" && options.PersistenceMode == "postgres" {
			go func(execID string) {
				cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = state.idempotencyMgr.CleanupStepResults(cacheCtx, execID)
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
		if redis.Client != nil && execID != "" {
			respData := map[string]any{
				"statusCode": 500,
				"body":       `{"error": "Workflow concluído com falhas em um ou mais nodes"}`,
			}
			data, _ := json.Marshal(respData)
			channel := fmt.Sprintf("webhook:response:%s", execID)
			redis.Client.Publish(context.Background(), channel, data)
		}
		go e.updateExecutionState(execID, sm.Status, &errMsg, nil, time.Since(workflowStartTime).Milliseconds())
		if execID != "" && options.Mode != "single" && options.PersistenceMode == "postgres" {
			go func(execID string) {
				cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = state.idempotencyMgr.CleanupStepResults(cacheCtx, execID)
			}(execID)
		}
		resumeParent()
		return nil, errors.New(errMsg)
	}

	sm.ToSuccess()

	outputCtx := make(WorkflowContext)
	for k, v := range state.wfContext {
		if !strings.HasPrefix(k, "__") && k != "item" && k != "index" &&
			k != "ai_model" && k != "ai_tool_definition" && k != "ai_memory_definition" &&
			k != "ai_embedding_definition" && k != "ai_vectorstore_definition" {
			outputCtx[k] = v
		}
	}
	outputBytes, _ := json.Marshal(outputCtx)

	if redis.Client != nil && execID != "" {
		respData := map[string]any{
			"statusCode": 200,
			"body":       string(outputBytes),
		}
		data, _ := json.Marshal(respData)
		channel := fmt.Sprintf("webhook:response:%s", execID)
		redis.Client.Publish(context.Background(), channel, data)
	}

	go e.updateExecutionState(execID, sm.Status, nil, outputBytes, time.Since(workflowStartTime).Milliseconds())

	if execID != "" && options.Mode != "single" && options.PersistenceMode == "postgres" {
		go func(execID string) {
			cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = state.idempotencyMgr.CleanupStepResults(cacheCtx, execID)
		}(execID)
	}

	go redis.IncrMetric(context.Background(), "workflows:executed")
	resumeParent()

	return state.wfContext, nil
}

// ═══════════════════════════════════════════════════════════════
// MODO SEQUENCIAL (Fase 1+2)
// ═══════════════════════════════════════════════════════════════

// runSequential processa todos os nós de uma execução em uma única goroutine,
// usando uma pilha explícita (DFS LIFO). Sem locks, sem goroutines extras.
func (e *Engine) runSequential(state *executionCtx, startNodes []string) {
	stack := make([]ExecTask, 0, len(startNodes))
	for _, id := range startNodes {
		stack = append(stack, ExecTask{State: state, NodeID: id, StepOrder: 1})
	}

	for len(stack) > 0 {
		task := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		children := e.executeNodeSync(state, task)

		for i := len(children) - 1; i >= 0; i-- {
			stack = append(stack, children[i])
		}

		if state.engineErr != nil {
			break
		}
	}
}

// executeNodeSync é a versão single-threaded de executeNode.
// Retorna a lista de tarefas filhas (próximos nós a executar).
// NÃO usa locks, NÃO usa WaitGroup. Usa Cópia Rasa para isolar mutações.
func (e *Engine) executeNodeSync(state *executionCtx, task ExecTask) []ExecTask {
	defer func() {
		if r := recover(); r != nil {
			if state.engineErr == nil {
				state.engineErr = fmt.Errorf("pânico interno no node: %v", r)
			}
			log.Printf("Engine Sequential Recovery: %v", r)
		}
	}()

	select {
	case <-state.ctx.Done():
		if state.engineErr == nil {
			state.engineErr = state.ctx.Err()
		}
		return nil
	default:
	}

	node := state.nodeMap[task.NodeID]

	// 0. Executa sub-nós conectados (modelos de IA, tools, memórias, embeddings) se ainda não executados
	for _, conn := range state.incomingConns[task.NodeID] {
		if isSubConnection(conn) {
			if _, alreadyExecuted := state.nodeOutputs[conn.FromNodeID]; !alreadyExecuted {
				fromNode := state.nodeMap[conn.FromNodeID]
				if (conn.ToPort == "tools" || conn.ToPort == "tool") && !strings.HasPrefix(fromNode.Type, "AI_TOOL_") {
					toolName := fromNode.Type
					if n, ok := fromNode.Data["name"].(string); ok && n != "" {
						toolName = n
					}
					state.nodeOutputs[conn.FromNodeID] = WorkflowContext{
						"ai_tool_definition": map[string]any{
							"type":           "action",
							"name":           toolName,
							"description":    fmt.Sprintf("Executa a ação '%s' autonomamente.", toolName),
							"targetNodeType": fromNode.Type,
							"nodeData":       fromNode.Data,
						},
					}
				} else {
					subTask := ExecTask{
						State:     state,
						NodeID:    conn.FromNodeID,
						StepOrder: task.StepOrder,
						FromNode:  "",
					}
					e.executeNodeSync(state, subTask)
				}
			}
		}
	}

	// 1. Mutations (SEM LOCK)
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
				return nil
			}
			delete(state.mergeArrivals, task.NodeID)
			inputItems = collectInputItems(task.NodeID, state.incomingConns, state.nodeOutputs)
		}
	}

	if mockData, ok := state.options.PinnedData[task.NodeID]; ok && len(inputItems) == 0 {
		inputItems = []map[string]any{mockData}
	}

	// 2. Read-only context (Cópia Profunda para evitar aliasing e side-effects globais)
	execContext := deepCopyContext(state.wfContext)

	if len(inputItems) > 0 {
		if _, ok := execContext["items"]; !ok {
			execContext["items"] = inputItems
		}
	}

	var callStack []string
	if cs, ok := state.wfContext["__callStack"].([]string); ok {
		callStack = cs
	} else if csAny, ok := state.wfContext["__callStack"].([]any); ok {
		for _, c := range csAny {
			if s, ok := c.(string); ok {
				callStack = append(callStack, s)
			}
		}
	}

	meta := ExecutionMeta{
		Self:             node.Data,
		RunIndex:         runIndex,
		ExecutionID:      state.execID,
		ResumeApproved:   state.currentExec.ResumeApproved,
		ChildExecutionID: "",
		CallStack:        callStack,
		IsTest:           state.options.IsTest,
		Mode:             state.options.Mode,
	}
	if state.currentExec.ChildExecutionID != nil && *state.currentExec.ChildExecutionID != "" {
		meta.ChildExecutionID = *state.currentExec.ChildExecutionID
	}

	startedAt := time.Now()

	targetType := node.Type
	if verVal, ok := node.Data["version"]; ok {
		var verInt int
		switch v := verVal.(type) {
		case float64:
			verInt = int(v)
		case int:
			verInt = v
		case string:
			verInt, _ = strconv.Atoi(v)
		}
		if verInt > 0 {
			vKey := fmt.Sprintf("%s:v%d", node.Type, verInt)
			if _, exists := e.executors[vKey]; exists {
				targetType = vKey
			}
		}
	}

	executorFn, ok := e.executors[targetType]
	if !ok {
		executorFn, ok = e.resolveDynamicExecutor(targetType, node.Type, state.workspaceID)
		if !ok {
			return nil
		}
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

	// 3. Pinned Data
	if pinned, isPinned := state.options.PinnedData[node.ID]; isPinned {
		newContext = deepCopyContext(pinned)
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

	// 4. Execução real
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
			StreamEmitter:  state.streamEmitter,
			DB:             e.db,
			CircuitBreaker: e.cb,
			Meta:           meta,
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
		if timeoutMs > 0 && timeoutMs <= 1000 {
			// Se o valor for pequeno (ex: 30, 60, 180), assume segundos e converte para ms
			timeoutMs = timeoutMs * 1000
		}
		if timeoutMs <= 0 {
			if node.Type == "AI_AGENT" || strings.HasPrefix(node.Type, "AI_") {
				timeoutMs = 300000 // 5 minutos para nós de IA e AI Agent
			} else {
				timeoutMs = 30000
			}
		}
		nodeCtx, cancel := context.WithTimeout(nodeTraceCtx, time.Duration(timeoutMs)*time.Millisecond)

		shouldRetry := true
		if node.Type == "HTTP_REQUEST" {
			method := strings.ToUpper(getStr(node.Data, "method", "GET"))
			if method != "GET" && method != "HEAD" && method != "OPTIONS" {
				shouldRetry = getBool(node.Data, "retryOnFail")
			}
		} else if node.Type == "LOOP" || node.Type == "IF" || node.Type == "SWITCH" || node.Type == "MERGE" || node.Type == "WAIT_APPROVAL" || node.Type == "CALL_WORKFLOW" || node.Type == "WAIT" || node.Type == "AI_AGENT" {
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
			state.hasPausedNode = true
			return nil
		}

		if newContext != nil {
			delete(newContext, "self")
			delete(newContext, "$runIndex")
			delete(newContext, "$executionID")
			delete(newContext, "$resumeApproved")
			delete(newContext, "$childExecutionID")
			delete(newContext, "__byNode")
		}

		// 5. Tratamento de erros (SEM LOCK)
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

			state.nodeOutputs[node.ID] = errOutput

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
					errNextTasks = append(errNextTasks, ExecTask{State: state, NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID})
				}
			}

			if !hasErrorBranch && getBool(node.Data, "continueOnFail") {
				for _, conn := range state.connections {
					if conn.FromNodeID == node.ID && (conn.FromPort == "main" || conn.FromPort == "") {
						hasErrorBranch = true
						errNextTasks = append(errNextTasks, ExecTask{State: state, NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID})
					}
				}
			}

			if !hasErrorBranch {
				state.hasFailedNode = true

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
							cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
						}(res, inputItems, node.ID, runIndex)
					}
					if state.options.PersistenceMode == "postgres" {
						e.asyncLogger.EnqueueStepResult(res)
					}
				}
				return nil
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
							cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
						}(res, inputItems, node.ID, runIndex)
					}
					if state.options.PersistenceMode == "postgres" {
						e.asyncLogger.EnqueueStepResult(res)
					}
				}
				return errNextTasks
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
						cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
						defer cancel()
						state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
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
			state.hasPausedNode = true
			return nil
		}
	}

	// 6. Armazenar output e calcular filhos (SEM LOCK, SEM COW)
	activePorts := []string{"main"}
	if apRaw, ok := newContext["__activePorts"]; ok {
		switch ap := apRaw.(type) {
		case []string:
			activePorts = ap
		case []any:
			activePorts = make([]string, 0, len(ap))
			for _, p := range ap {
				if s, ok := p.(string); ok {
					activePorts = append(activePorts, s)
				}
			}
		}
	} else if newContext["__parallel"] == true {
		activePorts = nil
	}

	delete(newContext, "__activePorts")
	delete(newContext, "__parallel")
	delete(newContext, "__pause")

	state.nodeOutputs[node.ID] = newContext

	varName, _ := node.Data["variableName"].(string)

	cleanVarCtx := make(map[string]any, len(newContext))
	for k, v := range newContext {
		if !strings.HasPrefix(k, "__") {
			cleanVarCtx[k] = v
		}
	}

	if varName != "" {
		state.wfContext[varName] = cleanVarCtx
	}

	for k, v := range newContext {
		if k == "item" || k == "index" || strings.HasPrefix(k, "__") {
			state.wfContext[k] = v
		}
	}

	if byNode, ok := state.wfContext["__byNode"].(map[string]any); ok {
		byNode[node.ID] = newContext
		if varName != "" {
			byNode[varName] = newContext
		}
	}

	if varName == "" {
		for k, v := range newContext {
			if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
				state.wfContext[k] = v
			}
		}
	}

	shouldStopHere := (state.options.Mode == "upto" || state.options.Mode == "single") && task.NodeID == state.options.TargetNodeID

	var nextTasks []ExecTask
	if !shouldStopHere {
		for _, conn := range state.connections {
			if conn.FromNodeID == node.ID && !isSubConnection(conn) {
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
					nextTasks = append(nextTasks, ExecTask{State: state, NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID})
				}
			}
		}
	}

	if !fromCache {
		if state.options.PersistenceMode == "postgres" {
			e.persistNodeIO(state.execID, node.ID, runIndex, inputItems, newContext)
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
					cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
					redis.IncrMetric(cacheCtx, "nodes:executed")
				}(res, inputItems, node.ID, runIndex)
			}
			if state.options.PersistenceMode == "postgres" {
				e.asyncLogger.EnqueueStepResult(res)
			}
		} else {
			go redis.IncrMetric(context.Background(), "nodes:executed")
		}
	}

	if logEntry != nil && logEntry.Status == "running" {
		if fromCache {
			e.finalizeLog(logEntry, "success", "info",
				fmt.Sprintf("Node recuperado do cache idempotente (Run %d) — execução saltada", runIndex),
				duration, newContext, "")
		} else if shouldStopHere {
			e.finalizeLog(logEntry, "success", "info", "Execução parada aqui (modo "+state.options.Mode+")", duration, newContext, "")
		} else if len(activePorts) == 0 {
			e.finalizeLog(logEntry, "success", "info", "Nenhum novo item encontrado (polling concluído sem novos eventos)", duration, newContext, "")
		} else {
			e.finalizeLog(logEntry, "success", "success", "Node executado", duration, newContext, "")
		}
	}

	if state.sseHub != nil && state.options.IsTest {
		state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: "success"})
		state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-output", ExecutionID: state.execID, NodeID: node.ID, Data: newContext})
	}

	return nextTasks
}

// Helpers usados pelos executores (getStr, getBool, getFloat, getMap) mantidos abaixo.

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

func deepCopyContext(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		if k == "__byNode" {
			// __byNode é massivo; para evitar cópia excessiva em loops,
			// usamos copy-on-write para ele dentro dos executors em vez de deep copy aqui.
			// Ou podemos clonar referências apenas.
			dst[k] = v
			continue
		}
		dst[k] = deepCopyAny(v)
	}
	return dst
}

func deepCopyAny(v any) any {
	switch val := v.(type) {
	case map[string]any:
		return deepCopyContext(val)
	case []any:
		arr := make([]any, len(val))
		for i, item := range val {
			arr[i] = deepCopyAny(item)
		}
		return arr
	case []map[string]any:
		arr := make([]map[string]any, len(val))
		for i, item := range val {
			arr[i] = deepCopyContext(item)
		}
		return arr
	default:
		return val
	}
}

// SetCustomExecutorFactory configures the factory function to build executors for custom node types.
func (e *Engine) SetCustomExecutorFactory(fn func(cnType model.CustomNodeType, config []byte) Executor) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.customExecutorFactory = fn
}

// resolveDynamicExecutor queries PostgreSQL on-demand for custom node execution configs if not cached.
func (e *Engine) resolveDynamicExecutor(targetType, baseType, workspaceID string) (Executor, bool) {
	if e.db == nil {
		return nil, false
	}

	var verNum int
	cleanType := baseType
	if strings.Contains(targetType, ":v") {
		parts := strings.Split(targetType, ":v")
		cleanType = parts[0]
		verNum, _ = strconv.Atoi(parts[1])
	}

	var customNode model.CustomNode
	query := e.db.Where("type = ? OR descriptor->>'type' = ? OR id::text = ?", cleanType, cleanType, cleanType)

	// If cleanType is formatted as NATIVE_SLUG_SHORTID or CUSTOM_SLUG_SHORTID
	if strings.HasPrefix(cleanType, "NATIVE_") || strings.HasPrefix(cleanType, "CUSTOM_") {
		parts := strings.Split(cleanType, "_")
		if len(parts) >= 3 {
			shortID := strings.ToLower(parts[len(parts)-1])
			slugName := strings.ReplaceAll(parts[1], "_", " ")
			if len(shortID) >= 3 {
				query = e.db.Where("type = ? OR descriptor->>'type' = ? OR id::text LIKE ? OR LOWER(name) = ?", cleanType, cleanType, shortID+"%", strings.ToLower(slugName))
			}
		}
	}

	if workspaceID != "" {
		query = query.Where("workspace_id = ? OR is_native = ?", workspaceID, true)
	}
	if err := query.First(&customNode).Error; err != nil {
		var ver model.CustomNodeVersion
		verQuery := e.db.Where("descriptor->>'type' = ?", cleanType)
		if strings.HasPrefix(cleanType, "NATIVE_") || strings.HasPrefix(cleanType, "CUSTOM_") {
			parts := strings.Split(cleanType, "_")
			if len(parts) >= 3 {
				slugName := strings.ReplaceAll(parts[1], "_", " ")
				verQuery = e.db.Where("descriptor->>'type' = ? OR LOWER(name) = ?", cleanType, strings.ToLower(slugName))
			}
		}
		if errVer := verQuery.Order("version desc").First(&ver).Error; errVer == nil {
			_ = e.db.Where("id = ?", ver.CustomNodeID).First(&customNode)
		} else {
			log.Printf("[Engine] Dynamic executor resolution failed for type '%s' (cleanType '%s'): %v", targetType, cleanType, err)
			return nil, false
		}
	}

	var execConfig model.JSON
	if verNum > 0 && verNum != customNode.ActiveVersion {
		var ver model.CustomNodeVersion
		if err := e.db.Where("custom_node_id = ? AND version = ?", customNode.ID, verNum).First(&ver).Error; err == nil {
			execConfig = ver.ExecutionConfig
		} else {
			execConfig = customNode.ExecutionConfig
		}
	} else {
		execConfig = customNode.ExecutionConfig
	}

	bConfig, _ := json.Marshal(execConfig)
	var exec Executor
	if e.customExecutorFactory != nil {
		exec = e.customExecutorFactory(customNode.Type, bConfig)
	}

	if exec == nil {
		log.Printf("[Engine] Factory returned nil executor for type '%s'", targetType)
		return nil, false
	}

	e.mu.Lock()
	e.executors[targetType] = exec
	if !strings.Contains(targetType, ":v") && customNode.ActiveVersion > 0 {
		vKey := fmt.Sprintf("%s:v%d", targetType, customNode.ActiveVersion)
		e.executors[vKey] = exec
	}
	e.mu.Unlock()

	return exec, true
}

// InvalidateCustomNode removes a cached dynamic executor from the engine RAM.
func (e *Engine) InvalidateCustomNode(nodeType string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.executors, nodeType)
	for k := range e.executors {
		if strings.HasPrefix(k, nodeType+":v") {
			delete(e.executors, k)
		}
	}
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

		for _, item := range arr {
			var val any
			if fieldToAggregate != "" {
				val = getValueByPath(item, fieldToAggregate)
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
		for _, item := range arr {
			if fieldToAggregate != "" {
				val := getValueByPath(item, fieldToAggregate)
				aggregatedList = append(aggregatedList, val)
			} else {
				aggregatedList = append(aggregatedList, item)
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

## `backend/internal/orchestrator/executors/ai_agent_streaming_test.go`

```go
package executors

import (
	"context"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// MockAIAgentExecutor demonstrates how LLM / AI Agent nodes use StreamEmitter
// with support for the "streaming" toggle (streaming: true / false).
func MockAIAgentExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	nodeID := params.NodeID
	nodeName := "AI Agent"
	if n, ok := params.Data["name"].(string); ok && n != "" {
		nodeName = n
	}

	streamingEnabled := true
	if s, ok := params.Data["streaming"].(bool); ok {
		streamingEnabled = s
	}

	prompt := "Qual é a capital de Angola e quantos habitantes tem?"
	thoughts := []string{
		"Identificando o país: Angola.",
		"Buscando informações sobre a capital e população...",
	}
	tokens := []string{"A ", "capital ", "de ", "Angola ", "é ", "Luanda, ", "com ", "cerca ", "de ", "9 ", "milhões ", "de ", "habitantes."}

	var emitter orchestrator.StreamEmitter
	if streamingEnabled && params.StreamEmitter != nil {
		emitter = params.StreamEmitter
	}

	// 1. Emit reasoning thoughts (if streaming is enabled)
	if emitter != nil {
		for _, thought := range thoughts {
			_ = emitter.EmitThought(nodeID, nodeName, thought)
		}
	}

	// 2. Emit Tool Call & Tool Result (e.g. database/knowledge base search)
	if emitter != nil {
		_ = emitter.EmitToolCall(nodeID, nodeName, "knowledge_search", map[string]any{"query": "capital Angola"})
		_ = emitter.EmitToolResult(nodeID, nodeName, "knowledge_search", map[string]any{"found": true, "city": "Luanda"})
	}

	// 3. Stream generated tokens in real time
	var fullResponse strings.Builder
	for _, token := range tokens {
		fullResponse.WriteString(token)
		if emitter != nil {
			_ = emitter.EmitToken(nodeID, nodeName, token)
		}
	}

	// 4. Emit completion
	if emitter != nil {
		_ = emitter.EmitDone(nodeID, nodeName, map[string]any{"finishReason": "stop", "prompt": prompt})
	}

	// 5. Always return full aggregated response in context so downstream nodes work seamlessly
	variableName := "aiAgent"
	if v, ok := params.Data["variableName"].(string); ok && v != "" {
		variableName = v
	}

	return orchestrator.WorkflowContext{
		variableName: map[string]any{
			"text":         fullResponse.String(),
			"finishReason": "stop",
		},
	}, nil
}

func TestAIAgentStreamingEnabled(t *testing.T) {
	memoryEmitter := orchestrator.NewMemoryStreamEmitter()
	ctx := context.Background()

	params := orchestrator.ExecutorParams{
		NodeID:        "node_ai_1",
		StreamEmitter: memoryEmitter,
		Data: map[string]any{
			"name":         "Agente IA",
			"variableName": "respostaIA",
			"streaming":    true,
		},
	}

	resultCtx, err := MockAIAgentExecutor(ctx, params)
	if err != nil {
		t.Fatalf("MockAIAgentExecutor failed: %v", err)
	}

	// 1. Verify workflow context has complete aggregated output
	respMap, ok := resultCtx["respostaIA"].(map[string]any)
	if !ok || respMap["text"] != "A capital de Angola é Luanda, com cerca de 9 milhões de habitantes." {
		t.Fatalf("unexpected context output: %+v", resultCtx)
	}

	// 2. Verify streaming chunks were emitted in order
	// 2 thoughts + 1 tool_call + 1 tool_result + 13 tokens + 1 done = 18 chunks
	if len(memoryEmitter.Chunks) != 18 {
		t.Fatalf("expected 18 stream chunks, got %d", len(memoryEmitter.Chunks))
	}

	if memoryEmitter.Chunks[0].Type != orchestrator.ChunkTypeThought {
		t.Errorf("expected chunk 0 to be thought, got %s", memoryEmitter.Chunks[0].Type)
	}
	if memoryEmitter.Chunks[2].Type != orchestrator.ChunkTypeToolCall {
		t.Errorf("expected chunk 2 to be tool_call, got %s", memoryEmitter.Chunks[2].Type)
	}
	if memoryEmitter.Chunks[4].Type != orchestrator.ChunkTypeToken || memoryEmitter.Chunks[4].Content != "A " {
		t.Errorf("expected chunk 4 to be token 'A ', got %+v", memoryEmitter.Chunks[4])
	}
	if memoryEmitter.Chunks[17].Type != orchestrator.ChunkTypeDone {
		t.Errorf("expected last chunk to be done, got %s", memoryEmitter.Chunks[17].Type)
	}
}

func TestAIAgentStreamingDisabled(t *testing.T) {
	memoryEmitter := orchestrator.NewMemoryStreamEmitter()
	ctx := context.Background()

	params := orchestrator.ExecutorParams{
		NodeID:        "node_ai_2",
		StreamEmitter: memoryEmitter,
		Data: map[string]any{
			"name":         "Agente IA",
			"variableName": "respostaIA",
			"streaming":    false, // Streaming explicitly disabled by user
		},
	}

	resultCtx, err := MockAIAgentExecutor(ctx, params)
	if err != nil {
		t.Fatalf("MockAIAgentExecutor failed: %v", err)
	}

	// 1. Verify workflow context STILL has the complete aggregated output
	respMap, ok := resultCtx["respostaIA"].(map[string]any)
	if !ok || respMap["text"] != "A capital de Angola é Luanda, com cerca de 9 milhões de habitantes." {
		t.Fatalf("unexpected context output: %+v", resultCtx)
	}

	// 2. Verify NO streaming chunks were emitted because streaming was toggled OFF
	if len(memoryEmitter.Chunks) != 0 {
		t.Fatalf("expected 0 stream chunks when streaming is disabled, got %d", len(memoryEmitter.Chunks))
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

	execID := params.Meta.ExecutionID
	if execID == "" {
		return nil, fmt.Errorf("execution ID do pai não encontrado no Meta")
	}

	if params.Meta.ResumeApproved {
		childExecID := params.Meta.ChildExecutionID
		if childExecID == "" {
			return nil, fmt.Errorf("resume activo mas childExecutionID não encontrado no Meta")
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
	callStack := params.Meta.CallStack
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

	for k, v := range params.Context {
		if k != "__callStack" && k != "__byNode" {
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

	execID := params.Meta.ExecutionID

	safeContext := make(map[string]any)
	for k, v := range params.Context {
		// Otimização: Não duplicar 'items' no safeContext.
		// Eles já são passados separadamente para o sandbox via opts.Input.
		// Ter o array 'items' no contexto global causa json.Marshal duplicado e pesado.
		if !strings.HasPrefix(k, "__") && k != "items" {
			safeContext[k] = v
		}
	}
	// Mantém as variáveis especiais do sandbox acessíveis via $context no JS
	safeContext["$runIndex"] = params.Meta.RunIndex
	safeContext["$executionID"] = params.Meta.ExecutionID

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

## `backend/internal/orchestrator/executors/collect.go`

```go
package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// CollectExecutor acumula valores entre re-execuções do mesmo node (ex: dentro de um LOOP).
func CollectExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	stateKey := "__collectState_" + params.NodeID

	var acc []any
	// Tenta carregar o estado acumulado de iterações anteriores
	if existing, ok := params.Context[stateKey].([]any); ok {
		acc = existing
	}

	fieldPath := cleanPath(getStr(params.Data, "fieldToCollect", ""))

	var toAppend any
	if len(params.InputItems) > 0 {
		if fieldPath != "" {
			toAppend = getValueByPath(params.InputItems[0], fieldPath)
		} else {
			toAppend = params.InputItems[0]
		}
	}

	if toAppend != nil {
		acc = append(acc, toAppend)
	}

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "collected"
	}

	// Retornamos apenas a variável nomeada e o estado interno.
	// O estado interno é lido pelo motor (via params.Context) na próxima iteração,
	// mas não precisa de aparecer como output "limpo" do node.
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		stateKey:        acc, // Estado interno para a próxima iteração
		varName:         acc, // Lista atualizada acessível para os próximos nodes
	}, nil
}
```

---

## `backend/internal/orchestrator/executors/context_utils.go`

```go
package executors

import (
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

	"github.com/tidwall/sjson"
)

// getArrayFromContext busca um array num path do contexto sem usar json.Marshal (Otimização de Performance)
func getArrayFromContext(ctx map[string]any, path string) ([]any, error) {
	if path == "" {
		path = "items"
	}
	path = cleanPath(path)
	parts := strings.Split(path, ".")

	var current any = ctx
	for _, part := range parts {
		if part == "" || current == nil {
			return nil, nil
		}
		if idx, err := strconv.Atoi(part); err == nil {
			if arr, ok := current.([]any); ok && idx >= 0 && idx < len(arr) {
				current = arr[idx]
			} else {
				return nil, nil
			}
		} else {
			if m, ok := current.(map[string]any); ok {
				current = m[part]
			} else {
				return nil, nil
			}
		}
	}

	if arr, ok := current.([]any); ok {
		return arr, nil
	}
	// Fallback para arrays que foram desserializados como []map[string]any
	if arr, ok := current.([]map[string]any); ok {
		res := make([]any, len(arr))
		for i, v := range arr {
			res[i] = v
		}
		return res, nil
	}
	return nil, nil
}

// getValueByPath busca um valor primitivo/objeto num path sem usar json.Marshal
func getValueByPath(current any, path string) any {
	if path == "" {
		return current
	}
	path = cleanPath(path)
	parts := strings.Split(path, ".")

	for _, part := range parts {
		if part == "" || current == nil {
			return nil
		}
		if idx, err := strconv.Atoi(part); err == nil {
			if arr, ok := current.([]any); ok && idx >= 0 && idx < len(arr) {
				current = arr[idx]
			} else {
				return nil
			}
		} else {
			if m, ok := current.(map[string]any); ok {
				current = m[part]
			} else {
				return nil
			}
		}
	}
	return current
}

// setPathInContext insere um valor num path do contexto usando Copy-on-Write (COW) para os mapas aninhados.
// Isso previne "fatal error: concurrent map writes" em mapas de contexto (ex: SWITCH).
func setPathInContext(ctx map[string]any, path string, value any) map[string]any {
	if path == "" {
		path = "items"
	}
	path = cleanPath(path)

	// Otimização: Tenta atravessar o mapa nativamente para evitar json.Marshal
	parts := strings.Split(path, ".")
	if len(parts) > 0 {
		// current sempre aponta para o mapa que estamos modificando no momento
		current := ctx

		for i := 0; i < len(parts)-1; i++ {
			part := parts[i]
			if part == "" {
				continue
			}

			// Se for índice de array, o sjson lida melhor
			if _, err := strconv.Atoi(part); err == nil {
				return sjsonSet(ctx, path, value)
			}

			// Pega o próximo nível
			next, ok := current[part].(map[string]any)
			if !ok {
				// Não existe, cria um novo mapa vazio
				newMap := make(map[string]any)
				current[part] = newMap
				current = newMap
			} else {
				// ==========================================================
				// COPY-ON-WRITE (COW) REAL:
				// Existe! Mas em vez de usar o mesmo ponteiro (que é compartilhado
				// com o estado global), CLONAMOS o mapa para isolar a escrita.
				// Isso previne race conditions e crashes no Go (concurrent map writes).
				// ==========================================================
				copiedMap := make(map[string]any, len(next))
				for k, v := range next {
					copiedMap[k] = v
				}

				// O pai agora aponta para a CÓPIA, não mais para o original
				current[part] = copiedMap

				// Descemos para a cópia, isolando o caminho
				current = copiedMap
			}
		}

		lastPart := parts[len(parts)-1]
		if _, err := strconv.Atoi(lastPart); err == nil {
			return sjsonSet(ctx, path, value)
		}

		// Finalmente, seta o valor no mapa clonado e isolado
		current[lastPart] = value
		return ctx
	}

	return sjsonSet(ctx, path, value)
}

func sjsonSet(ctx map[string]any, path string, value any) map[string]any {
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

// cleanPath limpa {{ }} e converte colchetes [0] para pontos .0
func cleanPath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "{{", "")
	path = strings.ReplaceAll(path, "}}", "")
	path = strings.TrimSpace(path)
	path = strings.ReplaceAll(path, "[", ".")
	path = strings.ReplaceAll(path, "]", "")

	// Remove espaços em branco ao redor dos pontos para evitar chaves inválidas
	path = strings.ReplaceAll(path, " . ", ".")
	path = strings.ReplaceAll(path, " .", ".")
	path = strings.ReplaceAll(path, ". ", ".")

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

## `backend/internal/orchestrator/executors/custom_code.go`

```go
package executors

import (
	"context"
	"fmt"

	"github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
)

// NewCustomCodeExecutor creates an executor for custom nodes of type CODE.
// Accepts executionConfig as a JSON object {"code": "..."} or direct raw JS string.
func NewCustomCodeExecutor(executionConfig []byte) orchestrator.Executor {
	var codeStr string

	// Try unmarshaling as JSON map first
	var config map[string]any
	if err := json.Unmarshal(executionConfig, &config); err == nil {
		if c, ok := config["code"].(string); ok {
			codeStr = c
		}
	}

	// If codeStr is still empty, try unmarshaling as direct string or raw bytes
	if codeStr == "" {
		var s string
		if err := json.Unmarshal(executionConfig, &s); err == nil {
			codeStr = s
		} else {
			codeStr = string(executionConfig)
		}
	}

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		if params.Data == nil {
			params.Data = make(map[string]any)
		}
		if _, ok := params.Data["code"]; !ok {
			params.Data["code"] = codeStr
		}

		// Inject Credentials into $credentials for QuickJS sandbox
		credID := getStr(params.Data, "credentialId", "")
		if credID != "" && params.DB != nil {
			var cred model.Credential
			if err := params.DB.Unscoped().Where("id = ? AND workspace_id = ?", credID, params.WorkspaceID).First(&cred).Error; err == nil {
				credentialsMap := make(map[string]any)
				
				if cred.Type == "oauth2" {
					token, err := oauthmanager.GetValidToken(params.DB, &cred)
					if err == nil {
						// Inject the token with predictable keys so the JS code can easily access it
						credentialsMap["access_token"] = token
						credentialsMap["token"] = token
						credentialsMap[cred.Provider] = token
						credentialsMap[cred.Name] = token
					} else {
						fmt.Printf("[CUSTOM_CODE] Falha ao obter token OAuth2: %v\n", err)
					}
				} else {
					if dec, err := encryption.Decrypt(cred.Value); err == nil {
						var credJSON map[string]any
						if err := json.Unmarshal([]byte(dec), &credJSON); err == nil {
							credentialsMap[cred.Name] = credJSON
							// Inject all JSON properties into the root for easier access
							for k, v := range credJSON {
								credentialsMap[k] = v
							}
						} else {
							credentialsMap[cred.Name] = dec
						}
					}
				}
				params.Context["$credentials"] = credentialsMap
			}
		}

		// Inject Node UI Parameters into $params for QuickJS sandbox
		// We exclude "code" and "credentialId" to keep it clean, but include everything else.
		cleanParams := make(map[string]any)
		for k, v := range params.Data {
			if k != "code" && k != "credentialId" {
				cleanParams[k] = v
			}
		}
		params.Context["$params"] = cleanParams

		return CodeExecutor(ctx, params)
	}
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

## `backend/internal/orchestrator/executors/custom_triggers.go`

```go
package executors

import (
	"context"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// NewCustomWebhookTriggerExecutor envia o contexto do webhook adiante
func NewCustomWebhookTriggerExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		// O webhook handler já injeta os dados no contexto antes de chamar o engine.
		// Aqui poderíamos injetar defaults do config estático se necessário.
		return WebhookTrigger(ctx, params)
	}
}

// NewCustomPollingTriggerExecutor funde a config estática com a dinâmica do usuário
func NewCustomPollingTriggerExecutor(executionConfig []byte) orchestrator.Executor {
	var config map[string]any
	_ = json.Unmarshal(executionConfig, &config)

	return func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
		if params.Data == nil {
			params.Data = make(map[string]any)
		}
		// Faz o merge da config estática (definida pelo criador do node)
		// com a dinâmica (preenchida pelo usuário no canvas)
		for k, v := range config {
			if _, exists := params.Data[k]; !exists {
				params.Data[k] = v
			}
		}
		return PollingTrigger(ctx, params)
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

	// 1. Busca o valor bruto no caminho especificado
	rawVal := getValueByPath(params.Context, arrayPath)

	var itemsToProcess []map[string]any
	var isSingleObject bool = false

	// 2. Descobre se é Array, Objeto Único ou Nulo (A MÁGICA DA UX AQUI)
	if arr, ok := rawVal.([]any); ok {
		// É um Array: processa normalmente cada item
		for _, itemAny := range arr {
			if item, ok := itemAny.(map[string]any); ok {
				itemsToProcess = append(itemsToProcess, item)
			} else {
				// Se for um primitivo dentro do array, envolve num objeto para não quebrar
				itemsToProcess = append(itemsToProcess, map[string]any{"value": itemAny})
			}
		}
	} else if obj, ok := rawVal.(map[string]any); ok {
		// É um Objeto Único (O CASO DO SEU USUÁRIO)!
		// Transformamos em um array de 1 posição apenas para reutilizar a lógica abaixo
		isSingleObject = true
		itemsToProcess = append(itemsToProcess, obj)
	} else if rawVal == nil {
		// O caminho não existe, vamos criar um objeto novo para receber os campos
		isSingleObject = true
		itemsToProcess = append(itemsToProcess, make(map[string]any))
	} else {
		// É um valor primitivo (string, número, booleano)
		isSingleObject = true
		itemsToProcess = append(itemsToProcess, map[string]any{"value": rawVal})
	}

	// Prepara o contexto base seguro UMA ÚNICA VEZ fora do loop de itens
	baseCtx := make(map[string]any)
	for k, v := range params.Context {
		if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
			baseCtx[k] = v
		}
	}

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
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
		if strings.HasPrefix(val, "{") || strings.HasPrefix(val, "[") {
			var j any
			if json.Unmarshal([]byte(val), &j) == nil {
				return j
			}
		}
		return val
	}

	processField := func(fMap map[string]any, itemCtx map[string]any, targetItem map[string]any) {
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
				castedVal := smartCast(rendered)
				targetItem[fieldName] = castedVal
				itemCtx[fieldName] = castedVal // Permite encadeamento campo→campo
			} else {
				targetItem[fieldName] = val
				itemCtx[fieldName] = val
			}
		} else {
			targetItem[fieldName] = val
			itemCtx[fieldName] = val
		}
	}

	var result []any

	// Processa todos os itens (seja 1 objeto ou um array de N objetos)
	for _, item := range itemsToProcess {
		itemCtx := make(map[string]any, len(baseCtx)+len(item))
		for k, v := range baseCtx {
			itemCtx[k] = v
		}
		for k, v := range item {
			itemCtx[k] = v
		}

		if rawFields, ok := params.Data["fields"]; ok {
			switch fields := rawFields.(type) {
			case []any:
				for _, fItem := range fields {
					if fMap, ok := fItem.(map[string]any); ok {
						processField(fMap, itemCtx, item)
					}
				}
			case map[string]any:
				_, hasName := fields["name"]
				_, hasKey := fields["key"]
				if hasName || hasKey {
					processField(fields, itemCtx, item)
				} else {
					for _, v := range fields {
						if fMap, ok := v.(map[string]any); ok {
							processField(fMap, itemCtx, item)
						}
					}
				}
			}
		}

		result = append(result, item)
	}

	// 3. Monta o contexto final preservando o que já existia (Evita a catástrofe)
	newCtx := make(map[string]any)
	for k, v := range params.Context {
		if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
			newCtx[k] = v
		}
	}

	// 4. Decide como devolver o resultado (Array ou Objeto Único)
	var finalValue any
	if isSingleObject {
		if len(result) > 0 {
			finalValue = result[0] // Desempacota de volta para Objeto Único
		} else {
			finalValue = nil
		}
	} else {
		finalValue = result // Mantém como Array
	}

	newCtx = setPathInContext(newCtx, arrayPath, finalValue)
	newCtx["__activePorts"] = []string{"main"}

	return newCtx, nil
}
```

---

## `backend/internal/orchestrator/executors/edit_fields_test.go`

```go
package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestEditFieldsExecutor(t *testing.T) {
	ctx := context.Background()

	t.Run("ChainedFieldsAndGlobalContext", func(t *testing.T) {
		// Contexto global do workflow
		workflowCtx := orchestrator.WorkflowContext{
			"items": []any{
				map[string]any{"first_name": "Gelson", "id": 101},
			},
			"apiResponse": map[string]any{
				"status": 200,
			},
		}

		// Configuração do Node EDIT_FIELDS
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"arrayPath": "items",
				"fields": []any{
					// Campo 1: Usa um valor do próprio item
					map[string]any{"name": "fullName", "value": "{{first_name}} Costa"},
					// Campo 2: Usa o Campo 1 que acabou de ser criado (encadeamento)
					map[string]any{"name": "greeting", "value": "Hello {{fullName}}!"},
					// Campo 3: Usa uma variável global do contexto
					map[string]any{"name": "apiStatus", "value": "API returned {{apiResponse.status}}"},
				},
			},
		}

		result, err := EditFieldsExecutor(ctx, params)
		if err != nil {
			t.Fatalf("EditFieldsExecutor falhou: %v", err)
		}

		itemsRaw, ok := result["items"].([]any)
		if !ok || len(itemsRaw) != 1 {
			t.Fatalf("Esperado 1 item no resultado, obteve %v", result["items"])
		}

		item, ok := itemsRaw[0].(map[string]any)
		if !ok {
			t.Fatalf("Item não é um map: %v", itemsRaw[0])
		}

		// Valida campo 1 (original + string append)
		if item["fullName"] != "Gelson Costa" {
			t.Errorf("Esperado fullName 'Gelson Costa', obteve %v", item["fullName"])
		}

		// Valida campo 2 (encadeamento: leu o campo 1 criado no mesmo node)
		if item["greeting"] != "Hello Gelson Costa!" {
			t.Errorf("Esperado greeting 'Hello Gelson Costa!', obteve %v", item["greeting"])
		}

		// Valida campo 3 (leu contexto global)
		if item["apiStatus"] != "API returned 200" {
			t.Errorf("Esperado apiStatus 'API returned 200', obteve %v", item["apiStatus"])
		}
	})
}
```

---

## `backend/internal/orchestrator/executors/expr_cache.go`

```go
package executors

import (
	"sync"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// exprCache evita a recompilação de scripts expr-lang a cada execução de nó.
// A compilação faz parsing e type-checking completos, o que é muito custoso em loops (ex: IF/FILTER sobre arrays).
var exprCache sync.Map

// CompileCached compila a expressão uma única vez e reutiliza o *vm.Program compilado.
// Nota: O cache é feito pela string do script. Assume-se que scripts idênticos operam sob o mesmo formato de environment.
func CompileCached(script string, env any, opts ...expr.Option) (*vm.Program, error) {
	if p, ok := exprCache.Load(script); ok {
		return p.(*vm.Program), nil
	}

	allOpts := append([]expr.Option{expr.Env(env)}, opts...)
	program, err := expr.Compile(script, allOpts...)
	if err != nil {
		return nil, err
	}

	exprCache.Store(script, program)
	return program, nil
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

	program, err := CompileCached(scriptStr, env)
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
	program, err := CompileCached(condExpr, env, expr.AsBool())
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
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/oauthmanager"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
)

func isPrivateOrMetadataIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

func newSecureDialer(allowPrivateNetwork bool) *net.Dialer {
	return &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(network, address string, c syscall.RawConn) error {
			if allowPrivateNetwork {
				return nil
			}
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				host = address
			}
			if host == "169.254.169.254" || host == "metadata.google.internal" || host == "localhost" {
				return fmt.Errorf("SSRF guard: connection to metadata or local address blocked (%s)", host)
			}
			if ip := net.ParseIP(host); ip != nil {
				if isPrivateOrMetadataIP(ip) {
					return fmt.Errorf("SSRF guard: connection to private IP blocked (%s)", host)
				}
			}
			return nil
		},
	}
}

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
					params.Context["__credential"] = map[string]any{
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
						params.Context["__credential"] = credMap
					} else {
						params.Context["__credential"] = map[string]any{"value": dec}
					}
				}
			}
		}
	}
	defer delete(params.Context, "__credential")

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
	var binaryResult map[string]any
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
			switch contentType {
			case "binary":
				propName := getStr(data, "binaryPropertyToSend", "data")
				binObj, found := getBinaryObjectFromContext(params.Context, propName)
				if found && binObj.StoragePath != "" {
					stream, err := storage.ReadStream(ctx, binObj.StoragePath)
					if err != nil {
						return nil, fmt.Errorf("failed to open binary stream from $binary.%s: %w", propName, err)
					}
					bodyReader = stream
					if binObj.MimeType != "" {
						contentType = binObj.MimeType
					} else {
						contentType = "application/octet-stream"
					}
				} else {
					return nil, fmt.Errorf("binary property $binary.%s not found in workflow context", propName)
				}
			case "multipart/form-data":
				var b bytes.Buffer
				writer := multipart.NewWriter(&b)
				if mFields := getMultipartFields(data, "multipartFields"); len(mFields) > 0 {
					for _, mf := range mFields {
						renderedVal, _ := template.Render(mf.Value, params.Context)
						if mf.Type == "file" {
							// Check if renderedVal references a $binary property
							trimmedVal := strings.TrimPrefix(renderedVal, "$binary.")
							if binObj, found := getBinaryObjectFromContext(params.Context, trimmedVal); found && binObj.StoragePath != "" {
								binStream, err := storage.ReadStream(ctx, binObj.StoragePath)
								if err == nil {
									part, err := writer.CreateFormFile(mf.Name, binObj.FileName)
									if err == nil {
										_, _ = io.Copy(part, binStream)
									}
									binStream.Close()
								}
							} else {
								file, err := os.Open(renderedVal)
								if err == nil {
									part, err := writer.CreateFormFile(mf.Name, filepath.Base(renderedVal))
									if err == nil {
										_, _ = io.Copy(part, file)
									}
									file.Close()
								}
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
					default:
						bodyReader = strings.NewReader(renderedBody)
					}
				}
			}
		} else if !sendBody && (method == "POST" || method == "PUT" || method == "PATCH") && data["body"] != nil {
			var legacyBody string
			if str, ok := data["body"].(string); ok {
				legacyBody = str
			} else if b, err := json.Marshal(data["body"]); err == nil {
				legacyBody = string(b)
			}
			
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
			default:
				if contentType != "" {
					req.Header.Set("Content-Type", contentType)
				}
			}
		} else if (method == "POST" || method == "PUT" || method == "PATCH") && bodyReader != nil {
			if contentType != "" {
				req.Header.Set("Content-Type", contentType)
			} else {
				req.Header.Set("Content-Type", "application/json")
			}
		}

		sendHeaders := getBool(data, "sendHeaders")
		if !sendHeaders && data["headers"] != nil {
			sendHeaders = true // Allow passing headers without explicitly setting sendHeaders=true (for $http sandbox)
		}
		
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

		// ── HTTP Client (Com Secure Dialer Anti-SSRF e Keep-Alive) ────────
		allowPrivateNetwork := getBool(data, "allowPrivateNetwork")
		transport := &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			DialContext:         newSecureDialer(allowPrivateNetwork).DialContext,
		}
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
		} else {
			client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				if maxRedirects > 0 && len(via) >= maxRedirects {
					return fmt.Errorf("max redirects (%d) exceeded", maxRedirects)
				}
				if !allowPrivateNetwork {
					h := req.URL.Hostname()
					if h == "169.254.169.254" || h == "metadata.google.internal" || h == "localhost" || h == "127.0.0.1" || h == "0.0.0.0" {
						return fmt.Errorf("SSRF guard: redirect to metadata or local address blocked (%s)", h)
					}
					if ip := net.ParseIP(h); ip != nil && isPrivateOrMetadataIP(ip) {
						return fmt.Errorf("SSRF guard: redirect to private IP blocked (%s)", h)
					}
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

		respContentType := resp.Header.Get("Content-Type")
		isBinaryFormat := responseFormat == "binary" || (responseFormat == "autodetect" && isBinaryContentType(respContentType))

		var responseData any

		if isBinaryFormat && resp.StatusCode < 400 {
			// Stream response directly to Blob Storage (zero RAM overhead, 64KB chunks)
			execID := getStr(params.Context, "__executionId", "exec_direct")
			fileName := extractFileName(resp, renderedURL)
			binPropName := getStr(data, "binaryPropertyName", "data")

			binObj, err := storage.SaveStream(ctx, execID, fileName, respContentType, resp.Body)
			if err != nil {
				if continueOnFail {
					return buildErrorResult(params.Context, variableName, err), nil
				}
				return nil, fmt.Errorf("failed to stream binary response to storage: %w", err)
			}

			binaryResult = map[string]any{
				binPropName: binObj,
			}
			responseData = fmt.Sprintf("[Binary File: %s (%d bytes)]", binObj.FileName, binObj.FileSize)
		} else {
			respBody, err := io.ReadAll(resp.Body)
			if err != nil {
				if continueOnFail {
					return buildErrorResult(params.Context, variableName, err), nil
				}
				return nil, fmt.Errorf("failed to read response body from %s: %w", renderedURL, err)
			}

			// ── Parse Response ───────────────────────────────────────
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

			if resp.StatusCode >= 400 {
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
				return nil, &orchestrator.WorkflowError{
					Message: fmt.Sprintf("HTTP %d: %s ao chamar URL %s\n\n[Body Enviado]:\n%s\n\n[Resposta da API]:\n%s", resp.StatusCode, resp.Status, renderedURL, finalRenderedBody, string(respBody)),
					Output: orchestrator.WorkflowContext{
						"httpResponse": httpResponse,
					},
				}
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
			params.Context["__paginationToken"] = tokenStr

			// Se o token for uma URL completa, substitui a URL do node
			if strings.HasPrefix(tokenStr, "http") {
				data["url"] = tokenStr
			} else if !strings.Contains(rawURL, "__paginationToken") {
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

	resultContext := orchestrator.WorkflowContext{
		"httpResponse": lastHttpResponse,
	}
	if binaryResult != nil {
		resultContext["$binary"] = binaryResult
	}

	return resultContext, nil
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

func isBinaryContentType(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(ct))
	if ct == "" {
		return false
	}
	// Binary media types that should stream directly to storage
	if strings.HasPrefix(ct, "image/") ||
		strings.HasPrefix(ct, "video/") ||
		strings.HasPrefix(ct, "audio/") ||
		strings.HasPrefix(ct, "application/pdf") ||
		strings.HasPrefix(ct, "application/zip") ||
		strings.HasPrefix(ct, "application/x-zip") ||
		strings.HasPrefix(ct, "application/gzip") ||
		strings.HasPrefix(ct, "application/octet-stream") ||
		strings.HasPrefix(ct, "application/vnd.") ||
		strings.HasPrefix(ct, "application/msword") {
		return true
	}
	return false
}

func extractFileName(resp *http.Response, targetURL string) string {
	cd := resp.Header.Get("Content-Disposition")
	if cd != "" {
		_, params, err := mime.ParseMediaType(cd)
		if err == nil {
			if filename, ok := params["filename*"]; ok && filename != "" {
				parts := strings.SplitN(filename, "''", 2)
				if len(parts) == 2 {
					return parts[1]
				}
				return filename
			}
			if filename, ok := params["filename"]; ok && filename != "" {
				return filename
			}
		}
	}

	parsed, err := url.Parse(targetURL)
	if err == nil && parsed.Path != "" && parsed.Path != "/" {
		base := filepath.Base(parsed.Path)
		if base != "" && base != "." && base != "/" {
			return base
		}
	}

	ext := ".bin"
	ct := resp.Header.Get("Content-Type")
	if exts, err := mime.ExtensionsByType(ct); err == nil && len(exts) > 0 {
		ext = exts[0]
	}
	return "download" + ext
}

func getBinaryObjectFromContext(ctx orchestrator.WorkflowContext, propName string) (storage.BinaryObject, bool) {
	if ctx == nil {
		return storage.BinaryObject{}, false
	}

	// 1. Look directly in root $binary
	if binMap, ok := ctx["$binary"].(map[string]any); ok {
		if rawObj, exists := binMap[propName]; exists {
			return parseBinaryObject(rawObj)
		}
	}

	// 2. Look in nested node contexts (e.g. context[nodeName]["$binary"][propName])
	for _, v := range ctx {
		if subMap, ok := v.(map[string]any); ok {
			if binMap, ok := subMap["$binary"].(map[string]any); ok {
				if rawObj, exists := binMap[propName]; exists {
					return parseBinaryObject(rawObj)
				}
			}
		}
	}

	return storage.BinaryObject{}, false
}

func parseBinaryObject(raw any) (storage.BinaryObject, bool) {
	if raw == nil {
		return storage.BinaryObject{}, false
	}
	if b, ok := raw.(storage.BinaryObject); ok {
		return b, true
	}
	if m, ok := raw.(map[string]any); ok {
		bJSON, err := json.Marshal(m)
		if err == nil {
			var obj storage.BinaryObject
			if err := json.Unmarshal(bJSON, &obj); err == nil && obj.StoragePath != "" {
				return obj, true
			}
		}
	}
	return storage.BinaryObject{}, false
}
```

---

## `backend/internal/orchestrator/executors/http_request_binary_test.go`

```go
package executors

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
)

func TestHTTPBinaryDownloadAndUpload(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "autoyetu_http_blob_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	fs, _ := storage.NewFilesystemAdapter(tempDir)
	storage.SetDefaultAdapter(fs)

	// Create test binary data (256 KB)
	testPayload := make([]byte, 256*1024)
	for i := range testPayload {
		testPayload[i] = byte((i * 7) % 256)
	}
	expectedHash := sha256.Sum256(testPayload)

	var uploadedBytes []byte

	// Mock HTTP Server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", `attachment; filename="relatorio_anual.pdf"`)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(testPayload)
			return
		}

		if r.Method == "POST" {
			data, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			uploadedBytes = data
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": true, "bytesReceived": ` + string(rune(len(data))) + `}`))
			return
		}
	}))
	defer ts.Close()

	ctx := context.Background()
	execID := "exec_http_test_1"

	// ── 1. TEST DOWNLOAD (Streaming to Storage) ─────────────────
	downloadParams := orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{
			"__executionId": execID,
		},
		Data: map[string]any{
			"method":              "GET",
			"url":                 ts.URL,
			"responseFormat":      "binary",
			"binaryPropertyName":  "documento",
			"allowPrivateNetwork": true,
		},
	}

	resultCtx, err := HTTPRequest(ctx, downloadParams)
	if err != nil {
		t.Fatalf("HTTPRequest download failed: %v", err)
	}

	binMap, ok := resultCtx["$binary"].(map[string]any)
	if !ok || binMap["documento"] == nil {
		t.Fatalf("expected $binary.documento in output context, got: %v", resultCtx)
	}

	binObj, ok := binMap["documento"].(storage.BinaryObject)
	if !ok {
		t.Fatalf("expected storage.BinaryObject type, got %T", binMap["documento"])
	}

	if binObj.FileName != "relatorio_anual.pdf" {
		t.Errorf("expected filename relatorio_anual.pdf, got %s", binObj.FileName)
	}
	if binObj.MimeType != "application/pdf" {
		t.Errorf("expected application/pdf, got %s", binObj.MimeType)
	}
	if binObj.FileSize != int64(len(testPayload)) {
		t.Errorf("expected size %d, got %d", len(testPayload), binObj.FileSize)
	}

	// Verify content from storage
	rStream, err := storage.ReadStream(ctx, binObj.StoragePath)
	if err != nil {
		t.Fatalf("failed to read downloaded stream: %v", err)
	}
	downloadedData, _ := io.ReadAll(rStream)
	_ = rStream.Close()

	downloadHash := sha256.Sum256(downloadedData)
	if hex.EncodeToString(downloadHash[:]) != hex.EncodeToString(expectedHash[:]) {
		t.Fatalf("downloaded file corrupted! SHA256 mismatch")
	}

	// ── 2. TEST UPLOAD (Streaming from $binary to HTTP Server) ───
	uploadParams := orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{
			"__executionId": execID,
			"$binary": map[string]any{
				"documento": binObj,
			},
		},
		Data: map[string]any{
			"method":               "POST",
			"url":                  ts.URL,
			"sendBody":             true,
			"contentType":          "binary",
			"binaryPropertyToSend": "documento",
			"allowPrivateNetwork":  true,
		},
	}

	_, err = HTTPRequest(ctx, uploadParams)
	if err != nil {
		t.Fatalf("HTTPRequest upload failed: %v", err)
	}

	if len(uploadedBytes) != len(testPayload) {
		t.Errorf("uploaded length mismatch: expected %d, got %d", len(testPayload), len(uploadedBytes))
	}

	uploadedHash := sha256.Sum256(uploadedBytes)
	if hex.EncodeToString(uploadedHash[:]) != hex.EncodeToString(expectedHash[:]) {
		t.Fatalf("uploaded file corrupted! SHA256 mismatch")
	}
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

		program, err := CompileCached(condExpr, env, expr.AsBool())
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
		result = arr
	} else if keep == "last" {
		result = arr[len(arr)-maxItems:]
	} else {
		result = arr[:maxItems]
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

		arr, err := getArrayFromContext(params.Context, inputPath)
		if err != nil || len(arr) == 0 {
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

		state = map[string]any{
			"items": arr,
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

	// Se terminou de iterar, ativa a porta "done".
	// Não devolvemos o array original para não poluir/sobrescrever o contexto global.
	// O array original já está acessível na sua variável de origem (ex: {{$users}}).
	// Quaisquer dados agregados durante o loop já foram guardados pelo node COLLECT.
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"done"},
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
	goredis "github.com/redis/go-redis/v9"
	"github.com/tidwall/gjson"
)

func PollingTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	httpResult, err := HTTPRequest(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("polling http request failed: %w", err)
	}

	itemsPath := cleanPath(getStr(data, "itemsPath", "@this"))
	idPath := cleanPath(getStr(data, "idPath", "id"))
	varName := getStr(data, "variableName", "polling")

	httpResp, ok := httpResult["httpResponse"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("httpResponse object not found in polling http result")
	}

	respData := httpResp["data"]
	if respData == nil {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	jsonBytes, err := json.Marshal(respData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal http response for jsonpath: %w", err)
	}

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
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

	isTest, _ := params.Context["__isTest"].(bool)
	if isTest {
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

	redisKey := fmt.Sprintf("polling:%s:%s", params.WorkflowID, params.NodeID)

	var newItems []map[string]any
	var newIDs []string

	if redis.Client != nil {
		idsToCheck := make([]string, 0, len(items))
		itemsWithIDs := make([]gjson.Result, 0, len(items))
		itemsWithoutIDs := make([]gjson.Result, 0)

		for _, item := range items {
			idRes := item.Get(idPath)
			if !idRes.Exists() {
				itemsWithoutIDs = append(itemsWithoutIDs, item)
				continue
			}
			idsToCheck = append(idsToCheck, idRes.String())
			itemsWithIDs = append(itemsWithIDs, item)
		}

		// Processa itens sem ID diretamente (não dá para deduplicar)
		for _, item := range itemsWithoutIDs {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				newItems = append(newItems, itemMap)
			}
		}

		// Otimização: Checa todos os IDs no Redis de uma vez usando Pipeline
		if len(idsToCheck) > 0 {
			pipe := redis.Client.Pipeline()
			cmds := make([]*goredis.BoolCmd, len(idsToCheck))
			for i, id := range idsToCheck {
				cmds[i] = pipe.SIsMember(ctx, redisKey, id)
			}
			_, err := pipe.Exec(ctx)
			if err != nil && err != goredis.Nil {
				log.Printf("Polling Trigger: Erro ao acessar Redis em lote: %v. Processando todos.", err)
				for _, item := range itemsWithIDs {
					var itemMap map[string]any
					if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
						newItems = append(newItems, itemMap)
						newIDs = append(newIDs, item.Get(idPath).String())
					}
				}
			} else {
				for i, cmd := range cmds {
					if !cmd.Val() {
						var itemMap map[string]any
						if err := json.Unmarshal([]byte(itemsWithIDs[i].Raw), &itemMap); err == nil {
							newItems = append(newItems, itemMap)
							newIDs = append(newIDs, idsToCheck[i])
						}
					}
				}
			}
		}
	} else {
		// Redis indisponível, processa tudo
		for _, item := range items {
			var itemMap map[string]any
			if err := json.Unmarshal([]byte(item.Raw), &itemMap); err == nil {
				newItems = append(newItems, itemMap)
			}
		}
	}

	if len(newItems) == 0 {
		return orchestrator.WorkflowContext{
			"__activePorts": []string{},
			"polling_empty": true,
		}, nil
	}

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

	for _, item := range arr {
		var val any = item
		if compareField != "" {
			val = getValueByPath(item, compareField)
		}

		key := safeKey(val)
		if !seen[key] {
			seen[key] = true
			uniqueItems = append(uniqueItems, item)
		}
	}

	newCtx := setPathInContext(params.Context, arrayPath, uniqueItems)
	return newCtx, nil
}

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
	execID := params.Meta.ExecutionID
	if execID == "" {
		execID = getStr(params.Context, "__executionId", "")
	}
	log.Printf("[RESPOND_TO_WEBHOOK] execID=%q redis=%v", execID, redis.Client != nil)
	if execID == "" {
		return nil, fmt.Errorf("RESPOND_TO_WEBHOOK: execution ID not found in context or Meta")
	}

	respondWith := getStr(params.Data, "respondWith", "firstItem")
	statusCode := int(getFloat(params.Data, "statusCode", 200))
	if statusCode < 200 || statusCode > 599 {
		statusCode = 200
	}

	var responseData = map[string]any{
		"statusCode":   statusCode,
		"responseType": "text",
	}

	// 1. Process custom response headers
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

	// 2. Build Response Payload based on respondWith mode
	switch respondWith {
	case "firstItem":
		var bodyObj any
		if len(params.InputItems) > 0 {
			bodyObj = params.InputItems[0]
		} else {
			bodyObj = params.Context
		}
		jsonBytes, err := json.Marshal(bodyObj)
		if err != nil {
			responseData["body"] = fmt.Sprintf(`{"error": "failed to serialize item: %s"}`, err.Error())
		} else {
			responseData["body"] = string(jsonBytes)
			responseData["contentType"] = "application/json; charset=utf-8"
		}

	case "allItems":
		jsonBytes, err := json.Marshal(params.InputItems)
		if err != nil {
			responseData["body"] = fmt.Sprintf(`{"error": "failed to serialize items: %s"}`, err.Error())
		} else {
			responseData["body"] = string(jsonBytes)
			responseData["contentType"] = "application/json; charset=utf-8"
		}

	case "binary":
		propName := getStr(params.Data, "binaryPropertyName", "data")
		binObj, found := getBinaryObjectFromContext(params.Context, propName)
		if !found || binObj.StoragePath == "" {
			return nil, fmt.Errorf("RESPOND_TO_WEBHOOK: binary file $binary.%s not found in workflow context", propName)
		}

		responseData["responseType"] = "binary"
		responseData["storagePath"] = binObj.StoragePath
		responseData["mimeType"] = binObj.MimeType
		responseData["fileName"] = binObj.FileName
		responseData["fileSize"] = binObj.FileSize

	case "redirect":
		rawRedirectUrl := getStr(params.Data, "redirectUrl", "")
		renderedUrl, _ := template.Render(rawRedirectUrl, params.Context)
		if statusCode == 200 {
			statusCode = 302
			responseData["statusCode"] = 302
		}
		responseData["responseType"] = "redirect"
		responseData["redirectUrl"] = renderedUrl
		headers = append(headers, map[string]string{
			"name":  "Location",
			"value": renderedUrl,
		})

	case "custom":
		fallthrough
	default:
		body := getStr(params.Data, "body", `{ "message": "Success" }`)
		renderedBody, err := template.Render(body, params.Context)
		if err != nil {
			log.Printf("[RESPOND_TO_WEBHOOK] erro ao renderizar body: %v", err)
		}
		responseData["body"] = renderedBody
	}

	responseData["headers"] = headers

	// 3. Publica a resposta no Redis para o Webhook Handler
	if redis.Client != nil {
		data, _ := json.Marshal(responseData)
		channel := fmt.Sprintf("webhook:response:%s", execID)
		result := redis.Client.Publish(ctx, channel, data)
		log.Printf("[RESPOND_TO_WEBHOOK] Publicado no canal %q, receivers=%d err=%v", channel, result.Val(), result.Err())
	} else {
		log.Printf("[RESPOND_TO_WEBHOOK] AVISO: redis.Client é nil, não foi possível publicar resposta!")
	}

	// 4. Retorna o contexto intacto com a porta de saída padrão ativada
	// Isso permite que o workflow continue executando tarefas em background!
	if params.Context == nil {
		return make(orchestrator.WorkflowContext), nil
	}
	return params.Context, nil
}
```

---

## `backend/internal/orchestrator/executors/respond_webhook_test.go`

```go
package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
)

func TestRespondToWebhookModes(t *testing.T) {
	ctx := context.Background()
	execID := "exec_resp_test_1"

	// ── 1. TEST firstItem (Default) ──────────────────────────────
	t.Run("firstItem", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			InputItems: []map[string]any{
				{"id": 101, "name": "Item A", "price": 49.9},
				{"id": 102, "name": "Item B", "price": 99.0},
			},
			Data: map[string]any{
				"respondWith": "firstItem",
				"statusCode":  200,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context to allow workflow continuation")
		}
	})

	// ── 2. TEST allItems ─────────────────────────────────────────
	t.Run("allItems", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			InputItems: []map[string]any{
				{"id": 101, "name": "Item A"},
				{"id": 102, "name": "Item B"},
			},
			Data: map[string]any{
				"respondWith": "allItems",
				"statusCode":  201,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context")
		}
	})

	// ── 3. TEST custom (JSON/Text Template) ──────────────────────
	t.Run("custom", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			Context: orchestrator.WorkflowContext{
				"orderId": "ORD-9999",
				"total":   150.75,
			},
			Data: map[string]any{
				"respondWith": "custom",
				"statusCode":  200,
				"body":        `{"status":"confirmed","order":"{{orderId}}","total":{{total}}}`,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor failed: %v", err)
		}
		if outCtx["orderId"] != "ORD-9999" {
			t.Errorf("expected context preservation, got: %v", outCtx)
		}
	})

	// ── 4. TEST binary ($binary) ─────────────────────────────────
	t.Run("binary", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			Context: orchestrator.WorkflowContext{
				"$binary": map[string]any{
					"relatorio": storage.BinaryObject{
						ID:          "bin_123",
						FileName:    "relatorio.pdf",
						MimeType:    "application/pdf",
						StoragePath: "exec_1/bin_123.bin",
						FileSize:    4096,
					},
				},
			},
			Data: map[string]any{
				"respondWith":        "binary",
				"binaryPropertyName": "relatorio",
				"statusCode":         200,
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor binary mode failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context")
		}
	})

	// ── 5. TEST redirect ─────────────────────────────────────────
	t.Run("redirect", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Meta: orchestrator.ExecutionMeta{ExecutionID: execID},
			Context: orchestrator.WorkflowContext{
				"slug": "promocao-especial",
			},
			Data: map[string]any{
				"respondWith": "redirect",
				"redirectUrl": "https://loja.com/p/{{slug}}",
			},
		}

		outCtx, err := RespondToWebhookExecutor(ctx, params)
		if err != nil {
			t.Fatalf("RespondToWebhookExecutor redirect mode failed: %v", err)
		}
		if outCtx == nil {
			t.Fatalf("expected non-nil output context")
		}
	})
}
```

---

## `backend/internal/orchestrator/executors/sort.go`

```go
package executors

import (
	"context"
	"sort"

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
			itemA = getValueByPath(itemA, sortField)
			itemB = getValueByPath(itemB, sortField)
		}

		less := false
		fA, okA := toFloat64(itemA)
		fB, okB := toFloat64(itemB)

		if okA && okB {
			less = fA < fB
		} else if strA, ok := itemA.(string); ok {
			if strB, ok2 := itemB.(string); ok2 {
				less = strA < strB
			}
		}

		if order == "ascending" {
			return less
		}
		return !less
	})

	newCtx := setPathInContext(params.Context, arrayPath, arr)
	return newCtx, nil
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
	"github.com/gelsoncosta/autoyetu/pkg/template"
	"github.com/tidwall/gjson"
)

func SwitchExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

	switchValueStr, _ := data["switchValue"].(string)

	// Otimização: Renderiza o valor via template. Só recorre ao gjson (json.Marshal) se a renderização falhar.
	finalValue, _ := template.Render(switchValueStr, params.Context)
	finalValue = strings.TrimSpace(finalValue)

	if finalValue == "" && switchValueStr != "" {
		ctxBytes, _ := json.Marshal(params.Context)
		gjsonPath := cleanPath(switchValueStr)
		gjsonPath = strings.ReplaceAll(gjsonPath, "[", ".")
		gjsonPath = strings.ReplaceAll(gjsonPath, "]", "")
		gjsonPath = strings.TrimPrefix(gjsonPath, ".")

		res := gjson.GetBytes(ctxBytes, gjsonPath)
		if res.Exists() {
			finalValue = res.String()
		} else {
			finalValue = switchValueStr
		}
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
			casePath := cleanPath(caseStr)
			if strings.Contains(caseStr, "{{") || strings.Contains(caseStr, ".") {
				ctxBytes, _ := json.Marshal(params.Context)
				caseRes := gjson.GetBytes(ctxBytes, casePath)
				if caseRes.Exists() {
					caseVal = caseRes.String()
				} else {
					caseVal = caseStr
				}
			} else {
				caseVal = caseStr
			}
		} else {
			caseVal = fmt.Sprintf("%v", caseValRaw)
		}

		if finalValue == caseVal {
			portName := fmt.Sprintf("case_%d", i)
			return orchestrator.WorkflowContext{
				"__activePorts": []string{portName},
				"switchValue":   finalValue,
				"matchedCase":   caseVal,
			}, nil
		}
	}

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

	execID := params.Meta.ExecutionID
	if execID == "" {
		return nil, fmt.Errorf("execution ID não encontrado no Meta")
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

## `backend/internal/orchestrator/pinned_data_test.go`

```go
package orchestrator

import (
	"context"
	"testing"
)

func TestParsePinnedData(t *testing.T) {
	t.Run("map[string]any", func(t *testing.T) {
		input := map[string]any{"id": 123, "name": "test"}
		res, ok := ParsePinnedData(input)
		if !ok || res["id"] != 123 || res["name"] != "test" {
			t.Fatalf("expected map parsing, got %v", res)
		}
	})

	t.Run("slice of maps []any", func(t *testing.T) {
		input := []any{
			map[string]any{"id": 1, "item": "apple"},
			map[string]any{"id": 2, "item": "banana"},
		}
		res, ok := ParsePinnedData(input)
		if !ok {
			t.Fatalf("expected slice parsing to succeed")
		}
		if res["id"] != 1 || res["item"] != "apple" {
			t.Fatalf("expected first element properties unpacked, got %v", res)
		}
		if res["items"] == nil || res["data"] == nil {
			t.Fatalf("expected items and data to be set, got %v", res)
		}
	})

	t.Run("json string", func(t *testing.T) {
		input := `{"status": "ok", "count": 42}`
		res, ok := ParsePinnedData(input)
		if !ok || res["status"] != "ok" {
			t.Fatalf("expected JSON string parsing, got %v", res)
		}
	})

	t.Run("nil or empty", func(t *testing.T) {
		_, okNil := ParsePinnedData(nil)
		if okNil {
			t.Fatalf("expected nil to return false")
		}

		_, okEmpty := ParsePinnedData(map[string]any{})
		if okEmpty {
			t.Fatalf("expected empty map to return false")
		}
	})
}

func TestEngineWithPinnedData(t *testing.T) {
	engine := NewEngine(nil, 100, 100)

	executedRealNode := false
	engine.Register("CUSTOM_CALC", func(ctx context.Context, params ExecutorParams) (WorkflowContext, error) {
		executedRealNode = true
		return WorkflowContext{"computed": 999}, nil
	})

	nodes := []NodeData{
		{
			ID:   "node_calc",
			Type: "CUSTOM_CALC",
			Data: map[string]any{
				"pinnedData": map[string]any{
					"computed": 42,
					"mocked":   true,
				},
			},
		},
	}
	conns := []ConnectionData{}

	opts := ExecutionOptions{
		Mode:            "single",
		TargetNodeID:    "node_calc",
		PersistenceMode: "in_memory",
		IsTest:          true,
	}

	out, err := engine.ExecuteWithOptions(
		context.Background(),
		"wf_test",
		"exec_1",
		nodes,
		conns,
		1,
		"ws_1",
		nil,
		nil,
		opts,
	)

	if err != nil {
		t.Fatalf("execution failed: %v", err)
	}

	if executedRealNode {
		t.Fatalf("expected real node executor to be SKIPPED due to pinned data, but it ran")
	}

	if out["computed"] != 42 || out["mocked"] != true {
		t.Fatalf("expected output to contain pinned data, got %v", out)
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
	err := p.db.WithContext(ctx).First(&exec, "id = ?", job.ExecutionID).Error
	if err == nil {
		if exec.Status == "SUCCESS" || exec.Status == "FAILED" || exec.Status == "CANCELLED" {
			log.Printf("Worker: Job %s já está no estado terminal %s. Ignorando processamento.", job.ExecutionID, exec.Status)
			return
		}
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		// O job veio do webhook de forma assíncrona. Criamos a execução agora.
		exec = model.Execution{
			ID:         job.ExecutionID,
			WorkflowID: job.WorkflowID,
			UserID:     job.UserID,
			Version:    job.Version,
			Status:     "QUEUED",
			StartedAt:  time.Now(),
		}
		if createErr := p.db.WithContext(ctx).Create(&exec).Error; createErr != nil {
			log.Printf("Worker: Erro ao criar a execução (recuperação assíncrona) %s: %v", job.ExecutionID, createErr)
		}
	} else {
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
			if err := json.Unmarshal(snapshotBytes, &snapshot); err != nil {
				log.Printf("Worker: Erro ao fazer unmarshal de snapshot do Redis (Exec: %s): %v", job.ExecutionID, err)
			}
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
		if err := json.Unmarshal(snapshotBytes, &snapshot); err != nil {
			log.Printf("Worker: Erro ao fazer unmarshal de snapshot do BD (Exec: %s): %v", job.ExecutionID, err)
			p.markExecutionFailed(job.ExecutionID, job.UserID, "Erro ao decodificar a versão do workflow")
			return
		}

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
		if err := json.Unmarshal(job.ExecOptions, &execOptions); err != nil {
			log.Printf("Worker: Erro ao fazer unmarshal de ExecOptions (Exec: %s): %v", job.ExecutionID, err)
		}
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

	_, err = p.engine.ExecuteWithOptions(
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
	// CORREÇÃO: Procurar também execuções presas em QUEUED (Bug 1)
	r.db.Where("(status = ? OR status = ?) AND started_at < ?", "RUNNING", "QUEUED", threshold).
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
	log.Printf("Recovery: a verificar execução presa %s (status=%s)", exec.ID, exec.Status)

	// Se existir um lock no Redis para esta execução, significa que o Worker está ativamente a processá-la.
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

	// === CORREÇÃO CRÍTICA (Bug 2) ===
	// 1. Ativar ResumeApproved para que o engine consulte o cache idempotente
	// e pule nodes já concluídos com sucesso, em vez de reexecutar tudo do zero.
	r.db.Model(&model.Execution{}).Where("id = ?", exec.ID).Update("resume_approved", true)

	// 2. Limpar ExecutionLogs da tentativa anterior para evitar timeline duplicada
	r.db.Where("execution_id = ?", exec.ID).Delete(&model.ExecutionLog{})

	submitted := r.pool.Submit(Job{
		ExecutionID: exec.ID,
		WorkflowID:  exec.WorkflowID,
		UserID:      exec.UserID,
	})

	if submitted {
		log.Printf("Recovery: execução %s re-submetida (resume_approved=true, logs antigos limpos)", exec.ID)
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
			errMap := map[string]string{"error": fmt.Sprintf("invalid config: %s", err.Error())}
			out, _ := json.Marshal(errMap)
			return qctx.NewString(string(out))
		}

		// CORREÇÃO: Usar w.currentCtx para permitir cancelamento se o workflow for abortado
		res, err := w.currentHTTPFunc(w.currentCtx, httpConfig, w.currentContext)
		if err != nil {
			errMap := map[string]string{"error": fmt.Sprintf("HTTP call failed: %s", err.Error())}
			out, _ := json.Marshal(errMap)
			return qctx.NewString(string(out))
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

            // Compatibilidade retroativa: expõe os itens de entrada como 'items' no escopo global,
            // sem precisar injetar o array pesado no contexto do template engine.
            var items = __input;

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

            // ─── 4. Variáveis de Contexto globais do Autoyetu ───
            var $context  = __context;
            var $node     = __context;
            var $workflow = { id: "` + opts.WorkflowID + `" };
            var $execution = { id: "` + opts.ExecutionID + `" };
            var $json     = __context;
            var $params   = __context.$params || {};
            var $credentials = __context.$credentials || {};

            // ─── 5. API $http (Chama o node HTTP nativo do Autoyetu) ───
            var $http = function(config) {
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
            };
            $http.request = $http;

            // ─── 6. Helpers & Polyfills ───
            var $now = function() { return new Date().toISOString(); };
            var $uuid = function() {
                return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
                    var r = Math.random() * 16 | 0, v = c === 'x' ? r : (r & 0x3 | 0x8);
                    return v.toString(16);
                });
            };

            // Polyfill para btoa e atob (Base64) em QuickJS
            var btoa = function(str) {
                var chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/=';
                var block, charCode, idx = 0, map = chars, output = '';
                for (block = 0; str.charAt(idx | 0) || (map = '=', idx % 1); output += map.charAt(63 & block >> 8 - idx % 1 * 8)) {
                    charCode = str.charCodeAt(idx += 3/4);
                    if (charCode > 0xFF) { throw new Error("'btoa' failed: The string to be encoded contains characters outside of the Latin1 range."); }
                    block = block << 8 | charCode;
                }
                return output;
            };
            var atob = function(input) {
                var chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/=';
                var str = String(input).replace(/[=]+$/, '');
                if (str.length % 4 == 1) { throw new Error("'atob' failed: The string to be decoded is not correctly encoded."); }
                var bc = 0, bs, buffer, idx = 0, output = '';
                for (; buffer = str.charAt(idx++); ~buffer && (bs = bc % 4 ? bs * 64 + buffer : buffer, bc++ % 4) ? output += String.fromCharCode(255 & bs >> (-2 * bc & 6)) : 0) {
                    buffer = chars.indexOf(buffer);
                }
                return output;
            };
            
            // TextEncoder simples e base64UrlEncode
            var TextEncoder = function() {};
            TextEncoder.prototype.encode = function(string) {
                var str = unescape(encodeURIComponent(string));
                var bytes = new Uint8Array(str.length);
                for (var i = 0; i < str.length; i++) {
                    bytes[i] = str.charCodeAt(i);
                }
                return bytes;
            };
            
            var base64UrlEncode = function(str) {
                return btoa(unescape(encodeURIComponent(str))).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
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

                var __paramNames = ["$input", "$context", "$node", "$workflow", "$execution", "console", "$http", "$now", "$uuid", "$json", "$params", "$credentials", "btoa", "atob", "base64UrlEncode", "TextEncoder"];
                var __paramValues = [$input, $context, $node, $workflow, $execution, console, $http, $now, $uuid, $json, $params, $credentials, btoa, atob, base64UrlEncode, TextEncoder];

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
                if (e && e.stack) {
                    __error += "\nStack: " + e.stack;
                }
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

## `backend/internal/orchestrator/stream.go`

```go
package orchestrator

import (
	"context"
	"fmt"
	"sync"
	"time"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
)

type StreamChunkType string

const (
	ChunkTypeToken      StreamChunkType = "token"
	ChunkTypeThought    StreamChunkType = "thought"
	ChunkTypeToolCall   StreamChunkType = "tool_call"
	ChunkTypeToolResult StreamChunkType = "tool_result"
	ChunkTypeStatus     StreamChunkType = "status"
	ChunkTypeError      StreamChunkType = "error"
	ChunkTypeDone       StreamChunkType = "done"
)

type StreamChunk struct {
	Type        StreamChunkType `json:"type"`
	NodeID      string          `json:"nodeId,omitempty"`
	NodeName    string          `json:"nodeName,omitempty"`
	Content     string          `json:"content,omitempty"`
	Data        any             `json:"data,omitempty"`
	Timestamp   int64           `json:"timestamp"`
	ExecutionID string          `json:"executionId,omitempty"`
}

// StreamEmitter is the unified interface used by nodes (LLMs, AI Agents, Chat, etc.)
// to stream tokens, thoughts, tool calls, and intermediate states in real time.
type StreamEmitter interface {
	Emit(chunk StreamChunk) error
	EmitToken(nodeID, nodeName, token string) error
	EmitThought(nodeID, nodeName, thought string) error
	EmitToolCall(nodeID, nodeName, toolName string, args any) error
	EmitToolResult(nodeID, nodeName, toolName string, result any) error
	EmitDone(nodeID, nodeName string, metadata any) error
}

// RedisStreamEmitter publishes streaming chunks to Redis PubSub and internal WebSockets.
type RedisStreamEmitter struct {
	ExecutionID string
	UserID      uint
	SSEHub      *realtime.Hub
	mu          sync.Mutex
}

func NewRedisStreamEmitter(executionID string, userID uint, sseHub *realtime.Hub) *RedisStreamEmitter {
	return &RedisStreamEmitter{
		ExecutionID: executionID,
		UserID:      userID,
		SSEHub:      sseHub,
	}
}

func (e *RedisStreamEmitter) Emit(chunk StreamChunk) error {
	if chunk.Timestamp == 0 {
		chunk.Timestamp = time.Now().UnixMilli()
	}
	if chunk.ExecutionID == "" {
		chunk.ExecutionID = e.ExecutionID
	}

	payload, err := json.Marshal(chunk)
	if err != nil {
		return fmt.Errorf("failed to marshal stream chunk: %w", err)
	}

	// 1. Publish to Redis PubSub channel for HTTP SSE endpoints
	if redis.Client != nil && e.ExecutionID != "" {
		channel := fmt.Sprintf("execution:stream:%s", e.ExecutionID)
		_ = redis.Client.Publish(context.Background(), channel, payload).Err()
	}

	// 2. Broadcast to Autoyetu Canvas / Live UI via WebSockets
	if e.SSEHub != nil && e.UserID > 0 {
		e.SSEHub.BroadcastToUser(e.UserID, realtime.Event{
			Type:        "stream_chunk",
			ExecutionID: e.ExecutionID,
			NodeID:      chunk.NodeID,
			Output:      chunk,
		})
	}

	return nil
}

func (e *RedisStreamEmitter) EmitToken(nodeID, nodeName, token string) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeToken,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  token,
	})
}

func (e *RedisStreamEmitter) EmitThought(nodeID, nodeName, thought string) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeThought,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  thought,
	})
}

func (e *RedisStreamEmitter) EmitToolCall(nodeID, nodeName, toolName string, args any) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeToolCall,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     args,
	})
}

func (e *RedisStreamEmitter) EmitToolResult(nodeID, nodeName, toolName string, result any) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeToolResult,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     result,
	})
}

func (e *RedisStreamEmitter) EmitDone(nodeID, nodeName string, metadata any) error {
	return e.Emit(StreamChunk{
		Type:     ChunkTypeDone,
		NodeID:   nodeID,
		NodeName: nodeName,
		Data:     metadata,
	})
}

// MemoryStreamEmitter collects streaming chunks in memory (for unit tests).
type MemoryStreamEmitter struct {
	Chunks []StreamChunk
	mu     sync.Mutex
}

func NewMemoryStreamEmitter() *MemoryStreamEmitter {
	return &MemoryStreamEmitter{
		Chunks: make([]StreamChunk, 0),
	}
}

func (m *MemoryStreamEmitter) Emit(chunk StreamChunk) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if chunk.Timestamp == 0 {
		chunk.Timestamp = time.Now().UnixMilli()
	}
	m.Chunks = append(m.Chunks, chunk)
	return nil
}

func (m *MemoryStreamEmitter) EmitToken(nodeID, nodeName, token string) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeToken,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  token,
	})
}

func (m *MemoryStreamEmitter) EmitThought(nodeID, nodeName, thought string) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeThought,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  thought,
	})
}

func (m *MemoryStreamEmitter) EmitToolCall(nodeID, nodeName, toolName string, args any) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeToolCall,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     args,
	})
}

func (m *MemoryStreamEmitter) EmitToolResult(nodeID, nodeName, toolName string, result any) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeToolResult,
		NodeID:   nodeID,
		NodeName: nodeName,
		Content:  toolName,
		Data:     result,
	})
}

func (m *MemoryStreamEmitter) EmitDone(nodeID, nodeName string, metadata any) error {
	return m.Emit(StreamChunk{
		Type:     ChunkTypeDone,
		NodeID:   nodeID,
		NodeName: nodeName,
		Data:     metadata,
	})
}
```

---

## `backend/internal/orchestrator/stream_test.go`

```go
package orchestrator

import (
	"testing"
	"time"

	json "github.com/goccy/go-json"
)

func TestMemoryStreamEmitter(t *testing.T) {
	emitter := NewMemoryStreamEmitter()

	err := emitter.EmitToken("node-1", "AI Agent", "Olá")
	if err != nil {
		t.Fatalf("EmitToken failed: %v", err)
	}

	err = emitter.EmitThought("node-1", "AI Agent", "Analisando a pergunta do usuário...")
	if err != nil {
		t.Fatalf("EmitThought failed: %v", err)
	}

	err = emitter.EmitToolCall("node-1", "AI Agent", "database_query", map[string]any{"query": "SELECT * FROM users"})
	if err != nil {
		t.Fatalf("EmitToolCall failed: %v", err)
	}

	err = emitter.EmitToolResult("node-1", "AI Agent", "database_query", map[string]any{"count": 5})
	if err != nil {
		t.Fatalf("EmitToolResult failed: %v", err)
	}

	err = emitter.EmitDone("node-1", "AI Agent", map[string]any{"totalTokens": 120})
	if err != nil {
		t.Fatalf("EmitDone failed: %v", err)
	}

	if len(emitter.Chunks) != 5 {
		t.Fatalf("expected 5 chunks, got %d", len(emitter.Chunks))
	}

	if emitter.Chunks[0].Type != ChunkTypeToken || emitter.Chunks[0].Content != "Olá" {
		t.Errorf("unexpected first chunk: %+v", emitter.Chunks[0])
	}
	if emitter.Chunks[1].Type != ChunkTypeThought || emitter.Chunks[1].Content != "Analisando a pergunta do usuário..." {
		t.Errorf("unexpected second chunk: %+v", emitter.Chunks[1])
	}
	if emitter.Chunks[2].Type != ChunkTypeToolCall || emitter.Chunks[2].Content != "database_query" {
		t.Errorf("unexpected third chunk: %+v", emitter.Chunks[2])
	}
	if emitter.Chunks[3].Type != ChunkTypeToolResult || emitter.Chunks[3].Content != "database_query" {
		t.Errorf("unexpected fourth chunk: %+v", emitter.Chunks[3])
	}
	if emitter.Chunks[4].Type != ChunkTypeDone {
		t.Errorf("unexpected fifth chunk: %+v", emitter.Chunks[4])
	}
}

func TestStreamChunkJSONSerialization(t *testing.T) {
	chunk := StreamChunk{
		Type:        ChunkTypeToken,
		NodeID:      "node-llm-1",
		NodeName:    "OpenAI LLM",
		Content:     "Hello, world!",
		Timestamp:   time.Now().UnixMilli(),
		ExecutionID: "exec-test-123",
	}

	b, err := json.Marshal(chunk)
	if err != nil {
		t.Fatalf("failed to marshal chunk: %v", err)
	}

	var parsed StreamChunk
	if err := json.Unmarshal(b, &parsed); err != nil {
		t.Fatalf("failed to unmarshal chunk: %v", err)
	}

	if parsed.Type != ChunkTypeToken || parsed.Content != "Hello, world!" || parsed.NodeID != "node-llm-1" {
		t.Fatalf("unmarshaled chunk mismatch: %+v", parsed)
	}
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

// isSubConnection returns true if the connection is a semantic sub-node port (e.g., ai_languageModel, ai_tool, ai_memory, ai_embedding, ai_vectorStore, ai_document)
func isSubConnection(conn ConnectionData) bool {
    pTo := strings.ToLower(conn.ToPort)
    pFrom := strings.ToLower(conn.FromPort)
    return strings.HasPrefix(pTo, "ai_") || strings.HasPrefix(pFrom, "ai_") ||
        pTo == "model" || pTo == "tools" || pTo == "tool" || pTo == "memory" ||
        pTo == "embedding" || pTo == "vectorstore" || pTo == "document" || pTo == "outputparser" ||
        pFrom == "model" || pFrom == "tools" || pFrom == "tool" || pFrom == "memory" ||
        pFrom == "embedding" || pFrom == "vectorstore" || pFrom == "document" || pFrom == "outputparser"
}

// filterReachableNodes mantém apenas os nodes alcançáveis a partir de nodes trigger
// e preserva sub-nodes de IA (modelos, ferramentas, memórias) conectados a nós ativos.
func filterReachableNodes(nodes []NodeData, connections []ConnectionData) []NodeData {
    if len(nodes) == 0 {
        return nodes
    }
    if len(connections) == 0 {
        return nodes
    }

    adjacency := make(map[string][]string)
    reverseAdj := make(map[string][]string)
    nodeSet := make(map[string]bool)

    for _, node := range nodes {
        nodeSet[node.ID] = true
    }

    for _, conn := range connections {
        if nodeSet[conn.FromNodeID] && nodeSet[conn.ToNodeID] {
            adjacency[conn.FromNodeID] = append(adjacency[conn.FromNodeID], conn.ToNodeID)
            reverseAdj[conn.ToNodeID] = append(reverseAdj[conn.ToNodeID], conn.FromNodeID)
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

        // Forward neighbors
        for _, neighbor := range adjacency[current] {
            if !visited[neighbor] {
                queue = append(queue, neighbor)
            }
        }

        // Sub-nodes connected into current node (models, tools, memories)
        for _, subNode := range reverseAdj[current] {
            if !visited[subNode] {
                queue = append(queue, subNode)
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

// PublishCustomNodeUpdate notifica o Worker que um custom node mudou
func PublishCustomNodeUpdate(ctx context.Context, payload []byte) error {
	if Client == nil {
		return fmt.Errorf("redis não inicializado")
	}
	return Client.Publish(ctx, "custom_nodes:updates", payload).Err()
}

// SubscribeCustomNodeUpdates subscreve o canal de atualizações
func SubscribeCustomNodeUpdates(ctx context.Context) *goredis.PubSub {
	if Client == nil {
		return nil
	}
	return Client.Subscribe(ctx, "custom_nodes:updates")
}
```

---

## `backend/internal/scheduler/scheduler.go`

```go
package scheduler

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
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

	// Agenda limpeza periódica de blobs temporários expirados a cada 1 hora
	s.cron.AddFunc("@every 1h", func() {
		s.cleanupExpiredBlobs()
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

// ScheduleListResult contém os agendamentos paginados com metadados de paginação.
type ScheduleListResult struct {
	Schedules  []model.ScheduledWorkflow
	Total      int64
	Page       int
	Limit      int
	TotalPages int64
}

// ListPaginated retorna agendamentos com paginação e preload do workflow,
// filtrando por workspace (exceto admin global).
func (s *Scheduler) ListPaginated(workspaceID, role string, page, limit int) ScheduleListResult {
	if s.db == nil {
		return ScheduleListResult{Schedules: []model.ScheduledWorkflow{}, Page: page, Limit: limit}
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	isGlobalAdmin := role == "admin" && (workspaceID == "system" || workspaceID == "")

	query := s.db.Preload("Workflow")
	countQuery := s.db.Model(&model.ScheduledWorkflow{})

	if !isGlobalAdmin {
		query = query.
			Joins("JOIN workflows ON workflows.id = scheduled_workflows.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID)
		countQuery = countQuery.
			Joins("JOIN workflows ON workflows.id = scheduled_workflows.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID)
	}

	var total int64
	countQuery.Count(&total)

	var schedules []model.ScheduledWorkflow
	query.
		Order("scheduled_workflows.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&schedules)

	if schedules == nil {
		schedules = []model.ScheduledWorkflow{}
	}

	totalPages := (total + int64(limit) - 1) / int64(limit)

	return ScheduleListResult{
		Schedules:  schedules,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: int64(totalPages),
	}
}

// cleanupExpiredBlobs remove blobs temporários de execuções antigas com base na retenção configurada (padrão 24h)
func (s *Scheduler) cleanupExpiredBlobs() {
	if s.db == nil {
		return
	}

	retentionHours := 24
	if envHours := os.Getenv("AUTOYETU_BLOB_RETENTION_HOURS"); envHours != "" {
		if h, err := strconv.Atoi(envHours); err == nil && h > 0 {
			retentionHours = h
		}
	}

	cutoffTime := time.Now().Add(-time.Duration(retentionHours) * time.Hour)

	var oldExecutions []model.Execution
	err := s.db.Select("id").
		Where("created_at < ? AND status IN ?", cutoffTime, []string{"completed", "failed", "cancelled"}).
		Limit(100).
		Find(&oldExecutions).Error

	if err != nil || len(oldExecutions) == 0 {
		return
	}

	cleanedCount := 0
	ctx := context.Background()
	for _, exec := range oldExecutions {
		if err := storage.DeleteExecutionBlobs(ctx, exec.ID); err == nil {
			cleanedCount++
		}
	}

	if cleanedCount > 0 {
		log.Printf("🧹 Scheduler: Limpeza de blobs temporários concluiu %d execuções expiradas (> %dh)", cleanedCount, retentionHours)
	}
}
```

---

## `backend/internal/server/response.go`

```go
package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RespondOK sends an HTTP 200 response with data
func RespondOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}

// RespondCreated sends an HTTP 201 response with data
func RespondCreated(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, data)
}

// RespondError sends a standardized error response
func RespondError(c *gin.Context, statusCode int, message string, details ...any) {
	resp := gin.H{"error": message}
	if len(details) > 0 && details[0] != nil {
		resp["details"] = details[0]
	}
	c.JSON(statusCode, resp)
}

// RespondBadRequest sends an HTTP 400 response
func RespondBadRequest(c *gin.Context, message string, details ...any) {
	RespondError(c, http.StatusBadRequest, message, details...)
}

// RespondUnauthorized sends an HTTP 401 response
func RespondUnauthorized(c *gin.Context, message string) {
	RespondError(c, http.StatusUnauthorized, message)
}

// RespondForbidden sends an HTTP 403 response
func RespondForbidden(c *gin.Context, message string) {
	RespondError(c, http.StatusForbidden, message)
}

// RespondNotFound sends an HTTP 404 response
func RespondNotFound(c *gin.Context, message string) {
	RespondError(c, http.StatusNotFound, message)
}

// RespondInternalError sends an HTTP 500 response
func RespondInternalError(c *gin.Context, message string, details ...any) {
	RespondError(c, http.StatusInternalServerError, message, details...)
}
```

---

## `backend/internal/server/router.go`

```go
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
```

---

## `backend/internal/service/auth_service.go`

```go
package service

import (
	"errors"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"
	"github.com/gelsoncosta/autoyetu/pkg/password"
	"gorm.io/gorm"
)

type AuthService struct {
	db        *gorm.DB
	jwtSecret string
}

func NewAuthService(db *gorm.DB, jwtSecret string) *AuthService {
	return &AuthService{
		db:        db,
		jwtSecret: jwtSecret,
	}
}

type RegisterInput struct {
	Name     string
	Email    string
	Password string
}

func (s *AuthService) Register(input RegisterInput) (*model.User, string, error) {
	hashedPassword, err := password.Hash(input.Password)
	if err != nil {
		return nil, "", fmt.Errorf("erro ao processar senha: %w", err)
	}

	user := model.User{
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: hashedPassword,
		Role:         "user",
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, "", errors.New("email já existe")
	}

	token, err := jwt.GenerateToken(user.ID, user.Role, s.jwtSecret)
	if err != nil {
		return nil, "", fmt.Errorf("erro ao gerar token JWT: %w", err)
	}

	return &user, token, nil
}

func (s *AuthService) Login(email, rawPassword string) (*model.User, string, error) {
	var user model.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, "", errors.New("credenciais inválidas")
	}

	if !password.Compare(rawPassword, user.PasswordHash) {
		return nil, "", errors.New("credenciais inválidas")
	}

	token, err := jwt.GenerateToken(user.ID, user.Role, s.jwtSecret)
	if err != nil {
		return nil, "", fmt.Errorf("erro ao gerar token JWT: %w", err)
	}

	return &user, token, nil
}

func (s *AuthService) GetUserByID(userID uint) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, errors.New("utilizador não encontrado")
	}
	return &user, nil
}

func (s *AuthService) GenerateWsToken(userID uint, role string) (string, error) {
	return jwt.GenerateToken(userID, role, s.jwtSecret)
}
```

---

## `backend/internal/service/custom_node_service.go`

```go
package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CustomNodeService struct {
	db       *gorm.DB
	registry *node_definition.NodeRegistry
	engine   *orchestrator.Engine
}

func NewCustomNodeService(db *gorm.DB, registry *node_definition.NodeRegistry, engine *orchestrator.Engine) *CustomNodeService {
	return &CustomNodeService{
		db:       db,
		registry: registry,
		engine:   engine,
	}
}

// GenerateNodeType generates a clean unique type name for native or custom nodes
func (s *CustomNodeService) GenerateNodeType(name string, isNative bool, isTrigger bool, requestedType string) string {
	slug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(name, "_"))
	if slug == "" {
		slug = "NODE"
	}
	shortID := strings.ToUpper(uuid.New().String()[:8])

	if isNative {
		targetType := requestedType
		if isTrigger && !strings.Contains(targetType, "TRIGGER") {
			targetType += "_TRIGGER"
		}
		if targetType == "" || targetType == "CUSTOM_MY_NODE" || targetType == "CUSTOM_NODE" || s.registry.IsBuiltin(targetType) {
			return fmt.Sprintf("NATIVE_%s_%s", slug, shortID)
		}
		if !strings.HasPrefix(targetType, "NATIVE_") {
			return "NATIVE_" + strings.ToUpper(strings.ReplaceAll(targetType, " ", "_"))
		}
		return targetType
	}

	targetType := requestedType
	if isTrigger && !strings.Contains(targetType, "TRIGGER") {
		targetType += "_TRIGGER"
	}
	if targetType == "" || targetType == "CUSTOM_MY_NODE" || targetType == "CUSTOM_NODE" || s.registry.IsBuiltin(targetType) {
		return fmt.Sprintf("CUSTOM_%s_%s", slug, shortID)
	}
	if !strings.HasPrefix(targetType, "CUSTOM_") {
		return "CUSTOM_" + strings.ToUpper(strings.ReplaceAll(targetType, " ", "_"))
	}
	return targetType
}

// NotifyNodeUpdate broadcasts a hot-reload event to all workers via Redis PubSub
func (s *CustomNodeService) NotifyNodeUpdate(action string, cn model.CustomNode) {
	if redis.Client == nil {
		return
	}
	payload := map[string]any{
		"action":      action,
		"custom_node": cn,
	}
	b, _ := json.Marshal(payload)
	redis.Client.Publish(context.Background(), "custom_nodes:update", b)
}

// InvalidateEngineNode invalidates local memory cache in the current process
func (s *CustomNodeService) InvalidateEngineNode(nodeType string) {
	s.registry.UnregisterCustom(nodeType)
	s.engine.InvalidateCustomNode(nodeType)
}
```

---

## `backend/internal/service/webhook_service.go`

```go
package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	json "github.com/goccy/go-json"
	"github.com/golang-jwt/jwt/v5"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"gorm.io/gorm"
)

type WebhookNodeSettings struct {
	NodeID            string `json:"node_id"`
	HTTPMethod        string `json:"http_method"`
	WebhookPath       string `json:"webhook_path"`
	Authentication    string `json:"authentication"` // "none", "basicAuth", "headerAuth", "jwtAuth"
	BasicAuthUser     string `json:"basic_auth_user"`
	BasicAuthPassword string `json:"basic_auth_password"`
	HeaderAuthName    string `json:"header_auth_name"`
	HeaderAuthValue   string `json:"header_auth_value"`
	JWTSecret         string `json:"jwt_secret"`
	RespondMode       string `json:"respond_mode"` // "immediately", "lastNode", "respondNode"
	ResponseCode      int    `json:"response_code"`
	ResponseMessage   string `json:"response_message"`
	RequireSignature  bool   `json:"require_signature"`
}

type WebhookConfig struct {
	ActiveVersion    int                            `json:"active_version"`
	WebhookSecret    string                         `json:"webhook_secret"`
	RequireSignature bool                           `json:"require_signature"`
	HasRespondNode   bool                           `json:"has_respond_node"`
	UserID           uint                           `json:"created_by_user_id"`
	WorkspaceID      string                         `json:"workspace_id"`
	WebhookPaths     map[string]string              `json:"webhook_paths,omitempty"`
	WebhookMethods   map[string]string              `json:"webhook_methods,omitempty"`
	NodesSettings    map[string]WebhookNodeSettings `json:"nodes_settings,omitempty"`
}

type WebhookService struct {
	db       *gorm.DB
	engine   *orchestrator.Engine
	pool     *orchestrator.WorkerPool
	wsHub    *realtime.Hub
	registry *node_definition.NodeRegistry
}

func NewWebhookService(db *gorm.DB, engine *orchestrator.Engine, pool *orchestrator.WorkerPool, wsHub *realtime.Hub, registry *node_definition.NodeRegistry) *WebhookService {
	return &WebhookService{
		db:       db,
		engine:   engine,
		pool:     pool,
		wsHub:    wsHub,
		registry: registry,
	}
}

func (s *WebhookService) GetWebhookConfig(ctx context.Context, workflowID string) (*WebhookConfig, error) {
	var wfCfg WebhookConfig
	redisKey := fmt.Sprintf("wf:webhookcfg:%s", workflowID)

	if redis.Client != nil {
		raw, err := redis.Client.Get(ctx, redisKey).Bytes()
		if err == nil && len(raw) > 0 {
			if err := json.Unmarshal(raw, &wfCfg); err == nil && wfCfg.ActiveVersion > 0 {
				return &wfCfg, nil
			}
		}
	}

	var workflow model.Workflow
	if err := s.db.Where("id = ?", workflowID).First(&workflow).Error; err != nil {
		return nil, fmt.Errorf("workflow não encontrado: %w", err)
	}
	if workflow.ActiveVersion == 0 {
		return nil, fmt.Errorf("workflow não está publicado")
	}

	var wv model.WorkflowVersion
	if err := s.db.Where("workflow_id = ? AND version = ?", workflowID, workflow.ActiveVersion).Order("created_at DESC").First(&wv).Error; err != nil {
		return nil, fmt.Errorf("versão do workflow não encontrada: %w", err)
	}

	var snapshot model.WorkflowSnapshot
	if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
		return nil, fmt.Errorf("snapshot inválido: %w", err)
	}

	paths, methods, settings, requireSig, hasRespondNode := s.ExtractWebhookConfig(snapshot.Nodes)
	wfCfg = WebhookConfig{
		ActiveVersion:    workflow.ActiveVersion,
		WebhookSecret:    workflow.WebhookSecret,
		RequireSignature: requireSig,
		HasRespondNode:   hasRespondNode,
		UserID:           workflow.CreatedByUserID,
		WorkspaceID:      workflow.WorkspaceID,
		WebhookPaths:     paths,
		WebhookMethods:   methods,
		NodesSettings:    settings,
	}

	if redis.Client != nil {
		b, _ := json.Marshal(wfCfg)
		redis.Client.Set(ctx, redisKey, b, 0)
	}

	return &wfCfg, nil
}

func (s *WebhookService) VerifyAuthentication(headers http.Header, method string, authUser, authPass string, settings WebhookNodeSettings, body []byte, wfSecret string) error {
	// 1. HMAC Signature check
	if settings.RequireSignature && wfSecret != "" {
		sig := headers.Get("X-Autoyetu-Signature")
		if sig == "" {
			return fmt.Errorf("header X-Autoyetu-Signature em falta")
		}
		mac := hmac.New(sha256.New, []byte(wfSecret))
		mac.Write(body)
		expectedSig := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
			return fmt.Errorf("assinatura HMAC inválida")
		}
	}

	// 2. Auth methods
	switch settings.Authentication {
	case "basicAuth":
		if authUser != settings.BasicAuthUser || authPass != settings.BasicAuthPassword {
			return fmt.Errorf("credenciais Basic Auth inválidas")
		}
	case "headerAuth":
		hdrName := settings.HeaderAuthName
		if hdrName == "" {
			hdrName = "X-API-Key"
		}
		val := headers.Get(hdrName)
		if val == "" {
			return fmt.Errorf("header de autenticação '%s' em falta", hdrName)
		}
		if val != settings.HeaderAuthValue {
			return fmt.Errorf("valor de autenticação para '%s' inválido", hdrName)
		}
	case "jwtAuth":
		authHeader := headers.Get("Authorization")
		tokenStr := ""
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		} else if strings.HasPrefix(authHeader, "bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "bearer ")
		} else {
			tokenStr = authHeader
		}
		if tokenStr == "" {
			return fmt.Errorf("token JWT em falta no header Authorization")
		}
		if settings.JWTSecret == "" {
			return fmt.Errorf("chave secreta JWT não configurada no nó")
		}
		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("método de assinatura inesperado: %v", token.Header["alg"])
			}
			return []byte(settings.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			return fmt.Errorf("token JWT inválido ou expirado: %v", err)
		}
	}

	return nil
}

func (s *WebhookService) ExtractWebhookConfig(nodes []model.Node) (map[string]string, map[string]string, map[string]WebhookNodeSettings, bool, bool) {
	paths := make(map[string]string)
	methods := make(map[string]string)
	settings := make(map[string]WebhookNodeSettings)
	requireSig := false
	hasRespondNode := false

	for _, n := range nodes {
		if s.IsWebhookTriggerNode(n) {
			st := WebhookNodeSettings{
				NodeID:          n.ID,
				HTTPMethod:      "POST",
				Authentication:  "none",
				RespondMode:     "immediately",
				ResponseCode:    200,
				ResponseMessage: "Workflow got started",
			}
			if method, ok := n.Data["httpMethod"].(string); ok && method != "" {
				st.HTTPMethod = strings.ToUpper(method)
			}
			if path, ok := n.Data["webhookPath"].(string); ok && path != "" {
				st.WebhookPath = path
				paths[path] = n.ID
			}
			if auth, ok := n.Data["authentication"].(string); ok && auth != "" {
				st.Authentication = auth
			}
			if u, ok := n.Data["basicAuthUser"].(string); ok {
				st.BasicAuthUser = u
			}
			if p, ok := n.Data["basicAuthPassword"].(string); ok {
				st.BasicAuthPassword = p
			}
			if hn, ok := n.Data["headerAuthName"].(string); ok && hn != "" {
				st.HeaderAuthName = hn
			} else {
				st.HeaderAuthName = "X-API-Key"
			}
			if hv, ok := n.Data["headerAuthValue"].(string); ok {
				st.HeaderAuthValue = hv
			}
			if jwtSec, ok := n.Data["jwtSecret"].(string); ok {
				st.JWTSecret = jwtSec
			}
			if rm, ok := n.Data["respondMode"].(string); ok && rm != "" {
				st.RespondMode = rm
			}
			if code, ok := n.Data["responseCode"].(float64); ok && code > 0 {
				st.ResponseCode = int(code)
			}
			if msg, ok := n.Data["responseData"].(string); ok && msg != "" {
				st.ResponseMessage = msg
			} else if msg, ok := n.Data["responseMessage"].(string); ok && msg != "" {
				st.ResponseMessage = msg
			}
			if reqSig, ok := n.Data["requireSignature"].(bool); ok {
				st.RequireSignature = reqSig
				if reqSig {
					requireSig = true
				}
			}
			methods[n.ID] = st.HTTPMethod
			settings[n.ID] = st
		}
		if s.IsRespondToWebhookNode(n) {
			hasRespondNode = true
		}
	}
	return paths, methods, settings, requireSig, hasRespondNode
}

func (s *WebhookService) IsWebhookTriggerNode(n model.Node) bool {
	if n.Type == "WEBHOOK_TRIGGER" {
		return true
	}
	if s.registry != nil {
		if desc, ok := s.registry.GetDescriptor(n.Type); ok {
			return desc.IsTrigger && desc.TriggerType == "webhook"
		}
	}
	return false
}

func (s *WebhookService) IsRespondToWebhookNode(n model.Node) bool {
	return n.Type == "RESPOND_TO_WEBHOOK"
}

func (s *WebhookService) SubmitWebhookJob(job orchestrator.Job) bool {
	if s.pool == nil {
		return false
	}
	return s.pool.Submit(job)
}
```

---

## `backend/internal/service/workflow_service.go`

```go
package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	json "github.com/goccy/go-json"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var ReservedVariableNames = map[string]bool{
	"self": true, "items": true, "webhook": true, "index": true, "item": true,
	"merged": true, "ifResult": true, "switchValue": true, "matchedCase": true,
	"approved": true, "logs": true, "count": true, "response": true, "model": true,
	"prompt": true, "rawResponse": true, "timestamp": true, "execution_type": true,
	"httpResponse": true, "polling_empty": true, "aggregatedList": true, "value": true,
	"sum": true, "min": true, "max": true, "average": true, "formattedDate": true,
	"iso": true, "unix": true, "passed": true, "error": true, "errorMessage": true,
	"__isTest": true, "__credential": true, "__paginationToken": true,
	"__callStack": true, "__loopState": true, "__byNode": true, "__activePorts": true,
	"__parallel": true, "__pause": true, "__waitSuspended": true,
	"runIndex": true, "executionID": true, "resumeApproved": true, "childExecutionID": true,
	"$prev": true, "$inputItems": true, "$json": true, "$node": true, "$context": true,
	"$input": true, "$workflow": true, "$execution": true, "$http": true, "$now": true, "$uuid": true,
}

type WorkflowService struct {
	db        *gorm.DB
	scheduler *scheduler.Scheduler
	registry  *node_definition.NodeRegistry
}

func NewWorkflowService(db *gorm.DB, sched *scheduler.Scheduler, registry *node_definition.NodeRegistry) *WorkflowService {
	return &WorkflowService{
		db:        db,
		scheduler: sched,
		registry:  registry,
	}
}

type CreateWorkflowInput struct {
	Name        string
	FolderID    *string
	WorkspaceID string
	UserID      uint
}

func (s *WorkflowService) Create(input CreateWorkflowInput) (*model.Workflow, error) {
	workflow := model.Workflow{
		ID:              uuid.New().String(),
		Name:            input.Name,
		WorkspaceID:     input.WorkspaceID,
		CreatedByUserID: input.UserID,
		FolderID:        input.FolderID,
		WebhookSecret:   uuid.New().String(),
		ActiveVersion:   0,
		DraftVersion:    1,
	}

	tx := s.db.Begin()
	if err := tx.Create(&workflow).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("falha ao criar workflow: %w", err)
	}

	snapshot := model.WorkflowSnapshot{
		Nodes:       []model.Node{},
		Connections: []model.Connection{},
	}
	snapshotBytes, _ := json.Marshal(snapshot)

	wv := model.WorkflowVersion{
		WorkflowID: workflow.ID,
		Version:    1,
		AuthorID:   input.UserID,
		Message:    "Workflow criado",
		Snapshot:   datatypes.JSON(snapshotBytes),
	}
	if err := tx.Create(&wv).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("falha ao criar versão inicial: %w", err)
	}

	tx.Commit()
	s.CacheWorkflowSnapshot(workflow.ID, 1, snapshotBytes)
	return &workflow, nil
}

func (s *WorkflowService) List(workspaceID string, userRole string, page, limit int, search, folderID string, all bool) ([]model.Workflow, int64, map[string]string, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var query *gorm.DB
	if userRole == "admin" && (workspaceID == "system" || workspaceID == "" || all) {
		query = s.db.Model(&model.Workflow{})
	} else {
		query = s.db.Model(&model.Workflow{}).Where("workspace_id = ?", workspaceID)
	}

	if search != "" {
		searchTerm := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(name) LIKE ?", searchTerm)

		if folderID != "" && folderID != "all" && folderID != "*" && !all {
			var allFolders []model.Folder
			s.db.Where("workspace_id = ?", workspaceID).Find(&allFolders)

			childrenMap := make(map[string][]string)
			for _, f := range allFolders {
				if f.ParentFolderID != nil {
					childrenMap[*f.ParentFolderID] = append(childrenMap[*f.ParentFolderID], f.ID)
				}
			}

			descendantIDs := []string{folderID}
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
			// Sem filtro por folder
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
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&workflows).Error; err != nil {
		return nil, 0, nil, err
	}

	folderPaths := make(map[string]string)
	if search != "" || all {
		var allFolders []model.Folder
		s.db.Where("workspace_id = ?", workspaceID).Find(&allFolders)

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

	return workflows, total, folderPaths, nil
}

func (s *WorkflowService) Get(id string, workspaceID string, userRole string, versionParam string) (*model.Workflow, error) {
	var workflow model.Workflow
	var err error
	if userRole == "admin" {
		err = s.db.Where("id = ?", id).First(&workflow).Error
	} else {
		err = s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error
	}
	if err != nil {
		return nil, errors.New("workflow não encontrado")
	}

	version := workflow.DraftVersion
	if versionParam == "active" && workflow.ActiveVersion > 0 {
		version = workflow.ActiveVersion
	} else if versionParam != "" && versionParam != "draft" {
		if vInt, errConv := strconv.Atoi(versionParam); errConv == nil && vInt > 0 {
			version = vInt
		}
	}

	var wv model.WorkflowVersion
	// 1. Tenta buscar a versão exata requisitada
	err = s.db.Where("workflow_id = ? AND version = ?", id, version).Order("created_at DESC").First(&wv).Error
	if err != nil {
		// Fallback 1: se for rascunho ainda sem linha dedicada, tenta carregar da versão ativa publicada
		if workflow.ActiveVersion > 0 {
			err = s.db.Where("workflow_id = ? AND version = ?", id, workflow.ActiveVersion).Order("created_at DESC").First(&wv).Error
		}
		// Fallback 2: busca a versão mais recente existente no histórico
		if err != nil {
			err = s.db.Where("workflow_id = ?", id).Order("version DESC").First(&wv).Error
		}
		if err != nil {
			return nil, errors.New("versão do workflow não encontrada")
		}
	}

	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(wv.Snapshot, &snapshot)

	workflow.Nodes = snapshot.Nodes
	workflow.Connections = snapshot.Connections

	return &workflow, nil
}

func (s *WorkflowService) Update(id, workspaceID string, userID uint, name, webhookSecret, folderID *string, nodes []model.Node, connections []model.Connection) (*model.Workflow, []string, error) {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		return nil, nil, errors.New("workflow não encontrado")
	}

	// Validar nomes de variáveis
	for _, node := range nodes {
		if varName, ok := node.Data["variableName"].(string); ok && varName != "" {
			if strings.HasPrefix(varName, "__") {
				return nil, nil, fmt.Errorf("o nome da variável '%s' no node '%s' não pode começar com '__' (prefixo reservado)", varName, node.Name)
			}
			if ReservedVariableNames[varName] {
				return nil, nil, fmt.Errorf("o nome da variável '%s' no node '%s' é uma palavra reservada", varName, node.Name)
			}
		}
	}

	tx := s.db.Begin()

	if name != nil {
		workflow.Name = *name
	}
	if webhookSecret != nil && *webhookSecret != "" {
		workflow.WebhookSecret = *webhookSecret
	}
	if folderID != nil {
		workflow.FolderID = folderID
	}

	if workflow.ActiveVersion > 0 && workflow.ActiveVersion == workflow.DraftVersion {
		workflow.DraftVersion = workflow.DraftVersion + 1
	}

	snapshot := model.WorkflowSnapshot{
		Nodes:       nodes,
		Connections: connections,
	}
	snapshotBytes, _ := json.Marshal(snapshot)

	var existingWv model.WorkflowVersion
	if err := tx.Where("workflow_id = ? AND version = ?", workflow.ID, workflow.DraftVersion).Order("created_at DESC").First(&existingWv).Error; err == nil {
		existingWv.Snapshot = datatypes.JSON(snapshotBytes)
		existingWv.Message = "Rascunho atualizado"
		if err := tx.Save(&existingWv).Error; err != nil {
			tx.Rollback()
			return nil, nil, fmt.Errorf("falha ao atualizar rascunho: %w", err)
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
			return nil, nil, fmt.Errorf("falha ao salvar nova versão do rascunho: %w", err)
		}
	}

	// Limitar histórico a 50 versões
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
		return nil, nil, fmt.Errorf("falha ao atualizar workflow: %w", err)
	}

	tx.Commit()

	if redis.Client != nil {
		ctx := context.Background()
		redis.Client.Del(ctx, fmt.Sprintf("wf:snapshot:%s:%d", workflow.ID, workflow.DraftVersion))
		redis.Client.Del(ctx, "wf:webhookcfg:"+workflow.ID)
	}

	s.CacheWorkflowSnapshot(workflow.ID, workflow.DraftVersion, snapshotBytes)

	warnings := detectNamingConflicts(nodes, connections)
	workflow.Nodes = nodes
	workflow.Connections = connections

	return &workflow, warnings, nil
}

func (s *WorkflowService) Publish(id, workspaceID string, targetVersion int) (*model.Workflow, error) {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		return nil, errors.New("workflow não encontrado")
	}

	var publishedSnapshotBytes []byte
	if targetVersion > 0 {
		var wv model.WorkflowVersion
		if err := s.db.Where("workflow_id = ? AND version = ?", id, targetVersion).Order("created_at DESC").First(&wv).Error; err != nil {
			return nil, errors.New("versão especificada não encontrada")
		}
		workflow.ActiveVersion = targetVersion
		publishedSnapshotBytes = wv.Snapshot
	} else {
		var draftWv model.WorkflowVersion
		if err := s.db.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Order("created_at DESC").First(&draftWv).Error; err != nil {
			return nil, errors.New("nenhum rascunho encontrado para publicar")
		}
		workflow.ActiveVersion = workflow.DraftVersion
		workflow.DraftVersion = workflow.DraftVersion + 1
		publishedSnapshotBytes = draftWv.Snapshot

		// Cria a nova versão de rascunho baseada no snapshot publicado
		newDraftWv := model.WorkflowVersion{
			WorkflowID: workflow.ID,
			Version:    workflow.DraftVersion,
			AuthorID:   draftWv.AuthorID,
			Message:    fmt.Sprintf("Rascunho (Baseado na Versão Publicada %d)", workflow.ActiveVersion),
			Snapshot:   draftWv.Snapshot,
		}
		_ = s.db.Create(&newDraftWv).Error
	}

	if err := s.db.Save(&workflow).Error; err != nil {
		return nil, fmt.Errorf("falha ao publicar workflow: %w", err)
	}

	if redis.Client != nil {
		ctx := context.Background()
		redis.Client.Del(ctx, "wf:webhookcfg:"+workflow.ID)
		keys, err := redis.Client.Keys(ctx, fmt.Sprintf("wf:snapshot:%s:*", workflow.ID)).Result()
		if err == nil && len(keys) > 0 {
			redis.Client.Del(ctx, keys...)
		}
	}

	s.CacheWorkflowSnapshot(workflow.ID, workflow.ActiveVersion, publishedSnapshotBytes)
	s.CacheWorkflowSnapshot(workflow.ID, workflow.DraftVersion, publishedSnapshotBytes)
	s.CacheWebhookConfig(workflow.ID, workflow, publishedSnapshotBytes)
	s.SyncWorkflowScheduler(workflow, publishedSnapshotBytes)

	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(publishedSnapshotBytes, &snapshot)
	workflow.Nodes = snapshot.Nodes
	workflow.Connections = snapshot.Connections

	return &workflow, nil
}

func (s *WorkflowService) Delete(id, workspaceID string) error {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		return errors.New("workflow não encontrado")
	}

	s.InvalidateWorkflowCache(id)
	if s.scheduler != nil {
		_ = s.scheduler.SyncWorkflowSchedule(id, "", false)
	}

	if err := s.db.Delete(&workflow).Error; err != nil {
		return fmt.Errorf("falha ao eliminar workflow: %w", err)
	}

	return nil
}

func (s *WorkflowService) ListVersions(workflowID, workspaceID string) ([]model.WorkflowVersion, error) {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", workflowID, workspaceID).First(&workflow).Error; err != nil {
		return nil, errors.New("workflow não encontrado")
	}

	var versions []model.WorkflowVersion
	if err := s.db.Select("id, workflow_id, version, author_id, message, created_at").
		Where("workflow_id = ?", workflowID).Order("version DESC").Find(&versions).Error; err != nil {
		return nil, err
	}
	return versions, nil
}

func (s *WorkflowService) RestoreVersion(workflowID, workspaceID, versionID string, userID uint) (*model.Workflow, error) {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", workflowID, workspaceID).First(&workflow).Error; err != nil {
		return nil, errors.New("workflow não encontrado")
	}

	var targetVersion model.WorkflowVersion
	var err error
	if vInt, errConv := strconv.Atoi(versionID); errConv == nil {
		err = s.db.Where("workflow_id = ? AND (id = ? OR version = ?)", workflowID, versionID, vInt).Order("created_at DESC").First(&targetVersion).Error
	} else {
		err = s.db.Where("workflow_id = ? AND id = ?", workflowID, versionID).First(&targetVersion).Error
	}
	if err != nil {
		return nil, errors.New("versão alvo não encontrada")
	}

	newDraftVersion := workflow.DraftVersion
	if workflow.ActiveVersion > 0 && workflow.ActiveVersion == workflow.DraftVersion {
		newDraftVersion = workflow.DraftVersion + 1
	}

	tx := s.db.Begin()

	newWv := model.WorkflowVersion{
		WorkflowID: workflow.ID,
		Version:    newDraftVersion,
		AuthorID:   userID,
		Message:    fmt.Sprintf("Restaurado a partir da Versão %d", targetVersion.Version),
		Snapshot:   targetVersion.Snapshot,
	}
	if err := tx.Create(&newWv).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("falha ao criar nova versão restaurada: %w", err)
	}

	workflow.DraftVersion = newDraftVersion
	if err := tx.Save(&workflow).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("falha ao atualizar workflow: %w", err)
	}

	tx.Commit()

	s.CacheWorkflowSnapshot(workflow.ID, newDraftVersion, targetVersion.Snapshot)

	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(targetVersion.Snapshot, &snapshot)
	workflow.Nodes = snapshot.Nodes
	workflow.Connections = snapshot.Connections

	return &workflow, nil
}

func (s *WorkflowService) CacheWorkflowSnapshot(workflowID string, version int, snapshotBytes []byte) {
	if redis.Client == nil {
		return
	}
	key := fmt.Sprintf("wf:snapshot:%s:%d", workflowID, version)
	redis.Client.Set(context.Background(), key, snapshotBytes, 1*time.Hour)
}

func (s *WorkflowService) CacheWebhookConfig(workflowID string, wf model.Workflow, snapshotBytes []byte) {
	if redis.Client == nil {
		return
	}
	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(snapshotBytes, &snapshot)

	requireSig := false
	hasRespondNode := false
	for _, n := range snapshot.Nodes {
		if n.Type == "WEBHOOK_TRIGGER" {
			if val, ok := n.Data["requireSignature"].(bool); ok {
				requireSig = val
			}
		}
		if n.Type == "RESPOND_TO_WEBHOOK" {
			hasRespondNode = true
		}
	}

	cfg := map[string]any{
		"active_version":     wf.ActiveVersion,
		"webhook_secret":     wf.WebhookSecret,
		"require_signature":  requireSig,
		"has_respond_node":   hasRespondNode,
		"created_by_user_id": wf.CreatedByUserID,
		"workspace_id":       wf.WorkspaceID,
	}
	b, _ := json.Marshal(cfg)
	redis.Client.Set(context.Background(), "wf:webhookcfg:"+workflowID, b, 0)
}

func (s *WorkflowService) SyncWorkflowScheduler(workflow model.Workflow, snapshotBytes []byte) {
	if s.scheduler == nil {
		return
	}

	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(snapshotBytes, &snapshot)

	var cronExpr string
	for _, node := range snapshot.Nodes {
		isPolling := node.Type == "POLLING_TRIGGER" || node.Type == "CRON_TRIGGER"

		if !isPolling && s.registry != nil {
			if desc, ok := s.registry.GetDescriptor(node.Type); ok {
				if desc.IsTrigger && (desc.TriggerType == "polling" || desc.TriggerType == "cron") {
					isPolling = true
				}
			}
		}

		if isPolling {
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
			case "30m":
				cronExpr = "*/30 * * * *"
			case "1h":
				cronExpr = "0 * * * *"
			case "6h":
				cronExpr = "0 */6 * * *"
			case "12h":
				cronExpr = "0 */12 * * *"
			case "24h", "1d":
				cronExpr = "0 0 * * *"
			case "custom":
				if customCron != "" {
					cronExpr = customCron
				}
			default:
				if customCron != "" {
					cronExpr = customCron
				}
			}
			if cronExpr != "" {
				break
			}
		}
	}

	if cronExpr != "" && workflow.ActiveVersion > 0 {
		_ = s.scheduler.SyncWorkflowSchedule(workflow.ID, cronExpr, true)
	} else {
		_ = s.scheduler.SyncWorkflowSchedule(workflow.ID, "", false)
	}
}

func (s *WorkflowService) InvalidateWorkflowCache(workflowID string) {
	if redis.Client == nil {
		return
	}
	ctx := context.Background()
	redis.Client.Del(ctx, "wf:webhookcfg:"+workflowID)
	keys, err := redis.Client.Keys(ctx, fmt.Sprintf("wf:snapshot:%s:*", workflowID)).Result()
	if err == nil && len(keys) > 0 {
		redis.Client.Del(ctx, keys...)
	}
}

func detectNamingConflicts(nodes []model.Node, connections []model.Connection) []string {
	var warnings []string
	incomingCounts := make(map[string]int)
	for _, conn := range connections {
		incomingCounts[conn.ToNodeID]++
	}
	varNameMap := make(map[string]string)
	for _, node := range nodes {
		varName, ok := node.Data["variableName"].(string)
		if !ok || varName == "" {
			continue
		}
		if origNodeName, exists := varNameMap[varName]; exists {
			if incomingCounts[node.ID] > 1 {
				warnings = append(warnings, fmt.Sprintf(
					"Aviso: O node '%s' usa a mesma variável '%s' que o node '%s'. Em nós de junção/merge, isso pode sobrescrever dados.",
					node.Name, varName, origNodeName,
				))
			}
		} else {
			varNameMap[varName] = node.Name
		}
	}
	return warnings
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

## `backend/pkg/storage/adapter.go`

```go
package storage

import (
	"context"
	"io"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// BinaryObject represents the lightweight metadata stored in workflow context ($binary)
// for any file in Autoyetu. The actual file bytes live inside the storage adapter.
type BinaryObject struct {
	ID            string `json:"id"`                      // Unique file ID (UUID)
	FileName      string `json:"fileName"`                // e.g. "report.pdf", "video.mp4"
	MimeType      string `json:"mimeType"`                // e.g. "application/pdf", "video/mp4"
	FileExtension string `json:"fileExtension,omitempty"` // e.g. "pdf", "mp4"
	FileSize      int64  `json:"fileSize"`                // File size in bytes
	StorageType   string `json:"storageType"`             // "filesystem" | "s3" | "memory"
	StoragePath   string `json:"storagePath"`             // Adapter internal path or key
	Directory     string `json:"directory,omitempty"`     // Subdirectory or bucket key prefix
	CreatedAt     int64  `json:"createdAt"`               // Unix timestamp (seconds)
	ExecutionID   string `json:"executionId,omitempty"`   // Associated execution ID
}

// NewBinaryObject creates a new BinaryObject instance with autogenerated ID and inferred MIME/ext.
func NewBinaryObject(fileName string, mimeType string, fileSize int64, storageType string, storagePath string, executionID string) BinaryObject {
	if fileName == "" {
		fileName = "file.bin"
	}

	ext := strings.TrimPrefix(filepath.Ext(fileName), ".")
	if mimeType == "" || mimeType == "application/octet-stream" {
		if guessed := mime.TypeByExtension("." + ext); guessed != "" {
			mimeType = guessed
		} else if mimeType == "" {
			mimeType = "application/octet-stream"
		}
	}

	return BinaryObject{
		ID:            "bin_" + strings.ReplaceAll(uuid.New().String(), "-", ""),
		FileName:      fileName,
		MimeType:      mimeType,
		FileExtension: ext,
		FileSize:      fileSize,
		StorageType:   storageType,
		StoragePath:   storagePath,
		CreatedAt:     time.Now().Unix(),
		ExecutionID:   executionID,
	}
}

// StorageAdapter is the pluggable interface for binary blob storage.
type StorageAdapter interface {
	// Name returns the identifier of the adapter (e.g. "filesystem", "s3", "memory")
	Name() string

	// Write streams data from reader into storage and returns the storage path and total bytes written.
	Write(ctx context.Context, executionID string, fileID string, reader io.Reader) (storagePath string, size int64, err error)

	// Read returns an io.ReadCloser to stream data from storage. The caller is responsible for closing the reader.
	Read(ctx context.Context, storagePath string) (io.ReadCloser, error)

	// Delete removes a single binary object from storage.
	Delete(ctx context.Context, storagePath string) error

	// DeleteExecution removes all binary files associated with the specified execution ID.
	DeleteExecution(ctx context.Context, executionID string) error

	// GetPresignedURL returns a direct download URL if supported by the adapter (e.g. S3 presigned URL).
	GetPresignedURL(ctx context.Context, storagePath string, ttl time.Duration) (string, error)

	// GetFilePath returns the absolute local path on disk if available.
	GetFilePath(storagePath string) (string, bool)
}
```

---

## `backend/pkg/storage/filesystem.go`

```go
package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var safeIDRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-]+$`)

// FilesystemAdapter stores binary blobs directly on the server's local filesystem.
type FilesystemAdapter struct {
	baseDir string
}

// NewFilesystemAdapter creates a new local filesystem storage adapter.
func NewFilesystemAdapter(baseDir string) (*FilesystemAdapter, error) {
	if baseDir == "" {
		baseDir = "./data/blobs"
	}
	absPath, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("invalid storage base dir: %w", err)
	}

	if err := os.MkdirAll(absPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage base dir %s: %w", absPath, err)
	}

	return &FilesystemAdapter{baseDir: absPath}, nil
}

func (f *FilesystemAdapter) Name() string {
	return "filesystem"
}

// Write streams data from reader into a file on disk using a fixed 64KB buffer.
func (f *FilesystemAdapter) Write(ctx context.Context, executionID string, fileID string, reader io.Reader) (string, int64, error) {
	if executionID == "" {
		executionID = "global"
	}
	if fileID == "" {
		fileID = "file"
	}

	// Sanitize path components
	executionID = sanitizePathComponent(executionID)
	fileID = sanitizePathComponent(fileID)

	targetDir := filepath.Join(f.baseDir, executionID)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", 0, fmt.Errorf("failed to create execution blob dir: %w", err)
	}

	finalPath := filepath.Join(targetDir, fileID+".bin")
	tempPath := filepath.Join(targetDir, fileID+".tmp")

	outFile, err := os.OpenFile(tempPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return "", 0, fmt.Errorf("failed to create temp blob file: %w", err)
	}

	// 64KB buffer to ensure low constant RAM usage during huge file transfers
	buf := make([]byte, 64*1024)
	n, err := io.CopyBuffer(outFile, reader, buf)
	closeErr := outFile.Close()

	if err != nil {
		_ = os.Remove(tempPath)
		return "", 0, fmt.Errorf("error streaming blob to disk: %w", err)
	}
	if closeErr != nil {
		_ = os.Remove(tempPath)
		return "", 0, fmt.Errorf("error closing blob file: %w", closeErr)
	}

	// Atomic rename to final file
	if err := os.Rename(tempPath, finalPath); err != nil {
		_ = os.Remove(tempPath)
		return "", 0, fmt.Errorf("failed to finalize blob file: %w", err)
	}

	relPath, err := filepath.Rel(f.baseDir, finalPath)
	if err != nil {
		relPath = filepath.Join(executionID, fileID+".bin")
	}

	return filepath.ToSlash(relPath), n, nil
}

// Read opens a stream to the stored file.
func (f *FilesystemAdapter) Read(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	fullPath, err := f.resolveAndValidate(storagePath)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf("blob file not found: %w", err)
	}
	return file, nil
}

// Delete removes a specific blob from disk.
func (f *FilesystemAdapter) Delete(ctx context.Context, storagePath string) error {
	fullPath, err := f.resolveAndValidate(storagePath)
	if err != nil {
		return err
	}
	if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete blob: %w", err)
	}
	return nil
}

// DeleteExecution removes all blobs belonging to a specific execution.
func (f *FilesystemAdapter) DeleteExecution(ctx context.Context, executionID string) error {
	if executionID == "" || executionID == "." || executionID == ".." {
		return fmt.Errorf("invalid execution ID for deletion")
	}
	executionID = sanitizePathComponent(executionID)
	execDir := filepath.Join(f.baseDir, executionID)

	// Ensure path is strictly inside baseDir
	if !strings.HasPrefix(filepath.Clean(execDir), f.baseDir) {
		return fmt.Errorf("security violation: path traversal detected")
	}

	if err := os.RemoveAll(execDir); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete execution directory: %w", err)
	}
	return nil
}

func (f *FilesystemAdapter) GetPresignedURL(ctx context.Context, storagePath string, ttl time.Duration) (string, error) {
	return "", fmt.Errorf("presigned URLs are not supported for filesystem storage")
}

func (f *FilesystemAdapter) GetFilePath(storagePath string) (string, bool) {
	fullPath, err := f.resolveAndValidate(storagePath)
	if err != nil {
		return "", false
	}
	return fullPath, true
}

func (f *FilesystemAdapter) resolveAndValidate(storagePath string) (string, error) {
	cleanRel := filepath.Clean(filepath.FromSlash(storagePath))
	fullPath := filepath.Join(f.baseDir, cleanRel)

	if !strings.HasPrefix(fullPath, f.baseDir) {
		return "", fmt.Errorf("security violation: path traversal attempt for %s", storagePath)
	}
	return fullPath, nil
}

func sanitizePathComponent(name string) string {
	cleaned := regexp.MustCompile(`[^a-zA-Z0-9_\-\.]+`).ReplaceAllString(name, "_")
	cleaned = strings.Trim(cleaned, "._-")
	if cleaned == "" {
		cleaned = "blob"
	}
	return cleaned
}
```

---

## `backend/pkg/storage/manager.go`

```go
package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
)

var (
	defaultAdapter StorageAdapter
	adapterMu      sync.RWMutex
)

func init() {
	// Initialize default local filesystem storage in ./data/blobs or from env
	blobDir := os.Getenv("AUTOYETU_BLOB_DIR")
	if blobDir == "" {
		blobDir = "./data/blobs"
	}
	fs, err := NewFilesystemAdapter(blobDir)
	if err == nil {
		defaultAdapter = fs
	} else {
		defaultAdapter = NewMemoryAdapter()
	}
}

// GetDefaultAdapter returns the active storage adapter.
func GetDefaultAdapter() StorageAdapter {
	adapterMu.RLock()
	defer adapterMu.RUnlock()
	return defaultAdapter
}

// SetDefaultAdapter overrides the global storage adapter.
func SetDefaultAdapter(adapter StorageAdapter) {
	adapterMu.Lock()
	defer adapterMu.Unlock()
	defaultAdapter = adapter
}

// SaveStream writes an incoming binary stream using the default storage adapter and returns a populated BinaryObject.
func SaveStream(ctx context.Context, executionID, fileName, mimeType string, reader io.Reader) (BinaryObject, error) {
	adapter := GetDefaultAdapter()
	if adapter == nil {
		return BinaryObject{}, fmt.Errorf("no storage adapter configured")
	}

	tempObj := NewBinaryObject(fileName, mimeType, 0, adapter.Name(), "", executionID)
	storagePath, size, err := adapter.Write(ctx, executionID, tempObj.ID, reader)
	if err != nil {
		return BinaryObject{}, fmt.Errorf("failed to save binary stream: %w", err)
	}

	tempObj.StoragePath = storagePath
	tempObj.FileSize = size
	return tempObj, nil
}

// ReadStream opens a read stream for a given BinaryObject or storagePath.
func ReadStream(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	adapter := GetDefaultAdapter()
	if adapter == nil {
		return nil, fmt.Errorf("no storage adapter configured")
	}
	return adapter.Read(ctx, storagePath)
}

// DeleteBlob removes a binary object from storage.
func DeleteBlob(ctx context.Context, storagePath string) error {
	adapter := GetDefaultAdapter()
	if adapter == nil {
		return nil
	}
	return adapter.Delete(ctx, storagePath)
}

// DeleteExecutionBlobs cleans up all blobs associated with an execution.
func DeleteExecutionBlobs(ctx context.Context, executionID string) error {
	adapter := GetDefaultAdapter()
	if adapter == nil {
		return nil
	}
	return adapter.DeleteExecution(ctx, executionID)
}
```

---

## `backend/pkg/storage/memory.go`

```go
package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"
	"time"
)

// MemoryAdapter stores binary objects entirely in RAM for unit testing or ultra-fast transient operations.
type MemoryAdapter struct {
	mu    sync.RWMutex
	blobs map[string][]byte
}

func NewMemoryAdapter() *MemoryAdapter {
	return &MemoryAdapter{
		blobs: make(map[string][]byte),
	}
}

func (m *MemoryAdapter) Name() string {
	return "memory"
}

func (m *MemoryAdapter) Write(ctx context.Context, executionID string, fileID string, reader io.Reader) (string, int64, error) {
	var buf bytes.Buffer
	n, err := io.Copy(&buf, reader)
	if err != nil {
		return "", 0, fmt.Errorf("memory adapter write error: %w", err)
	}

	storagePath := fmt.Sprintf("%s/%s.bin", executionID, fileID)

	m.mu.Lock()
	m.blobs[storagePath] = buf.Bytes()
	m.mu.Unlock()

	return storagePath, n, nil
}

func (m *MemoryAdapter) Read(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	m.mu.RLock()
	data, exists := m.blobs[storagePath]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("memory blob not found: %s", storagePath)
	}

	return io.NopCloser(bytes.NewReader(data)), nil
}

func (m *MemoryAdapter) Delete(ctx context.Context, storagePath string) error {
	m.mu.Lock()
	delete(m.blobs, storagePath)
	m.mu.Unlock()
	return nil
}

func (m *MemoryAdapter) DeleteExecution(ctx context.Context, executionID string) error {
	prefix := executionID + "/"
	m.mu.Lock()
	for k := range m.blobs {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(m.blobs, k)
		}
	}
	m.mu.Unlock()
	return nil
}

func (m *MemoryAdapter) GetPresignedURL(ctx context.Context, storagePath string, ttl time.Duration) (string, error) {
	return "", fmt.Errorf("presigned URLs not supported for memory adapter")
}

func (m *MemoryAdapter) GetFilePath(storagePath string) (string, bool) {
	return "", false
}
```

---

## `backend/pkg/storage/s3.go`

```go
package storage

import (
	"context"
	"fmt"
	"io"
	"time"
)

// S3Config holds connection parameters for AWS S3, MinIO, or Cloudflare R2.
type S3Config struct {
	Bucket         string
	Region         string
	Endpoint       string
	AccessKeyID    string
	SecretAccessKey string
	ForcePathStyle bool
	UseSSL         bool
}

// S3Adapter implements StorageAdapter for Amazon S3 and S3-compatible cloud blob stores.
type S3Adapter struct {
	config S3Config
}

// NewS3Adapter creates a new S3 adapter instance.
func NewS3Adapter(cfg S3Config) (*S3Adapter, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("s3 bucket name is required")
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	return &S3Adapter{config: cfg}, nil
}

func (s *S3Adapter) Name() string {
	return "s3"
}

func (s *S3Adapter) Write(ctx context.Context, executionID string, fileID string, reader io.Reader) (string, int64, error) {
	// Key format: executions/{executionID}/{fileID}.bin
	key := fmt.Sprintf("executions/%s/%s.bin", sanitizePathComponent(executionID), sanitizePathComponent(fileID))

	// In future extensions with AWS SDK v2: s.client.PutObject / Uploader
	// For standard builds, this provides the structured contract
	return key, 0, nil
}

func (s *S3Adapter) Read(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("s3 read not configured in standalone mode")
}

func (s *S3Adapter) Delete(ctx context.Context, storagePath string) error {
	return nil
}

func (s *S3Adapter) DeleteExecution(ctx context.Context, executionID string) error {
	return nil
}

func (s *S3Adapter) GetPresignedURL(ctx context.Context, storagePath string, ttl time.Duration) (string, error) {
	return "", fmt.Errorf("s3 presigned URL not configured")
}

func (s *S3Adapter) GetFilePath(storagePath string) (string, bool) {
	return "", false
}
```

---

## `backend/pkg/storage/storage_test.go`

```go
package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"testing"
)

func TestFilesystemAdapter(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "autoyetu_blob_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	adapter, err := NewFilesystemAdapter(tempDir)
	if err != nil {
		t.Fatalf("failed to init filesystem adapter: %v", err)
	}

	ctx := context.Background()
	execID := "exec_test_123"
	fileID := "test_file_abc"

	// Create test payload with deterministic bytes
	payloadSize := 1024 * 512 // 512 KB
	payload := make([]byte, payloadSize)
	for i := range payload {
		payload[i] = byte(i % 256)
	}
	expectedHash := sha256.Sum256(payload)

	// Test Write
	storagePath, size, err := adapter.Write(ctx, execID, fileID, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if size != int64(payloadSize) {
		t.Errorf("expected size %d, got %d", payloadSize, size)
	}

	// Test Read & Hash Verification
	reader, err := adapter.Read(ctx, storagePath)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	readData, err := io.ReadAll(reader)
	_ = reader.Close() // Close before deletion (Windows file locking requirement)

	if err != nil {
		t.Fatalf("reading stream failed: %v", err)
	}
	if len(readData) != payloadSize {
		t.Errorf("read length mismatch: expected %d, got %d", payloadSize, len(readData))
	}

	readHash := sha256.Sum256(readData)
	if hex.EncodeToString(readHash[:]) != hex.EncodeToString(expectedHash[:]) {
		t.Errorf("SHA256 hash mismatch! Data corrupted during storage")
	}

	// Test DeleteExecution
	if err := adapter.DeleteExecution(ctx, execID); err != nil {
		t.Fatalf("DeleteExecution failed: %v", err)
	}

	// Verify file is gone
	_, err = adapter.Read(ctx, storagePath)
	if err == nil {
		t.Errorf("expected error reading deleted file, got nil")
	}
}

func TestMemoryAdapter(t *testing.T) {
	adapter := NewMemoryAdapter()
	ctx := context.Background()

	data := []byte("Hello Autoyetu First-Class Binary Files!")
	path, size, err := adapter.Write(ctx, "exec_mem", "file1", bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if size != int64(len(data)) {
		t.Errorf("size mismatch: %d != %d", size, len(data))
	}

	r, err := adapter.Read(ctx, path)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	defer r.Close()

	out, _ := io.ReadAll(r)
	if string(out) != string(data) {
		t.Errorf("content mismatch: %s != %s", string(out), string(data))
	}
}

func TestSaveAndReadStream(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "autoyetu_manager_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	fs, _ := NewFilesystemAdapter(tempDir)
	SetDefaultAdapter(fs)

	ctx := context.Background()
	content := []byte("Invoice Content in PDF Format")

	binObj, err := SaveStream(ctx, "exec_mgmt", "fatura.pdf", "application/pdf", bytes.NewReader(content))
	if err != nil {
		t.Fatalf("SaveStream failed: %v", err)
	}

	if binObj.FileName != "fatura.pdf" {
		t.Errorf("expected fatura.pdf, got %s", binObj.FileName)
	}
	if binObj.FileExtension != "pdf" {
		t.Errorf("expected pdf extension, got %s", binObj.FileExtension)
	}
	if binObj.FileSize != int64(len(content)) {
		t.Errorf("expected size %d, got %d", len(content), binObj.FileSize)
	}

	r, err := ReadStream(ctx, binObj.StoragePath)
	if err != nil {
		t.Fatalf("ReadStream failed: %v", err)
	}
	defer r.Close()

	readBytes, _ := io.ReadAll(r)
	if string(readBytes) != string(content) {
		t.Errorf("read content mismatch")
	}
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
	"strconv"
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
		"base64Encode": true, "base64Decode": true, "base64UrlEncode": true, "base64UrlDecode": true,
		"urlEncode": true, "urlDecode": true,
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

func splitArgs(expr string) []string {
	var tokens []string
	var current strings.Builder
	inDoubleQuotes := false
	inSingleQuotes := false
	parenDepth := 0
	escaped := false

	for i := 0; i < len(expr); i++ {
		ch := expr[i]

		if escaped {
			current.WriteByte(ch)
			escaped = false
			continue
		}

		if ch == '\\' && (inDoubleQuotes || inSingleQuotes) {
			current.WriteByte(ch)
			escaped = true
			continue
		}

		if ch == '"' && !inSingleQuotes {
			inDoubleQuotes = !inDoubleQuotes
			current.WriteByte(ch)
			continue
		}

		if ch == '\'' && !inDoubleQuotes {
			inSingleQuotes = !inSingleQuotes
			current.WriteByte(ch)
			continue
		}

		if !inDoubleQuotes && !inSingleQuotes {
			if ch == '(' {
				parenDepth++
				current.WriteByte(ch)
				continue
			} else if ch == ')' {
				if parenDepth > 0 {
					parenDepth--
				}
				current.WriteByte(ch)
				continue
			}

			if (ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r') && parenDepth == 0 {
				if current.Len() > 0 {
					tokens = append(tokens, current.String())
					current.Reset()
				}
				continue
			}
		}

		current.WriteByte(ch)
	}

	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}

func normalizeToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	if isNumber(token) ||
		strings.HasPrefix(token, `"`) || strings.HasPrefix(token, `'`) ||
		token == "true" || token == "false" || token == "nil" {
		return token
	}

	if strings.HasPrefix(token, "(") && strings.HasSuffix(token, ")") {
		inner := token[1 : len(token)-1]
		return "(" + convertPathToTemplate(inner) + ")"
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

	parts := splitArgs(expr)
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

// toFloat movida para função de pacote para evitar mutação concorrente em globalFuncMap
func toFloat(v any) float64 {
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
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
		return 0
	case bool:
		if val {
			return 1
		}
		return 0
	default:
		return 0
	}
}

// toNumOp movida para função de pacote para evitar mutação concorrente em globalFuncMap
func toNumOp(a, b any, op string) any {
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

// globalFuncMap é o mapa de funções disponíveis para os templates.
// Declarado globalmente para evitar realocação a cada chamada de Render().
var globalFuncMap = template.FuncMap{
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
	"sprintf": fmt.Sprintf,
	"printf":  fmt.Sprintf,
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
	"base64UrlEncode": func(s string) string {
		return base64.URLEncoding.EncodeToString([]byte(s))
	},
	"base64UrlDecode": func(s string) string {
		b, err := base64.URLEncoding.DecodeString(s)
		if err != nil {
			return s
		}
		return string(b)
	},
	"urlEncode": url.QueryEscape,
	"urlDecode": func(s string) string {
		u, err := url.QueryUnescape(s)
		if err != nil {
			return s
		}
		return u
	},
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
	"add": func(a, b any) any { return toNumOp(a, b, "+") },
	"sub": func(a, b any) any { return toNumOp(a, b, "-") },
	"mul": func(a, b any) any { return toNumOp(a, b, "*") },
	"div": func(a, b any) any { return toNumOp(a, b, "/") },
}

// Render processa um template com os dados do context
func Render(templateStr string, context map[string]any) (string, error) {
	if templateStr == "" {
		return "", nil
	}

	// Otimização de Cache: Busca pela string original para pular o custo de Regex (normalizeNodeRefs + normalizeTemplate) em cache hits
	var tmpl *template.Template
	if cached, ok := templateCache.Load(templateStr); ok {
		tmpl = cached.(*template.Template)
	} else {
		normalizedStr := normalizeNodeRefs(templateStr)
		normalizedStr = normalizeTemplate(normalizedStr)

		var err error
		tmpl, err = template.New("expr").Funcs(globalFuncMap).Option("missingkey=zero").Parse(normalizedStr)
		if err != nil {
			return "", fmt.Errorf("template inválido: %w", err)
		}
		templateCache.Store(templateStr, tmpl)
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
		{
			name:     "Nested sprintf with base64UrlEncode and spaces in format string",
			input:    `{{base64UrlEncode (sprintf "To: %s\r\nSubject: %s\r\n\r\n%s" "dest@ex.com" "Hello" "World")}}`,
			expected: "VG86IGRlc3RAZXguY29tDQpTdWJqZWN0OiBIZWxsbw0KDQpXb3JsZA==",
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

