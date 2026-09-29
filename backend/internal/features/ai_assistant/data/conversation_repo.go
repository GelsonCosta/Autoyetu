package data

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/model"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ConversationRepository struct {
	db *gorm.DB
}

var _ domain.IConversationRepository = (*ConversationRepository)(nil)

func NewConversationRepository(db *gorm.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

func (r *ConversationRepository) GetOrCreateConversation(
	ctx context.Context,
	id string,
	scope domain.ConversationScope,
	workspaceID string,
	title string,
) (*domain.AIConversationDTO, error) {
	if r.db == nil {
		return &domain.AIConversationDTO{
			ID:          id,
			Scope:       scope.Kind,
			WorkflowID:  scope.WorkflowID,
			WorkspaceID: workspaceID,
			Title:       title,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}, nil
	}

	var conv model.AIConversation
	if id != "" {
		err := r.db.WithContext(ctx).
			Preload("Messages", func(db *gorm.DB) *gorm.DB {
				return db.Order("created_at asc")
			}).
			Where("id = ?", id).
			First(&conv).Error
		if err == nil {
			return mapConversationToDTO(&conv), nil
		}
	}

	// Create new conversation
	if id == "" {
		id = uuid.New().String()
	}
	if title == "" {
		title = "Nova Conversa com Copiloto"
	}

	conv = model.AIConversation{
		ID:           id,
		Scope:        scope.Kind,
		WorkflowID:   optionalID(scope.WorkflowID),
		CustomNodeID: optionalID(scope.NodeID),
		WorkspaceID:  workspaceID,
		Title:        title,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := r.db.WithContext(ctx).Create(&conv).Error; err != nil {
		return nil, fmt.Errorf("falha ao criar conversa: %w", err)
	}

	return mapConversationToDTO(&conv), nil
}

func (r *ConversationRepository) SaveMessage(ctx context.Context, msg domain.AIMessageDTO) error {
	if r.db == nil {
		return nil
	}

	if msg.ID == "" {
		msg.ID = uuid.New().String()
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}

	var planJSON datatypes.JSON
	if msg.Plan != nil {
		bytes, err := json.Marshal(msg.Plan)
		if err == nil {
			planJSON = datatypes.JSON(bytes)
		}
	}

	var canvasJSON datatypes.JSON
	if msg.Canvas != nil {
		bytes, err := json.Marshal(msg.Canvas)
		if err == nil {
			canvasJSON = datatypes.JSON(bytes)
		}
	}

	dbMsg := model.AIMessage{
		ID:             msg.ID,
		ConversationID: msg.ConversationID,
		Role:           msg.Role,
		Content:        msg.Content,
		Thinking:       msg.Thinking,
		PlanJSON:       planJSON,
		CanvasJSON:     canvasJSON,
		CreatedAt:      msg.CreatedAt,
	}

	if err := r.db.WithContext(ctx).Create(&dbMsg).Error; err != nil {
		return fmt.Errorf("falha ao salvar mensagem de chat: %w", err)
	}

	// Update conversation updated_at
	_ = r.db.WithContext(ctx).
		Model(&model.AIConversation{}).
		Where("id = ?", msg.ConversationID).
		Update("updated_at", time.Now()).Error

	return nil
}

func (r *ConversationRepository) GetConversationHistory(ctx context.Context, conversationID string) ([]domain.AIMessageDTO, error) {
	if r.db == nil || conversationID == "" {
		return []domain.AIMessageDTO{}, nil
	}

	var msgs []model.AIMessage
	if err := r.db.WithContext(ctx).
		Where("conversation_id = ?", conversationID).
		Order("created_at asc").
		Find(&msgs).Error; err != nil {
		return nil, fmt.Errorf("falha ao carregar histórico da conversa: %w", err)
	}

	dtos := make([]domain.AIMessageDTO, len(msgs))
	for i, m := range msgs {
		var plan any
		if len(m.PlanJSON) > 0 {
			_ = json.Unmarshal(m.PlanJSON, &plan)
		}
		dtos[i] = domain.AIMessageDTO{
			ID:             m.ID,
			ConversationID: m.ConversationID,
			Role:           m.Role,
			Content:        m.Content,
			Thinking:       m.Thinking,
			Plan:           plan,
			Canvas:         decodeJSON(m.CanvasJSON),
			CreatedAt:      m.CreatedAt,
		}
	}
	return dtos, nil
}

// RewindConversation deletes every message created after the target one (including same-instant
// siblings) and returns the target message, which carries the canvas snapshot to restore.
func (r *ConversationRepository) RewindConversation(
	ctx context.Context,
	conversationID string,
	messageID string,
) (*domain.AIMessageDTO, error) {
	if r.db == nil {
		return nil, fmt.Errorf("base de dados não configurada")
	}
	if conversationID == "" || messageID == "" {
		return nil, fmt.Errorf("conversa e mensagem são obrigatórias")
	}

	var target model.AIMessage
	if err := r.db.WithContext(ctx).
		Where("id = ? AND conversation_id = ?", messageID, conversationID).
		First(&target).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("mensagem não encontrada nesta conversa")
		}
		return nil, fmt.Errorf("falha ao carregar a mensagem: %w", err)
	}

	return r.rewindAfter(ctx, &target)
}

// RewindConversationByIndex is the positional variant used by editors that track the conversation
// locally: the index is the 0-based position of the message in chronological order.
func (r *ConversationRepository) RewindConversationByIndex(
	ctx context.Context,
	conversationID string,
	index int,
) (*domain.AIMessageDTO, error) {
	if r.db == nil {
		return nil, fmt.Errorf("base de dados não configurada")
	}
	if conversationID == "" {
		return nil, fmt.Errorf("conversa é obrigatória")
	}
	if index < 0 {
		return nil, fmt.Errorf("índice de mensagem inválido")
	}

	var messages []model.AIMessage
	if err := r.db.WithContext(ctx).
		Where("conversation_id = ?", conversationID).
		Order("created_at asc, id asc").
		Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("falha ao carregar a conversa: %w", err)
	}
	if index >= len(messages) {
		return nil, fmt.Errorf("a mensagem %d não existe nesta conversa", index)
	}

	target := messages[index]
	return r.rewindAfter(ctx, &target)
}

// rewindAfter deletes every message that came after the target and returns it.
func (r *ConversationRepository) rewindAfter(ctx context.Context, target *model.AIMessage) (*domain.AIMessageDTO, error) {
	if err := r.db.WithContext(ctx).
		Where("conversation_id = ?", target.ConversationID).
		Where("created_at > ? OR (created_at = ? AND id <> ?)", target.CreatedAt, target.CreatedAt, target.ID).
		Delete(&model.AIMessage{}).Error; err != nil {
		return nil, fmt.Errorf("falha ao remover as mensagens seguintes: %w", err)
	}

	var plan any
	if len(target.PlanJSON) > 0 {
		_ = json.Unmarshal(target.PlanJSON, &plan)
	}

	return &domain.AIMessageDTO{
		ID:             target.ID,
		ConversationID: target.ConversationID,
		Role:           target.Role,
		Content:        target.Content,
		Thinking:       target.Thinking,
		Plan:           plan,
		Canvas:         decodeJSON(target.CanvasJSON),
		CreatedAt:      target.CreatedAt,
	}, nil
}

// decodeJSON turns a stored JSON column into a generic value for API responses.
func decodeJSON(raw datatypes.JSON) any {
	if len(raw) == 0 {
		return nil
	}
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil
	}
	return decoded
}

func (r *ConversationRepository) ListConversations(ctx context.Context, scope domain.ConversationScope) ([]domain.AIConversationDTO, error) {
	column, value := scopeColumn(scope)
	if r.db == nil || value == "" {
		return []domain.AIConversationDTO{}, nil
	}

	var convs []model.AIConversation
	if err := r.db.WithContext(ctx).
		Where("scope = ? AND "+column+" = ?", scope.Kind, value).
		Order("updated_at desc").
		Limit(20).
		Find(&convs).Error; err != nil {
		return nil, fmt.Errorf("falha ao listar conversas: %w", err)
	}

	dtos := make([]domain.AIConversationDTO, len(convs))
	for i, c := range convs {
		dtos[i] = *mapConversationToDTO(&c)
	}
	return dtos, nil
}

func mapConversationToDTO(c *model.AIConversation) *domain.AIConversationDTO {
	dto := &domain.AIConversationDTO{
		ID:          c.ID,
		Scope:       c.Scope,
		WorkflowID:  derefID(c.WorkflowID),
		NodeID:      derefID(c.CustomNodeID),
		WorkspaceID: c.WorkspaceID,
		Title:       c.Title,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
		Messages:    make([]domain.AIMessageDTO, 0, len(c.Messages)),
	}

	for _, m := range c.Messages {
		var plan any
		if len(m.PlanJSON) > 0 {
			_ = json.Unmarshal(m.PlanJSON, &plan)
		}
		dto.Messages = append(dto.Messages, domain.AIMessageDTO{
			ID:             m.ID,
			ConversationID: m.ConversationID,
			Role:           m.Role,
			Content:        m.Content,
			Thinking:       m.Thinking,
			Plan:           plan,
			Canvas:         decodeJSON(m.CanvasJSON),
			CreatedAt:      m.CreatedAt,
		})
	}
	return dto
}

// scopeColumn is the column a scope's id lives in. Asking with the wrong one returns nothing rather
// than someone else's threads, which is the failure mode worth designing against.
func scopeColumn(scope domain.ConversationScope) (string, string) {
	if scope.Kind == model.ConversationScopeNode {
		return "custom_node_id", scope.NodeID
	}
	return "workflow_id", scope.WorkflowID
}

// optionalID stores an empty id as NULL. The columns are uuid, and an empty string is not a uuid —
// the insert would be rejected outright rather than storing something meaningless.
func optionalID(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}

func derefID(id *string) string {
	if id == nil {
		return ""
	}
	return *id
}
