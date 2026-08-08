package orchestrator

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

type IntegrityChecker struct {
	db *gorm.DB
}

func NewIntegrityChecker(db *gorm.DB) *IntegrityChecker {
	return &IntegrityChecker{db: db}
}

func (ic *IntegrityChecker) CheckExecutionIntegrity(ctx context.Context, execID string) (bool, string) {
	if ic.db == nil {
		return false, "DB indisponível"
	}
	var exec model.Execution
	if err := ic.db.First(&exec, "id = ?", execID).Error; err != nil {
		return false, "Execução não encontrada"
	}

	// NOVO: Busca a versão do workflow para verificar se tem nodes no Snapshot
	var wv model.WorkflowVersion
	if err := ic.db.Where("workflow_id = ? AND version = ?", exec.WorkflowID, exec.Version).First(&wv).Error; err != nil {
		return false, "Versão do workflow não encontrada"
	}

	var snapshot model.WorkflowSnapshot
	json.Unmarshal(wv.Snapshot, &snapshot)

	if len(snapshot.Nodes) == 0 {
		return false, "Workflow não tem nodes no snapshot"
	}

	if exec.Status == "SUCCESS" || exec.Status == "FAILED" || exec.Status == "CANCELLED" {
		return false, "Execução já está num estado final"
	}

	return true, "OK"
}

func (ic *IntegrityChecker) RepairOrphanedExecutions(ctx context.Context) {
	if ic.db == nil {
		return
	}
	threshold := time.Now().Add(-10 * time.Minute)

	var orphaned []model.Execution
	ic.db.Where("status = ? AND started_at < ?", "RUNNING", threshold).
		Find(&orphaned)

	for _, exec := range orphaned {
		now := time.Now()
		errMsg := "Execução interrompida - recuperação automática falhou"
		ic.db.Model(&exec).Updates(map[string]any{
			"status":       "FAILED",
			"error":        errMsg,
			"completed_at": now,
		})
		log.Printf("Integrity: execução %s marcada como falhada (órfã)", exec.ID)
	}
}
