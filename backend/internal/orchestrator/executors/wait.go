package executors

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// WaitExecutor cuida da pausa/atraso na execução do workflow.
func WaitExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data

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

	// Acima de cinco minutos, a espera não bloqueia o Worker: a execução é
	// suspensa e o lugar no pool é libertado.
	//
	// O instante de retoma é devolvido ao motor, que o grava no estado durável.
	// Sem isso, a execução ficava em RUNNING sem nada a assinalar quando devia
	// ser retomada, e a única coisa que a voltava a pôr em marcha era o
	// varrimento de execuções paradas, de cinco em cinco minutos, que reexecuta
	// o grafo inteiro de cada vez.
	if waitDuration > 5*time.Minute && params.DB != nil && execID != "" {
		return orchestrator.WorkflowContext{
			"__activePorts":   []string{},
			"__waitSuspended": true,
			"__waitResumeAt":  time.Now().Add(waitDuration).UTC().Format(time.RFC3339),
		}, nil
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

	// RETORNO LIMPO: Apenas ativa a porta "main".
	// Não injeta chaves no contexto, preservando os dados originais do workflow.
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"main"},
	}, nil
}
