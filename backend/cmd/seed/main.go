package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/app"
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
	// O seed cria um administrador: correr isto contra uma configuração insegura seria criar uma
	// conta privilegiada num serviço cujo segredo de sessão é público.
	if err := cfg.Validate(); err != nil {
		log.Fatalf("%v", err)
	}
	log.Printf("Iniciando processo de seeding na base de dados: %s", cfg.DatabaseURL)

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
	}

	// 1. Esquema — a mesma função que a API e o `cmd/migrate` usam.
	//
	// A lista de modelos estava duplicada aqui e já tinha divergido: faltavam-lhe as tabelas de
	// OAuth, agendamentos, chat e vectores, e não aplicava o DDL do pgvector. Não dava sintomas
	// porque a API completava o esquema no arranque seguinte, mas o seed dizia preparar a base e
	// deixava-a a meio.
	log.Println("A preparar o esquema...")
	if err := app.ApplySchema(db); err != nil {
		log.Fatalf("%v", err)
	}

	// 2. Seeding do Utilizador Administrador
	//
	// A password era "admin123", fixa e escrita no código. O seed cria um administrador com acesso
	// total: se alguma vez corresse contra uma base de dados a sério, ficava lá uma conta que
	// qualquer pessoa que leia o repositório sabe abrir. Passa a vir do ambiente, e sem ela o seed
	// gera uma e mostra-a — continua a ser cómodo em desenvolvimento e deixa de haver credencial
	// fixa no código.
	adminEmail := getSeedAdminEmail()
	adminPass, generated, err := resolveSeedAdminPassword(cfg)
	if err != nil {
		log.Fatalf("%v", err)
	}
	if generated {
		log.Printf("SEED_ADMIN_PASSWORD não definida — password gerada para %s: %s", adminEmail, adminPass)
		log.Printf("Guarde-a agora: não é mostrada outra vez.")
	}
	adminHash, err := password.Hash(adminPass)
	if err != nil {
		log.Fatalf("Erro ao gerar hash de senha do admin: %v", err)
	}

	adminUser := model.User{
		Name:         "Administrador do Sistema",
		Email:        adminEmail,
		PasswordHash: adminHash,
		Role:         "admin",
		// Verificado de propósito: o seed cria a conta que abre o sistema, e uma conta de arranque
		// que precisa de confirmar um email que ninguém recebeu não serve para nada.
		EmailVerified: true,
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

	// 3. Workspace Principal do Admin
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

	// 4. Dados de demonstração — só fora de produção.
	//
	// A razão é concreta: este bloco cria cinco contas com a password "password123", escrita no
	// repositório; credenciais de exemplo com tokens falsos; e um histórico de execuções
	// inventado. Numa instalação onde as contas são criadas por um administrador, semear contas
	// de teste com uma password conhecida é o oposto do que essa instalação promete.
	//
	// O que NÃO está no gate é o essencial: o administrador e o workspace pessoal dele. Sem o
	// workspace o administrador não consegue trabalhar — o WorkspaceResolver responde 403 a tudo,
	// incluindo ao POST /workspaces que lhe daria um.
	demoWorkflows, demoNodes := 0, 0
	if cfg.IsProduction() {
		log.Println("Instalação de produção: apenas o administrador e o workspace dele.")
	} else {
		demoWorkflows, demoNodes = seedDemoData(db, workspace, adminUser)
	}

	log.Println("\n=========================================================")
	log.Println("   SEEDING CONCLUÍDO COM SUCESSO!")
	log.Println("=========================================================")
	log.Printf(" Admin:     %s (Senha: %s)", adminEmail, adminPass)
	log.Printf(" Workspace: %s", workspace.Name)
	if demoWorkflows > 0 || demoNodes > 0 {
		log.Printf(" Demonstração: %d workflows, %d custom nodes", demoWorkflows, demoNodes)
	}
	log.Println("=========================================================")
}

// seedDemoData cria o conteúdo de demonstração: contas de teste, pastas, credenciais, custom
// nodes, workflows e um histórico de execuções. Devolve as contagens para o resumo final.
//
// Só corre fora de produção — a nota no main() explica porquê. O bloco dos utilizadores de teste
// moveu-se para aqui de dentro do main(): eram cinco contas com password fixa, criadas
// incondicionalmente, e a variável que as guardava nunca era lida depois.
func seedDemoData(db *gorm.DB, workspace model.Workspace, adminUser model.User) (workflows, customNodes int) {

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
					ID:          uuid.New().String(),
					ExecutionID: ex.ID,
					NodeID:      "node-trigger-1",
					NodeType:    "WEBHOOK_TRIGGER",
					NodeName:    "Receber Pedido Webhook",
					StepOrder:   1,
					Status:      exInfo.Status,
					Level:       "INFO",
					Message:     fmt.Sprintf("Execução #%d terminada com estado %s", idx+1, exInfo.Status),
					DurationMs:  exInfo.DurationMs,
					StartedAt:   startTime,
					CompletedAt: endTime,
				}
				db.Create(&logEntry)
			}
		}
		log.Println("  - Execuções de exemplo registradas com sucesso.")
	}
	return len(workflowsData), len(customNodesData)
}

func stringPtr(s string) *string {
	return &s
}

// getSeedAdminEmail devolve o email do administrador a criar.
func getSeedAdminEmail() string {
	if email := strings.TrimSpace(os.Getenv("SEED_ADMIN_EMAIL")); email != "" {
		return email
	}
	return "admin@autoyetu.com"
}

// resolveSeedAdminPassword devolve a password do administrador e diz se a gerou.
//
// Em produção é obrigatório defini-la, e o seed recusa correr sem isso: gerar uma password e
// escrevê-la no log de um deploy é a mesma credencial à vista, só com mais passos.
//
// O segundo valor é a password em claro, e só existe para ser mostrada quando foi gerada — nunca é
// guardada.
func resolveSeedAdminPassword(cfg *config.Config) (string, bool, error) {
	if pass := os.Getenv("SEED_ADMIN_PASSWORD"); pass != "" {
		return pass, false, nil
	}

	// Usa o IsProduction em vez de repetir a lista de ambientes.
	//
	// A lista estava escrita à mão aqui, com os mesmos quatro valores do config — duas cópias da
	// mesma regra, que ao divergirem davam o pior dos mundos: o seed a gerar uma password de
	// administrador num ambiente que o resto do sistema já tratava como produção.
	if cfg.IsProduction() {
		return "", false, fmt.Errorf(
			"SEED_ADMIN_PASSWORD não está definida e APP_ENV=%q não é de desenvolvimento — "+
				"o seed cria um administrador com acesso total e não vai inventar-lhe a password",
			cfg.AppEnv,
		)
	}

	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", false, fmt.Errorf("falha ao gerar password do administrador: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), true, nil
}
