package ai_agent

import (
	"context"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
)

// loadChatHistory loads existing message history from Redis or PostgreSQL
func loadChatHistory(ctx context.Context, memoryDef map[string]any, params orchestrator.ExecutorParams) []ChatTurn {
	var history []ChatTurn
	sessionID := maputil.GetString(memoryDef, "sessionId", "")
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
		err := params.DB.Where("session_id = ?", sessionID).
			Order("created_at desc").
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
	sessionID := maputil.GetString(memoryDef, "sessionId", "")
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
