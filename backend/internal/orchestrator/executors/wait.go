package executors

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/realtime"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// WaitExecutor cuida da pausa/atraso na execução do workflow.
func WaitExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	varName := getStr(data, "variableName", "wait")
	mode := getStr(data, "mode", "duration")

	var waitDuration time.Duration

	if mode == "untilDate" {
		rawTarget := getStr(data, "targetDate", "")
		if rawTarget == "" {
			return nil, fmt.Errorf("targetDate is required when mode is 'untilDate'")
		}

		renderedTarget, err := template.Render(rawTarget, params.Context)
		if err != nil {
			return nil, fmt.Errorf("failed to render targetDate template: %w", err)
		}

		targetTime, err := time.Parse(time.RFC3339, renderedTarget)
		if err != nil {
			// Tenta fallback com data curta no formato 2006-01-02
			if t, parseErr := time.Parse("2006-01-02", renderedTarget); parseErr == nil {
				targetTime = t
			} else {
				return nil, fmt.Errorf("failed to parse targetDate '%s' (expected RFC3339 ISO format): %w", renderedTarget, err)
			}
		}

		waitDuration = time.Until(targetTime)
		if waitDuration < 0 {
			log.Printf("Wait Node: Target date %s is in the past. Proceeding immediately.", targetTime.Format(time.RFC3339))
			waitDuration = 0
		}
	} else {
		// Modo duration
		amount := getFloat(data, "amount", 5)
		if amount < 0 {
			amount = 0
		}

		unit := getStr(data, "unit", "seconds")
		switch unit {
		case "seconds":
			waitDuration = time.Duration(amount) * time.Second
		case "minutes":
			waitDuration = time.Duration(amount) * time.Minute
		case "hours":
			waitDuration = time.Duration(amount) * time.Hour
		case "days":
			waitDuration = time.Duration(amount) * 24 * time.Hour
		default:
			waitDuration = time.Duration(amount) * time.Second
		}
	}

	execID := getStr(params.Context, "$executionID", "")

	// Atrasos > 5 minutos utilizam Suspensão de Estado (Stateful Suspension) para liberar o worker
	if waitDuration > 5*time.Minute && params.DB != nil && execID != "" {
		resumeAt := time.Now().Add(waitDuration)
		log.Printf("Wait Node (%s): Suspendendo execução %s no banco até %v (liberando o worker)...", params.NodeID, execID, resumeAt.Format(time.RFC3339))

		err := params.DB.Model(&model.Execution{}).Where("id = ?", execID).Updates(map[string]any{
			"status":         "WAITING",
			"paused_node_id": params.NodeID,
			"resume_at":      resumeAt,
		}).Error

		if err == nil {
			if params.SSEHub != nil {
				params.SSEHub.BroadcastToUser(params.UserID, realtime.Event{
					Type:    "node-status",
					NodeID:  params.NodeID,
					Status:  "paused",
					Message: fmt.Sprintf("Workflow pausado até %s", resumeAt.Format("02/01/2006 15:04:05")),
				})
			}

			return orchestrator.WorkflowContext{
				"__activePorts":   []string{}, // Pausa a propagação nos workers ativas
				"__waitSuspended": true,
				"waited_seconds":  waitDuration.Seconds(),
				"resume_at":       resumeAt.Format(time.RFC3339),
			}, nil
		}
		log.Printf("Wait Node: Erro ao suspender no banco: %v. Fazendo fallback para inline timer.", err)
	}

	if waitDuration > 0 {
		log.Printf("Wait Node (%s): Pausando execução inline por %v...", params.NodeID, waitDuration)

		timer := time.NewTimer(waitDuration)
		defer timer.Stop()

		select {
		case <-timer.C:
			log.Printf("Wait Node (%s): Pausa concluída.", params.NodeID)
		case <-ctx.Done():
			return nil, fmt.Errorf("wait execution cancelled or context expired: %w", ctx.Err())
		}
	}

	completedAt := time.Now().Format(time.RFC3339)
	waitedSecs := waitDuration.Seconds()

	return orchestrator.WorkflowContext{
		"__activePorts":  []string{"main"},
		"waited_seconds": waitedSecs,
		"completed_at":   completedAt,
		varName: map[string]any{
			"waited_seconds": waitedSecs,
			"completed_at":   completedAt,
		},
	}, nil
}
