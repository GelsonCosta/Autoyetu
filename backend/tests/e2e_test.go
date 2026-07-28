package tests

import (
	"bytes"
	"context"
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
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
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

    registry := executors.NewRegistry()
    engine := orchestrator.NewEngine(db)
    for nodeType, execFn := range registry.All() {
        engine.Register(nodeType, execFn)
    }

    // O WorkerPool agora recebe db, engine e wsHub para consumir do Redis e processar
    pool := orchestrator.NewWorkerPool(5, db, engine, wsHub)
    pool.Start()

    r := gin.New()

    authHandler := handler.NewAuthHandler(db, cfg)
    userHandler := handler.NewUserHandler(db)
    workflowHandler := handler.NewWorkflowHandler(db)
    credentialHandler := handler.NewCredentialHandler(db)
    executionHandler := handler.NewExecutionHandler(db,pool)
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

        auth.POST("/workflows/:id/execute", executeHandler.Execute)
        auth.POST("/workflows/:id/schedule", scheduleHandler.CreateSchedule)

        auth.POST("/credentials", credentialHandler.Create)
        auth.GET("/credentials", credentialHandler.List)
        auth.GET("/credentials/:id", credentialHandler.Get)
        auth.PUT("/credentials/:id", credentialHandler.Update)
        auth.DELETE("/credentials/:id", credentialHandler.Delete)

        auth.GET("/executions", executionHandler.List)
        auth.GET("/executions/:id", executionHandler.Get)
        auth.GET("/executions/:id/logs", logHandler.GetExecutionLogs)

        auth.GET("/schedules", scheduleHandler.ListSchedules)
        auth.DELETE("/schedules/:id", scheduleHandler.DeleteSchedule)

        auth.GET("/metrics", metricsHandler.GetMetrics)
    }

    return r, cfg, wsHub, pool, engine
}

// Helper para criar utilizador e gerar token com role customizado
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
    // ── DAG válido ─────────────────────────────────────────────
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

    // ── Ciclo acidental simples ───────────────────────────────
    cyclicConnections := []orchestrator.ConnectionData{
        {FromNodeID: "node-1", ToNodeID: "node-2"},
        {FromNodeID: "node-2", ToNodeID: "node-3"},
        {FromNodeID: "node-3", ToNodeID: "node-1"},
    }
    _, errCycle := orchestrator.TopologicalSort(nodes, cyclicConnections)
    if errCycle != orchestrator.ErrCycleDetected {
        t.Fatalf("Esperado ErrCycleDetected, obteve: %v", errCycle)
    }

    // ── Testar ciclo intencional (LOOP) ───────────────────────
    loopNodes := []orchestrator.NodeData{
        {ID: "trigger-1", Type: "MANUAL_TRIGGER"},
        {ID: "loop-1", Type: "LOOP"},
        {ID: "http-1", Type: "HTTP_REQUEST"},
    }
    loopConnections := []orchestrator.ConnectionData{
        {FromNodeID: "trigger-1", ToNodeID: "loop-1"},
        {FromNodeID: "loop-1", ToNodeID: "http-1"},
        {FromNodeID: "http-1", ToNodeID: "loop-1"}, // back-edge para LOOP
    }
    _, errLoop := orchestrator.TopologicalSort(loopNodes, loopConnections)
    if errLoop != nil {
        t.Fatalf("Ciclo intencional com LOOP não deveria falhar: %v", errLoop)
    }

    // ── Testar ciclo acidental dentro de LOOP ─────────────────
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
        {FromNodeID: "http-2", ToNodeID: "http-1"}, // ciclo acidental!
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

    wsURL := "ws" + strings.TrimPrefix(testServer.URL, "http") + "/api/ws?token=" + token
    ws, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
    if err != nil {
        t.Fatalf("Falha ao conectar no WebSocket: %v", err)
    }
    defer ws.Close()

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

    // ── Testar que runIndex diferente não colide ────────────────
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

    // ── Testar que input diferente não colide (hash diferente) ──
    differentInput := map[string]any{"method": "POST", "url": "https://api.test.com"}
    cachedDiff, _ := mgr.GetStepResult(ctx, execID, nodeID, runIndex, differentInput)
    if cachedDiff != nil {
        t.Fatalf("Esperado nil para input com hash diferente do que foi salvo")
    }

    // ── Testar cleanup ──────────────────────────────────────────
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

    // Normal user trying to access /api/admin/users gets 403 Forbidden
    wNormal := httptest.NewRecorder()
    reqNormal, _ := http.NewRequest("GET", "/api/admin/users", nil)
    reqNormal.Header.Set("Authorization", "Bearer "+userToken)
    r.ServeHTTP(wNormal, reqNormal)

    if wNormal.Code != http.StatusForbidden {
        t.Fatalf("Esperado 403 Forbidden para utilizador normal em /api/admin/users, obteve %d", wNormal.Code)
    }

    // Admin creates a new normal user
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

    // Admin lists users with search query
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

    // Admin updates user
    updateBody := `{"name":"Utilizador Atualizado"}`
    wUpdate := httptest.NewRecorder()
    reqUpdate, _ := http.NewRequest("PUT", fmt.Sprintf("/api/admin/users/%d", newUserID), bytes.NewBufferString(updateBody))
    reqUpdate.Header.Set("Content-Type", "application/json")
    reqUpdate.Header.Set("Authorization", "Bearer "+adminToken)
    r.ServeHTTP(wUpdate, reqUpdate)

    if wUpdate.Code != http.StatusOK {
        t.Fatalf("Esperado 200 OK no Admin Update User, obteve %d", wUpdate.Code)
    }

    // Admin deletes user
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

    // User A creates a workflow
    wfA := model.Workflow{
        ID:     "11111111-aaaa-1111-aaaa-111111111111",
        Name:   "Workflow Privado do User A",
        UserID: userA_ID,
    }
    db.Create(&wfA)

    // User B attempts to GET User A's workflow
    wGetWf := httptest.NewRecorder()
    reqGetWf, _ := http.NewRequest("GET", "/api/workflows/"+wfA.ID, nil)
    reqGetWf.Header.Set("Authorization", "Bearer "+userB_Token)
    r.ServeHTTP(wGetWf, reqGetWf)

    if wGetWf.Code != http.StatusNotFound {
        t.Fatalf("Esperado 404 Not Found quando User B tenta aceder workflow do User A, obteve %d", wGetWf.Code)
    }

    // User A creates a credential
    credA := model.Credential{
        ID:     "22222222-aaaa-2222-aaaa-222222222222",
        Name:   "Chave Privada User A",
        Value:  "encrypted_secret",
        Type:   "BEARER",
        UserID: userA_ID,
    }
    db.Create(&credA)

    // User B attempts to GET User A's credential
    wGetCred := httptest.NewRecorder()
    reqGetCred, _ := http.NewRequest("GET", "/api/credentials/"+credA.ID, nil)
    reqGetCred.Header.Set("Authorization", "Bearer "+userB_Token)
    r.ServeHTTP(wGetCred, reqGetCred)

    if wGetCred.Code != http.StatusNotFound {
        t.Fatalf("Esperado 404 Not Found quando User B tenta aceder credencial do User A, obteve %d", wGetCred.Code)
    }

    // User B lists workflows -> User A's workflow must NOT appear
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

// 11. Admin Privacy Boundary Test (Admin gets overall metrics, but CANNOT view user confidential payload outputs or credential values)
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

    // User A has a private execution with confidential payload output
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

    // Admin attempts to view confidential execution details
    wExec := httptest.NewRecorder()
    reqExec, _ := http.NewRequest("GET", "/api/executions/"+confidentialExec.ID, nil)
    reqExec.Header.Set("Authorization", "Bearer "+adminToken)
    r.ServeHTTP(wExec, reqExec)

    if wExec.Code != http.StatusForbidden {
        t.Fatalf("Esperado 403 Forbidden quando Admin tenta visualizar payload confidencial de execução, obteve %d", wExec.Code)
    }

    // Admin requests system metrics -> receives total counts, ZERO payload secrets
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