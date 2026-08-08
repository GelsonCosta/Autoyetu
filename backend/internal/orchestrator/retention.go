package orchestrator

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"
)

// RetentionService é responsável por limpar dados antigos do banco de dados
// para evitar crescimento infinito e degradação de performance.
type RetentionService struct {
	db            *gorm.DB
	interval      time.Duration
	retentionDays int
	stopped       bool
}

// NewRetentionService cria um novo agente de limpeza.
// O intervalo define com que frequência ele roda (ex: a cada 6 horas).
// retentionDays define a idade máxima dos dados (ex: 14 dias).
func NewRetentionService(db *gorm.DB) *RetentionService {
	return &RetentionService{
		db:            db,
		interval:      6 * time.Hour,
		retentionDays: 14, // Mantém logs e IOs por 14 dias
	}
}

func (r *RetentionService) Start() {
	go func() {
		// Executa uma limpeza logo na inicialização
		r.PurgeOldRecords(context.Background())

		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()

		log.Printf("Retention Service iniciado. Limpeza automática agendada para rodar a cada %v (retendo %d dias de histórico).", r.interval, r.retentionDays)

		for range ticker.C {
			if r.stopped {
				return
			}
			r.PurgeOldRecords(context.Background())
		}
	}()
}

func (r *RetentionService) Stop() {
	r.stopped = true
}

func (r *RetentionService) PurgeOldRecords(ctx context.Context) {
	if r.db == nil {
		return
	}

	threshold := time.Now().AddDate(0, 0, -r.retentionDays)
	log.Printf("Retention: Iniciando limpeza para dados anteriores a %s", threshold.Format("2006-01-02 15:04:05"))

	tables := []string{"step_results", "node_io_data", "execution_logs"}

	for _, table := range tables {
		deletedCount := int64(0)
		// Deleta em lotes de 5000 para não estourar o WAL do Postgres nem causar locks longos
		for {
			result := r.db.WithContext(ctx).
				Table(table).
				Where("created_at < ?", threshold).
				Limit(5000).
				Delete(nil)

			if result.Error != nil {
				log.Printf("Retention: Erro ao limpar %s: %v", table, result.Error)
				break
			}

			if result.RowsAffected == 0 {
				break
			}
			deletedCount += result.RowsAffected
		}
		if deletedCount > 0 {
			log.Printf("Retention: %d linhas removidas da tabela %s.", deletedCount, table)
		}
	}
}
