package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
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
	InputItems []map[string]any // Input data from predecessor nodes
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

// writeLog cria um ExecutionLog registado na BD
func (e *Engine) writeLog(execID string, node NodeData, stepOrder int, status, level, message string, startedAt time.Time) *model.ExecutionLog {
	if e.db == nil || execID == "" {
		return nil
	}

	// Extrair nome do node dos dados (definido pelo user no editor)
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
		Status:      status,
		Level:       level,
		Message:     message,
		StartedAt:   startedAt,
		CreatedAt:   time.Now(),
	}
	e.db.Create(&logEntry)
	return &logEntry
}

// updateLog atualiza um ExecutionLog existente na BD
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

func (e *Engine) Execute(
	ctx context.Context,
	workflowID string,
	execID string,
	nodes []NodeData,
	connections []ConnectionData,
	userID uint,
	sseHub *realtime.Hub,
) (WorkflowContext, error) {

	// 1. Acquire Redis lock to prevent duplicate concurrent runs
	if execID != "" {
		acquired, _ := redis.AcquireLock(ctx, execID, 5*time.Minute)
		if !acquired {
			return nil, fmt.Errorf("execução %s já está a ser processada", execID)
		}
		defer redis.ReleaseLock(ctx, execID)
	}

	// 2. State Machine initialization
	sm := NewStateMachine(execID, 3)
	if err := sm.Transition(StatusRunning, ""); err == nil {
		e.updateExecutionState(execID, sm.Status, nil, nil)
	}

	// 3. Topological Sort
	sorted, err := TopologicalSort(nodes, connections)
	if err != nil {
		sm.ToFailed(err.Error())
		e.updateExecutionState(execID, sm.Status, &sm.LastError, nil)
		return nil, fmt.Errorf("falha ao ordenar nodes: %w", err)
	}

	wfContext := make(WorkflowContext)
	nodeOutputs := make(map[string]map[string]any) // per-node output tracking
	idempotencyMgr := NewIdempotencyManager(e.db)
	stepOrder := 0

	// 4. Run nodes sequentially
	for _, node := range sorted {
		startedAt := time.Now()

		// A. Check Redis step state cache / Idempotency
		if execID != "" {
			cachedRedisState, _ := redis.GetStepState(ctx, execID, node.ID)
			if cachedRedisState != nil && cachedRedisState.Status == "success" {
				log.Printf("Idempotência (Redis): node %s já executado, reutilizando output", node.ID)
				logEntry := e.writeLog(execID, node, stepOrder, "skipped", "info", "Node já executado (cache Redis), reutilizando output", startedAt)
				if logEntry != nil {
					e.updateLog(logEntry.ID, "skipped", "info", "Reutilizado de cache Redis", time.Since(startedAt).Milliseconds(), cachedRedisState.Output, "")
				}
				stepOrder++
				for k, v := range cachedRedisState.Output {
					wfContext[k] = v
				}
				continue
			}

			cachedDBState, _ := idempotencyMgr.GetStepResult(ctx, execID, node.ID, node.Data)
			if cachedDBState != nil && cachedDBState.Status == "success" {
				log.Printf("Idempotência (DB): node %s já executado, reutilizando output", node.ID)
				var cachedOutput map[string]any
				if err := json.Unmarshal(cachedDBState.Output, &cachedOutput); err == nil {
					logEntry := e.writeLog(execID, node, stepOrder, "skipped", "info", "Node já executado (cache BD), reutilizando output", startedAt)
					if logEntry != nil {
						e.updateLog(logEntry.ID, "skipped", "info", "Reutilizado de cache BD", time.Since(startedAt).Milliseconds(), cachedOutput, "")
					}
					stepOrder++
					for k, v := range cachedOutput {
						wfContext[k] = v
					}
					continue
				}
			}
		}

		executorFn, ok := e.executors[node.Type]
		if !ok {
			log.Printf("Aviso: sem executor para tipo %s, ignorando node %s", node.Type, node.ID)
			logEntry := e.writeLog(execID, node, stepOrder, "skipped", "warn", fmt.Sprintf("Sem executor para tipo %s, ignorando", node.Type), startedAt)
			if logEntry != nil {
				e.updateLog(logEntry.ID, "skipped", "warn", "Node ignorado (tipo sem executor)", time.Since(startedAt).Milliseconds(), nil, "")
			}
			stepOrder++
			continue
		}

		// Collect input data from predecessor nodes
		inputItems := collectInputItems(node.ID, connections, nodeOutputs)

		// Broadcast "loading" status via WebSocket
		if sseHub != nil {
			sseHub.BroadcastToUser(userID, realtime.Event{
				Type:   "node-status",
				NodeID: node.ID,
				Status: "loading",
			})
			// Broadcast node-input event
			if len(inputItems) > 0 {
				sseHub.BroadcastToUser(userID, realtime.Event{
					Type:   "node-input",
					NodeID: node.ID,
					Data:   inputItems,
				})
			}
		}

		// Criar log de inicio
		logEntry := e.writeLog(execID, node, stepOrder, "running", "info", fmt.Sprintf("A executar node %s", node.Type), startedAt)

		log.Printf("Executando node %s (tipo: %s)", node.ID, node.Type)

		params := ExecutorParams{
			NodeID:     node.ID,
			NodeType:   node.Type,
			Data:       node.Data,
			InputItems: inputItems,
			UserID:     userID,
			Context:    wfContext,
			WorkflowID: workflowID,
			SSEHub:     sseHub,
			DB:         e.db,
		}

		start := time.Now()
		retryable := &RetryableExecutor{
			Executor: executorFn,
			Config:   DefaultRetryConfig(),
		}

		newContext, err := retryable.Execute(ctx, params)
		duration := time.Since(start).Milliseconds()

		if err != nil {
			if sseHub != nil {
				sseHub.BroadcastToUser(userID, realtime.Event{
					Type:   "node-status",
					NodeID: node.ID,
					Status: "error",
				})
			}

			// Atualizar log com erro
			if logEntry != nil {
				e.updateLog(logEntry.ID, "error", "error", fmt.Sprintf("Falha: %s", err.Error()), duration, nil, err.Error())
			}

			// Enviar log de erro via WebSocket
			if sseHub != nil && logEntry != nil {
				sseHub.BroadcastToUser(userID, realtime.Event{
					Type:     "execution-log",
					NodeID:   node.ID,
					Status:   "error",
					Message:  err.Error(),
					Step:     fmt.Sprintf("%d", stepOrder),
				})
			}

			if execID != "" {
				_ = idempotencyMgr.SaveStepResult(ctx, execID, node.ID, node.Data, nil, "error", err.Error())
			}

			sm.ToFailed(err.Error())
			e.updateExecutionState(execID, sm.Status, &sm.LastError, nil)
			return nil, fmt.Errorf("falha no node %s: %w", node.ID, err)
		}

		// Save Step State in Redis & DB
		if execID != "" {
			_ = redis.SaveStepState(ctx, execID, node.ID, redis.StepState{
				NodeID:   node.ID,
				Output:   newContext,
				Status:   "success",
				Duration: duration,
			})
			_ = idempotencyMgr.SaveStepResult(ctx, execID, node.ID, node.Data, newContext, "success", "")
		}
		redis.IncrMetric(ctx, "nodes:executed")

		// Merge result into wfContext
		for k, v := range newContext {
			wfContext[k] = v
		}

		// Track per-node output
		nodeOutputs[node.ID] = newContext

		// Persist NodeIOData
		e.persistNodeIO(execID, node.ID, inputItems, newContext)

		// Atualizar log com sucesso
		if logEntry != nil {
			e.updateLog(logEntry.ID, "success", "success", fmt.Sprintf("Node %s executado com sucesso", node.Type), duration, newContext, "")
		}

		if sseHub != nil {
			sseHub.BroadcastToUser(userID, realtime.Event{
				Type:   "node-status",
				NodeID: node.ID,
				Status: "success",
			})

			// Broadcast node-output event
			sseHub.BroadcastToUser(userID, realtime.Event{
				Type:   "node-output",
				NodeID: node.ID,
				Data:   newContext,
			})

			// Enviar log de sucesso via WebSocket
			if logEntry != nil {
				sseHub.BroadcastToUser(userID, realtime.Event{
					Type:     "execution-log",
					NodeID:   node.ID,
					Status:   "success",
					Message:  fmt.Sprintf("Executado em %dms", duration),
					Step:     fmt.Sprintf("%d", stepOrder),
				})
			}
		}

		log.Printf("Node %s executado com sucesso em %dms", node.ID, duration)
		stepOrder++
	}

	// 5. Finalize execution status in DB & Redis
	sm.ToSuccess()
	outputBytes, _ := json.Marshal(wfContext)
	e.updateExecutionState(execID, sm.Status, nil, outputBytes)

	if execID != "" {
		redis.CleanupStepStates(ctx, execID)
	}
	redis.IncrMetric(ctx, "workflows:executed")

	return wfContext, nil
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

// ExecuteWithInitialContext executa um workflow com dados iniciais no contexto
// Usado pelo webhook trigger para passar dados da requisição HTTP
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
	// 1. Acquire Redis lock
	if execID != "" {
		acquired, _ := redis.AcquireLock(ctx, execID, 5*time.Minute)
		if !acquired {
			return nil, fmt.Errorf("execução %s já está a ser processada", execID)
		}
		defer redis.ReleaseLock(ctx, execID)
	}

	// 2. State Machine initialization
	sm := NewStateMachine(execID, 3)
	if err := sm.Transition(StatusRunning, ""); err == nil {
		e.updateExecutionState(execID, sm.Status, nil, nil)
	}

	// 3. Topological Sort
	sorted, err := TopologicalSort(nodes, connections)
	if err != nil {
		sm.ToFailed(err.Error())
		e.updateExecutionState(execID, sm.Status, &sm.LastError, nil)
		return nil, fmt.Errorf("falha ao ordenar nodes: %w", err)
	}

	// 4. Iniciar com contexto fornecido
	wfContext := make(WorkflowContext)
	for k, v := range initialContext {
		wfContext[k] = v
	}

	nodeOutputs := make(map[string]map[string]any) // per-node output tracking
	idempotencyMgr := NewIdempotencyManager(e.db)
	stepOrder := 0

	// 5. Run nodes sequentially
	for _, node := range sorted {
		startedAt := time.Now()

		// Check idempotency
		if execID != "" {
			cachedRedisState, _ := redis.GetStepState(ctx, execID, node.ID)
			if cachedRedisState != nil && cachedRedisState.Status == "success" {
				log.Printf("Idempotência (Redis): node %s já executado, reutilizando output", node.ID)
				logEntry := e.writeLog(execID, node, stepOrder, "skipped", "info", "Node já executado (cache Redis), reutilizando output", startedAt)
				if logEntry != nil {
					e.updateLog(logEntry.ID, "skipped", "info", "Reutilizado de cache Redis", time.Since(startedAt).Milliseconds(), cachedRedisState.Output, "")
				}
				stepOrder++
				for k, v := range cachedRedisState.Output {
					wfContext[k] = v
				}
				continue
			}

			cachedDBState, _ := idempotencyMgr.GetStepResult(ctx, execID, node.ID, node.Data)
			if cachedDBState != nil && cachedDBState.Status == "success" {
				log.Printf("Idempotência (DB): node %s já executado, reutilizando output", node.ID)
				var cachedOutput map[string]any
				if err := json.Unmarshal(cachedDBState.Output, &cachedOutput); err == nil {
					logEntry := e.writeLog(execID, node, stepOrder, "skipped", "info", "Node já executado (cache BD), reutilizando output", startedAt)
					if logEntry != nil {
						e.updateLog(logEntry.ID, "skipped", "info", "Reutilizado de cache BD", time.Since(startedAt).Milliseconds(), cachedOutput, "")
					}
					stepOrder++
					for k, v := range cachedOutput {
						wfContext[k] = v
					}
					continue
				}
			}
		}

		executorFn, ok := e.executors[node.Type]
		if !ok {
			log.Printf("Aviso: sem executor para tipo %s, ignorando node %s", node.Type, node.ID)
			logEntry := e.writeLog(execID, node, stepOrder, "skipped", "warn", fmt.Sprintf("Sem executor para tipo %s, ignorando", node.Type), startedAt)
			if logEntry != nil {
				e.updateLog(logEntry.ID, "skipped", "warn", "Node ignorado (tipo sem executor)", time.Since(startedAt).Milliseconds(), nil, "")
			}
			stepOrder++
			continue
		}

		// Collect input data from predecessor nodes
		inputItems := collectInputItems(node.ID, connections, nodeOutputs)

		// Broadcast "loading" status
		if sseHub != nil {
			sseHub.BroadcastToUser(userID, realtime.Event{
				Type:   "node-status",
				NodeID: node.ID,
				Status: "loading",
			})
			// Broadcast node-input event
			if len(inputItems) > 0 {
				sseHub.BroadcastToUser(userID, realtime.Event{
					Type:   "node-input",
					NodeID: node.ID,
					Data:   inputItems,
				})
			}
		}

		// Criar log de inicio
		logEntry := e.writeLog(execID, node, stepOrder, "running", "info", fmt.Sprintf("A executar node %s", node.Type), startedAt)

		log.Printf("Executando node %s (tipo: %s)", node.ID, node.Type)

		params := ExecutorParams{
			NodeID:     node.ID,
			NodeType:   node.Type,
			Data:       node.Data,
			InputItems: inputItems,
			UserID:     userID,
			Context:    wfContext,
			WorkflowID: workflowID,
			SSEHub:     sseHub,
			DB:         e.db,
		}

		start := time.Now()
		retryable := &RetryableExecutor{
			Executor: executorFn,
			Config:   DefaultRetryConfig(),
		}

		newContext, err := retryable.Execute(ctx, params)
		duration := time.Since(start).Milliseconds()

		if err != nil {
			if sseHub != nil {
				sseHub.BroadcastToUser(userID, realtime.Event{
					Type:   "node-status",
					NodeID: node.ID,
					Status: "error",
				})
			}

			if logEntry != nil {
				e.updateLog(logEntry.ID, "error", "error", fmt.Sprintf("Falha: %s", err.Error()), duration, nil, err.Error())
			}

			if sseHub != nil && logEntry != nil {
				sseHub.BroadcastToUser(userID, realtime.Event{
					Type:     "execution-log",
					NodeID:   node.ID,
					Status:   "error",
					Message:  err.Error(),
					Step:     fmt.Sprintf("%d", stepOrder),
				})
			}

			if execID != "" {
				_ = idempotencyMgr.SaveStepResult(ctx, execID, node.ID, node.Data, nil, "error", err.Error())
			}

			sm.ToFailed(err.Error())
			e.updateExecutionState(execID, sm.Status, &sm.LastError, nil)
			return nil, fmt.Errorf("falha no node %s: %w", node.ID, err)
		}

		// Save Step State
		if execID != "" {
			_ = redis.SaveStepState(ctx, execID, node.ID, redis.StepState{
				NodeID:   node.ID,
				Output:   newContext,
				Status:   "success",
				Duration: duration,
			})
			_ = idempotencyMgr.SaveStepResult(ctx, execID, node.ID, node.Data, newContext, "success", "")
		}
		redis.IncrMetric(ctx, "nodes:executed")

		for k, v := range newContext {
			wfContext[k] = v
		}

		// Track per-node output
		nodeOutputs[node.ID] = newContext

		// Persist NodeIOData
		e.persistNodeIO(execID, node.ID, inputItems, newContext)

		if logEntry != nil {
			e.updateLog(logEntry.ID, "success", "success", fmt.Sprintf("Node %s executado com sucesso", node.Type), duration, newContext, "")
		}

		if sseHub != nil {
			sseHub.BroadcastToUser(userID, realtime.Event{
				Type:   "node-status",
				NodeID: node.ID,
				Status: "success",
			})

			// Broadcast node-output event
			sseHub.BroadcastToUser(userID, realtime.Event{
				Type:   "node-output",
				NodeID: node.ID,
				Data:   newContext,
			})

			if logEntry != nil {
				sseHub.BroadcastToUser(userID, realtime.Event{
					Type:     "execution-log",
					NodeID:   node.ID,
					Status:   "success",
					Message:  fmt.Sprintf("Executado em %dms", duration),
					Step:     fmt.Sprintf("%d", stepOrder),
				})
			}
		}

		log.Printf("Node %s executado com sucesso em %dms", node.ID, duration)
		stepOrder++
	}

	// 6. Finalize
	sm.ToSuccess()
	outputBytes, _ := json.Marshal(wfContext)
	e.updateExecutionState(execID, sm.Status, nil, outputBytes)

	if execID != "" {
		redis.CleanupStepStates(ctx, execID)
	}
	redis.IncrMetric(ctx, "workflows:executed")

	return wfContext, nil
}

// collectInputItems gathers output data from all predecessor nodes for a given node.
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

// persistNodeIO saves the input/output data for a node execution to the database.
func (e *Engine) persistNodeIO(execID, nodeID string, inputItems []map[string]any, outputData map[string]any) {
	if e.db == nil || execID == "" {
		return
	}

	ioData := model.NodeIOData{
		ID:          uuid.New().String(),
		ExecutionID: execID,
		NodeID:      nodeID,
	}

	// Convert inputItems to JSON
	if len(inputItems) > 0 {
		inputMap := make(map[string]any)
		for i, item := range inputItems {
			inputMap[fmt.Sprintf("input_%d", i)] = item
		}
		ioData.InputData = model.JSON(inputMap)
	}

	// Convert outputData to JSON
	if outputData != nil {
		outMap := make(map[string]any)
		for k, v := range outputData {
			outMap[k] = v
		}
		ioData.OutputData = model.JSON(outMap)
	}

	e.db.Create(&ioData)
}
