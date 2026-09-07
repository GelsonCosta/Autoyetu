package orchestrator

import (
	"encoding/json"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AsyncLogger struct {
	db        *gorm.DB
	logQueue  chan *model.ExecutionLog
	ioQueue   chan *model.NodeIOData
	stepQueue chan *StepResult
	batchSize int
	quit      chan struct{}
	stopOnce  sync.Once
}

func NewAsyncLogger(db *gorm.DB) *AsyncLogger {
	return &AsyncLogger{
		db:        db,
		logQueue:  make(chan *model.ExecutionLog, 10000), // Aumentado buffer
		ioQueue:   make(chan *model.NodeIOData, 10000),   // Aumentado buffer
		stepQueue: make(chan *StepResult, 10000),         // Aumentado buffer
		batchSize: 200,
		quit:      make(chan struct{}),
	}
}

func (al *AsyncLogger) Start() {
	go al.processLogs()
	go al.processNodeIOs()
	go al.processStepResults()
	log.Println("AsyncLogger iniciado: Processando logs, IOs e StepResults em lote")
}

func (al *AsyncLogger) Stop() {
	al.stopOnce.Do(func() {
		close(al.quit)
		al.flushLogs()
		al.flushNodeIOs()
		al.flushStepResults()
		log.Println("AsyncLogger parado graciosamente")
	})
}

// --- Métodos para Logs ---

func (al *AsyncLogger) EnqueueLog(logEntry *model.ExecutionLog) {
	select {
	case al.logQueue <- logEntry:
	default:
		// CORREÇÃO: Se a fila encher, descarta em background para não bloquear o motor
		go func(l *model.ExecutionLog) {
			if al.db != nil {
				al.db.Create(l)
			}
		}(logEntry)
	}
}

func (al *AsyncLogger) processLogs() {
	batch := make([]*model.ExecutionLog, 0, al.batchSize)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case logEntry := <-al.logQueue:
			batch = append(batch, logEntry)
			if len(batch) >= al.batchSize {
				al.insertLogBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				al.insertLogBatch(batch)
				batch = batch[:0]
			}
		case <-al.quit:
			if len(batch) > 0 {
				al.insertLogBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) flushLogs() {
	batch := make([]*model.ExecutionLog, 0, al.batchSize)
	for {
		select {
		case logEntry := <-al.logQueue:
			batch = append(batch, logEntry)
			if len(batch) >= al.batchSize {
				al.insertLogBatch(batch)
				batch = batch[:0]
			}
		default:
			if len(batch) > 0 {
				al.insertLogBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) insertLogBatch(batch []*model.ExecutionLog) {
	if len(batch) == 0 || al.db == nil {
		return
	}
	for _, l := range batch {
		if l != nil {
			l.Message = strings.ReplaceAll(strings.ReplaceAll(l.Message, "\x00", ""), "\\u0000", "")
			l.ErrorMessage = strings.ReplaceAll(strings.ReplaceAll(l.ErrorMessage, "\x00", ""), "\\u0000", "")
			if l.Details != nil {
				if _, err := json.Marshal(l.Details); err != nil {
					l.Details = model.JSON{
						"warning": "detalhes do log omitidos devido a referência cíclica ou erro de serialização",
						"error":   err.Error(),
					}
				}
			}
		}
	}
	if err := al.db.CreateInBatches(batch, len(batch)).Error; err != nil {
		log.Printf("Erro ao inserir lote de logs: %v", err)
	}
}

// --- Métodos para NodeIO ---

func (al *AsyncLogger) EnqueueNodeIO(ioData *model.NodeIOData) {
	select {
	case al.ioQueue <- ioData:
	default:
		go func(d *model.NodeIOData) {
			if al.db != nil {
				al.db.Create(d)
			}
		}(ioData)
	}
}

func (al *AsyncLogger) processNodeIOs() {
	batch := make([]*model.NodeIOData, 0, al.batchSize)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case ioData := <-al.ioQueue:
			batch = append(batch, ioData)
			if len(batch) >= al.batchSize {
				al.insertIOBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				al.insertIOBatch(batch)
				batch = batch[:0]
			}
		case <-al.quit:
			if len(batch) > 0 {
				al.insertIOBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) flushNodeIOs() {
	batch := make([]*model.NodeIOData, 0, al.batchSize)
	for {
		select {
		case ioData := <-al.ioQueue:
			batch = append(batch, ioData)
			if len(batch) >= al.batchSize {
				al.insertIOBatch(batch)
				batch = batch[:0]
			}
		default:
			if len(batch) > 0 {
				al.insertIOBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) insertIOBatch(batch []*model.NodeIOData) {
	if len(batch) == 0 || al.db == nil {
		return
	}
	if err := al.db.CreateInBatches(batch, len(batch)).Error; err != nil {
		log.Printf("Erro ao inserir lote de NodeIO: %v", err)
	}
}

// --- Métodos para StepResults ---

func (al *AsyncLogger) EnqueueStepResult(result *StepResult) {
	select {
	case al.stepQueue <- result:
	default:
		go func(r *StepResult) {
			if al.db != nil {
				al.db.Clauses(clause.OnConflict{DoNothing: true}).Create(r)
			}
		}(result)
	}
}

func (al *AsyncLogger) processStepResults() {
	batch := make([]*StepResult, 0, al.batchSize)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case result := <-al.stepQueue:
			batch = append(batch, result)
			if len(batch) >= al.batchSize {
				al.insertStepBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				al.insertStepBatch(batch)
				batch = batch[:0]
			}
		case <-al.quit:
			if len(batch) > 0 {
				al.insertStepBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) flushStepResults() {
	batch := make([]*StepResult, 0, al.batchSize)
	for {
		select {
		case result := <-al.stepQueue:
			batch = append(batch, result)
			if len(batch) >= al.batchSize {
				al.insertStepBatch(batch)
				batch = batch[:0]
			}
		default:
			if len(batch) > 0 {
				al.insertStepBatch(batch)
			}
			return
		}
	}
}

func (al *AsyncLogger) insertStepBatch(batch []*StepResult) {
	if len(batch) == 0 || al.db == nil {
		return
	}
	if err := al.db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}).CreateInBatches(batch, len(batch)).Error; err != nil {
		log.Printf("Erro ao inserir lote de StepResults: %v", err)
	}
}
