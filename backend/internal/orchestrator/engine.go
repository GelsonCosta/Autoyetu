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
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type WorkflowContext = map[string]any

type Executor func(ctx context.Context, params ExecutorParams) (WorkflowContext, error)

type ExecutorParams struct {
	NodeID     string
	NodeType   string
	Data       map[string]any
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
	idempotencyMgr := NewIdempotencyManager(e.db)

	// 4. Run nodes sequentially
	for _, node := range sorted {
		// A. Check Redis step state cache / Idempotency
		if execID != "" {
			cachedRedisState, _ := redis.GetStepState(ctx, execID, node.ID)
			if cachedRedisState != nil && cachedRedisState.Status == "success" {
				log.Printf("Idempotência (Redis): node %s já executado, reutilizando output", node.ID)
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
			continue
		}

		// Broadcast "loading" status via WebSocket
		if sseHub != nil {
			sseHub.BroadcastToUser(userID, realtime.Event{
				Type:   "node-status",
				NodeID: node.ID,
				Status: "loading",
			})
		}

		log.Printf("Executando node %s (tipo: %s)", node.ID, node.Type)

		params := ExecutorParams{
			NodeID:     node.ID,
			NodeType:   node.Type,
			Data:       node.Data,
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

		if sseHub != nil {
			sseHub.BroadcastToUser(userID, realtime.Event{
				Type:   "node-status",
				NodeID: node.ID,
				Status: "success",
			})
		}

		log.Printf("Node %s executado com sucesso em %dms", node.ID, duration)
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
