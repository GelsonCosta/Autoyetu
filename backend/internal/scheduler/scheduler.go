package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

type Scheduler struct {
	db       *gorm.DB
	cron     *cron.Cron
	executor func(ctx context.Context, workflowID string) error
	entryMap map[string]cron.EntryID
}

func NewScheduler(db *gorm.DB, executor func(ctx context.Context, workflowID string) error) *Scheduler {
	return &Scheduler{
		db:       db,
		cron:     cron.New(),
		executor: executor,
		entryMap: make(map[string]cron.EntryID),
	}
}

func (s *Scheduler) Start() {
	if s.db == nil {
		return
	}
	var scheduled []model.ScheduledWorkflow
	s.db.Where("enabled = ?", true).Find(&scheduled)

	for _, sched := range scheduled {
		s.addJob(sched)
	}

	// Agenda verificação de execuções pausadas no Wait Node a cada 15 segundos
	s.cron.AddFunc("@every 15s", func() {
		s.checkWaitingExecutions()
	})

	s.cron.Start()
	log.Printf("Agendador iniciado com %d jobs", len(scheduled))
}

func (s *Scheduler) checkWaitingExecutions() {
	if s.db == nil {
		return
	}
	var waiting []model.Execution
	now := time.Now()
	if err := s.db.Where("status = ? AND resume_at IS NOT NULL AND resume_at <= ?", "WAITING", now).Find(&waiting).Error; err != nil || len(waiting) == 0 {
		return
	}

	for _, exec := range waiting {
		log.Printf("Scheduler: Retomando execução pausada %s (Wait Node concluído)", exec.ID)

		s.db.Model(&exec).Updates(map[string]any{
			"status":          "QUEUED",
			"resume_approved": true,
			"resume_at":       nil,
		})

		if redis.Client != nil {
			redisJob := redis.Job{
				ExecutionID: exec.ID,
				WorkflowID:  exec.WorkflowID,
				UserID:      exec.UserID,
				Version:     exec.Version,
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = redis.EnqueueJob(ctx, redisJob)
			cancel()
		}
	}
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
}

func (s *Scheduler) AddSchedule(workflowID, cronExpr string) (*model.ScheduledWorkflow, error) {
	if s.db == nil {
		return nil, gorm.ErrInvalidDB
	}
	sched := model.ScheduledWorkflow{
		ID:         uuid.New().String(),
		WorkflowID: workflowID,
		CronExpr:   cronExpr,
		Enabled:    true,
		CreatedAt:  time.Now(),
	}

	if err := s.db.Create(&sched).Error; err != nil {
		return nil, err
	}

	s.addJob(sched)
	return &sched, nil
}

func (s *Scheduler) RemoveSchedule(id string) error {
	if s.db == nil {
		return gorm.ErrInvalidDB
	}
	if entryID, ok := s.entryMap[id]; ok {
		s.cron.Remove(entryID)
		delete(s.entryMap, id)
	}
	return s.db.Where("id = ?", id).Delete(&model.ScheduledWorkflow{}).Error
}

func (s *Scheduler) addJob(sched model.ScheduledWorkflow) {
	entryID, err := s.cron.AddFunc(sched.CronExpr, func() {
		log.Printf("Executando workflow agendado: %s", sched.WorkflowID)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		if s.executor != nil {
			if err := s.executor(ctx, sched.WorkflowID); err != nil {
				log.Printf("Erro ao executar workflow agendado %s: %v", sched.WorkflowID, err)
			}
		}

		now := time.Now()
		if s.db != nil {
			s.db.Model(&sched).Updates(map[string]any{
				"last_run": now,
			})
		}
	})

	if err == nil {
		s.entryMap[sched.ID] = entryID
	}
}

func (s *Scheduler) ListSchedules() []model.ScheduledWorkflow {
	var scheduled []model.ScheduledWorkflow
	if s.db != nil {
		s.db.Find(&scheduled)
	}
	return scheduled
}
