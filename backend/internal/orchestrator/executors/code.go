package executors

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

var codeSandboxPool sandbox.SandboxEngine

func InitCodeSandboxPool(cfg sandbox.PoolConfig) {
	codeSandboxPool = sandbox.NewQuickJSEngine(cfg)
}

func ShutdownCodeSandboxPool() {
	if codeSandboxPool != nil {
		codeSandboxPool.Close()
	}
}

func CodeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	if codeSandboxPool == nil {
		return nil, fmt.Errorf("code sandbox pool not initialized")
	}

	data := params.Data
	userCode := getStr(data, "code", "")
	if strings.TrimSpace(userCode) == "" {
		return nil, fmt.Errorf("code is required")
	}

	renderedCode, err := template.Render(userCode, params.Context)
	if err != nil {
		return nil, fmt.Errorf("failed to render code template: %w", err)
	}

	varName := getStr(data, "variableName", "code")
	mode := getStr(data, "mode", "once")

	var inputItems []map[string]any
	if len(params.InputItems) > 0 {
		for _, inCtx := range params.InputItems {
			if items, ok := inCtx["items"].([]map[string]any); ok {
				inputItems = append(inputItems, items...)
			} else if itemsAny, ok := inCtx["items"].([]any); ok {
				for _, it := range itemsAny {
					if m, ok := it.(map[string]any); ok {
						inputItems = append(inputItems, m)
					}
				}
			} else {
				inputItems = append(inputItems, inCtx)
			}
		}
	}
	if len(inputItems) == 0 && params.Context != nil {
		inputItems = []map[string]any{params.Context}
	}

	timeoutMs := int64(getFloat(data, "timeoutMs", 10000))
	if timeoutMs <= 0 || timeoutMs > 60000 {
		timeoutMs = 10000
	}

	memLimit := int64(getFloat(data, "memoryLimitMB", 128)) * 1024 * 1024
	if memLimit <= 0 || memLimit > 256*1024*1024 {
		memLimit = 128 * 1024 * 1024
	}

	execID, _ := params.Context["$executionID"].(string)

	safeContext := make(map[string]any)
	for k, v := range params.Context {
		if !strings.HasPrefix(k, "__") && !strings.HasPrefix(k, "$") && k != "self" {
			safeContext[k] = v
		}
	}

	// ─── Constrói a função callback HTTP nativa ───
	nativeHTTPFunc := func(ctx context.Context, config map[string]any, context map[string]any) (map[string]any, error) {
		execContext := make(map[string]any)
		for k, v := range params.Context {
			execContext[k] = v
		}
		for k, v := range context {
			execContext[k] = v
		}

		execParams := orchestrator.ExecutorParams{
			NodeID:         params.NodeID,
			NodeType:       "HTTP_REQUEST",
			Data:           config,
			UserID:         params.UserID,
			WorkspaceID:    params.WorkspaceID,
			Context:        execContext,
			WorkflowID:     params.WorkflowID,
			DB:             params.DB,
			CircuitBreaker: params.CircuitBreaker,
			SSEHub:         params.SSEHub,
		}

		// Chama o executor HTTP nativo do Autoyetu
		result, err := HTTPRequest(ctx, execParams)
		if err != nil {
			return nil, err
		}

		// CORREÇÃO: Extrair o pacote httpResponse de dentro do contexto retornado
		// O HTTPRequest coloca os dados dentro de uma variável (default: "httpRequest")
		httpVarName := getStr(config, "variableName", "httpRequest")
		httpResultWrapper, ok := result[httpVarName].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("malformed http response from engine (wrapper not found)")
		}

		httpResponse, ok := httpResultWrapper["httpResponse"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("malformed http response from engine (response not found)")
		}

		return httpResponse, nil
	}

	opts := sandbox.ExecOptions{
		Code:              renderedCode,
		Input:             inputItems,
		Context:           safeContext,
		WorkflowID:        params.WorkflowID,
		ExecutionID:       execID,
		Timeout:           time.Duration(timeoutMs) * time.Millisecond,
		MemoryLimit:       memLimit,
		NativeHTTPRequest: nativeHTTPFunc,
	}

	var finalOutput []map[string]any
	var allLogs []string

	if mode == "item" {
		for i, item := range inputItems {
			itemOpts := opts
			itemOpts.Input = []map[string]any{item}

			res, err := codeSandboxPool.Execute(ctx, itemOpts)
			if err != nil {
				return nil, fmt.Errorf("code execution failed on item %d: %w", i, err)
			}
			if len(res.Output) == 0 {
				finalOutput = append(finalOutput, item)
			} else {
				finalOutput = append(finalOutput, res.Output...)
			}
			allLogs = append(allLogs, res.Logs...)
		}
	} else {
		res, err := codeSandboxPool.Execute(ctx, opts)
		if err != nil {
			return nil, fmt.Errorf("code execution failed: %w", err)
		}
		finalOutput = res.Output
		allLogs = res.Logs

		if len(finalOutput) == 0 {
			finalOutput = inputItems
		}
	}

	if params.SSEHub != nil && len(allLogs) > 0 {
		params.SSEHub.BroadcastToUser(params.UserID, realtime.Event{
			Type:        "node-logs",
			ExecutionID: execID,
			NodeID:      params.NodeID,
			Data:        allLogs,
		})
	}

	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
		"items":         finalOutput,
		"count":         len(finalOutput),
		varName: map[string]any{
			"items": finalOutput,
			"count": len(finalOutput),
			"logs":  allLogs,
		},
	}, nil
}
