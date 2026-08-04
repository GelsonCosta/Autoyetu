package executors

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/google/uuid"
)

// CallWorkflowExecutor invoca outro workflow de forma assíncrona.
// Ele pausa a execução atual, enfileira a nova execução no Redis, e espera que o filho termine.
func CallWorkflowExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
    if params.DB == nil {
        return nil, fmt.Errorf("DB indisponível para Call Workflow")
    }

    execID, ok := params.Context["$executionID"].(string)
    if !ok || execID == "" {
        return nil, fmt.Errorf("execution ID do pai não encontrado no contexto")
    }

    // ── Verificar se estamos a retomar de uma pausa ──────────
    if resumeApproved, ok := params.Context["$resumeApproved"].(bool); ok && resumeApproved {
        childExecID, _ := params.Context["$childExecutionID"].(string)
        if childExecID == "" {
            return nil, fmt.Errorf("resume activo mas childExecutionID não encontrado no contexto")
        }

        var childExec model.Execution
        if err := params.DB.First(&childExec, "id = ?", childExecID).Error; err != nil {
            return nil, fmt.Errorf("child execution não encontrada: %w", err)
        }

        if childExec.Status == "SUCCESS" {
            var childOutput map[string]any
            if err := json.Unmarshal(childExec.Output, &childOutput); err == nil {
                // FASE 1: Remover o __byNode do filho para não sobrescrever o do pai
                delete(childOutput, "__byNode")
                return childOutput, nil
            }
            return orchestrator.WorkflowContext{}, nil
        } else {
            errMsg := "child workflow falhou"
            if childExec.Error != nil {
                errMsg = *childExec.Error
            }
            return nil, fmt.Errorf("%s", errMsg)
        }
    }

    // ── Iniciar nova chamada de workflow ─────────────────────
    targetWorkflowID := getStr(params.Data, "workflowId", "")
    if targetWorkflowID == "" {
        return nil, fmt.Errorf("workflowId é obrigatório no node CALL_WORKFLOW")
    }

    // Prevenção de ciclos infinitos (A chama B, B chama A)
    callStack, _ := params.Context["__callStack"].([]string)
    for _, wfID := range callStack {
        if wfID == targetWorkflowID {
            return nil, fmt.Errorf("infinite loop detected: workflow %s já está em execução na call stack", targetWorkflowID)
        }
    }

    // Buscar workflow de destino para determinar versão a executar
    var targetWorkflow model.Workflow
    if err := params.DB.First(&targetWorkflow, "id = ?", targetWorkflowID).Error; err != nil {
        return nil, fmt.Errorf("target workflow %s não encontrado: %w", targetWorkflowID, err)
    }

    targetVersion := targetWorkflow.ActiveVersion
    if targetVersion == 0 {
        targetVersion = targetWorkflow.DraftVersion
    }

    // Criar execução filha (usando ponteiros para os IDs do pai)
    childExec := model.Execution{
        ID:                uuid.New().String(),
        WorkflowID:        targetWorkflowID,
        UserID:            params.UserID,
        Version:           targetVersion,
        Status:            "QUEUED",
        StartedAt:         time.Now(),
        ParentExecutionID: &execID,
        ParentWorkflowID:  &params.WorkflowID,
        ParentNodeID:      params.NodeID,
    }
    if err := params.DB.Create(&childExec).Error; err != nil {
        return nil, fmt.Errorf("falha ao criar child execution: %w", err)
    }

    // Atualizar execução pai com o ID da filha
    params.DB.Model(&model.Execution{}).Where("id = ?", execID).Update("child_execution_id", childExec.ID)

    // Construir contexto inicial para o filho
    childInitialContext := map[string]any{
        "__callStack": append(callStack, params.WorkflowID),
    }
    
    // Passar o contexto atual do pai como input para o filho
    for k, v := range params.Context {
        // FASE 1: Garantir que o __byNode do pai não vaze para o filho
        if k != "self" && k != "$runIndex" && k != "$executionID" && k != "$resumeApproved" && k != "$childExecutionID" && k != "__callStack" && k != "__byNode" {
            childInitialContext[k] = v
        }
    }
    // Enfileirar o filho no Redis
    if err := redis.EnqueueJob(ctx, redis.Job{
        ExecutionID:    childExec.ID,
        WorkflowID:     childExec.WorkflowID,
        UserID:         childExec.UserID,
        Version:        targetVersion,
        InitialContext: childInitialContext,
    }); err != nil {
        return nil, fmt.Errorf("falha ao enfileirar child workflow: %w", err)
    }

    // Sinalizar o engine para pausar a execução pai
    return orchestrator.WorkflowContext{
        "__pause": true,
    }, nil
}