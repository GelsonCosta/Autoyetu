package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type ExecTask struct {
	State     *executionCtx
	NodeID    string
	StepOrder int
	FromNode  string
	IsSubTask bool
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

// storeToolDefinition publishes the tool definition a node exposes through an agent's tool socket.
//
// A node wired into a "tools" port is never executed as a standalone step: it becomes a function the
// calling agent may invoke. The definition is cached in nodeOutputs, so the walk over an agent's
// sockets can visit the same node more than once without building it twice.
func (e *Engine) storeToolDefinition(state *executionCtx, fromNode NodeData, stepOrder int) map[string]any {
	if cached, ok := state.nodeOutputs[fromNode.ID]; ok {
		if def, ok := cached["ai_tool_definition"].(map[string]any); ok && def != nil {
			return def
		}
	}

	// "label" is the node's name; "name" is only a legacy fallback. Reading "name" first exposed a
	// provider field as the function name — a Slack "Create Channel" node offered the model a tool
	// named after the channel it was going to create.
	toolName := fromNode.Type
	if label, ok := fromNode.Data["label"].(string); ok && label != "" {
		toolName = label
	} else if n, ok := fromNode.Data["name"].(string); ok && n != "" {
		toolName = n
	}
	desc := fmt.Sprintf("Executa a ação '%s' autonomamente.", toolName)
	if d, ok := fromNode.Data["aiDescription"].(string); ok && d != "" {
		desc = d
	} else if d, ok := fromNode.Data["description"].(string); ok && d != "" {
		desc = d
	}

	toolDef := map[string]any{
		"nodeId":         fromNode.ID,
		"type":           "action",
		"name":           toolName,
		"description":    desc,
		"targetNodeType": fromNode.Type,
		"nodeData":       fromNode.Data,
	}

	if fromNode.Type == "AI_AGENT" {
		toolDef["type"] = "agent"
		// Multi-agent is inline: the specialist lives on this same canvas, so it brings its own
		// model, memory and nested tools. They are resolved here, while the graph is at hand, and
		// travel inside the tool definition for the delegation to use.
		e.attachSubAgentSatellites(state, fromNode, toolDef, stepOrder)
	}

	state.nodeOutputs[fromNode.ID] = WorkflowContext{"ai_tool_definition": toolDef}
	return toolDef
}

// attachSubAgentSatellites resolves the sub-nodes wired to an inline sub-agent — its language
// model, its memory and its own nested tools — and writes them into the tool definition handed to
// the supervisor.
//
// The engine is the last place that still sees the graph, so the satellites are resolved here
// (exactly as a direct run of that agent would) and the runtime replays them into the child agent's
// params. Resolving them here is also what keeps a nested team working at any depth: a specialist
// used by another specialist is turned into a tool definition too, never executed as a step.
func (e *Engine) attachSubAgentSatellites(
	state *executionCtx,
	agent NodeData,
	toolDef map[string]any,
	stepOrder int,
) {
	var toolItems []map[string]any

	for _, conn := range state.incomingConns[agent.ID] {
		if !isSubConnection(conn) {
			continue
		}

		port := strings.ToLower(conn.ToPort)
		if port != "model" && port != "memory" && port != "tools" && port != "tool" {
			continue
		}

		if port == "tools" || port == "tool" {
			e.storeToolDefinition(state, state.nodeMap[conn.FromNodeID], stepOrder)
		} else if _, executed := state.nodeOutputs[conn.FromNodeID]; !executed {
			// Models and memories are plain configuration nodes: running them just publishes the
			// config the child agent needs.
			e.executeNodeSync(state, ExecTask{
				State:     state,
				NodeID:    conn.FromNodeID,
				StepOrder: stepOrder,
				IsSubTask: true,
			})
		}

		output := state.nodeOutputs[conn.FromNodeID]
		if output == nil {
			continue
		}

		if modelCfg, ok := output["ai_model"].(map[string]any); ok && modelCfg != nil {
			toolDef["modelConfig"] = modelCfg
			continue
		}
		if memoryDef, ok := output["ai_memory_definition"].(map[string]any); ok && memoryDef != nil {
			toolDef["memoryDefinition"] = memoryDef
			continue
		}
		if toolItem, ok := output["ai_tool_definition"].(map[string]any); ok && toolItem != nil {
			toolItems = append(toolItems, output)
		}
	}

	if len(toolItems) > 0 {
		toolDef["subTools"] = toolItems
	}
}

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
			fromNode := state.nodeMap[conn.FromNodeID]

			// Se estiver conectado à porta "tools" ou "tool" e não for um wrapper AI_TOOL_*,
			// converte SEMPRE em tool definition para o AI Agent (nunca executa como ação avulsa)
			if (conn.ToPort == "tools" || conn.ToPort == "tool") && !strings.HasPrefix(fromNode.Type, "AI_TOOL_") {
				e.storeToolDefinition(state, fromNode, task.StepOrder)
				continue
			}

			if _, alreadyExecuted := state.nodeOutputs[conn.FromNodeID]; !alreadyExecuted {
				subTask := ExecTask{
					State:     state,
					NodeID:    conn.FromNodeID,
					StepOrder: task.StepOrder,
					FromNode:  "",
					IsSubTask: true,
				}
				e.executeNodeSync(state, subTask)
			}
		}
	}

	// 1. Mutations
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

	// 2. Read-only context (Cópia Profunda para isolamento)
	execContext := deepCopyContext(state.wfContext)

	if len(inputItems) > 0 {
		if _, ok := execContext["items"]; !ok {
			execContext["items"] = inputItems
		}
		firstItem := inputItems[0]
		execContext["json"] = firstItem
		execContext["$json"] = firstItem
		execContext["prev"] = firstItem
		execContext["$prev"] = firstItem
	} else {
		fallback := make(map[string]any, len(state.wfContext))
		for k, v := range state.wfContext {
			if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "json" && k != "self" {
				fallback[k] = v
			}
		}
		execContext["json"] = fallback
		execContext["$json"] = fallback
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

	if state.sseHub != nil && state.options.IsTest && !task.IsSubTask {
		state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: NodeStatusLoading})
		if len(inputItems) > 0 {
			state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-input", ExecutionID: state.execID, NodeID: node.ID, Data: inputItems})
		}
	}

	logEntry := e.newLogEntry(state.execID, node, task.StepOrder, runIndex, NodeStatusRunning, "info", fmt.Sprintf("A executar node %s (Run %d)", node.Type, runIndex), startedAt)

	var newContext map[string]any
	var execErr error
	duration := int64(0)
	fromCache := false

	// 2.1 Ignora nós visuais de anotação (STICKY_NOTE)
	if node.Type == "STICKY_NOTE" || node.Type == "NOTE" {
		return nil
	}

	// 2.2 Nó Desativado pelo utilizador (Disabled Node / Passthrough Bypass)
	if maputil.GetBool(node.Data, "disabled", false) {
		duration = time.Since(startedAt).Milliseconds()
		if logEntry != nil {
			e.finalizeLog(logEntry, NodeStatusSuccess, "info", "Nó desativado pelo utilizador (passthrough). Dados repassados intactos.", duration, nil, "")
		}
		if state.sseHub != nil && state.options.IsTest {
			state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: NodeStatusSuccess, DurationMs: duration})
		}
		passthroughContext := WorkflowContext{
			"__disabled":    true,
			"__activePorts": []string{"main", "true", "default"},
		}
		if len(inputItems) > 0 {
			passthroughContext["__inputItems"] = inputItems
			// Repassa propriedades do nó antecessor para que os nós seguintes recebam os dados
			for k, v := range inputItems[0] {
				if !strings.HasPrefix(k, "__") {
					passthroughContext[k] = v
				}
			}
		}
		newContext = passthroughContext
		fromCache = true
	}

	// 3. Pinned Data
	if pinned, isPinned := state.options.PinnedData[node.ID]; isPinned {
		newContext = deepCopyContext(pinned)
		duration = time.Since(startedAt).Milliseconds()
		fromCache = true
		if logEntry != nil {
			e.finalizeLog(logEntry, NodeStatusSuccess, "info", "Node executado com Pinned Data (mock)", duration, newContext, "")
		}
	} else if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != PersistenceInMemory {
		// Check idempotency cache both on explicit resume and when a crashed execution is
		// re-dispatched by Redis stale-queue recovery before RecoveryAgent flips ResumeApproved.
		isResume := state.currentExec.ResumeApproved || !state.currentExec.StartedAt.IsZero()
		if isResume {
			checkPostgres := state.options.PersistenceMode == PersistencePostgres
			cached, cacheErr := state.idempotencyMgr.GetStepResult(state.ctx, state.execID, node.ID, runIndex, inputItems, checkPostgres)
			if cacheErr == nil && cached != nil && cached.Status == NodeStatusSuccess {
				var cachedOutput map[string]any
				if jsonErr := json.Unmarshal(cached.Output, &cachedOutput); jsonErr == nil {
					newContext = cachedOutput
					duration = time.Since(startedAt).Milliseconds()
					fromCache = true
				}
			}
		}
	}

	// Visual Checkpoint / Pausa antes da execução para conferência manual
	pauseBefore := maputil.GetBool(node.Data, "pauseBeforeExecution", false)
	if !fromCache && pauseBefore && state.options.Mode != "single" {
		if state.currentExec.ResumeApproved && state.currentExec.PausedNodeID == node.ID {
			// Já foi aprovado pelo utilizador, consome aprovação e executa
			if e.db != nil && state.execID != "" {
				e.db.Model(&model.Execution{}).Where("id = ?", state.execID).Update("resume_approved", false)
			}
			state.currentExec.ResumeApproved = false
		} else {
			// Pausa imediatamente antes de executar o nó
			newContext = WorkflowContext{
				"__pause":        true,
				"__pausedBefore": true,
				"__inputItems":   inputItems,
			}
			duration = time.Since(startedAt).Milliseconds()
		}
	}

	// 4. Execução real
	if !fromCache && (newContext == nil || newContext["__pause"] != true) {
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

		timeoutMs := int64(maputil.GetFloat(node.Data, "timeout", 0))
		if node.Type == "WAIT" {
			mode := maputil.GetString(node.Data, "mode", "duration")
			if mode == "untilDate" {
				rawTarget := maputil.GetString(node.Data, "targetDate", "")
				if renderedTarget, err := template.Render(rawTarget, execContext); err == nil {
					if targetTime, err := time.Parse(time.RFC3339, renderedTarget); err == nil {
						waitSecs := time.Until(targetTime).Seconds()
						if waitSecs > 0 {
							timeoutMs = int64((waitSecs + 30) * 1000)
						}
					}
				}
			} else {
				amount := maputil.GetFloat(node.Data, "amount", 5)
				unit := maputil.GetString(node.Data, "unit", "seconds")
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
			timeoutMs = timeoutMs * 1000
		}
		if timeoutMs <= 0 {
			if node.Type == "AI_AGENT" || strings.HasPrefix(node.Type, "AI_") || strings.Contains(node.Type, "STREAM_AI") {
				timeoutMs = 300000 // 5 minutos para AI Agent e Streaming AI
			} else {
				timeoutMs = 30000
			}
		}
		nodeCtx, cancel := context.WithTimeout(nodeTraceCtx, time.Duration(timeoutMs)*time.Millisecond)

		shouldRetry := true
		switch node.Type {
		case "HTTP_REQUEST":
			method := strings.ToUpper(maputil.GetString(node.Data, "method", "GET"))
			if method != "GET" && method != "HEAD" && method != "OPTIONS" {
				shouldRetry = maputil.GetBool(node.Data, "retryOnFail", false)
			}
		case "LOOP", "LOOP_OVER_ITEMS", "IF", "SWITCH", "MERGE", "WAIT_APPROVAL", "CALL_WORKFLOW", "WAIT", "AI_AGENT":
			shouldRetry = false
		}

		if shouldRetry {
			maxTries := maputil.GetInt(node.Data, "maxTries", 3)
			if maxTries < 1 {
				maxTries = 1
			}
			retryIntervalMs := maputil.GetInt64(node.Data, "retryIntervalMs", 1000)
			if retryIntervalMs <= 0 {
				retryIntervalMs = 1000
			}
			retryCfg := RetryConfig{
				MaxRetries:  maxTries - 1,
				InitialWait: time.Duration(retryIntervalMs) * time.Millisecond,
				MaxWait:     30 * time.Second,
				Backoff:     2.0,
				Jitter:      DefaultRetryJitter,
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

			// A espera passa a ficar registada no estado durável, com o instante em
			// que deve ser retomada. Sem isto, a execução ficava em RUNNING, sem
			// nada que a distinguisse de uma execução presa: o agente de
			// recuperação encontrava-a passados cinco minutos, voltava a submetê-la,
			// o grafo era repercorrido e a espera suspendia outra vez, num ciclo
			// que só terminava quando o tempo de espera se esgotasse.
			//
			// Com o estado gravado, a retoma passa a ser do agendador, no instante
			// exacto, e o agente de recuperação deixa de ter razões para lhe tocar.
			var resumeAt *time.Time
			if raw, ok := newContext["__waitResumeAt"].(string); ok {
				if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
					resumeAt = &parsed
				}
			}
			delete(newContext, "__waitResumeAt")

			if e.db != nil && state.execID != "" && resumeAt != nil {
				e.db.Model(&model.Execution{}).Where("id = ?", state.execID).Updates(map[string]any{
					"status":    string(StatusWaiting),
					"resume_at": resumeAt,
				})
			}

			if logEntry != nil {
				e.finalizeLog(logEntry, NodeStatusPaused, "info", "Execução suspensa no node de espera: retoma agendada e lugar no pool libertado.", duration, nil, "")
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

		// 5. Tratamento de erros
		if execErr != nil {
			// Build debug output: include inputs received by the node for debugging
			debugOutput := WorkflowContext{
				"error":        true,
				"errorMessage": execErr.Error(),
			}
			if len(inputItems) > 0 {
				debugOutput["__inputItems"] = inputItems
			}
			// Include any partial output the node produced before failing
			if newContext != nil {
				for k, v := range newContext {
					if k != "error" && k != "errorMessage" {
						debugOutput[k] = v
					}
				}
			}
			if logEntry != nil {
				e.finalizeLog(logEntry, NodeStatusError, "error", fmt.Sprintf("Falha: %s", execErr.Error()), duration, debugOutput, execErr.Error())
			}
			if state.sseHub != nil && state.options.IsTest {
				state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: NodeStatusError, DurationMs: duration, ErrorMessage: execErr.Error()})
			}

			errOutput := WorkflowContext{
				"error":        true,
				"errorMessage": execErr.Error(),
			}
			// Preserve any partial output for debugging
			if newContext != nil {
				for k, v := range newContext {
					if k != "error" && k != "errorMessage" {
						errOutput[k] = v
					}
				}
			}
			if len(inputItems) > 0 {
				errOutput["__inputItems"] = inputItems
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

			if !hasErrorBranch && maputil.GetBool(node.Data, "continueOnFail", false) {
				for _, conn := range state.connections {
					if conn.FromNodeID == node.ID && (conn.FromPort == "main" || conn.FromPort == "") {
						hasErrorBranch = true
						errNextTasks = append(errNextTasks, ExecTask{State: state, NodeID: conn.ToNodeID, StepOrder: task.StepOrder + 1, FromNode: node.ID})
					}
				}
			}

			if !hasErrorBranch {
				state.hasFailedNode = true

				if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != PersistenceInMemory {
					res := &StepResult{
						ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
						ExecutionID:  state.execID,
						NodeID:       node.ID,
						RunIndex:     runIndex,
						StepHash:     computeHash(inputItems),
						Output:       nil,
						Status:       NodeStatusError,
						ErrorMessage: execErr.Error(),
						CreatedAt:    time.Now(),
					}
					if state.options.PersistenceMode != PersistenceInMemory {
						go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
							cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
						}(res, inputItems, node.ID, runIndex)
					}
					if state.options.PersistenceMode == PersistencePostgres {
						e.asyncLogger.EnqueueStepResult(res)
					}
				}
				return nil
			} else {
				if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != PersistenceInMemory {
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
					if state.options.PersistenceMode != PersistenceInMemory {
						go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
							cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
						}(res, inputItems, node.ID, runIndex)
					}
					if state.options.PersistenceMode == PersistencePostgres {
						e.asyncLogger.EnqueueStepResult(res)
					}
				}
				return errNextTasks
			}
		}

		if newContext != nil && newContext["__pause"] == true {
			logMsg := "Aguardando aprovação/manual resume ou sub-workflow"
			if newContext["__pausedBefore"] == true {
				logMsg = "Execução pausada antes deste passo para conferência manual"
			}
			if logEntry != nil {
				e.finalizeLog(logEntry, NodeStatusPaused, "info", logMsg, duration, nil, "")
			}
			if state.sseHub != nil && state.options.IsTest {
				state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: NodeStatusPaused, DurationMs: duration})
			}

			if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != PersistenceInMemory {
				outBytes, _ := json.Marshal(newContext)
				res := &StepResult{
					ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
					ExecutionID:  state.execID,
					NodeID:       node.ID,
					RunIndex:     runIndex,
					StepHash:     computeHash(inputItems),
					Output:       outBytes,
					Status:       NodeStatusPaused,
					ErrorMessage: "",
					CreatedAt:    time.Now(),
				}
				if state.options.PersistenceMode != PersistenceInMemory {
					go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
						cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
						defer cancel()
						state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
					}(res, inputItems, node.ID, runIndex)
				}
				if state.options.PersistenceMode == PersistencePostgres {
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

	// 6. Armazenar output e calcular filhos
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

	varName := maputil.GetString(node.Data, "variableName", "")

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
		if state.options.PersistenceMode == PersistencePostgres {
			e.persistNodeIO(state.execID, node.ID, runIndex, inputItems, newContext)
		}

		if state.execID != "" && state.options.Mode != "single" && state.options.PersistenceMode != PersistenceInMemory {
			outBytes, _ := json.Marshal(newContext)
			res := &StepResult{
				ID:           fmt.Sprintf("%s-%s-%d", state.execID, node.ID, runIndex),
				ExecutionID:  state.execID,
				NodeID:       node.ID,
				RunIndex:     runIndex,
				StepHash:     computeHash(inputItems),
				Output:       outBytes,
				Status:       NodeStatusSuccess,
				ErrorMessage: "",
				CreatedAt:    time.Now(),
			}
			if state.options.PersistenceMode != PersistenceInMemory {
				go func(r *StepResult, in []map[string]any, nID string, rIdx int) {
					cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					state.idempotencyMgr.WarmCache(cacheCtx, state.execID, nID, rIdx, in, r)
					redis.IncrMetric(cacheCtx, "nodes:executed")
				}(res, inputItems, node.ID, runIndex)
			}
			if state.options.PersistenceMode == PersistencePostgres {
				e.asyncLogger.EnqueueStepResult(res)
			}
		} else {
			go redis.IncrMetric(context.Background(), "nodes:executed")
		}
	}

	if logEntry != nil && logEntry.Status == NodeStatusRunning {
		var logDetails any = newContext
		if state.options.LightLogs {
			logDetails = lightLogDetails()
		}
		if fromCache {
			e.finalizeLog(logEntry, NodeStatusSuccess, "info",
				fmt.Sprintf("Node recuperado do cache idempotente (Run %d) — execução saltada", runIndex),
				duration, logDetails, "")
		} else if shouldStopHere {
			e.finalizeLog(logEntry, NodeStatusSuccess, "info", "Execução parada aqui (modo "+state.options.Mode+")", duration, logDetails, "")
		} else if len(activePorts) == 0 {
			e.finalizeLog(logEntry, NodeStatusSuccess, "info", "Nenhum novo item encontrado (polling concluído sem novos eventos)", duration, logDetails, "")
		} else {
			e.finalizeLog(logEntry, NodeStatusSuccess, "success", "Node executado", duration, logDetails, "")
		}
	}

	if state.sseHub != nil && state.options.IsTest && !task.IsSubTask {
		state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-status", ExecutionID: state.execID, NodeID: node.ID, Status: NodeStatusSuccess, DurationMs: duration})
		state.sseHub.BroadcastToUser(state.userID, realtime.Event{Type: "node-output", ExecutionID: state.execID, NodeID: node.ID, Data: newContext})
	}

	return nextTasks
}
