package webhook

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestWebhookRecorder_CircularBuffer(t *testing.T) {
	ctx := context.Background()
	wfID := "wf-test-recorder"
	nodeID := "node-test-1"

	// Ensure clean slate
	_ = ClearWebhookEvents(ctx, wfID, nodeID)

	// Record 12 events
	for i := 1; i <= 12; i++ {
		ev := CapturedWebhookEvent{
			ID:        fmt.Sprintf("evt-%d", i),
			Timestamp: time.Now(),
			Method:    "POST",
			Body:      map[string]any{"index": i},
		}
		if err := RecordWebhookEvent(ctx, wfID, nodeID, ev); err != nil {
			t.Fatalf("failed to record event %d: %v", i, err)
		}
	}

	// Fetch events
	events, err := GetRecentWebhookEvents(ctx, wfID, nodeID)
	if err != nil {
		t.Fatalf("failed to get events: %v", err)
	}

	// Should cap at 10 events
	if len(events) != 10 {
		t.Fatalf("expected 10 events, got %d", len(events))
	}

	// Most recent should be evt-12
	if events[0].ID != "evt-12" {
		t.Errorf("expected newest event to be evt-12, got %s", events[0].ID)
	}

	// Oldest kept should be evt-3 (evt-1 and evt-2 pruned)
	if events[9].ID != "evt-3" {
		t.Errorf("expected oldest kept event to be evt-3, got %s", events[9].ID)
	}

	// Clear events
	if err := ClearWebhookEvents(ctx, wfID, nodeID); err != nil {
		t.Fatalf("failed to clear events: %v", err)
	}

	clearedEvents, err := GetRecentWebhookEvents(ctx, wfID, nodeID)
	if err != nil {
		t.Fatalf("failed to get events after clear: %v", err)
	}

	if len(clearedEvents) != 0 {
		t.Errorf("expected 0 events after clear, got %d", len(clearedEvents))
	}
}
