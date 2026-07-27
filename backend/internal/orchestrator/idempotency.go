package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// StepResult regista o resultado de uma execução individual de um node.
// A chave primária inclui runIndex para que iterações de LOOP não se sobrescrevam.
type StepResult struct {
    ID           string `gorm:"primaryKey"`
    ExecutionID  string `gorm:"index:idx_exec_node_run"`
    NodeID       string `gorm:"index:idx_exec_node_run"`
    RunIndex     int    `gorm:"index:idx_exec_node_run"`
    StepHash     string `gorm:"index"` // hash dos inputItems — garante que inputs diferentes não colidem
    Output       []byte `gorm:"type:jsonb"`
    Status       string
    ErrorMessage string
    CreatedAt    time.Time
}

type IdempotencyManager struct {
    db *gorm.DB
}

func NewIdempotencyManager(db *gorm.DB) *IdempotencyManager {
    if db != nil {
        _ = db.AutoMigrate(&StepResult{})
    }
    return &IdempotencyManager{db: db}
}

// GetStepResult procura um resultado previamente salvo para a combinação
// (executionID, nodeID, runIndex, inputHash). Retorna nil se não encontrar.
//
// Isto é chamado pelo engine.Execute ANTES de executar o node. Se encontrar
// um resultado "success", o engine salta a execução e reutiliza o output
// cached — prevenindo efeitos colaterais duplicados (enviar email, cobrar
// cartão, criar recurso via POST) durante recovery.
func (m *IdempotencyManager) GetStepResult(ctx context.Context, executionID, nodeID string, runIndex int, input any) (*StepResult, error) {
    if m.db == nil {
        return nil, nil
    }
    hash := computeHash(input)

    var result StepResult
    err := m.db.Where("execution_id = ? AND node_id = ? AND run_index = ? AND step_hash = ?",
        executionID, nodeID, runIndex, hash).First(&result).Error

    if err == gorm.ErrRecordNotFound {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    return &result, nil
}

// SaveStepResult persiste o resultado de uma execução de node.
// O ID inclui runIndex: fmt.Sprintf("%s-%s-%d", execID, nodeID, runIndex)
// para que um node de LOOP que corre 10 vezes tenha 10 registos distintos.
func (m *IdempotencyManager) SaveStepResult(ctx context.Context, execID, nodeID string, runIndex int, input, output any, status, errMsg string) error {
    if m.db == nil {
        return nil
    }
    hash := computeHash(input)
    outputJSON, _ := json.Marshal(output)

    result := StepResult{
        ID:           fmt.Sprintf("%s-%s-%d", execID, nodeID, runIndex),
        ExecutionID:  execID,
        NodeID:       nodeID,
        RunIndex:     runIndex,
        StepHash:     hash,
        Output:       outputJSON,
        Status:       status,
        ErrorMessage: errMsg,
        CreatedAt:    time.Now(),
    }

    return m.db.Save(&result).Error
}

// CleanupStepResults remove todos os StepResults de uma execução concluída.
// Chamado após o workflow terminar com sucesso (não há necessidade de recovery).
func (m *IdempotencyManager) CleanupStepResults(ctx context.Context, execID string) error {
    if m.db == nil {
        return nil
    }
    return m.db.Where("execution_id = ?", execID).Delete(&StepResult{}).Error
}

func computeHash(input any) string {
    data, _ := json.Marshal(input)
    hash := sha256.Sum256(data)
    return fmt.Sprintf("%x", hash)
}