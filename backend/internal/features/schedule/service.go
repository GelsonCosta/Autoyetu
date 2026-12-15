package schedule

import (
	"errors"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// ErrNotFound é devolvido quando o workflow ou o agendamento não existe no
// workspace de quem pede. Não distingue "não existe" de "é de outro workspace",
// para não revelar a existência de recursos alheios.
var ErrNotFound = errors.New("não encontrado")

type Service struct {
	scheduler *scheduler.Scheduler
	db        *gorm.DB
}

func NewService(sched *scheduler.Scheduler, db *gorm.DB) *Service {
	return &Service{scheduler: sched, db: db}
}

func (s *Service) workflowInWorkspace(workflowID, workspaceID string) bool {
	var n int64
	s.db.Model(&model.Workflow{}).Where("id = ? AND workspace_id = ?", workflowID, workspaceID).Count(&n)
	return n > 0
}

func (s *Service) CreateSchedule(workflowID, workspaceID, cronExpr string) (*model.ScheduledWorkflow, error) {
	if !s.workflowInWorkspace(workflowID, workspaceID) {
		return nil, ErrNotFound
	}
	if _, err := cron.ParseStandard(cronExpr); err != nil {
		return nil, errors.New("expressão cron inválida")
	}

	sched, err := s.scheduler.AddSchedule(workflowID, cronExpr)
	if err != nil {
		return nil, err
	}

	return sched, nil
}

// DeleteSchedule aceita o identificador do agendamento ou o do workflow, como
// Scheduler.RemoveSchedule, mas só dentro do workspace de quem pede.
func (s *Service) DeleteSchedule(id, workspaceID string) error {
	var sched model.ScheduledWorkflow
	err := s.db.Joins("JOIN workflows ON workflows.id = scheduled_workflows.workflow_id").
		Where("(scheduled_workflows.id = ? OR scheduled_workflows.workflow_id = ?) AND workflows.workspace_id = ?", id, id, workspaceID).
		First(&sched).Error
	if err != nil {
		return ErrNotFound
	}
	return s.scheduler.RemoveSchedule(sched.ID)
}

func (s *Service) ListSchedules(workspaceID, userRole string, page, limit int) scheduler.ScheduleListResult {
	return s.scheduler.ListPaginated(workspaceID, userRole, page, limit)
}
