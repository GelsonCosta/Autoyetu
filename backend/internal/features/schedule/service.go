package schedule

import (
	"errors"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/robfig/cron/v3"
)

type Service struct {
	scheduler *scheduler.Scheduler
}

func NewService(sched *scheduler.Scheduler) *Service {
	return &Service{scheduler: sched}
}

func (s *Service) CreateSchedule(workflowID, cronExpr string) (*model.ScheduledWorkflow, error) {
	if _, err := cron.ParseStandard(cronExpr); err != nil {
		return nil, errors.New("expressão cron inválida")
	}

	sched, err := s.scheduler.AddSchedule(workflowID, cronExpr)
	if err != nil {
		return nil, err
	}

	return sched, nil
}

func (s *Service) DeleteSchedule(id string) error {
	return s.scheduler.RemoveSchedule(id)
}

func (s *Service) ListSchedules(workspaceID, userRole string, page, limit int) scheduler.ScheduleListResult {
	return s.scheduler.ListPaginated(workspaceID, userRole, page, limit)
}
