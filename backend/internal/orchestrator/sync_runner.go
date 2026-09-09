package orchestrator

import (
	"context"
	"fmt"
	"sync"
)

// WorkflowSyncRunner define a assinatura de execução síncrona de sub-workflows.
type WorkflowSyncRunner func(
	ctx context.Context,
	workflowID string,
	initialContext WorkflowContext,
	parentParams ExecutorParams,
) (WorkflowContext, error)

var (
	globalWorkflowSyncRunner WorkflowSyncRunner
	globalWorkflowSyncMu     sync.RWMutex
)

// SetGlobalWorkflowSyncRunner registra o executor síncrono no singleton global.
func SetGlobalWorkflowSyncRunner(runner WorkflowSyncRunner) {
	globalWorkflowSyncMu.Lock()
	defer globalWorkflowSyncMu.Unlock()
	globalWorkflowSyncRunner = runner
}

// RunSubWorkflowSync executa um sub-workflow diretamente em memória e retorna o contexto de saída.
func RunSubWorkflowSync(
	ctx context.Context,
	workflowID string,
	initialContext WorkflowContext,
	parentParams ExecutorParams,
) (WorkflowContext, error) {
	globalWorkflowSyncMu.RLock()
	runner := globalWorkflowSyncRunner
	globalWorkflowSyncMu.RUnlock()

	if runner == nil {
		return nil, fmt.Errorf("executor síncrono de sub-workflows não configurado")
	}

	return runner(ctx, workflowID, initialContext, parentParams)
}
