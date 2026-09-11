package data

import (
	"context"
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
	workflowID string,
	workspaceID string,
	title string,
) (*domain.AIConversationDTO, error) {
	if r.db == nil {
		return &domain.AIConversationDTO{
			ID:          id,
			WorkflowID:  workflowID,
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
		ID:          id,
		WorkflowID:  workflowID,
		WorkspaceID: workspaceID,
		Title:       title,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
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

	dbMsg := model.AIMessage{
		ID:             msg.ID,
		ConversationID: msg.ConversationID,
		Role:           msg.Role,
		Content:        msg.Content,
		Thinking:       msg.Thinking,
		PlanJSON:       planJSON,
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
			CreatedAt:      m.CreatedAt,
		}
	}
	return dtos, nil
}

func (r *ConversationRepository) ListConversations(ctx context.Context, workflowID string) ([]domain.AIConversationDTO, error) {
	if r.db == nil || workflowID == "" {
		return []domain.AIConversationDTO{}, nil
	}

	var convs []model.AIConversation
	if err := r.db.WithContext(ctx).
		Where("workflow_id = ?", workflowID).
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
		WorkflowID:  c.WorkflowID,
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
			CreatedAt:      m.CreatedAt,
		})
	}
	return dto
}
