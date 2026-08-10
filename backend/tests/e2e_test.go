package tests

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/handler"
	"github.com/gelsoncosta/autoyetu/internal/middleware"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/jwt"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// TestPauseAndResumeWithIfBranch valida o bug crítico do __activePorts após retomada.
func TestPauseAndResumeWithIfBranch(t *testing.T) {
	db := setupTestDBPhase1(t)
	if db == nil {
		return
	}
	r, cfg, _, pool, _ := setupTestServerPhase1(db)
	defer pool.Stop()

	// Servidor de mock para o HTTP Request
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"branch_correct"}`))
	}))
	defer ts.Close()

	_, token := createTestUserWithRolePhase1(db, cfg, "Pause User", "pause@if.com", "password", "user")

	// 1. Criar Workflow
	wCreate := httptest.NewRecorder()
	reqCreate, _ := http.NewRequest("POST", "/api/workflows", bytes.NewBufferString(`{"name":"Pause WF with IF"}`))
	reqCreate.Header.Set("Content-Type", "application/json")
	reqCreate.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(wCreate, reqCreate)

	if wCreate.Code != http.StatusCreated {
		t.Fatalf("Falha ao criar workflow: %d - %s", wCreate.Code, wCreate.Body.String())
	}

	var wfRes map[string]any
	json.Unmarshal(wCreate.Body.Bytes(), &wfRes)
	wfID := wfRes["id"].(string)

	// 2. Configurar Nodes: Trigger -> IF (sempre true) -> WAIT_APPROVAL -> HTTP
	updatePayload := fmt.Sprintf(`{
        "nodes": [
            {"id":"n1","name":"Trigger","type":"MANUAL_TRIGGER","data":{}},
            {"id":"n2","name":"IF","type":"IF","data":{"mode":"expression","condition":"1 == 1"}},
            {"id":"n3","name":"Wait","type":"WAIT_APPROVAL","data":{}},
            {"id":"n4","name":"HTTP","type":"HTTP_REQUEST","data":{"method":"GET","url":"%s"}}
        ],
        "connections": [
            {"from_node_id":"n1","to_node_id":"n2"},
            {"from_node_id":"n2","to_node_id":"n3","from_output":"true"},
            {"from_node_id":"n3","to_node_id":"n4"}
        ]
    }`, ts.URL)

	wUpdate := httptest.NewRecorder()
	reqUpdate, _ := http.NewRequest("PUT", "/api/workflows/"+wfID, bytes.NewBufferString(updatePayload))
	reqUpdate.Header.Set("Content-Type", "application/json")
	reqUpdate.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(wUpdate, reqUpdate)

	// 3. Executar
	wExec := httptest.NewRecorder()
	reqExec, _ := http.NewRequest("POST", "/api/workflows/"+wfID+"/execute", nil)
	reqExec.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(wExec, reqExec)

	var execRes map[string]any
	json.Unmarshal(wExec.Body.Bytes(), &execRes)
	execID := execRes["execution_id"].(string)

	// 4. Aguardar PAUSE
	var exec model.Execution
	for i := 0; i < 25; i++ {
		time.Sleep(200 * time.Millisecond)
		err := db.First(&exec, "id = ?", execID).Error
		if err == nil && exec.Status == "PAUSED" {
			break
		}
	}
	if exec.Status != "PAUSED" {
		t.Fatalf("Esperado PAUSED, obteve %s", exec.Status)
	}

	// 5. Retomar via API
	wResume := httptest.NewRecorder()
	reqResume, _ := http.NewRequest("POST", "/api/executions/"+execID+"/resume", nil)
	reqResume.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(wResume, reqResume)

	// 6. Aguardar conclusão
	var finalExec model.Execution
	for i := 0; i < 25; i++ {
		time.Sleep(200 * time.Millisecond)
		err := db.First(&finalExec, "id = ?", execID).Error
		if err == nil && (finalExec.Status == "SUCCESS" || finalExec.Status == "FAILED") {
			break
		}
	}

	if finalExec.Status != "SUCCESS" {
		t.Fatalf("Esperado SUCCESS após resume, obteve %s (erro: %v)", finalExec.Status, finalExec.Error)
	}

	// 7. Validar se o HTTP Request rodou na branch correta e bateu no mock
	var outputMap map[string]any
	json.Unmarshal(finalExec.Output, &outputMap)

	httpReq, ok := outputMap["httpRequest"].(map[string]any)
	if !ok {
		t.Fatalf("Output não contém httpRequest. Output: %v", outputMap)
	}

	httpResp, ok := httpReq["httpResponse"].(map[string]any)
	if !ok {
		t.Fatalf("Output não contém httpResponse. Output: %v", httpReq)
	}

	data, ok := httpResp["data"].(map[string]any)
	if !ok || data["status"] != "branch_correct" {
		t.Fatalf("Esperado status 'branch_correct' do mock, obteve: %v", httpResp["data"])
	}
}

// Helpers para o teste
func getTestDBURLPhase1() string {
	return "postgres://user:password@127.0.0.1:5434/autoyetu_test?sslmode=disable"
}
func getTestRedisURLPhase1() string {
	return "127.0.0.1:6380"
}
func setupTestDBPhase1(t *testing.T) *gorm.DB {
	gin.SetMode(gin.TestMode)
	dbURL := getTestDBURLPhase1()
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		t.Skipf("Ignorando teste e2e: instância PostgreSQL de teste (%s) não acessível. Erro: %v", dbURL, err)
		return nil
	}
	_ = db.Migrator().DropTable(
		&model.NodeIOData{}, &model.ExecutionLog{}, &orchestrator.StepResult{},
		&model.ScheduledWorkflow{}, &model.Execution{}, &model.Node{}, &model.Connection{},
		&model.Workflow{}, &model.Credential{}, &model.WorkspaceMember{}, &model.Workspace{}, &model.User{},
	)
	err = db.AutoMigrate(
		&model.User{}, &model.Workspace{}, &model.WorkspaceMember{}, &model.Workflow{}, &model.Node{}, &model.Connection{}, &model.Credential{},
		&model.Execution{}, &model.ExecutionLog{}, &model.ScheduledWorkflow{}, &model.NodeIOData{},
		&orchestrator.StepResult{},
	)
	if err != nil {
		t.Fatalf("AutoMigrate falhou: %v", err)
	}
	return db
}
func setupTestServerPhase1(db *gorm.DB) (*gin.Engine, *config.Config, *realtime.Hub, *orchestrator.WorkerPool, *orchestrator.Engine) {
	cfg := config.Load()
	cfg.DatabaseURL = getTestDBURLPhase1()
	cfg.RedisURL = getTestRedisURLPhase1()
	_ = encryption.Init(cfg.EncryptionKey)
	_ = redis.Init(cfg.RedisURL, cfg.RedisPoolSize)
	wsHub := realtime.NewHub()
	go wsHub.Run()
	nodeRegistry := node_definition.NewNodeRegistry()
	node_definition.RegisterBuiltinNodes(nodeRegistry)
	engine := orchestrator.NewEngine(db, 10, 500)
	for nodeType, execFn := range nodeRegistry.AllExecutors() {
		engine.Register(nodeType, execFn)
	}
	pool := orchestrator.NewWorkerPool(5, db, engine, wsHub)
	pool.Start()
	r := gin.New()
	authHandler := handler.NewAuthHandler(db, cfg)
	workflowHandler := handler.NewWorkflowHandler(db, nil)
	executionHandler := handler.NewExecutionHandler(db, pool)
	executeHandler := handler.NewExecuteHandler(db, engine, pool, wsHub)
	r.POST("/api/auth/register", authHandler.Register)
	r.POST("/api/auth/login", authHandler.Login)
	auth := r.Group("/api")
	auth.Use(middleware.AuthRequired(cfg.JWTSecret))

	// Middleware simulando o WorkspaceResolver para o teste
	auth.Use(func(c *gin.Context) {
		userID := c.GetUint("userID")
		var ws model.Workspace
		if err := db.Where("owner_id = ? AND type = ?", userID, "personal").First(&ws).Error; err == nil {
			c.Set("workspaceID", ws.ID)
			c.Set("workspaceRole", "admin")
		}
		c.Next()
	})

	{
		auth.POST("/workflows", workflowHandler.Create)
		auth.GET("/workflows/:id", workflowHandler.Get)
		auth.PUT("/workflows/:id", workflowHandler.Update)
		auth.POST("/workflows/:id/execute", executeHandler.Execute)
		auth.GET("/executions/:id", executionHandler.Get)
		auth.POST("/executions/:id/resume", executionHandler.Resume)
	}
	return r, cfg, wsHub, pool, engine
}
func createTestUserWithRolePhase1(db *gorm.DB, cfg *config.Config, name, email, password, role string) (uint, string) {
	u := model.User{Name: name, Email: email, PasswordHash: "$2a$14$abcdefghijklmnopqrstuu", Role: role}
	db.Create(&u)
	token, _ := jwt.GenerateToken(u.ID, u.Role, cfg.JWTSecret)
	return u.ID, token
}
