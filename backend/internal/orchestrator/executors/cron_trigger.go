package executors

import (
	"context"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// CronTrigger executa o disparo baseado em tempo/cron.
func CronTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	varName := getStr(data, "variableName", "schedule")
	now := time.Now().Format(time.RFC3339)

	return orchestrator.WorkflowContext{
		"__activePorts":  []string{"main"},
		"timestamp":      now,
		"execution_type": "scheduled",
		varName: map[string]any{
			"timestamp":      now,
			"execution_type": "scheduled",
		},
	}, nil
}
