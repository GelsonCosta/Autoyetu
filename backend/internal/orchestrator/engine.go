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

// ExecutionOptions controla modos especiais de execução (estilo n8n).
type ExecutionOptions struct {
	Mode             string                     `json:"mode,omitempty"`
	TargetNodeID     string                     `json:"target_node_id,omitempty"`
	PinnedData       map[string]WorkflowContext `json:"pinned_data,omitempty"`
	SkipTriggerCheck bool                       `json:"skip_trigger_check,omitempty"`
	// IsTest indica que esta execução foi disparada manualmente pelo editor (botão "Test").
	// Apenas execuções de teste enviam eventos WebSocket para o editor.
	// Execuções de produção (scheduler, webhooks, etc.) NÃO devem actualizar o editor.
	IsTest bool `json:"is_test,omitempty"`
}

type Engine struct {
	db                  *gorm.DB
	executors           map[string]Executor
	cb                  *CircuitBreakerManager
	asyncLogger         *AsyncLogger
	internalWorkerCount int
	maxNodeRunsLogged   int
}

func NewEngine(db *gorm.DB, internalWorkerCount, maxNodeRunsLogged int) *Engine {
	if internalWorkerCount <= 0 {
		internalWorkerCount = 10
	}
	if maxNodeRunsLogged <= 0 {
		maxNodeRunsLogged = 500 // Fallback seguro
	}
	return &Engine{
		db:                  db,
		executors:           make(map[string]Executor),
		cb:                  NewCircuitBreakerManager(),
		asyncLogger:         NewAsyncLogger(db),
		internalWorkerCount: internalWorkerCount,
		maxNodeRunsLogged:   maxNodeRunsLogged,
	}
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
		// Converte para o tipo JSON do model
		logEntry.Details = model.JSON(details.(map[string]any))
	}

	// Envia para o buffer assíncrono em vez de db.Create
	e.asyncLogger.EnqueueLog(logEntry)
}

func (e *Engine) updateExecutionState(execID string, status ExecutionStatus, errMsg *string, output []byte) {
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
	}
	if errMsg != nil {
		updates["error"] = *errMsg
	}
	if output != nil {
		updates["output"] = datatypes.JSON(output)
	}

	e.db.Model(&model.Execution{}).Where("id = ?", execID).Updates(updates)
}

func collectInputItems(nodeID string, incomingConns map[string][]ConnectionData, nodeOutputs map[string]map[string]any) []map[string]any {
	var inputItems []map[string]any

	// Busca O(1) no mapa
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

	// REDE DE SEGURANÇA: Se um node (geralmente dentro de um LOOP) rodar mais vezes
	// do que o limite configurado, não gravamos mais os IOs no banco para evitar
	// um pico desproporcional de dados (caso patológico de loop infinito/mal configurado).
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

	// Envia para a fila em vez de fazer db.Create
	e.asyncLogger.EnqueueNodeIO(&ioData)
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

	if _, err := TopologicalSort(nodes, connections); err != nil {
		return nil, fmt.Errorf("ciclo acidental detectado no workflow: %w", err)
	}
	// Reduz a contenção do contextMu drasticamente.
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

	// === Determinar nodes iniciais conforme o modo ===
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
	// ======================================================

	var wg sync.WaitGroup
	queue := make(chan ExecTask, 10000)

	for _, t := range startNodes {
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
	mergeArrivals := make(map[string]int)

	workerCount := e.internalWorkerCount
	if len(nodes) < workerCount {
		workerCount = len(nodes)
	}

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
				inputItems := collectInputItems(task.NodeID, incomingConns, nodeOutputs)

				if node.Type == "MERGE" {
					totalInputs := 0
					for _, conn := range connections {
						if conn.ToNodeID == task.NodeID {
							totalInputs++
						}
					}

					if totalInputs > 1 {
						mergeArrivals[task.NodeID]++
						arrived := mergeArrivals[task.NodeID]
						if arrived < totalInputs {
							contextMu.Unlock()
							wg.Done()
							continue
						}
						delete(mergeArrivals, task.NodeID)
						inputItems = collectInputItems(task.NodeID, incomingConns, nodeOutputs)
					}
				}

				if mockData, ok := options.PinnedData[task.NodeID]; ok && len(inputItems) == 0 {
					inputItems = []map[string]any{mockData}
				}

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

				// Só emitir eventos WebSocket em execuções de teste (disparadas do editor).
				// Execuções de produção (scheduler, webhooks, etc.) não actualizam o editor em tempo real.
				if sseHub != nil && options.IsTest {
					sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", ExecutionID: execID, NodeID: node.ID, Status: "loading"})
					if len(inputItems) > 0 {
						sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-input", ExecutionID: execID, NodeID: node.ID, Data: inputItems})
					}
				}

				logEntry := e.newLogEntry(execID, node, task.StepOrder, runIndex, "running", "info", fmt.Sprintf("A executar node %s (Run %d)", node.Type, runIndex), startedAt)

				var newContext map[string]any
				var execErr error
				duration := int64(0)
				fromCache := false

				// 1. Verificar Pinned Data
				if pinned, isPinned := options.PinnedData[node.ID]; isPinned {
					newContext = pinned
					duration = time.Since(startedAt).Milliseconds()
					fromCache = true
					if logEntry != nil {
						e.finalizeLog(logEntry, "success", "info", "Node executado com Pinned Data (mock)", duration, newContext, "")
					}
 } else if execID != "" && options.Mode != "single" {
                    // 2. Verificar Cache de Idempotência
                    // Só consultamos o Postgres se for um resume (ex: Wait Node pausado há muito tempo)
                    // Para execuções novas, o Redis GET é suficiente e muito mais rápido.
                    isResume := currentExec.ResumeApproved
                    cached, cacheErr := idempotencyMgr.GetStepResult(ctx, execID, node.ID, runIndex, inputItems, isResume)
					if cacheErr == nil && cached != nil && cached.Status == "success" {
						var cachedOutput map[string]any
						if jsonErr := json.Unmarshal(cached.Output, &cachedOutput); jsonErr == nil {
							newContext = cachedOutput
							duration = time.Since(startedAt).Milliseconds()
							fromCache = true
						}
					}
				}

				// 3. Executar o Node se não veio do cache/pinned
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
						WorkspaceID:    workspaceID,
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

					// Tratamento de Pausa (Wait Suspension)
					if newContext != nil && newContext["__waitSuspended"] == true {
						delete(newContext, "__waitSuspended")
						if logEntry != nil {
							e.finalizeLog(logEntry, "paused", "info", "Workflow pausado com sucesso no Wait Node (Worker libertado).", duration, nil, "")
						}
						errMu.Lock()
						hasPausedNode = true
						errMu.Unlock()
						wg.Done()
						continue
					}

					// Limpeza do Contexto
					if newContext != nil {
						delete(newContext, "self")
						delete(newContext, "$runIndex")
						delete(newContext, "$executionID")
						delete(newContext, "$resumeApproved")
						delete(newContext, "$childExecutionID")
						delete(newContext, "__callStack")
						delete(newContext, "__byNode")
					}

					// Tratamento de Erro
					if execErr != nil {
						if logEntry != nil {
							e.finalizeLog(logEntry, "error", "error", fmt.Sprintf("Falha: %s", execErr.Error()), duration, nil, execErr.Error())
						}
						if sseHub != nil && options.IsTest {
							sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", ExecutionID: execID, NodeID: node.ID, Status: "error"})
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

						contextMu.Lock()
						nodeOutputs[node.ID] = errOutput
						for k, v := range errOutput {
							if k != "__activePorts" && k != "__parallel" {
								wfContext[k] = v
							}
						}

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

							// Salvar StepResult de Erro não tratado
							if execID != "" && options.Mode != "single" {
								res := &StepResult{
									ID:           fmt.Sprintf("%s-%s-%d", execID, node.ID, runIndex),
									ExecutionID:  execID,
									NodeID:       node.ID,
									RunIndex:     runIndex,
									StepHash:     computeHash(inputItems),
									Output:       nil,
									Status:       "error",
									ErrorMessage: execErr.Error(),
									CreatedAt:    time.Now(),
								}
								idempotencyMgr.WarmCache(ctx, execID, node.ID, runIndex, inputItems, res)
								e.asyncLogger.EnqueueStepResult(res)
							}

							wg.Done() // ADICIONADO: Faltava isto aqui!
							continue
						} else {
							// Salvar StepResult de Erro tratado (desviou para porta error)
							if execID != "" && options.Mode != "single" {
								outBytes, _ := json.Marshal(errOutput)
								res := &StepResult{
									ID:           fmt.Sprintf("%s-%s-%d", execID, node.ID, runIndex),
									ExecutionID:  execID,
									NodeID:       node.ID,
									RunIndex:     runIndex,
									StepHash:     computeHash(inputItems),
									Output:       outBytes,
									Status:       "error_handled",
									ErrorMessage: execErr.Error(),
									CreatedAt:    time.Now(),
								}
								idempotencyMgr.WarmCache(ctx, execID, node.ID, runIndex, inputItems, res)
								e.asyncLogger.EnqueueStepResult(res)
							}

							wg.Done()
							continue
						}
					} // FIM DO BLOCO DE ERRO

					// Tratamento de Pausa (Approval / Call Workflow) - RETORNADO AO NÍVEL CORRETO
					if newContext != nil && newContext["__pause"] == true {
						if logEntry != nil {
							e.finalizeLog(logEntry, "paused", "info", "Aguardando aprovação/manual resume ou sub-workflow", duration, nil, "")
						}
						if sseHub != nil && options.IsTest {
							sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", ExecutionID: execID, NodeID: node.ID, Status: "paused"})
						}

						// Salvar StepResult de Pausa
						if execID != "" && options.Mode != "single" {
							outBytes, _ := json.Marshal(newContext)
							res := &StepResult{
								ID:           fmt.Sprintf("%s-%s-%d", execID, node.ID, runIndex),
								ExecutionID:  execID,
								NodeID:       node.ID,
								RunIndex:     runIndex,
								StepHash:     computeHash(inputItems),
								Output:       outBytes,
								Status:       "paused",
								ErrorMessage: "",
								CreatedAt:    time.Now(),
							}

							idempotencyMgr.WarmCache(ctx, execID, node.ID, runIndex, inputItems, res)
							e.asyncLogger.EnqueueStepResult(res)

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

					varName, _ := node.Data["variableName"].(string)
					if varName != "" {
						if _, exists := newContext[varName]; !exists {
							cleanCtx := make(map[string]any)
							for k, v := range newContext {
								if k != "__activePorts" && k != "__parallel" && k != "__pause" {
									cleanCtx[k] = v
								}
							}
							wfContext[varName] = cleanCtx
						}
					}
					if byNode, ok := wfContext["__byNode"].(map[string]any); ok {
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

					shouldStopHere := (options.Mode == "upto" || options.Mode == "single") && task.NodeID == options.TargetNodeID

					if !shouldStopHere {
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
					}
					contextMu.Unlock()

					e.persistNodeIO(execID, node.ID, runIndex, inputItems, newContext)

					if logEntry != nil {
						if fromCache {
							e.finalizeLog(logEntry, "success", "info",
								fmt.Sprintf("Node recuperado do cache idempotente (Run %d) — execução saltada", runIndex),
								duration, newContext, "")
						} else if shouldStopHere {
							e.finalizeLog(logEntry, "success", "info", "Execução parada aqui (modo "+options.Mode+")", duration, newContext, "")
						} else {
							e.finalizeLog(logEntry, "success", "success", "Node executado", duration, newContext, "")
						}
					}

					// Salvar StepResult de Sucesso (APENAS APÓS EXECUTAR COM SUCESSO)
					if execID != "" && options.Mode != "single" {
						outBytes, _ := json.Marshal(newContext)
						res := &StepResult{
							ID:           fmt.Sprintf("%s-%s-%d", execID, node.ID, runIndex),
							ExecutionID:  execID,
							NodeID:       node.ID,
							RunIndex:     runIndex,
							StepHash:     computeHash(inputItems),
							Output:       outBytes,
							Status:       "success",
							ErrorMessage: "",
							CreatedAt:    time.Now(),
						}
						idempotencyMgr.WarmCache(ctx, execID, node.ID, runIndex, inputItems, res)
						e.asyncLogger.EnqueueStepResult(res)
					}

					if sseHub != nil && options.IsTest {
						sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-status", ExecutionID: execID, NodeID: node.ID, Status: "success"})
						sseHub.BroadcastToUser(userID, realtime.Event{Type: "node-output", ExecutionID: execID, NodeID: node.ID, Data: newContext})
					}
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
					WorkspaceID: workspaceID,
					Version:     parentExec.Version,
				})
			}
		}
	}

	if engineErr != nil {
		sm.ToFailed(engineErr.Error())
		e.updateExecutionState(execID, sm.Status, &sm.LastError, nil)
		if execID != "" && options.Mode != "single" {
			go func(execID string) {
				_ = idempotencyMgr.CleanupStepResults(context.Background(), execID)
			}(execID)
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
		if execID != "" && options.Mode != "single" {
			go func(execID string) {
				_ = idempotencyMgr.CleanupStepResults(context.Background(), execID)
			}(execID)
		}
		resumeParent()
		return nil, errors.New(errMsg)
	}

	sm.ToSuccess()

	outputCtx := make(WorkflowContext)
	for k, v := range wfContext {
		if !strings.HasPrefix(k, "__") {
			outputCtx[k] = v
		}
	}
	outputBytes, _ := json.Marshal(outputCtx)

	e.updateExecutionState(execID, sm.Status, nil, outputBytes)

	if execID != "" && options.Mode != "single" {
		go func(execID string) {
			_ = idempotencyMgr.CleanupStepResults(context.Background(), execID)
		}(execID)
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
