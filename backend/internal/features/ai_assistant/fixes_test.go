package ai_assistant

import (
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/ratelimit"
	"testing"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

func TestRateLimiterBlocksAfterTheLimit(t *testing.T) {
	limiter := ratelimit.NewLimiter(3, time.Minute)
	now := time.Now()

	for i := 0; i < 3; i++ {
		if !limiter.Allow("user-1", now) {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if limiter.Allow("user-1", now) {
		t.Fatal("the fourth request must be blocked")
	}
	if !limiter.Allow("user-2", now) {
		t.Error("the limit is per user, another user must not be affected")
	}

	// Once the window slides the budget is restored.
	if !limiter.Allow("user-1", now.Add(61*time.Second)) {
		t.Error("requests must be allowed again after the window")
	}
}

func TestRateLimiterDisabledWhenLimitIsZero(t *testing.T) {
	limiter := ratelimit.NewLimiter(0, time.Minute)
	if limiter != nil {
		t.Fatal("a zero limit must disable rate limiting")
	}
	if !limiter.Allow("any", time.Now()) {
		t.Error("a disabled limiter must allow everything")
	}
}

func TestRecorderAggregatesRuns(t *testing.T) {
	recorder := NewRecorder()

	recorder.Record(RunStats{Model: "deepseek-flash", Outcome: "ok", Attempts: 1, Duration: 100 * time.Millisecond})
	recorder.Record(RunStats{Model: "deepseek-flash", Outcome: "failed", Attempts: 3, Issues: 2, Duration: 300 * time.Millisecond})
	recorder.Record(RunStats{Model: "gemini-2.5-flash", Outcome: "fallback", Attempts: 3, ToolTurns: 2, Duration: 200 * time.Millisecond})

	snapshot := recorder.Snapshot()

	if snapshot.Requests != 3 {
		t.Errorf("expected 3 requests, got %d", snapshot.Requests)
	}
	if snapshot.Failures != 1 {
		t.Errorf("expected 1 failure, got %d", snapshot.Failures)
	}
	if snapshot.RecipeFallbacks != 1 {
		t.Errorf("expected 1 recipe fallback, got %d", snapshot.RecipeFallbacks)
	}
	if snapshot.ModelCalls != 7 {
		t.Errorf("expected 7 model calls, got %d", snapshot.ModelCalls)
	}
	if snapshot.ToolTurns != 2 {
		t.Errorf("expected 2 tool turns, got %d", snapshot.ToolTurns)
	}
	if snapshot.CleanOnFirstAttempt != 1 {
		t.Errorf("expected 1 clean first attempt, got %d", snapshot.CleanOnFirstAttempt)
	}
	if snapshot.AverageLatencyMs != 200 {
		t.Errorf("expected 200ms average, got %d", snapshot.AverageLatencyMs)
	}
	if snapshot.MaxLatencyMs != 300 {
		t.Errorf("expected 300ms max, got %d", snapshot.MaxLatencyMs)
	}
	if snapshot.ModelCallsByProvider["deepseek-flash"] != 2 {
		t.Errorf("unexpected per-model counters: %v", snapshot.ModelCallsByProvider)
	}
}

func TestCanvasSnapshotsCaptureBothSidesOfATurn(t *testing.T) {
	request := domain.AssistantChatRequest{
		CurrentNodes: []domain.CanvasNodeInput{{ID: "n1", Type: "MANUAL_TRIGGER", Name: "Início"}},
		CurrentEdges: []domain.CanvasEdgeInput{{ID: "e1", Source: "n1", Target: "n1"}},
	}

	before := canvasSnapshotFromRequest(request)
	if before == nil || len(before.Nodes) != 1 || len(before.Edges) != 1 {
		t.Fatalf("expected the pre-prompt canvas to be captured, got %+v", before)
	}

	if snapshot := canvasSnapshotFromRequest(domain.AssistantChatRequest{}); snapshot != nil {
		t.Error("an empty canvas must not produce a snapshot")
	}

	graph := &domain.GeneratedWorkflowGraph{
		Nodes: []domain.GeneratedNode{
			{ID: "n1", Type: "MANUAL_TRIGGER", Name: "Início", Data: map[string]any{"variableName": "manualTrigger1"}, Position: domain.Position{X: 10, Y: 20}},
		},
		Edges: []domain.GeneratedEdge{{ID: "e1", Source: "n1", Target: "n1", SourceHandle: "main", TargetHandle: "main"}},
	}

	after := canvasSnapshotFromGraph(graph)
	if after == nil || len(after.Nodes) != 1 {
		t.Fatalf("expected the produced canvas to be captured, got %+v", after)
	}
	if after.Nodes[0].Position.X != 10 || after.Nodes[0].Position.Y != 20 {
		t.Error("the snapshot must preserve node positions so a restore is faithful")
	}
	if after.Nodes[0].Data["variableName"] != "manualTrigger1" {
		t.Error("the snapshot must preserve node data")
	}
}

func TestRewindRequiresDatabaseAndIdentifiers(t *testing.T) {
	service := NewService(nil)

	if _, err := service.conversationRepo.RewindConversation(nil, "conv", "msg"); err == nil {
		t.Error("rewinding without a database must fail loudly")
	}
}
