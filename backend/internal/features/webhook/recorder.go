package webhook

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/redis"
	json "github.com/goccy/go-json"
)

type CapturedWebhookEvent struct {
	ID        string            `json:"id"`
	Timestamp time.Time         `json:"timestamp"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	Query     map[string]string `json:"query"`
	Body      any               `json:"body"`
	ClientIP  string            `json:"clientIp"`
}

var (
	memBufferMu sync.RWMutex
	memBuffer   = make(map[string][]CapturedWebhookEvent)
)

func RecordWebhookEvent(ctx context.Context, workflowID, nodeID string, event CapturedWebhookEvent) error {
	key := fmt.Sprintf("webhook:recent:%s:%s", workflowID, nodeID)

	if redis.Client != nil {
		eventBytes, err := json.Marshal(event)
		if err == nil {
			pipe := redis.Client.Pipeline()
			pipe.LPush(ctx, key, eventBytes)
			pipe.LTrim(ctx, key, 0, 9)
			pipe.Expire(ctx, key, 24*time.Hour)
			_, _ = pipe.Exec(ctx)
		}
	}

	memBufferMu.Lock()
	events := memBuffer[key]
	events = append([]CapturedWebhookEvent{event}, events...)
	if len(events) > 10 {
		events = events[:10]
	}
	memBuffer[key] = events
	memBufferMu.Unlock()

	return nil
}

func GetRecentWebhookEvents(ctx context.Context, workflowID, nodeID string) ([]CapturedWebhookEvent, error) {
	key := fmt.Sprintf("webhook:recent:%s:%s", workflowID, nodeID)

	if redis.Client != nil {
		vals, err := redis.Client.LRange(ctx, key, 0, 9).Result()
		if err == nil && len(vals) > 0 {
			results := make([]CapturedWebhookEvent, 0, len(vals))
			for _, v := range vals {
				var ev CapturedWebhookEvent
				if err := json.Unmarshal([]byte(v), &ev); err == nil {
					results = append(results, ev)
				}
			}
			return results, nil
		}
	}

	memBufferMu.RLock()
	defer memBufferMu.RUnlock()
	if events, exists := memBuffer[key]; exists {
		cpy := make([]CapturedWebhookEvent, len(events))
		copy(cpy, events)
		return cpy, nil
	}

	return []CapturedWebhookEvent{}, nil
}

func ClearWebhookEvents(ctx context.Context, workflowID, nodeID string) error {
	key := fmt.Sprintf("webhook:recent:%s:%s", workflowID, nodeID)

	if redis.Client != nil {
		_ = redis.Client.Del(ctx, key).Err()
	}

	memBufferMu.Lock()
	delete(memBuffer, key)
	memBufferMu.Unlock()

	return nil
}
