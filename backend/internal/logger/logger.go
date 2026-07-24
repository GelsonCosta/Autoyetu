package logger

import (
	"log/slog"
	"os"
	"time"
)

type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

func Setup(level LogLevel) {
	var logLevel slog.Level
	switch level {
	case LogLevelDebug:
		logLevel = slog.LevelDebug
	case LogLevelInfo:
		logLevel = slog.LevelInfo
	case LogLevelWarn:
		logLevel = slog.LevelWarn
	case LogLevelError:
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})

	slog.SetDefault(slog.New(handler))
}

type WorkflowLog struct {
	Timestamp   time.Time `json:"timestamp"`
	ExecutionID string    `json:"execution_id"`
	WorkflowID  string    `json:"workflow_id"`
	NodeID      string    `json:"node_id,omitempty"`
	NodeType    string    `json:"node_type,omitempty"`
	Status      string    `json:"status"`
	Message     string    `json:"message"`
	Details     any       `json:"details,omitempty"`
	Duration    string    `json:"duration,omitempty"`
}

func LogWorkflowStarted(executionID, workflowID string) {
	slog.Info("Workflow iniciado",
		"component", "orchestrator",
		"execution_id", executionID,
		"workflow_id", workflowID,
	)
}

func LogNodeStarted(executionID, nodeID, nodeType string) {
	slog.Info("Node iniciado",
		"component", "orchestrator",
		"execution_id", executionID,
		"node_id", nodeID,
		"node_type", nodeType,
	)
}

func LogNodeCompleted(executionID, nodeID string, duration time.Duration) {
	slog.Info("Node concluído",
		"component", "orchestrator",
		"execution_id", executionID,
		"node_id", nodeID,
		"duration_ms", duration.Milliseconds(),
	)
}

func LogNodeFailed(executionID, nodeID, nodeType, reason string) {
	slog.Error("Node falhou",
		"component", "orchestrator",
		"execution_id", executionID,
		"node_id", nodeID,
		"node_type", nodeType,
		"reason", reason,
	)
}

func LogRetryAttempt(executionID, nodeID string, attempt, maxRetries int) {
	slog.Warn("Retry em andamento",
		"component", "retry",
		"execution_id", executionID,
		"node_id", nodeID,
		"attempt", attempt,
		"max_retries", maxRetries,
	)
}

func LogWorkflowCompleted(executionID string, duration time.Duration) {
	slog.Info("Workflow concluído",
		"component", "orchestrator",
		"execution_id", executionID,
		"duration_ms", duration.Milliseconds(),
	)
}

func LogWorkflowFailed(executionID, reason string) {
	slog.Error("Workflow falhou",
		"component", "orchestrator",
		"execution_id", executionID,
		"reason", reason,
	)
}
