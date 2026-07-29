package orchestrator

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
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

    // Calcula a data limite
    threshold := time.Now().AddDate(0, 0, -r.retentionDays)
    log.Printf("Retention: Iniciando limpeza para dados anteriores a %s", threshold.Format("2006-01-02 15:04:05"))

    // 1. Limpar StepResults (Cache de Idempotência)
    // Esta tabela cresce muito rápido pois salva o input/output de cada node.
    if res := r.db.WithContext(ctx).Where("created_at < ?", threshold).Delete(&StepResult{}); res.Error != nil {
        log.Printf("Retention: Erro ao limpar StepResults: %v", res.Error)
    } else if res.RowsAffected > 0 {
        log.Printf("Retention: %d StepResults antigos removidos.", res.RowsAffected)
    }

    // 2. Limpar NodeIOData (Inputs/Outputs pesados de cada execução)
    // Contém os JSONs grandes com os dados que passaram pelos nodes.
    if res := r.db.WithContext(ctx).Where("created_at < ?", threshold).Delete(&model.NodeIOData{}); res.Error != nil {
        log.Printf("Retention: Erro ao limpar NodeIOData: %v", res.Error)
    } else if res.RowsAffected > 0 {
        log.Printf("Retention: %d NodeIOData antigos removidos.", res.RowsAffected)
    }

    // 3. Limpar ExecutionLogs (Logs detalhados de execução)
    if res := r.db.WithContext(ctx).Where("created_at < ?", threshold).Delete(&model.ExecutionLog{}); res.Error != nil {
        log.Printf("Retention: Erro ao limpar ExecutionLogs: %v", res.Error)
    } else if res.RowsAffected > 0 {
        log.Printf("Retention: %d ExecutionLogs antigos removidos.", res.RowsAffected)
    }

    // Nota: Não estamos limpando a tabela 'Executions' principal ainda.
    // É bom manter o histórico de que um workflow rodou (mesmo que limpemos os inputs/outputs pesados)
    // para que o usuário possa ver o histórico no painel. Se no futuro a tabela 'Executions' 
    // também ficar gigante, podemos adicionar uma política para deletar execuções com mais de 90 dias.
}