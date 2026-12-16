package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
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
	Meta           ExecutionMeta
}

type ExecutionOptions struct {
	Mode             string                     `json:"mode,omitempty"`
	TargetNodeID     string                     `json:"target_node_id,omitempty"`
	PinnedData       map[string]WorkflowContext `json:"pinned_data,omitempty"`
	SkipTriggerCheck bool                       `json:"skip_trigger_check,omitempty"`
	IsTest           bool                       `json:"is_test,omitempty"`
	PersistenceMode  string                     `json:"persistence_mode,omitempty"`
	// LightLogs omite do registo a saída dos nós que correm bem (modo leve). Os erros continuam
	// a ser gravados com todos os detalhes.
	LightLogs   bool   `json:"light_logs,omitempty"`
	Version     int    `json:"version,omitempty"`
	IsFreshJob  bool   `json:"is_fresh_job,omitempty"`
	StartNodeID string `json:"start_node_id,omitempty"`
	Streaming   bool   `json:"streaming,omitempty"`
}

// ParsePinnedData converts any arbitrary JSON value into a standardized WorkflowContext map.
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

	// durableSteps obriga a gravação em PostgreSQL do resultado de cada passo
	// concluído, mesmo nas execuções normais. Ver config.DurableSteps.
	durableSteps bool

	// lightExecutions troca, nas execuções normais, a persistência por passo pela execução em
	// memória e deixa de gravar a saída dos nós que correm bem. Ver config.LightExecutions.
	lightExecutions bool

	topoCache             sync.Map
	customExecutorFactory func(cnType model.CustomNodeType, config []byte) Executor
	mu                    sync.RWMutex
}

// SetDurableSteps liga a gravação durável em PostgreSQL do resultado de cada
// passo concluído. Desligado, a idempotência vive apenas na cache em Redis, que
// é o comportamento de melhor desempenho e o predefinido.
func (e *Engine) SetDurableSteps(on bool) {
	e.durableSteps = on
}

// SetLightExecutions liga o modo leve nas execuções normais (fila, webhooks, agendamentos):
// sem cache de passos nem resultados em PostgreSQL, e sem a saída dos nós que correm bem no
// registo. Tem um preço: uma execução leve interrompida a meio é retomada desde o início e repete
// os passos já feitos. ENGINE_DURABLE_STEPS, se também estiver ligado, prevalece.
func (e *Engine) SetLightExecutions(on bool) {
	e.lightExecutions = on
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

	// O modo de persistência decide se cada passo concluído fica registado em
	// PostgreSQL ou apenas na cache de idempotência em Redis. As execuções
	// normais usam o modo leve, e é isso que as torna baratas.
	//
	// Quando a gravação durável está ligada, é imposta aqui, num único ponto,
	// para que todas as decisões que dela dependem passem a concordar entre si:
	// a gravação das entradas e saídas de cada node, o registo dos passos, a
	// consulta desse registo na retoma e a limpeza no fim. Dispersar a decisão
	// por cada um desses pontos é como se chega a um estado em que se grava mas
	// não se lê, ou se lê mas não se grava.
	e.applyPersistenceMode(&options)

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
		e.updateExecutionState(execID, sm.Status, nil, nil, 0)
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
	outgoingConns := make(map[string][]ConnectionData)
	for _, c := range connections {
		inDegree[c.ToNodeID]++
		outgoingConns[c.FromNodeID] = append(outgoingConns[c.FromNodeID], c)
	}

	isSubNodeOnly := func(nodeID string) bool {
		conns := outgoingConns[nodeID]
		if len(conns) == 0 {
			return false
		}
		for _, c := range conns {
			if !isSubConnection(c) {
				return false
			}
		}
		return true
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
				if inDegree[n.ID] == 0 && !isSubNodeOnly(n.ID) {
					startNodes = append(startNodes, n.ID)
				}
			}
			if len(startNodes) == 0 && len(nodes) > 0 {
				startNodes = append(startNodes, nodes[0].ID)
			}
		} else {
			_, hasWebhookData := initialContext["webhook"]
			_, hasScheduleData := initialContext["timestamp"]
			_, hasChatData := initialContext["chat"]
			_, hasCallerData := initialContext["caller"]
			_, hasQueryData := initialContext["query"]

			for _, tID := range triggerNodes {
				tNode := nodeMap[tID]
				if (hasCallerData || hasQueryData) && (tNode.Type == "CALLED_BY_AGENT_TRIGGER" || strings.Contains(tNode.Type, "CALLED_BY")) {
					startNodes = append(startNodes, tID)
				} else if hasChatData && (tNode.Type == "CHAT_TRIGGER" || strings.Contains(tNode.Type, "CHAT")) {
					startNodes = append(startNodes, tID)
				} else if hasWebhookData && (strings.Contains(tNode.Type, "WEBHOOK") || strings.Contains(tNode.Type, "_ON_") || isTriggerNode(tNode.Type)) {
					startNodes = append(startNodes, tID)
				} else if hasScheduleData && (tNode.Type == "CRON_TRIGGER" || tNode.Type == "POLLING_TRIGGER" || strings.Contains(tNode.Type, "SCHEDULE")) {
					startNodes = append(startNodes, tID)
				} else if !hasWebhookData && !hasScheduleData && !hasChatData && !hasCallerData && !hasQueryData && tNode.Type == "MANUAL_TRIGGER" {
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

	// Execução sequencial determinística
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
		e.updateExecutionState(execID, sm.Status, &sm.LastError, nil, time.Since(workflowStartTime).Milliseconds())
		if execID != "" && options.Mode != "single" && options.PersistenceMode == PersistencePostgres {
			go func(execID string) {
				cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = state.idempotencyMgr.CleanupStepResults(cacheCtx, execID)
			}(execID)
		}
		go redis.IncrExecutionRate(context.Background())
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
		e.updateExecutionState(execID, sm.Status, &errMsg, nil, time.Since(workflowStartTime).Milliseconds())
		if execID != "" && options.Mode != "single" && options.PersistenceMode == PersistencePostgres {
			go func(execID string) {
				cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = state.idempotencyMgr.CleanupStepResults(cacheCtx, execID)
			}(execID)
		}
		go redis.IncrExecutionRate(context.Background())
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

	e.updateExecutionState(execID, sm.Status, nil, outputBytes, time.Since(workflowStartTime).Milliseconds())

	if execID != "" && options.Mode != "single" && options.PersistenceMode != PersistenceInMemory {
		go func(execID string) {
			// A cache de cada passo é escrita numa goroutine (WarmCache, até 5 s); a segunda
			// passagem apanha uma escrita que chegue depois da primeira.
			for _, espera := range []time.Duration{0, 6 * time.Second} {
				time.Sleep(espera)
				cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				_ = state.idempotencyMgr.ClearStepCache(cacheCtx, execID)
				cancel()
			}
		}(execID)
	}

	if execID != "" && options.Mode != "single" && options.PersistenceMode == PersistencePostgres {
		go func(execID string) {
			cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = state.idempotencyMgr.CleanupStepResults(cacheCtx, execID)
		}(execID)
	}

	go redis.IncrMetric(context.Background(), "workflows:executed")
	go redis.IncrExecutionRate(context.Background())
	resumeParent()

	return state.wfContext, nil
}

// ExecuteSubWorkflowSync executa um sub-workflow diretamente em memória para chamadas de sub-agentes.
func (e *Engine) ExecuteSubWorkflowSync(
	ctx context.Context,
	workflowID string,
	initialContext WorkflowContext,
	parentParams ExecutorParams,
) (WorkflowContext, error) {
	if e.db == nil {
		return nil, fmt.Errorf("banco de dados não disponível no motor de orquestração")
	}

	var wf model.Workflow
	if err := e.db.First(&wf, "id = ?", workflowID).Error; err != nil {
		return nil, fmt.Errorf("sub-workflow '%s' não encontrado: %w", workflowID, err)
	}

	version := wf.ActiveVersion
	if version == 0 {
		version = wf.DraftVersion
	}
	if version == 0 {
		version = 1
	}

	var snapshot model.WorkflowSnapshot
	var wv model.WorkflowVersion
	if err := e.db.Where("workflow_id = ? AND version = ?", wf.ID, version).Order("created_at DESC").First(&wv).Error; err == nil {
		_ = json.Unmarshal(wv.Snapshot, &snapshot)
	}

	if len(snapshot.Nodes) == 0 {
		var nodesDB []model.Node
		e.db.Where("workflow_id = ?", wf.ID).Find(&nodesDB)
		var connsDB []model.Connection
		e.db.Where("workflow_id = ?", wf.ID).Find(&connsDB)
		snapshot.Nodes = nodesDB
		snapshot.Connections = connsDB
	}

	if len(snapshot.Nodes) == 0 {
		return nil, fmt.Errorf("o sub-workflow '%s' não possui nós cadastrados", wf.Name)
	}

	var nodes []NodeData
	for _, n := range snapshot.Nodes {
		nodes = append(nodes, NodeData{ID: n.ID, Type: ResolveDeprecatedNodeType(n.Type), Data: map[string]any(n.Data)})
	}
	var connections []ConnectionData
	for _, c := range snapshot.Connections {
		connections = append(connections, ConnectionData{
			FromNodeID: c.FromNodeID,
			ToNodeID:   c.ToNodeID,
			FromPort:   c.FromOutput,
			ToPort:     c.ToInput,
		})
	}

	childExecID := uuid.New().String()
	childExec := model.Execution{
		ID:                childExecID,
		WorkflowID:        wf.ID,
		UserID:            parentParams.UserID,
		Version:           version,
		Status:            "RUNNING",
		StartedAt:         time.Now(),
		ParentExecutionID: &parentParams.Meta.ExecutionID,
		ParentWorkflowID:  &parentParams.WorkflowID,
		ParentNodeID:      parentParams.NodeID,
	}
	_ = e.db.Create(&childExec)

	childCtx := make(WorkflowContext)
	for k, v := range initialContext {
		childCtx[k] = v
	}
	childCtx["caller"] = map[string]any{
		"parentWorkflowId": parentParams.WorkflowID,
		"parentNodeId":     parentParams.NodeID,
		"executionId":      childExecID,
	}

	outCtx, err := e.ExecuteWithOptions(
		ctx,
		wf.ID,
		childExecID,
		nodes,
		connections,
		parentParams.UserID,
		parentParams.WorkspaceID,
		parentParams.SSEHub,
		childCtx,
		ExecutionOptions{
			IsTest: parentParams.Meta.IsTest,
		},
	)

	now := time.Now()
	if err != nil {
		errMsg := err.Error()
		_ = e.db.Model(&model.Execution{}).Where("id = ?", childExecID).Updates(map[string]any{
			"status":      "FAILED",
			"error":       errMsg,
			"finished_at": now,
		})
		return nil, fmt.Errorf("falha ao executar sub-workflow '%s': %w", wf.Name, err)
	}

	outBytes, _ := json.Marshal(outCtx)
	_ = e.db.Model(&model.Execution{}).Where("id = ?", childExecID).Updates(map[string]any{
		"status":      "SUCCESS",
		"output":      outBytes,
		"finished_at": now,
	})

	return outCtx, nil
}

// applyPersistenceMode decide, num único ponto, onde ficam os resultados de cada passo.
func (e *Engine) applyPersistenceMode(o *ExecutionOptions) {
	if e.durableSteps {
		o.PersistenceMode = PersistencePostgres
	}

	// O modo leve só se aplica a execuções completas e reais: os testes no editor (IsTest) e as
	// execuções parciais (Mode) precisam da saída de cada nó para a mostrar.
	if e.lightExecutions && !e.durableSteps && o.PersistenceMode == "" && !o.IsTest && o.Mode == "" {
		o.PersistenceMode = PersistenceInMemory
		o.LightLogs = true
	}

	if o.PersistenceMode == "" {
		o.PersistenceMode = PersistencePostgres
	}
}
