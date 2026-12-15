package orchestrator

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/realtime"
)

type RetryConfig struct {
	MaxRetries  int
	InitialWait time.Duration
	MaxWait     time.Duration
	Backoff     float64

	// Jitter é a fracção do intervalo que pode ser desviada, para cima ou para
	// baixo. Zero desliga o desvio e reproduz o comportamento anterior.
	//
	// Existe porque, sem ele, execuções que falham contra o mesmo serviço no
	// mesmo instante repetem todas no mesmo instante. O intervalo deixa de
	// distribuir a carga no tempo e passa a concentrá-la em picos regulares, o
	// que agrava a indisponibilidade do serviço que se está a tentar alcançar.
	Jitter float64
}

// DefaultRetryJitter é o desvio aplicado quando o nó não pede outro. Um quinto
// é suficiente para desfazer a sincronia sem alterar materialmente o intervalo
// médio.
const DefaultRetryJitter = 0.2

func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:  3,
		InitialWait: 1 * time.Second,
		MaxWait:     30 * time.Second,
		Backoff:     2.0,
		Jitter:      DefaultRetryJitter,
	}
}

// applyJitter desloca um intervalo numa fracção aleatória, simétrica, para que
// o valor médio se mantenha e apenas a dispersão aumente.
func applyJitter(d time.Duration, fraction float64) time.Duration {
	if d <= 0 || fraction <= 0 {
		return d
	}
	if fraction > 1 {
		fraction = 1
	}
	shifted := float64(d) * (1 + (rand.Float64()*2-1)*fraction)
	if shifted < 0 {
		return 0
	}
	return time.Duration(shifted)
}

type RetryableExecutor struct {
	Executor Executor
	Config   RetryConfig
}

func (r *RetryableExecutor) Execute(ctx context.Context, params ExecutorParams) (WorkflowContext, error) {
	var lastErr error

	for attempt := 0; attempt <= r.Config.MaxRetries; attempt++ {
		if attempt > 0 {
			waitTime := r.Config.InitialWait
			for i := 1; i < attempt; i++ {
				waitTime = min(time.Duration(float64(waitTime)*r.Config.Backoff), r.Config.MaxWait)
			}
			// O desvio aplica-se depois do limite, para que o teto continue a ser
			// respeitado em média e não seja excedido em cada tentativa.
			waitTime = applyJitter(waitTime, r.Config.Jitter)

			log.Printf("Retry %d/%d para node %s, esperando %v", attempt, r.Config.MaxRetries, params.NodeID, waitTime)

			if params.SSEHub != nil {
				params.SSEHub.BroadcastToUser(params.UserID, realtime.Event{
					Type:        "node-retry",
					ExecutionID: params.Meta.ExecutionID,
					NodeID:      params.NodeID,
					Step:        fmt.Sprintf("retry_%d", attempt),
					Retry:       attempt,
					Message:     fmt.Sprintf("Tentativa %d de %d", attempt, r.Config.MaxRetries),
				})
			}

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(waitTime):
			}
		}

		result, err := r.Executor(ctx, params)
		if err == nil {
			return result, nil
		}

		lastErr = err
		log.Printf("Node %s falhou (tentativa %d/%d): %v", params.NodeID, attempt+1, r.Config.MaxRetries+1, err)
	}

	return nil, fmt.Errorf("falha após %d tentativas: %w", r.Config.MaxRetries+1, lastErr)
}
