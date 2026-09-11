package ai_assistant

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/catalog"
	aiContext "github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/context"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/data"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/layout"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/llm"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/subworkflow"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/validator"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Service coordinates all specialized components (SRP)
type Service struct {
	catalogProvider    domain.ICatalogProvider
	clientFactory      *llm.ClientFactory
	contextEnricher    domain.IContextEnricher
	credentialResolver domain.ICredentialResolver
	conversationRepo   domain.IConversationRepository
	subWfManager       domain.ISubWorkflowManager
	validator          domain.IGraphValidator
	layoutEngine       domain.ILayoutEngine
}

var _ domain.IAssistantService = (*Service)(nil)

// NewService creates a new configured Service
func NewService(db *gorm.DB) *Service {
	catProvider := catalog.NewCatalogProvider()
	return &Service{
		catalogProvider:    catProvider,
		clientFactory:      llm.NewClientFactory(db),
		contextEnricher:    aiContext.NewContextEnricher(db, catProvider),
		credentialResolver: aiContext.NewCredentialResolver(db),
		conversationRepo:   data.NewConversationRepository(db),
		subWfManager:       subworkflow.NewManager(db),
		validator:          validator.NewGraphValidator(),
		layoutEngine:       layout.NewLayoutEngine(),
	}
}

// ProcessChatStream handles prompt processing and streaming of progressive graph construction
func (s *Service) ProcessChatStream(
	ctx context.Context,
	userID uint,
	req domain.AssistantChatRequest,
	eventChan chan<- domain.StreamEvent,
) error {
	defer close(eventChan)

	// Ensure or create conversation session for persistence
	convID := req.ConversationID
	if convID == "" && req.WorkflowID != "" {
		convID = uuid.New().String()
		req.ConversationID = convID
	}

	if convID != "" {
		_, _ = s.conversationRepo.GetOrCreateConversation(ctx, convID, req.WorkflowID, req.WorkspaceID, req.Prompt)
		_ = s.conversationRepo.SaveMessage(ctx, domain.AIMessageDTO{
			ConversationID: convID,
			Role:           "user",
			Content:        req.Prompt,
			CreatedAt:      time.Now(),
		})
	}

	// Step 1: Thinking notification
	eventChan <- domain.StreamEvent{
		Type: domain.EventThinking,
		Payload: map[string]any{
			"stage":   "analyzing_catalog",
			"message": "A analisar contexto do workspace, credenciais e catálogo de nós...",
		},
	}

	// Step 2: Enrich context with credentials and properties
	enriched, err := s.contextEnricher.BuildEnrichedContext(ctx, req)
	if err != nil {
		enriched = &domain.EnrichedContext{
			CatalogSummary:     "Catálogo Autoyetu padrão carregado.",
			CredentialsSummary: "Nenhuma credencial disponível.",
		}
	}

	// Step 3: Build prompts & resolve LLM
	systemPrompt := llm.BuildSystemPrompt(enriched)
	userPrompt := llm.BuildUserPromptPayload(req)

	messages := make([]domain.ChatMessage, 0, len(req.History)+1)
	for _, h := range req.History {
		messages = append(messages, h)
	}
	messages = append(messages, domain.ChatMessage{
		Role:    domain.RoleUser,
		Content: userPrompt,
	})

	llmClient := s.clientFactory.ResolveClient(ctx, req.WorkspaceID, req.Model)
	if llmClient == nil {
		err := fmt.Errorf("nenhum provedor de IA disponível. Configure uma chave DEEPSEEK_API_KEY, GEMINI_API_KEY ou vincule uma credencial")
		eventChan <- domain.StreamEvent{
			Type:    domain.EventError,
			Payload: err.Error(),
		}
		return err
	}

	eventChan <- domain.StreamEvent{
		Type: domain.EventThinking,
		Payload: map[string]any{
			"stage":   "generating_plan",
			"message": "A arquitetar o workflow e raciocinar sobre os nós necessários...",
		},
	}

	// Stream LLM tokens and capture real-time chunks
	var accumulatedText strings.Builder
	var thinkingAccumulated strings.Builder
	inThinkingBlock := false

	onChunkCallback := func(chunk string) error {
		accumulatedText.WriteString(chunk)

		// Check if we are streaming inside the thinking field
		fullStr := accumulatedText.String()
		if !inThinkingBlock {
			if strings.Contains(fullStr, "\"thinking\": \"") || strings.Contains(fullStr, "\"thinking\":\"") {
				inThinkingBlock = true
			}
		}

		if inThinkingBlock {
			thinkingAccumulated.WriteString(chunk)
			// Emit thinking chunk
			eventChan <- domain.StreamEvent{
				Type:    domain.EventThinkingChunk,
				Payload: chunk,
			}
		} else {
			// Emit standard token
			eventChan <- domain.StreamEvent{
				Type:    domain.EventToken,
				Payload: chunk,
			}
		}
		return nil
	}

	rawOutput, err := llmClient.StreamCompletion(ctx, systemPrompt, messages, onChunkCallback)
	if err != nil {
		eventChan <- domain.StreamEvent{
			Type:    domain.EventError,
			Payload: fmt.Sprintf("Falha na geração com o modelo de IA: %v", err),
		}
		return err
	}

	// Step 4: Parse LLM JSON
	cleanedJSON := cleanJSONResponse(rawOutput)

	type RawPlan struct {
		Thinking         string                   `json:"thinking"`
		Explanation      string                   `json:"explanation"`
		ArchitectureType domain.ArchitectureType  `json:"architectureType"`
		SubWorkflows     []domain.SubWorkflowSpec `json:"subWorkflows"`
		Nodes            []struct {
			ID               string         `json:"id"`
			Type             string         `json:"type"`
			Name             string         `json:"name"`
			Data             map[string]any `json:"data"`
			SubWorkflowIndex *int           `json:"subWorkflowIndex,omitempty"`
		} `json:"nodes"`
		Edges []domain.GeneratedEdge `json:"edges"`
	}

	var rawPlan RawPlan
	if err := json.Unmarshal([]byte(cleanedJSON), &rawPlan); err != nil {
		eventChan <- domain.StreamEvent{
			Type:    domain.EventError,
			Payload: fmt.Sprintf("Não foi possível interpretar o plano gerado em JSON: %v. Resposta bruta: %s", err, rawOutput),
		}
		return err
	}

	if rawPlan.Thinking != "" {
		eventChan <- domain.StreamEvent{
			Type: domain.EventThinking,
			Payload: map[string]any{
				"stage":   "thought_complete",
				"message": rawPlan.Thinking,
			},
		}
	}

	// Step 5: Multi-Agent Sub-Workflow Creation
	createdSubWorkflows := make([]domain.SubWorkflowResult, 0)
	subWfMap := make(map[int]string) // index -> created workflowID

	if len(rawPlan.SubWorkflows) > 0 {
		eventChan <- domain.StreamEvent{
			Type: domain.EventThinking,
			Payload: map[string]any{
				"stage":   "creating_subworkflows",
				"message": "A criar sub-workflows isolados para os especialistas...",
			},
		}

		for idx, spec := range rawPlan.SubWorkflows {
			res, err := s.subWfManager.CreateSubWorkflow(ctx, req.WorkspaceID, userID, spec)
			if err == nil && res != nil {
				createdSubWorkflows = append(createdSubWorkflows, *res)
				subWfMap[idx] = res.ID

				eventChan <- domain.StreamEvent{
					Type:    domain.EventSubWorkflowCreated,
					Payload: *res,
				}
			}
		}
	}

	// Step 6: Convert nodes and bind subworkflow IDs
	plannedNodes := make([]domain.GeneratedNode, 0, len(rawPlan.Nodes))
	for _, n := range rawPlan.Nodes {
		nodeData := n.Data
		if nodeData == nil {
			nodeData = make(map[string]any)
		}

		wfID := ""
		if n.SubWorkflowIndex != nil {
			if id, ok := subWfMap[*n.SubWorkflowIndex]; ok {
				wfID = id
				nodeData["workflowId"] = id
				nodeData["mode"] = "subworkflow"
			}
		}

		plannedNodes = append(plannedNodes, domain.GeneratedNode{
			ID:         n.ID,
			Type:       n.Type,
			Name:       n.Name,
			Data:       nodeData,
			WorkflowID: wfID,
			IsSubAgent: n.Type == "AI_TOOL_AGENT",
		})
	}

	graph := domain.GeneratedWorkflowGraph{
		Thinking:         rawPlan.Thinking,
		Explanation:      rawPlan.Explanation,
		ArchitectureType: rawPlan.ArchitectureType,
		SubWorkflows:     createdSubWorkflows,
		Nodes:            plannedNodes,
		Edges:            rawPlan.Edges,
		Warnings:         make([]string, 0),
	}

	if graph.ArchitectureType == "" {
		if len(createdSubWorkflows) > 0 {
			graph.ArchitectureType = domain.ArchMultiAgentSubWorkflow
		} else {
			graph.ArchitectureType = domain.ArchDeterministic
		}
	}

	// Step 7: Guarantee Trigger & Validate / Heal Graph
	s.validator.EnsureTrigger(&graph)

	if err := s.validator.ValidateAndHeal(&graph, req.WorkspaceID); err != nil {
		eventChan <- domain.StreamEvent{
			Type:    domain.EventError,
			Payload: fmt.Sprintf("Erro na validação do grafo: %v", err),
		}
		return err
	}

	// Step 8: Auto-bind credentials and detect missing ones
	credWarnings, _ := s.credentialResolver.ResolveAndBindCredentials(ctx, req.WorkspaceID, &graph)
	for _, w := range credWarnings {
		eventChan <- domain.StreamEvent{
			Type:    domain.EventWarning,
			Payload: w,
		}
	}

	// Step 9: Apply Hierarchical DAG Layout
	layoutedNodes, err := s.layoutEngine.ApplyLayout(graph.Nodes, graph.Edges)
	if err == nil {
		graph.Nodes = layoutedNodes
	}

	// Step 10: Emit Plan Ready for Review
	eventChan <- domain.StreamEvent{
		Type:    domain.EventPlanReady,
		Payload: graph,
	}

	// Step 11: If autoApply is requested, stream animation directly to canvas
	if req.AutoApply {
		eventChan <- domain.StreamEvent{
			Type:    domain.EventApplyStart,
			Payload: map[string]any{"nodeCount": len(graph.Nodes), "edgeCount": len(graph.Edges)},
		}

		for _, n := range graph.Nodes {
			eventChan <- domain.StreamEvent{
				Type:    domain.EventNodeAdded,
				Payload: n,
			}
		}

		for _, e := range graph.Edges {
			eventChan <- domain.StreamEvent{
				Type:    domain.EventEdgeAdded,
				Payload: e,
			}
		}

		eventChan <- domain.StreamEvent{
			Type: domain.EventLayoutApplied,
			Payload: map[string]any{
				"nodes": graph.Nodes,
				"edges": graph.Edges,
			},
		}
	}

	// Step 12: Final completion event
	eventChan <- domain.StreamEvent{
		Type:    domain.EventCompleted,
		Payload: graph,
	}

	// Save assistant's message in conversation history
	if convID != "" {
		_ = s.conversationRepo.SaveMessage(ctx, domain.AIMessageDTO{
			ConversationID: convID,
			Role:           "assistant",
			Content:        graph.Explanation,
			Thinking:       graph.Thinking,
			Plan:           graph,
			CreatedAt:      time.Now(),
		})
	}

	return nil
}

func cleanJSONResponse(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "```json") {
		trimmed = strings.TrimPrefix(trimmed, "```json")
		if idx := strings.LastIndex(trimmed, "```"); idx != -1 {
			trimmed = trimmed[:idx]
		}
	} else if strings.HasPrefix(trimmed, "```") {
		trimmed = strings.TrimPrefix(trimmed, "```")
		if idx := strings.LastIndex(trimmed, "```"); idx != -1 {
			trimmed = trimmed[:idx]
		}
	}
	return strings.TrimSpace(trimmed)
}
