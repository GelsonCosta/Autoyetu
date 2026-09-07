package executors

import (
	"context"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
)

// ChatTrigger serves as the entrypoint for conversational AI flows and chat widgets.
// It receives user messages, session IDs, and conversational state.
func ChatTrigger(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	varName := maputil.GetString(params.Data, "variableName", "chat")
	if varName == "" {
		varName = "chat"
	}

	chatData, ok := params.Context["chat"].(map[string]any)
	if !ok || chatData == nil {
		if len(params.InputItems) > 0 {
			chatData = params.InputItems[0]
		} else {
			chatData = make(map[string]any)
		}
	}

	msg := maputil.GetString(chatData, "message", "")
	if msg == "" {
		msg = maputil.GetString(chatData, "text", "")
	}
	if msg == "" {
		msg = maputil.GetString(chatData, "prompt", "Olá! Como posso ajudar você hoje?")
	}

	sessionID := maputil.GetString(chatData, "sessionId", "")
	if sessionID == "" {
		sessionID = maputil.GetString(chatData, "chatId", "default-session")
	}

	output := map[string]any{
		"message":   msg,
		"text":      msg,
		"sessionId": sessionID,
		"timestamp": time.Now().UnixMilli(),
	}

	for k, v := range chatData {
		if _, exists := output[k]; !exists {
			output[k] = v
		}
	}

	return orchestrator.WorkflowContext{
		"message":   msg,
		"text":      msg,
		"sessionId": sessionID,
		varName:     output,
	}, nil
}
