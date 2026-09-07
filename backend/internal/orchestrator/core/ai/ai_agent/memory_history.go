package ai_agent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// resolveSessionID resolves the unique session key using the agent runtime context
func resolveSessionID(memoryDef map[string]any, params orchestrator.ExecutorParams) string {
	rawSession := maputil.GetString(memoryDef, "rawSessionId", "")
	var sessionID string

	// 1. Tenta renderizar o template rawSessionId no contexto atual do AI_AGENT (que já contém os dados do trigger, como chat_id ou from)
	if rawSession != "" {
		if rendered, err := template.Render(rawSession, params.Context); err == nil {
			rendered = strings.TrimSpace(rendered)
			if rendered != "" && rendered != "default_session" {
				sessionID = rendered
			}
		}
	}

	// 2. Se não renderizou, verifica o sessionId já salvo no memoryDef
	if sessionID == "" {
		existing := strings.TrimSpace(maputil.GetString(memoryDef, "sessionId", ""))
		if existing != "" && existing != "default_session" {
			sessionID = existing
		}
	}

	// 3. Fallbacks diretos no params.Context
	if sessionID == "" {
		for _, key := range []string{"chat_id", "chatId", "from", "phone", "sender", "sessionId", "session_id", "userId", "user_id"} {
			if v, ok := params.Context[key]; ok && v != nil {
				if s := strings.TrimSpace(fmt.Sprintf("%v", v)); s != "" && s != "0" && s != "default_session" {
					sessionID = s
					break
				}
			}
		}
	}

	// 4. Fallback nos itens de entrada (InputItems)
	if sessionID == "" && len(params.InputItems) > 0 && params.InputItems[0] != nil {
		first := params.InputItems[0]
		for _, key := range []string{"chat_id", "chatId", "from", "phone", "sender", "sessionId", "session_id"} {
			if v, ok := first[key]; ok && v != nil {
				if s := strings.TrimSpace(fmt.Sprintf("%v", v)); s != "" && s != "0" && s != "default_session" {
					sessionID = s
					break
				}
			}
		}
	}

	// 5. Se ainda assim for genérico, isola por WorkflowID para que dois workflows não misturem conversas
	if sessionID == "" || sessionID == "default_session" {
		if params.WorkflowID != "" {
			sessionID = "default_session:" + params.WorkflowID
		} else {
			sessionID = "default_session"
		}
	}

	return sessionID
}

// loadChatHistory loads existing message history from Redis or PostgreSQL
func loadChatHistory(ctx context.Context, memoryDef map[string]any, params orchestrator.ExecutorParams) []ChatTurn {
	var history []ChatTurn
	sessionID := resolveSessionID(memoryDef, params)
	if sessionID == "" {
		return history
	}

	limit := maputil.GetInt(memoryDef, "contextWindowLength", 10)
	if limit <= 0 {
		limit = 10
	}

	mType := maputil.GetString(memoryDef, "type", "")

	// Redis Strategy
	if mType == "redis" && redis.Client != nil {
		key := "chat:session:" + sessionID
		vals, err := redis.Client.LRange(ctx, key, -int64(limit*2), -1).Result()
		if err == nil {
			for _, v := range vals {
				var turn ChatTurn
				if err := json.Unmarshal([]byte(v), &turn); err == nil {
					history = append(history, turn)
				}
			}
			return history
		}
	}

	// PostgreSQL Strategy
	if params.DB != nil {
		var dbMsgs []model.ChatMessage
		query := params.DB.Where("session_id = ?", sessionID)
		if strings.HasPrefix(sessionID, "default_session") && params.WorkflowID != "" {
			query = query.Where("workflow_id = ?", params.WorkflowID)
		}
		err := query.Order("created_at desc").
			Limit(limit * 2).
			Find(&dbMsgs).Error
		if err == nil {
			for i := len(dbMsgs) - 1; i >= 0; i-- {
				history = append(history, ChatTurn{
					Role:    dbMsgs[i].Role,
					Content: dbMsgs[i].Content,
				})
			}
		}
	}

	return history
}

// saveChatTurn persists the latest user/assistant turn into Redis or PostgreSQL
func saveChatTurn(ctx context.Context, memoryDef map[string]any, userPrompt, finalAnswer string, params orchestrator.ExecutorParams) {
	sessionID := resolveSessionID(memoryDef, params)
	if sessionID == "" {
		return
	}

	mType := maputil.GetString(memoryDef, "type", "")
	ttlSec := maputil.GetInt(memoryDef, "sessionTtl", 86400)
	if ttlSec <= 0 {
		ttlSec = 86400
	}

	// Save to Redis
	if mType == "redis" && redis.Client != nil {
		key := "chat:session:" + sessionID
		uTurn, _ := json.Marshal(ChatTurn{Role: "user", Content: userPrompt})
		aTurn, _ := json.Marshal(ChatTurn{Role: "assistant", Content: finalAnswer})

		pipe := redis.Client.Pipeline()
		pipe.RPush(ctx, key, string(uTurn), string(aTurn))
		pipe.Expire(ctx, key, time.Duration(ttlSec)*time.Second)
		_, _ = pipe.Exec(ctx)
		return
	}

	// Save to PostgreSQL com ordenação cronológica estrita
	if params.DB != nil {
		now := time.Now()
		userMsg := model.ChatMessage{
			ID:         uuid.New().String(),
			SessionID:  sessionID,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Role:       "user",
			Content:    userPrompt,
			CreatedAt:  now,
		}
		asstMsg := model.ChatMessage{
			ID:         uuid.New().String(),
			SessionID:  sessionID,
			UserID:     params.UserID,
			WorkflowID: params.WorkflowID,
			Role:       "assistant",
			Content:    finalAnswer,
			CreatedAt:  now.Add(2 * time.Millisecond),
		}
		_ = params.DB.Create(&[]model.ChatMessage{userMsg, asstMsg}).Error
	}
}

