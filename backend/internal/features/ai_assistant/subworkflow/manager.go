package subworkflow

import (
	"context"
	"fmt"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Manager implements domain.ISubWorkflowManager
type Manager struct {
	db *gorm.DB
}

// NewManager creates a new subworkflow manager
func NewManager(db *gorm.DB) *Manager {
	return &Manager{db: db}
}

// CreateSubWorkflow creates a child workflow in DB initiated with CALLED_BY_AGENT_TRIGGER
func (m *Manager) CreateSubWorkflow(
	ctx context.Context,
	workspaceID string,
	userID uint,
	spec domain.SubWorkflowSpec,
) (*domain.SubWorkflowResult, error) {
	if m.db == nil {
		return nil, fmt.Errorf("banco de dados não configurado para criação de sub-workflows")
	}

	wfID := uuid.New().String()
	name := spec.Name
	if name == "" {
		name = "Sub-Agente Especialista"
	}

	description := spec.Description
	if description == "" {
		description = spec.SpecialistGoal
	}

	// 1. Setup Trigger node (CALLED_BY_AGENT_TRIGGER)
	triggerNodeID := uuid.New().String()
	// Use the canonical descriptor name so the node created here can never drift from the catalog.
	triggerName := node_definition.CalledByAgentTriggerDescriptor.DisplayName
	nodes := []model.Node{
		{
			ID:          triggerNodeID,
			WorkflowID:  wfID,
			Name:        triggerName,
			Type:        "CALLED_BY_AGENT_TRIGGER",
			PositionX:   100,
			PositionY:   220,
			Data: model.JSON{
				"label":        triggerName,
				"name":         triggerName,
				"variableName": "calledByAgentTrigger1",
				"status":       "initial",
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	connections := []model.Connection{}

	// If explicit nodes were specified in spec, add them
	if len(spec.Nodes) > 0 {
		for _, n := range spec.Nodes {
			id := n.ID
			if id == "" {
				id = uuid.New().String()
			}
			nodes = append(nodes, model.Node{
				ID:         id,
				WorkflowID: wfID,
				Name:       n.Name,
				Type:       n.Type,
				PositionX:  n.Position.X,
				PositionY:  n.Position.Y,
				Data:       model.JSON(n.Data),
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			})
		}
		for _, c := range spec.Connections {
			connections = append(connections, model.Connection{
				ID:         uuid.New().String(),
				WorkflowID: wfID,
				FromNodeID: c.Source,
				ToNodeID:   c.Target,
				FromOutput: c.SourceHandle,
				ToInput:    c.TargetHandle,
			})
		}
	} else {
		// Create default Specialist AI Agent inside the sub-workflow
		agentNodeID := uuid.New().String()
		modelNodeID := uuid.New().String()

		systemMsg := spec.Description
		if systemMsg == "" {
			systemMsg = "Você é um sub-agente especialista autônomo. Resolva a solicitação com excelência técnica."
		}

		agentData := model.JSON{
			"label":         name,
			"name":          name,
			"systemMessage": systemMsg,
			"variableName":  "specialistAgent1",
			"status":        "initial",
			"maxIterations": 10,
		}

		modelData := model.JSON{
			"label": "Google Gemini 3.8 Flash",
			"name":  "Google Gemini 3.8 Flash",
			"model": "gemini-3.8-flash",
		}

		nodes = append(nodes,
			model.Node{
				ID:         agentNodeID,
				WorkflowID: wfID,
				Name:       name,
				Type:       "AI_AGENT",
				PositionX:  420,
				PositionY:  220,
				Data:       agentData,
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
			model.Node{
				ID:         modelNodeID,
				WorkflowID: wfID,
				Name:       "Gemini Chat Model",
				Type:       "GEMINI_CHAT_MODEL",
				PositionX:  370,
				PositionY:  350,
				Data:       modelData,
				CreatedAt:  time.Now(),
				UpdatedAt:  time.Now(),
			},
		)

		// Connection 1: Trigger (main) -> Agent (main)
		connections = append(connections, model.Connection{
			ID:         uuid.New().String(),
			WorkflowID: wfID,
			FromNodeID: triggerNodeID,
			ToNodeID:   agentNodeID,
			FromOutput: "main",
			ToInput:    "main",
		})

		// Connection 2: Model (model) -> Agent (model)
		connections = append(connections, model.Connection{
			ID:         uuid.New().String(),
			WorkflowID: wfID,
			FromNodeID: modelNodeID,
			ToNodeID:   agentNodeID,
			FromOutput: "model",
			ToInput:    "model",
		})
	}

	// 2. Transactionally save workflow in DB
	err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		wf := model.Workflow{
			ID:              wfID,
			Name:            name,
			WorkspaceID:     workspaceID,
			CreatedByUserID: userID,
			DraftVersion:    1,
			ActiveVersion:   1, // Set active so it can be invoked immediately by supervisor
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		if err := tx.Create(&wf).Error; err != nil {
			return err
		}

		if err := tx.Create(&nodes).Error; err != nil {
			return err
		}

		if len(connections) > 0 {
			if err := tx.Create(&connections).Error; err != nil {
				return err
			}
		}

		// Snapshot
		snapshot := model.WorkflowSnapshot{
			Nodes:       nodes,
			Connections: connections,
		}
		snapBytes, _ := json.Marshal(snapshot)
		wv := model.WorkflowVersion{
			ID:         uuid.New().String(),
			WorkflowID: wfID,
			Version:    1,
			Message:    fmt.Sprintf("Sub-Agente gerado automaticamente pela IA: %s", description),
			Snapshot:   datatypes.JSON(snapBytes),
			AuthorID:   userID,
			CreatedAt:  time.Now(),
		}
		return tx.Create(&wv).Error
	})

	if err != nil {
		return nil, fmt.Errorf("falha ao persistir sub-workflow no banco: %w", err)
	}

	return &domain.SubWorkflowResult{
		ID:          wfID,
		Name:        name,
		Description: description,
	}, nil
}
