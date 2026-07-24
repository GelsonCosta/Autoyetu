package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type StepResult struct {
	ID           string `gorm:"primaryKey"`
	ExecutionID  string `gorm:"index"`
	NodeID       string `gorm:"index"`
	StepHash     string `gorm:"index"`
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

func (m *IdempotencyManager) GetStepResult(ctx context.Context, executionID, nodeID string, input any) (*StepResult, error) {
	if m.db == nil {
		return nil, nil
	}
	hash := computeHash(input)

	var result StepResult
	err := m.db.Where("execution_id = ? AND node_id = ? AND step_hash = ?",
		executionID, nodeID, hash).First(&result).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (m *IdempotencyManager) SaveStepResult(ctx context.Context, execID, nodeID string, input, output any, status, errMsg string) error {
	if m.db == nil {
		return nil
	}
	hash := computeHash(input)
	outputJSON, _ := json.Marshal(output)

	result := StepResult{
		ID:           fmt.Sprintf("%s-%s", execID, nodeID),
		ExecutionID:  execID,
		NodeID:       nodeID,
		StepHash:     hash,
		Output:       outputJSON,
		Status:       status,
		ErrorMessage: errMsg,
		CreatedAt:    time.Now(),
	}

	return m.db.Save(&result).Error
}

func computeHash(input any) string {
	data, _ := json.Marshal(input)
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}
