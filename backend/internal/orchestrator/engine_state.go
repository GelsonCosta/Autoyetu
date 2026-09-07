package orchestrator

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	json "github.com/goccy/go-json"
	"go.opentelemetry.io/otel/trace"
)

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



func deepCopyContext(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		if k == "__byNode" || k == "json" || k == "$json" || k == "prev" || k == "$prev" || k == "self" {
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
