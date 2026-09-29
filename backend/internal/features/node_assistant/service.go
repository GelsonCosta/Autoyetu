package node_assistant

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/data"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/llm"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/web"
	"github.com/gelsoncosta/autoyetu/internal/features/custom_node"
	"github.com/gelsoncosta/autoyetu/internal/model"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// maxTurns bounds the tool loop.
//
// Lower than the workflow copilot's: every iteration here can be a real execution of the node being
// written, against a real credential. Ten chances to get it right is already generous.
const maxTurns = 6

// Service writes custom node definitions.
type Service struct {
	db      *gorm.DB
	factory *llm.ClientFactory
	convs   domain.IConversationRepository
	web     *web.Client
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db:      db,
		factory: llm.NewClientFactory(db),
		convs:   data.NewConversationRepository(db),
		web:     web.FromEnv(),
	}
}

// ConversationRepository exposes the shared thread store to the handler's read endpoints.
func (s *Service) ConversationRepository() domain.IConversationRepository { return s.convs }

// CanSearch reports whether this deployment has a search backend configured, so the editor can hide
// the toggle rather than offer something that cannot work.
func (s *Service) CanSearch() bool { return s.web != nil && s.web.CanSearch() }

// Process runs one authoring turn and emits events as it goes.
//
// The draft is validated deterministically before it is shown, and a draft that does not hold
// together is sent back for repair rather than presented — the mismatch between the descriptor and
// the code is the exact failure this whole feature exists to prevent, and it is invisible to the
// user until the node quietly returns undefined.
func (s *Service) Process(
	ctx context.Context,
	userID uint,
	workspaceID string,
	req Request,
	events chan<- domain.StreamEvent,
) {
	emit := func(eventType domain.StreamEventType, payload any) bool {
		select {
		case events <- domain.StreamEvent{Type: eventType, Payload: payload}:
			return true
		case <-ctx.Done():
			return false
		}
	}

	client := s.factory.ResolveClient(ctx, workspaceID, req.Model)
	if notice, ok := client.(domain.IFallbackNotifier); ok {
		if text := notice.FallbackNotice(); text != "" {
			emit(domain.EventWarning, map[string]any{"message": text})
		}
	}

	// The thread exists and its history is loaded before this turn is stored, so the prompt is not
	// replayed back to the model as something it already said.
	convID := req.ConversationID
	if convID == "" {
		convID = uuid.New().String()
	}
	scope := domain.ConversationScope{Kind: model.ConversationScopeNode, NodeID: req.CustomNodeID}
	if s.convs != nil {
		if _, err := s.convs.GetOrCreateConversation(ctx, convID, scope, workspaceID, titleFor(req.Prompt)); err == nil {
			req.ConversationID = convID
		}
	}

	emit(domain.EventConversation, map[string]any{"conversationId": convID})

	history := s.loadHistory(ctx, convID)
	if s.convs != nil {
		// The draft as it stands is this turn's "canvas": restoring to the message puts it back.
		_ = s.convs.SaveMessage(ctx, domain.AIMessageDTO{
			ConversationID: convID,
			Role:           "user",
			Content:        req.Prompt,
			Canvas:         NodeDraftState{Descriptor: req.Descriptor, ExecutionConfig: req.ExecutionConfig},
			CreatedAt:      time.Now(),
		})
	}

	toolClient, canUseTools := client.(domain.IToolCallingClient)
	tools := NewToolset(s.db, workspaceID, userID, req.NodeType, req.RunCode, req.CredentialID)
	// Reading a page the user linked never needs asking; searching on its own does.
	tools = tools.WithWeb(s.web, req.AllowWebSearch)

	systemPrompt := BuildSystemPrompt(req.NodeType)
	messages := append([]domain.ChatMessage{}, history...)
	messages = append(messages, domain.ChatMessage{Role: domain.RoleUser, Content: BuildUserPayload(req)})

	// Without tool calling the model still gets the schema-constrained path, which is enough for a
	// single well-formed answer — it just cannot check its own work.
	var toolDefinitions []domain.ToolDefinition
	if canUseTools && toolClient.SupportsToolCalling() {
		toolDefinitions = tools.Definitions()
	}

	for turn := 0; turn < maxTurns; turn++ {
		var text string
		var calls []domain.ToolCall
		var err error

		onChunk := func(chunk string) error {
			emit(domain.EventToken, map[string]any{"content": chunk})
			return nil
		}

		if len(toolDefinitions) > 0 {
			text, calls, err = toolClient.StreamCompletionWithTools(ctx, systemPrompt, messages, toolDefinitions, onChunk)
		} else {
			text, err = client.StreamCompletion(ctx, systemPrompt, messages, onChunk,
				domain.CompletionOptions{JSONSchema: BuildDraftJSONSchema()})
		}
		if err != nil {
			emit(domain.EventError, map[string]any{"message": err.Error()})
			return
		}

		if len(calls) > 0 {
			messages = append(messages, domain.ChatMessage{
				Role:      domain.RoleAssistant,
				Content:   text,
				ToolCalls: calls,
			})
			for _, call := range calls {
				emit(domain.EventToolActivity, map[string]any{
					"tool":   call.Name,
					"status": "running",
				})
				result, execErr := tools.Execute(ctx, call)
				if execErr != nil {
					result = map[string]any{"error": execErr.Error()}
				}
				encoded, _ := json.Marshal(result)
				emit(domain.EventToolActivity, map[string]any{
					"tool":    call.Name,
					"status":  "done",
					"summary": summarise(call.Name, result),
				})
				messages = append(messages, domain.ChatMessage{
					Role:       domain.RoleTool,
					Content:    string(encoded),
					ToolCallID: call.ID,
					ToolName:   call.Name,
				})
			}
			continue
		}

		// A definition may arrive as a tool call, so the streamed text is usually the answer the user
		// reads. Providers without tool calling can only put it in the text, which is why the parse
		// fallback is here at all.
		draft := tools.TakeSubmitted()
		prose := strings.TrimSpace(text)
		if draft == nil {
			if parsed, parseErr := parseDraft(text); parseErr == nil && len(parsed.Descriptor) > 0 {
				draft = &parsed
				// The whole answer was the JSON envelope, so there is no prose to show — say what was
				// built instead of leaving the turn blank.
				prose = fallbackProse(&parsed)
			}
		}

		// No definition, and the answer was not one. That is a legitimate end to a turn — a question
		// about an API, a doubt, test data, a request to look at something. Insisting on a submission
		// here is what made every message read as "build me a node".
		if draft == nil {
			if prose == "" {
				prose = "Não tenho nada a acrescentar a isso."
			}
			s.saveAssistantTurn(ctx, convID, prose, "", nil, NodeDraftState{})
			emit(domain.EventCompleted, map[string]any{"ok": true})
			return
		}

		issues := ValidateDraft(*draft)
		if HasBlocking(issues) && turn < maxTurns-1 {
			messages = append(messages,
				domain.ChatMessage{Role: domain.RoleAssistant, Content: text},
				domain.ChatMessage{Role: domain.RoleUser, Content: BuildRepairPrompt(Messages(issues))},
			)
			continue
		}

		// The non-blocking findings still go to the user — a declared-but-unread field is worth
		// knowing about, it just is not worth another round trip.
		var warnings []string
		for _, issue := range issues {
			warnings = append(warnings, issue.Message)
		}

		if draft.Thinking != "" {
			emit(domain.EventThinking, map[string]any{"content": draft.Thinking})
		}
		if len(warnings) > 0 {
			emit(domain.EventWarning, map[string]any{"messages": warnings})
		}

		// Stored before it is emitted: a turn the user can see but cannot come back to is worse than
		// one that was never shown.
		planJSON, _ := json.Marshal(draft)
		s.saveAssistantTurn(ctx, convID, prose, draft.Thinking, json.RawMessage(planJSON),
			NodeDraftState{Descriptor: draft.Descriptor, ExecutionConfig: draft.ExecutionConfig})

		emit(domain.EventPlanReady, draft)
		emit(domain.EventCompleted, map[string]any{"ok": true})
		return
	}

	emit(domain.EventError, map[string]any{
		"message": "não consegui chegar a uma definição coerente dentro do limite de tentativas",
	})
}

// parseDraft reads the model's answer. Providers differ on whether they wrap JSON in a code fence,
// so the fence is stripped rather than treated as a failure.
func parseDraft(text string) (Draft, error) {
	cleaned := strings.TrimSpace(text)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	start := strings.Index(cleaned, "{")
	end := strings.LastIndex(cleaned, "}")
	if start >= 0 && end > start {
		cleaned = cleaned[start : end+1]
	}

	var draft Draft
	if err := json.Unmarshal([]byte(cleaned), &draft); err != nil {
		return Draft{}, err
	}
	return draft, nil
}

// summarise is the one-line trace shown beside a tool call in the chat.
func summarise(tool string, result any) string {
	switch tool {
	case toolValidate:
		if asMap, ok := result.(map[string]any); ok {
			if issues, ok := asMap["issues"].([]Issue); ok {
				if len(issues) == 0 {
					return "descriptor e código concordam"
				}
				return "problemas encontrados: " + strings.Join(Messages(issues), "; ")
			}
		}
		return "verificado"
	case toolRun:
		if run, ok := result.(custom_node.NodeRunResult); ok {
			if run.Error != "" {
				return "falhou: " + firstLine(run.Error)
			}
			return "correu"
		}
		return "executado"
	default:
		return "ok"
	}
}

func firstLine(text string) string {
	if index := strings.IndexByte(text, '\n'); index >= 0 {
		return text[:index]
	}
	return text
}

// loadHistory replays the thread so the copilot keeps the thread of the conversation instead of
// starting from nothing on every message.
func (s *Service) loadHistory(ctx context.Context, conversationID string) []domain.ChatMessage {
	if s.convs == nil || conversationID == "" {
		return nil
	}
	stored, err := s.convs.GetConversationHistory(ctx, conversationID)
	if err != nil {
		return nil
	}

	messages := make([]domain.ChatMessage, 0, len(stored))
	for _, message := range stored {
		role := domain.RoleAssistant
		if message.Role == "user" {
			role = domain.RoleUser
		}
		if strings.TrimSpace(message.Content) == "" {
			continue
		}
		messages = append(messages, domain.ChatMessage{Role: role, Content: message.Content})
	}
	return messages
}

// titleFor names a thread after what it was asked for, which is what the user will recognise in a
// list. The first line, cut short — the copilot's own summary would need a second model call.
func titleFor(prompt string) string {
	line := strings.TrimSpace(strings.SplitN(prompt, "\n", 2)[0])
	const limit = 60
	if len(line) > limit {
		line = strings.TrimSpace(line[:limit]) + "…"
	}
	if line == "" {
		line = "Nova conversa"
	}
	return line
}

// DeleteConversation removes a thread. The messages go with it through the foreign key's cascade.
func (s *Service) DeleteConversation(ctx context.Context, conversationID string) error {
	if s.db == nil || conversationID == "" {
		return nil
	}
	return s.db.WithContext(ctx).
		Where("id = ? AND scope = ?", conversationID, model.ConversationScopeNode).
		Delete(&model.AIConversation{}).Error
}

// fallbackProse is the chat message for a turn that arrived as a bare JSON envelope.
//
// Providers that cannot call tools have nowhere else to put the definition, so the whole answer is
// JSON and there is no prose to show. Saying what was built beats an empty bubble — and an empty
// one is not merely ugly: it is what a stored turn reads back as.
func fallbackProse(draft *Draft) string {
	name, _ := draft.Descriptor["displayName"].(string)
	if name == "" {
		name, _ = draft.Descriptor["type"].(string)
	}
	if name == "" {
		name = "nó"
	}

	fields, _ := draft.Descriptor["properties"].([]any)
	return fmt.Sprintf("Definição de **%s** com %d campo(s). Revê nos separadores e testa antes de publicar.",
		name, len(fields))
}

// saveAssistantTurn stores one reply. A turn with no definition is stored just the same: those are
// answers to questions, and a thread that forgets them loses the context of everything after.
func (s *Service) saveAssistantTurn(
	ctx context.Context,
	conversationID string,
	content string,
	thinking string,
	plan json.RawMessage,
	draftState NodeDraftState,
) {
	if s.convs == nil || conversationID == "" {
		return
	}
	message := domain.AIMessageDTO{
		ConversationID: conversationID,
		Role:           "assistant",
		Content:        content,
		Thinking:       thinking,
		CreatedAt:      time.Now(),
	}
	if len(plan) > 0 {
		message.Plan = plan
	}
	if draftState.Descriptor != nil {
		message.Canvas = draftState
	}
	_ = s.convs.SaveMessage(ctx, message)
}
