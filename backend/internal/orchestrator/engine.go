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
