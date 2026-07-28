package executors

import (
	"context"
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// WaitApprovalExecutor pausa a execução até que seja manualmente aprovada.
func WaitApprovalExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
    if params.DB == nil {
        return nil, fmt.Errorf("DB indisponível para verificação de aprovação")
    }

    execID, ok := params.Context["$executionID"].(string)
    if !ok || execID == "" {
        return nil, fmt.Errorf("execution ID não encontrado no contexto")
    }

    var exec model.Execution
    if err := params.DB.First(&exec, "id = ?", execID).Error; err != nil {
        return nil, fmt.Errorf("execução não encontrada para wait approval: %w", err)
    }

    if exec.ResumeApproved {
        // Já foi aprovado, resetamos a flag e prosseguimos
        params.DB.Model(&exec).Update("resume_approved", false)
        return orchestrator.WorkflowContext{
            "__activePorts": []string{"main"},
            "approved":      true,
        }, nil
    }

    // Não foi aprovado, sinalizamos o engine para pausar
    return orchestrator.WorkflowContext{
        "__pause": true,
    }, nil
}