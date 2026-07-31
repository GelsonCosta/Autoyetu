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
    WorkspaceID    string // NOVO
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
    workspaceID string, // NOVO
    sseHub *realtime.Hub,
) (WorkflowContext, error) {
    return e.ExecuteWithInitialContext(ctx, workflowID, execID, nodes, connections, userID, workspaceID, sseHub, nil)
}

func (e *Engine) ExecuteWithInitialContext(
    ctx context.Context,
    workflowID string,
    execID string,
    nodes []NodeData,
    connections []ConnectionData,
    userID uint,
    workspaceID string, // NOVO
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
                    sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", ExecutionID: execID, NodeID: node.ID, Status: "loading"})
                    if len(inputItems) > 0 {
                        sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-input", ExecutionID: execID, NodeID: node.ID, Data: inputItems})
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
                        WorkspaceID:    workspaceID, // PASSADO PARA CÁ
                        Context:        execContext,
                        WorkflowID:     workflowID,
                        SSEHub:         sseHub,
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
                            e.updateLog(logEntry.ID, "paused", "info", "Workflow pausado com sucesso no Wait Node (Worker libertado).", duration, nil, "")
                        }
                        errMu.Lock()
                        hasPausedNode = true
                        errMu.Unlock()
                        wg.Done()
                        continue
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
                            e.updateLog(logEntry.ID, "error", "error", fmt.Sprintf("Falha: %s", execErr.Error()), duration, nil, execErr.Error())
                        }
                        if sseHub != nil {
                            sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", ExecutionID: execID, NodeID: node.ID, Status: "error"})
                        }

                        errOutput := WorkflowContext{
                            "error":        true,
                            "errorMessage": execErr.Error(),
                        }

                        contextMu.Lock()
                        nodeOutputs[node.ID] = errOutput
                        for k, v := range errOutput {
                            if k != "__activePorts" && k != "__parallel" {
                                wfContext[k] = v
                            }
                        }

                            // FASE 1: Indexar erro por Node ID e VariableName
                            if byNode, ok := wfContext["__byNode"].(map[string]any); ok {
                                byNode[node.ID] = errOutput
                                if varName, ok := node.Data["variableName"].(string); ok && varName != "" {
                                    byNode[varName] = errOutput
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
                        sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", ExecutionID: execID, NodeID: node.ID, Status: "paused"})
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

                // FASE 1: Indexar sucesso por Node ID e VariableName
                if byNode, ok := wfContext["__byNode"].(map[string]any); ok {
                    byNode[node.ID] = newContext
                    if varName, ok := node.Data["variableName"].(string); ok && varName != "" {
                        byNode[varName] = newContext
                    }
                }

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
                    sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", ExecutionID: execID, NodeID: node.ID, Status: "success"})
                    sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-output", ExecutionID: execID, NodeID: node.ID, Data: newContext})
                }

                wg.Done()
            }
        }()
    }

    wg.Wait()
    close(queue)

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
                    WorkspaceID: workspaceID, // NOVO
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

    // ──────────────────────────────────────────────────────────────────────────
    // FASE 0: Filtrar chaves reservadas antes de salvar no banco
    // ──────────────────────────────────────────────────────────────────────────
    outputCtx := make(WorkflowContext)
    for k, v := range wfContext {
        if !strings.HasPrefix(k, "__") {
            outputCtx[k] = v
        }
    }
    outputBytes, _ := json.Marshal(outputCtx)

    e.updateExecutionState(execID, sm.Status, nil, outputBytes)

    if execID != "" {
        _ = idempotencyMgr.CleanupStepResults(ctx, execID)
    }
    redis.IncrMetric(ctx, "workflows:executed")

    resumeParent()

    return wfContext, nil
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