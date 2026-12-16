package orchestrator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

func (e *Engine) newLogEntry(execID string, node NodeData, stepOrder int, runIndex int, status, level, message string, startedAt time.Time) *model.ExecutionLog {
	if execID == "" {
		return nil
	}
	// "label" first: it is what the canvas shows and what the editor writes when a node is renamed.
	// Reading only "name" left every node named since that convention changed logged anonymously.
	nodeName := ""
	if label, ok := node.Data["label"].(string); ok && label != "" {
		nodeName = label
	} else if name, ok := node.Data["name"].(string); ok {
		nodeName = name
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
		if dMap, ok := details.(map[string]any); ok {
			// Defensiva contra referências cíclicas em dMap para evitar stack overflow no driver SQL
			if b, err := json.Marshal(dMap); err == nil {
				var safeDetails map[string]any
				if json.Unmarshal(b, &safeDetails) == nil {
					logEntry.Details = model.JSON(safeDetails)
				} else {
					logEntry.Details = model.JSON(dMap)
				}
			} else {
				logEntry.Details = model.JSON{
					"warning": "detalhes omitidos devido a erro de serialização",
					"error":   err.Error(),
				}
			}
		}
	}
	e.asyncLogger.EnqueueLog(logEntry)
}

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
		updates["error"] = strings.ReplaceAll(strings.ReplaceAll(*errMsg, "\x00", ""), "\\u0000", "")
	}
	if output != nil {
		cleanOutput := bytes.ReplaceAll(output, []byte{0}, []byte{})
		cleanOutput = bytes.ReplaceAll(cleanOutput, []byte("\\u0000"), []byte{})
		updates["output"] = datatypes.JSON(cleanOutput)
	}

	q := e.db.Model(&model.Execution{}).Where("id = ?", execID)
	if !status.IsTerminal() {
		q = q.Where("status NOT IN ?", []string{string(StatusSuccess), string(StatusFailed), string(StatusCancelled)})
	}

	if err := q.Updates(updates).Error; err != nil {
		log.Printf("[updateExecutionState] falha ao atualizar execução %s para %s: %v", execID, status, err)
	}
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

// lightLogDetails é o que fica no registo de um nó que correu bem numa execução leve: só a
// indicação de que a saída não foi gravada, para o ecrã de execuções não parecer vazio por erro.
func lightLogDetails() map[string]any {
	return map[string]any{
		"info": "Saída não gravada: execução leve (ENGINE_LIGHT_EXECUTIONS). Os erros são gravados por inteiro.",
	}
}
