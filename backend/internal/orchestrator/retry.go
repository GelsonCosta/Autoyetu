package orchestrator

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/realtime"
)

type RetryConfig struct {
	MaxRetries  int
	InitialWait time.Duration
	MaxWait     time.Duration
	Backoff     float64
}

func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:  3,
		InitialWait: 1 * time.Second,
		MaxWait:     30 * time.Second,
		Backoff:     2.0,
	}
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
				waitTime = time.Duration(float64(waitTime) * r.Config.Backoff)
				if waitTime > r.Config.MaxWait {
					waitTime = r.Config.MaxWait
				}
			}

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
