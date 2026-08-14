package scheduler

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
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
	parser := cron.NewParser(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	return &Scheduler{
		db:       db,
		cron:     cron.New(cron.WithParser(parser)),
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

	// Agenda limpeza periódica de blobs temporários expirados a cada 1 hora
	s.cron.AddFunc("@every 1h", func() {
		s.cleanupExpiredBlobs()
	})

	s.cron.Start()
	log.Printf("Agendador iniciado com %d jobs ativos", len(scheduled))
}

func (s *Scheduler) SyncWorkflowSchedule(workflowID, cronExpr string, enabled bool) error {
	if s.db == nil {
		return gorm.ErrInvalidDB
	}

	// 1. Remove agendamento antigo em memória se existir
	if entryID, ok := s.entryMap[workflowID]; ok {
		s.cron.Remove(entryID)
		delete(s.entryMap, workflowID)
		log.Printf("Scheduler: Removido agendamento em memória antigo para workflow %s", workflowID)
	}

	if !enabled || cronExpr == "" {
		s.db.Where("workflow_id = ?", workflowID).Delete(&model.ScheduledWorkflow{})
		return nil
	}

	// 2. Atualiza ou cria na base de dados
	var sched model.ScheduledWorkflow
	err := s.db.Where("workflow_id = ?", workflowID).First(&sched).Error
	if err == nil {
		sched.CronExpr = cronExpr
		sched.Enabled = enabled
		s.db.Save(&sched)
	} else {
		sched = model.ScheduledWorkflow{
			ID:         uuid.New().String(),
			WorkflowID: workflowID,
			CronExpr:   cronExpr,
			Enabled:    enabled,
			CreatedAt:  time.Now(),
		}
		s.db.Create(&sched)
	}

	// 3. Adiciona imediatamente ao cron runner em memória
	s.addJob(sched)
	log.Printf("Scheduler: Novo agendamento '%s' ativado em memória para workflow %s", cronExpr, workflowID)
	return nil
}

func (s *Scheduler) checkWaitingExecutions() {
	if s.db == nil {
		return
	}
	var waiting []model.Execution
	now := time.Now()
	if err := s.db.Select("id", "workflow_id", "user_id", "version").Where("status = ? AND resume_at <= ?", "WAITING", now).Limit(50).Find(&waiting).Error; err != nil || len(waiting) == 0 {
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
	if err := s.SyncWorkflowSchedule(workflowID, cronExpr, true); err != nil {
		return nil, err
	}
	var sched model.ScheduledWorkflow
	s.db.Where("workflow_id = ?", workflowID).First(&sched)
	return &sched, nil
}

func (s *Scheduler) RemoveSchedule(id string) error {
	if s.db == nil {
		return gorm.ErrInvalidDB
	}
	var sched model.ScheduledWorkflow
	if err := s.db.Where("id = ? OR workflow_id = ?", id, id).First(&sched).Error; err == nil {
		if entryID, ok := s.entryMap[sched.WorkflowID]; ok {
			s.cron.Remove(entryID)
			delete(s.entryMap, sched.WorkflowID)
		}
		s.db.Delete(&sched)
	}
	return nil
}

func (s *Scheduler) addJob(sched model.ScheduledWorkflow) {
	entryID, err := s.cron.AddFunc(sched.CronExpr, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		// NOVO: Tenta adquirir um lock distribuído por 1 minuto.
		// Se outra réplica do Worker já pegou este job, esta instância ignora.
		lockKey := "schedule:" + sched.WorkflowID
		lockToken, err := redis.AcquireLock(ctx, lockKey, 1*time.Minute)
		if err != nil {
			return // Outra instância já está a disparar este workflow
		}
		defer redis.ReleaseLock(ctx, lockKey, lockToken)

		log.Printf("⏰ Scheduler: Executando workflow agendado: %s (%s)", sched.WorkflowID, sched.CronExpr)

		if s.executor != nil {
			if err := s.executor(ctx, sched.WorkflowID); err != nil {
				log.Printf("❌ Scheduler: Erro ao executar workflow agendado %s: %v", sched.WorkflowID, err)
			}
		}

		now := time.Now()
		if s.db != nil {
			s.db.Model(&model.ScheduledWorkflow{}).Where("id = ?", sched.ID).Update("last_run", now)
		}
	})

	if err != nil {
		log.Printf("⚠️ Scheduler: Falha ao adicionar expressão cron '%s' para workflow %s: %v", sched.CronExpr, sched.WorkflowID, err)
		return
	}

	s.entryMap[sched.WorkflowID] = entryID
}

func (s *Scheduler) ListSchedules() []model.ScheduledWorkflow {
	var scheduled []model.ScheduledWorkflow
	if s.db != nil {
		s.db.Find(&scheduled)
	}
	return scheduled
}

// ScheduleListResult contém os agendamentos paginados com metadados de paginação.
type ScheduleListResult struct {
	Schedules  []model.ScheduledWorkflow
	Total      int64
	Page       int
	Limit      int
	TotalPages int64
}

// ListPaginated retorna agendamentos com paginação e preload do workflow,
// filtrando por workspace (exceto admin global).
func (s *Scheduler) ListPaginated(workspaceID, role string, page, limit int) ScheduleListResult {
	if s.db == nil {
		return ScheduleListResult{Schedules: []model.ScheduledWorkflow{}, Page: page, Limit: limit}
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	isGlobalAdmin := role == "admin" && (workspaceID == "system" || workspaceID == "")

	query := s.db.Preload("Workflow")
	countQuery := s.db.Model(&model.ScheduledWorkflow{})

	if !isGlobalAdmin {
		query = query.
			Joins("JOIN workflows ON workflows.id = scheduled_workflows.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID)
		countQuery = countQuery.
			Joins("JOIN workflows ON workflows.id = scheduled_workflows.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID)
	}

	var total int64
	countQuery.Count(&total)

	var schedules []model.ScheduledWorkflow
	query.
		Order("scheduled_workflows.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&schedules)

	if schedules == nil {
		schedules = []model.ScheduledWorkflow{}
	}

	totalPages := (total + int64(limit) - 1) / int64(limit)

	return ScheduleListResult{
		Schedules:  schedules,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: int64(totalPages),
	}
}

// cleanupExpiredBlobs remove blobs temporários de execuções antigas com base na retenção configurada (padrão 24h)
func (s *Scheduler) cleanupExpiredBlobs() {
	if s.db == nil {
		return
	}

	retentionHours := 24
	if envHours := os.Getenv("AUTOYETU_BLOB_RETENTION_HOURS"); envHours != "" {
		if h, err := strconv.Atoi(envHours); err == nil && h > 0 {
			retentionHours = h
		}
	}

	cutoffTime := time.Now().Add(-time.Duration(retentionHours) * time.Hour)

	var oldExecutions []model.Execution
	err := s.db.Select("id").
		Where("created_at < ? AND status IN ?", cutoffTime, []string{"completed", "failed", "cancelled"}).
		Limit(100).
		Find(&oldExecutions).Error

	if err != nil || len(oldExecutions) == 0 {
		return
	}

	cleanedCount := 0
	ctx := context.Background()
	for _, exec := range oldExecutions {
		if err := storage.DeleteExecutionBlobs(ctx, exec.ID); err == nil {
			cleanedCount++
		}
	}

	if cleanedCount > 0 {
		log.Printf("🧹 Scheduler: Limpeza de blobs temporários concluiu %d execuções expiradas (> %dh)", cleanedCount, retentionHours)
	}
}
