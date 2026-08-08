package orchestrator

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	json "github.com/goccy/go-json"

	"github.com/gelsoncosta/autoyetu/internal/redis"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// StepResult regista o resultado de uma execução individual de um node.
type StepResult struct {
	ID           string `gorm:"primaryKey"`
	ExecutionID  string `gorm:"index:idx_exec_node_run"`
	NodeID       string `gorm:"index:idx_exec_node_run"`
	RunIndex     int    `gorm:"index:idx_exec_node_run"`
	StepHash     string `gorm:"index"`
	Output       []byte `gorm:"type:jsonb"`
	Status       string
	ErrorMessage string
	CreatedAt    time.Time `gorm:"index"`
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

// GetStepResult tenta buscar o resultado primeiro no Redis (Cache-Aside).
// Se não estiver no Redis, busca no Postgres (Fonte de Verdade) e reaquece o cache.
// GetStepResult tenta buscar o resultado primeiro no Redis.
// Se não estiver no Redis e checkPostgres for true, busca no Postgres (Fonte de Verdade) e reaquece o cache.
// Para execuções novas (checkPostgres=false), poupamos uma viagem ao banco de dados.
func (m *IdempotencyManager) GetStepResult(ctx context.Context, executionID, nodeID string, runIndex int, input any, checkPostgres bool) (*StepResult, error) {
    if redis.Client == nil {
        return nil, nil
    }

    hash := computeHash(input)
    redisKey := fmt.Sprintf("idem:%s:%s:%d:%s", executionID, nodeID, runIndex, hash)

    // 1. Tenta buscar do Redis (Super Rápido)
    val, err := redis.Client.Get(ctx, redisKey).Bytes()
    if err == nil && len(val) > 0 {
        var cachedResult StepResult
        if json.Unmarshal(val, &cachedResult) == nil {
            return &cachedResult, nil // Cache Hit!
        }
    }

    // 2. Se não estiver no Redis e for um resume/retry, busca no Postgres (Durável)
    if checkPostgres && m.db != nil {
        var result StepResult
        err := m.db.Where("execution_id = ? AND node_id = ? AND run_index = ? AND step_hash = ?",
            executionID, nodeID, runIndex, hash).First(&result).Error

        if err == gorm.ErrRecordNotFound {
            return nil, nil // Realmente nunca foi executado
        }
        if err != nil {
            return nil, err
        }

        // 3. Reaquece o cache do Redis para as próximas vezes (TTL de 7 dias)
        if cacheData, err := json.Marshal(result); err == nil {
            redis.Client.Set(ctx, redisKey, cacheData, 7*24*time.Hour)
        }
        return &result, nil
    }

    return nil, nil // Cache miss em execução nova = nunca executou
}

// SaveStepResult persiste o resultado no Postgres usando UPSERT (DoNothing se já existir).
// Depois, atualiza o cache do Redis.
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

	// UPSERT: Se o ID já existir (quem ganhou a corrida), não faz nada (DoNothing).
	// Isso protege contra reprocessamentos concorrentes do RecoveryAgent.
	err := m.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoNothing: true,
	}).Create(&result).Error

	if err != nil {
		return err
	}

	// Atualiza o cache do Redis
	if redis.Client != nil {
		redisKey := fmt.Sprintf("idem:%s:%s:%d:%s", execID, nodeID, runIndex, hash)
		if cacheData, err := json.Marshal(result); err == nil {
			redis.Client.Set(ctx, redisKey, cacheData, 7*24*time.Hour)
		}
	}

	return nil
}

// WarmCache salva o resultado imediatamente no Redis para leituras futuras rápidas,
// sem bloquear a execução esperando o UPSERT síncrono no Postgres.
func (m *IdempotencyManager) WarmCache(ctx context.Context, execID, nodeID string, runIndex int, input any, result *StepResult) {
	if redis.Client == nil || result == nil {
		return
	}

	hash := computeHash(input)
	redisKey := fmt.Sprintf("idem:%s:%s:%d:%s", execID, nodeID, runIndex, hash)

	if cacheData, err := json.Marshal(result); err == nil {
		// TTL de 7 dias para cobrir pausas longas
		redis.Client.Set(ctx, redisKey, cacheData, 7*24*time.Hour)
	}
}

// CleanupStepResults remove todos os StepResults de uma execução concluída do Postgres.
// Não precisamos limpar o Redis manualmente, o TTL cuidará disso.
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
