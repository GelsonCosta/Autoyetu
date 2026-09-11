package ai_assistant

import (
	"log"
	"sort"
	"sync"
	"time"
)

// RunStats summarises a single copilot request for observability purposes.
type RunStats struct {
	WorkspaceID string
	Model       string
	Outcome     string // "ok", "fallback" (recipe), "failed"
	Attempts    int
	ToolTurns   int
	Issues      int
	Nodes       int
	Duration    time.Duration
}

// TelemetrySnapshot is the aggregated view exposed by the metrics endpoint.
type TelemetrySnapshot struct {
	Requests             int64            `json:"requests"`
	Failures             int64            `json:"failures"`
	ModelCalls           int64            `json:"modelCalls"`
	ToolTurns            int64            `json:"toolTurns"`
	RecipeFallbacks      int64            `json:"recipeFallbacks"`
	CleanOnFirstAttempt  int64            `json:"cleanOnFirstAttempt"`
	ValidationIssues     int64            `json:"validationIssues"`
	AverageLatencyMs     int64            `json:"averageLatencyMs"`
	MaxLatencyMs         int64            `json:"maxLatencyMs"`
	RequestsByOutcome    map[string]int64 `json:"requestsByOutcome"`
	ModelCallsByProvider map[string]int64 `json:"modelCallsByProvider"`
}

// Recorder accumulates in-memory copilot telemetry.
//
// It is intentionally process-local: it answers "how is the copilot behaving right now?" without
// adding a write to every request. Aggregating across instances belongs in the metrics pipeline.
type Recorder struct {
	mu sync.Mutex

	requests            int64
	failures            int64
	modelCalls          int64
	toolTurns           int64
	recipeFallbacks     int64
	cleanOnFirstAttempt int64
	validationIssues    int64
	latencySumMs        int64
	latencyMaxMs        int64

	byOutcome map[string]int64
	byModel   map[string]int64
}

// NewRecorder creates an empty recorder.
func NewRecorder() *Recorder {
	return &Recorder{
		byOutcome: make(map[string]int64),
		byModel:   make(map[string]int64),
	}
}

// Record folds one request into the aggregate and emits a structured log line.
func (r *Recorder) Record(stats RunStats) {
	if r == nil {
		return
	}

	latencyMs := stats.Duration.Milliseconds()

	r.mu.Lock()
	r.requests++
	r.modelCalls += int64(stats.Attempts)
	r.toolTurns += int64(stats.ToolTurns)
	r.validationIssues += int64(stats.Issues)
	r.latencySumMs += latencyMs
	if latencyMs > r.latencyMaxMs {
		r.latencyMaxMs = latencyMs
	}
	if stats.Outcome == "failed" {
		r.failures++
	}
	if stats.Outcome == "fallback" {
		r.recipeFallbacks++
	}
	if stats.Outcome != "failed" && stats.Attempts == 1 {
		r.cleanOnFirstAttempt++
	}
	r.byOutcome[stats.Outcome]++
	if stats.Model != "" {
		r.byModel[stats.Model]++
	}
	r.mu.Unlock()

	log.Printf(
		"[AI Copilot] outcome=%s model=%s attempts=%d toolTurns=%d issues=%d nodes=%d latencyMs=%d workspace=%s",
		stats.Outcome, stats.Model, stats.Attempts, stats.ToolTurns, stats.Issues, stats.Nodes, latencyMs, stats.WorkspaceID)
}

// Snapshot returns a consistent copy of the current counters.
func (r *Recorder) Snapshot() TelemetrySnapshot {
	if r == nil {
		return TelemetrySnapshot{}
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	snapshot := TelemetrySnapshot{
		Requests:             r.requests,
		Failures:             r.failures,
		ModelCalls:           r.modelCalls,
		ToolTurns:            r.toolTurns,
		RecipeFallbacks:      r.recipeFallbacks,
		CleanOnFirstAttempt:  r.cleanOnFirstAttempt,
		ValidationIssues:     r.validationIssues,
		MaxLatencyMs:         r.latencyMaxMs,
		RequestsByOutcome:    copyCounters(r.byOutcome),
		ModelCallsByProvider: copyCounters(r.byModel),
	}
	if r.requests > 0 {
		snapshot.AverageLatencyMs = r.latencySumMs / r.requests
	}

	return snapshot
}

// Reset clears every counter. Used by tests.
func (r *Recorder) Reset() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	r.requests, r.failures, r.modelCalls, r.toolTurns = 0, 0, 0, 0
	r.recipeFallbacks, r.cleanOnFirstAttempt, r.validationIssues = 0, 0, 0
	r.latencySumMs, r.latencyMaxMs = 0, 0
	r.byOutcome = make(map[string]int64)
	r.byModel = make(map[string]int64)
}

func copyCounters(source map[string]int64) map[string]int64 {
	keys := make([]string, 0, len(source))
	for key := range source {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	cloned := make(map[string]int64, len(source))
	for _, key := range keys {
		cloned[key] = source[key]
	}
	return cloned
}
