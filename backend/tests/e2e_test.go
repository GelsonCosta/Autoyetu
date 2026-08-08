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
