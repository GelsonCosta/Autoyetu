package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type WorkflowContext = map[string]any

type Executor func(ctx context.Context, params ExecutorParams) (WorkflowContext, error)

type ExecutorParams struct {
    NodeID     string
    NodeType   string
    Data       map[string]any
    InputItems []map[string]any
    UserID     uint
    Context    WorkflowContext
    WorkflowID string
    SSEHub     *realtime.Hub
    DB         *gorm.DB
}

type Engine struct {
    db        *gorm.DB
    executors map[string]Executor
}

func NewEngine(db *gorm.DB) *Engine {
    return &Engine{
        db:        db,
        executors: make(map[string]Executor),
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

    // ── Pre-execution cycle detection ───────────────────────
    if _, err := TopologicalSort(nodes, connections); err != nil {
        return nil, fmt.Errorf("ciclo acidental detectado no workflow: %w", err)
    }

    if execID != "" {
        acquired, _ := redis.AcquireLock(ctx, execID, 5*time.Minute)
        if !acquired {
            return nil, fmt.Errorf("execução %s já está a ser processada", execID)
        }
        defer redis.ReleaseLock(ctx, execID)
    }

    sm := NewStateMachine(execID, 3)
    if err := sm.Transition(StatusRunning, ""); err == nil {
        e.updateExecutionState(execID, sm.Status, nil, nil)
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
    var errMu sync.Mutex
    var contextMu sync.Mutex

    nodeOutputs := make(map[string]map[string]any)
    nodeRuns := make(map[string]int)
    idempotencyMgr := NewIdempotencyManager(e.db)

    workerCount := 10
    for i := 0; i < workerCount; i++ {
        go func() {
            for task := range queue {
                
                // ── Propagação de Context Cancelled ────────────────────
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

                // ── Acquire run index and build execution context ─────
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
                contextMu.Unlock()

                startedAt := time.Now()

                executorFn, ok := e.executors[node.Type]
                if !ok {
                    wg.Done()
                    continue
                }

                // ── Broadcast loading status ──────────────────────────
                if sseHub != nil {
                    sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", NodeID: node.ID, Status: "loading"})
                    if len(inputItems) > 0 {
                        sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-input", NodeID: node.ID, Data: inputItems})
                    }
                }

                logEntry := e.writeLog(execID, node, task.StepOrder, runIndex, "running", "info", fmt.Sprintf("A executar node %s (Run %d)", node.Type, runIndex), startedAt)

                // ════════════════════════════════════════════════════════
                // IDEMPOTENCY CHECK
                // ════════════════════════════════════════════════════════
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
                    params := ExecutorParams{
                        NodeID:     node.ID,
                        NodeType:   node.Type,
                        Data:       node.Data,
                        InputItems: inputItems,
                        UserID:     userID,
                        Context:    execContext,
                        WorkflowID: workflowID,
                        SSEHub:     sseHub,
                        DB:         e.db,
                    }

                    // ── Retry Logic (Idempotency-aware) ────────────────
                    shouldRetry := true
                    if node.Type == "HTTP_REQUEST" {
                        method := strings.ToUpper(getStr(node.Data, "method", "GET"))
                        if method != "GET" && method != "HEAD" && method != "OPTIONS" {
                            shouldRetry = getBool(node.Data, "retryOnFail")
                        }
                    } else if node.Type == "LOOP" || node.Type == "IF" || node.Type == "SWITCH" || node.Type == "SPLIT" || node.Type == "MERGE" {
                        shouldRetry = false
                    }

                    if shouldRetry {
                        retryable := &RetryableExecutor{Executor: executorFn, Config: DefaultRetryConfig()}
                        newContext, execErr = retryable.Execute(ctx, params)
                    } else {
                        newContext, execErr = executorFn(ctx, params)
                    }
                    
                    duration = time.Since(startedAt).Milliseconds()

                    if newContext != nil {
                        delete(newContext, "self")
                        delete(newContext, "$runIndex")
                    }

                    if execErr != nil {
                        // ── Engine-level continueOnFail ────────────────────
                        if getBool(node.Data, "continueOnFail") {
                            newContext = make(WorkflowContext)
                            for k, v := range params.Context {
                                newContext[k] = v
                            }
                            newContext["error"] = true
                            newContext["errorMessage"] = execErr.Error()
                            
                            if logEntry != nil {
                                e.updateLog(logEntry.ID, "warning", "warn", fmt.Sprintf("Falha ignorada (continueOnFail): %s", execErr.Error()), duration, nil, execErr.Error())
                            }
                            if sseHub != nil {
                                sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", NodeID: node.ID, Status: "warning"})
                            }
                            execErr = nil
                        }
                    }

                    if execErr != nil {
                        // ── Isolamento de Ramo (Branch Isolation) ──────────
                        if logEntry != nil {
                            e.updateLog(logEntry.ID, "error", "error", fmt.Sprintf("Falha: %s", execErr.Error()), duration, nil, execErr.Error())
                        }
                        if sseHub != nil {
                            sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", NodeID: node.ID, Status: "error"})
                        }
                        
                        errMu.Lock()
                        hasFailedNode = true
                        errMu.Unlock()
                        
                        if execID != "" {
                            _ = idempotencyMgr.SaveStepResult(ctx, execID, node.ID, runIndex, inputItems, nil, "error", execErr.Error())
                        }
                        
                        wg.Done()
                        continue
                    }

                    // ── Persist step result for idempotency ───────────
                    if execID != "" {
                        _ = idempotencyMgr.SaveStepResult(ctx, execID, node.ID, runIndex, inputItems, newContext, "success", "")
                    }
                }

                redis.IncrMetric(ctx, "nodes:executed")

                // ── Determine active output ports ─────────────────────
                activePorts := []string{"main"}
                if apRaw, ok := newContext["__activePorts"]; ok {
                    if ap, ok := apRaw.([]string); ok {
                        activePorts = ap
                    }
                } else if newContext["__parallel"] == true {
                    activePorts = nil
                }

                // ── Propagate output to workflow context & enqueue successors ──
                contextMu.Lock()
                for k, v := range newContext {
                    if k != "__activePorts" && k != "__parallel" {
                        wfContext[k] = v
                    }
                }
                delete(wfContext, "__activePorts")
                delete(wfContext, "__parallel")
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

                // ── Persist I/O data for the UI panel ─────────────────
                e.persistNodeIO(execID, node.ID, runIndex, inputItems, newContext)

                // ── Update log ──
                if logEntry != nil {
                    if fromCache {
                        e.updateLog(logEntry.ID, "success", "info",
                            fmt.Sprintf("Node recuperado do cache idempotente (Run %d) — execução saltada", runIndex),
                            duration, newContext, "")
                    } else {
                        e.updateLog(logEntry.ID, "success", "success", "Node executado", duration, newContext, "")
                    }
                }

                // ── Broadcast success ──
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

    if engineErr != nil {
        sm.ToFailed(engineErr.Error())
        e.updateExecutionState(execID, sm.Status, &sm.LastError, nil)
        return nil, engineErr
    }

    if hasFailedNode {
        errMsg := "Workflow concluído com falhas em um ou mais nodes"
        sm.ToFailed(errMsg)
        e.updateExecutionState(execID, sm.Status, &errMsg, nil)
        return nil, fmt.Errorf(errMsg)
    }

    sm.ToSuccess()
    outputBytes, _ := json.Marshal(wfContext)
    e.updateExecutionState(execID, sm.Status, nil, outputBytes)

    if execID != "" {
        _ = idempotencyMgr.CleanupStepResults(ctx, execID)
    }
    redis.IncrMetric(ctx, "workflows:executed")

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