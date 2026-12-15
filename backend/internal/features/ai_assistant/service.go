package ai_assistant

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/catalog"
	aiContext "github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/context"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/data"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/layout"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/llm"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/plan"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/recipes"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/tools"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/validator"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/web"
	"github.com/gelsoncosta/autoyetu/internal/model"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	// maxPlanAttempts is the number of one-shot generations allowed per prompt (initial + repairs).
	maxPlanAttempts = 3
	// maxToolTurns bounds the agentic loop (tool calls plus compiler-driven repairs).
	maxToolTurns = 6
	// historyWindow is how many previous turns are replayed to the model as conversation memory.
	historyWindow = 12
)

// Service coordinates all specialized components (SRP)
type Service struct {
	catalogProvider    domain.ICatalogProvider
	clientFactory      *llm.ClientFactory
	db                 *gorm.DB
	contextEnricher    domain.IContextEnricher
	credentialResolver domain.ICredentialResolver
	conversationRepo   domain.IConversationRepository
	web                *web.Client
	validator          domain.IGraphValidator
	layoutEngine       domain.ILayoutEngine
	telemetry          *Recorder
}

var _ domain.IAssistantService = (*Service)(nil)

// NewService creates a new configured Service
// WorkflowInWorkspace diz se o workflow pertence ao workspace. Sem base de dados
// (testes unitários do copiloto) não há nada a verificar.
func (s *Service) WorkflowInWorkspace(workflowID, workspaceID string) bool {
	if s.db == nil {
		return true
	}
	var n int64
	s.db.Model(&model.Workflow{}).Where("id = ? AND workspace_id = ?", workflowID, workspaceID).Count(&n)
	return n > 0
}

// ConversationInWorkspace diz se a conversa existe e pertence ao workspace.
// Uma conversa que ainda não existe devolve (false, false): o chat pode criá-la.
func (s *Service) ConversationInWorkspace(conversationID, workspaceID string) (exists bool, ok bool) {
	if s.db == nil {
		return false, true
	}
	var conv model.AIConversation
	if err := s.db.Select("id", "workspace_id").Where("id = ?", conversationID).First(&conv).Error; err != nil {
		return false, false
	}
	return true, conv.WorkspaceID == workspaceID
}

func NewService(db *gorm.DB) *Service {
	catProvider := catalog.NewCatalogProvider()
	return &Service{
		catalogProvider:    catProvider,
		db:                 db,
		clientFactory:      llm.NewClientFactory(db),
		contextEnricher:    aiContext.NewContextEnricher(db, catProvider),
		credentialResolver: aiContext.NewCredentialResolver(db),
		conversationRepo:   data.NewConversationRepository(db),
		web:                web.FromEnv(),
		validator:          validator.NewGraphValidator(),
		layoutEngine:       layout.NewLayoutEngine(),
		telemetry:          NewRecorder(),
	}
}

// NewServiceWithClient creates a Service bound to a fixed LLM client.
//
// It is used by the evaluation harness, by deterministic tooling and by tests that need to inject
// a scripted model without going through provider discovery.
func NewServiceWithClient(db *gorm.DB, client domain.ILLMClient) *Service {
	service := NewService(db)
	service.clientFactory.SetClientOverride(client)
	return service
}

// Telemetry exposes the copilot counters for the metrics endpoint.
func (s *Service) Telemetry() *Recorder {
	return s.telemetry
}

// eventSink delivers stream events, aborting as soon as the client disconnects.
//
// Without this, a send on a full channel would block the goroutine forever once the HTTP handler
// stops reading, leaking the goroutine and the upstream model call.
type eventSink struct {
	ctx context.Context
	ch  chan<- domain.StreamEvent
}

// send returns false when the stream can no longer be delivered.
func (s eventSink) send(event domain.StreamEvent) bool {
	select {
	case <-s.ctx.Done():
		return false
	case s.ch <- event:
		return true
	}
}

// planRun accumulates per-request statistics for telemetry.
type planRun struct {
	attempts  int
	toolTurns int
	outcome   string
	issues    int
	nodes     int
	lastErr   error
}

// planSession holds the state shared by every attempt of a single prompt.
type planSession struct {
	req  domain.AssistantChatRequest
	run  *planRun
	sink eventSink
	// webSearchEnabled is the user's opt-in for this conversation, already combined with what the
	// deployment has configured.
	webSearchEnabled bool
}

// ProcessChatStream handles prompt processing and streaming of progressive graph construction
func (s *Service) ProcessChatStream(
	ctx context.Context,
	userID uint,
	req domain.AssistantChatRequest,
	eventChan chan<- domain.StreamEvent,
) error {
	defer close(eventChan)

	started := time.Now()
	run := &planRun{outcome: "failed"}
	sink := eventSink{ctx: ctx, ch: eventChan}

	defer func() {
		s.telemetry.Record(RunStats{
			WorkspaceID: req.WorkspaceID,
			Model:       req.Model,
			Outcome:     run.outcome,
			Attempts:    run.attempts,
			ToolTurns:   run.toolTurns,
			Issues:      run.issues,
			Nodes:       run.nodes,
			Duration:    time.Since(started),
		})
	}()

	// Step 1: Ensure the conversation exists and load its memory BEFORE storing the new turn, so the
	// current prompt is not duplicated in the replayed history.
	convID := req.ConversationID
	if convID == "" && req.WorkflowID != "" {
		convID = uuid.New().String()
		req.ConversationID = convID
	}

	var history []domain.ChatMessage
	if convID != "" {
		_, _ = s.conversationRepo.GetOrCreateConversation(ctx, convID, domain.ConversationScope{
			Kind:       model.ConversationScopeWorkflow,
			WorkflowID: req.WorkflowID,
		}, req.WorkspaceID, req.Prompt)
		history = s.loadConversationHistory(ctx, convID)
	}

	if !sink.send(domain.StreamEvent{
		Type:    domain.EventConversation,
		Payload: map[string]any{"conversationId": convID},
	}) {
		return ctx.Err()
	}

	// Step 2: Persist the user turn together with the canvas snapshot taken before the prompt, so
	// the user can later restore the workspace to this exact point.
	if convID != "" {
		_ = s.conversationRepo.SaveMessage(ctx, domain.AIMessageDTO{
			ConversationID: convID,
			Role:           "user",
			Content:        req.Prompt,
			Canvas:         canvasSnapshotFromRequest(req),
			CreatedAt:      time.Now(),
		})
	}

	if !sink.send(domain.StreamEvent{
		Type: domain.EventThinking,
		Payload: map[string]any{
			"stage":   "analyzing_catalog",
			"message": "A analisar contexto do workspace, credenciais e catálogo de nós...",
		},
	}) {
		return ctx.Err()
	}

	// Step 3: Enrich context with credentials and properties
	enriched, err := s.contextEnricher.BuildEnrichedContext(ctx, req)
	if err != nil {
		enriched = &domain.EnrichedContext{
			WorkspaceID:        req.WorkspaceID,
			CatalogSummary:     "Catálogo Autoyetu padrão carregado.",
			CredentialsSummary: "Nenhuma credencial disponível.",
		}
	}

	// Step 4: Match a curated recipe for an empty canvas.
	recipe := (*recipes.Recipe)(nil)
	if canvasIsEmpty(req) {
		recipe = recipes.Match(req.Prompt, req.WorkspaceID)
	}

	// Step 5: Resolve the model before building the prompt, so the prompt can announce the tools
	// that are actually available for this provider.
	llmClient := s.clientFactory.ResolveClient(ctx, req.WorkspaceID, req.Model)
	if llmClient == nil {
		err := fmt.Errorf("nenhum provedor de IA disponível. Configure uma chave DEEPSEEK_API_KEY, GEMINI_API_KEY ou vincule uma credencial ao workspace")
		sink.send(domain.StreamEvent{Type: domain.EventError, Payload: err.Error()})
		return err
	}
	if req.Model == "" {
		req.Model = llm.DefaultModel
	}

	toolClient, toolsEnabled := resolveToolCallingClient(llmClient)

	// The web capabilities are decided once, here, and then drive both what the prompt describes and
	// what the executor will accept — so the two can never disagree.
	webFetch := toolsEnabled && s.web.CanFetch()
	webSearch := webFetch && s.web.CanSearch() && req.AllowWebSearch

	systemPrompt := llm.BuildSystemPrompt(enriched, llm.PromptOptions{
		ToolsEnabled:  toolsEnabled,
		LeanCatalog:   toolsEnabled && envFlag("AI_COPILOT_LEAN_PROMPT"),
		FetchEnabled:  webFetch,
		SearchEnabled: webSearch,
	})
	userPrompt := llm.BuildUserPromptPayload(req, recipeHint(recipe))

	messages := make([]domain.ChatMessage, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, domain.ChatMessage{
		Role:    domain.RoleUser,
		Content: userPrompt,
	})

	// Ask for schema-constrained decoding whenever the provider can honour it.
	var planSchema map[string]any
	if capable, ok := llmClient.(domain.IJSONSchemaCapable); ok && capable.SupportsJSONSchema() {
		planSchema = llm.BuildPlanJSONSchema(req.WorkspaceID)
	}

	if !sink.send(domain.StreamEvent{
		Type: domain.EventThinking,
		Payload: map[string]any{
			"stage":   "generating_plan",
			"message": "A arquitetar o workflow e a raciocinar sobre os passos necessários...",
		},
	}) {
		return ctx.Err()
	}

	session := &planSession{req: req, run: run, sink: sink, webSearchEnabled: webSearch}

	var (
		graph  *domain.GeneratedWorkflowGraph
		issues []domain.ValidationError
	)

	// Preferred path: an agentic loop where the model consults the catalog, reads node schemas and
	// validates its own draft against the deterministic compiler.
	if toolsEnabled {
		graph, issues, _ = s.generatePlanWithTools(ctx, toolClient, systemPrompt, messages, planSchema, session)
	}

	// Fallback: single-shot generation with bounded deterministic repair.
	if graph == nil {
		graph, issues = s.generateValidatedPlan(ctx, llmClient, systemPrompt, messages, planSchema, session)
	}

	// Deterministic fallback: a matched recipe is guaranteed-valid by construction.
	if graph == nil && recipe != nil {
		graph, issues = session.build(recipe.Draft())
		if graph != nil {
			s.validator.EnsureTrigger(graph)
			if err := s.validator.ValidateAndHeal(graph, req.WorkspaceID); err != nil {
				graph = nil
			} else {
				run.outcome = "fallback"
				graph.Warnings = append(graph.Warnings,
					"O modelo de IA não devolveu um plano válido; foi aplicada a receita '"+recipe.Title+"'. Revê e ajusta os parâmetros.")
			}
		}
	}

	if graph == nil {
		// Explain a rejected credential before the generic failure, otherwise the user only sees an
		// opaque provider error.
		emitCredentialNotice(llmClient, sink)
		err := fmt.Errorf("não foi possível gerar um plano válido com o modelo de IA")
		if llm.IsAuthError(run.lastErr) {
			envKey := llm.EnvKeyName(llm.ProviderForModel(req.Model))
			if envKey == "" {
				envKey = "DEEPSEEK_API_KEY"
			}
			err = fmt.Errorf(
				"a chave de IA do ambiente foi recusada pelo provedor (autenticação). Verifica %s no .env e reinicia o serviço",
				envKey)
		}
		sink.send(domain.StreamEvent{Type: domain.EventError, Payload: err.Error()})
		return err
	}

	if run.outcome != "fallback" {
		run.outcome = "ok"
	}

	// A credential the provider refused is retried transparently with the next source; tell the user
	// so the stale credential can be fixed or removed.
	emitCredentialNotice(llmClient, sink)

	// Surface every remaining finding (warnings, and blocking issues we could not repair).
	run.issues = len(issues)
	run.nodes = len(graph.Nodes)
	if issueMessages := domain.IssueMessages(issues); len(issueMessages) > 0 {
		graph.Warnings = append(graph.Warnings, issueMessages...)
		for _, issue := range issues {
			if !issue.IsBlocking() {
				continue
			}
			sink.send(domain.StreamEvent{Type: domain.EventWarning, Payload: issue.Message})
		}
	}

	// Step 8: Auto-bind credentials and detect missing ones
	credWarnings, _ := s.credentialResolver.ResolveAndBindCredentials(ctx, req.WorkspaceID, graph)
	for _, w := range credWarnings {
		sink.send(domain.StreamEvent{Type: domain.EventWarning, Payload: w})
	}

	// Step 9: Apply Hierarchical DAG Layout
	layoutedNodes, err := s.layoutEngine.ApplyLayout(graph.Nodes, graph.Edges)
	if err == nil {
		graph.Nodes = layoutedNodes
	}

	// Step 10: Emit Plan Ready for Review. The payload is the single source of truth for what the
	// canvas should become; the client animates and persists it.
	if !sink.send(domain.StreamEvent{Type: domain.EventPlanReady, Payload: graph}) {
		return ctx.Err()
	}

	if req.AutoApply {
		sink.send(domain.StreamEvent{
			Type:    domain.EventApplyStart,
			Payload: map[string]any{"nodeCount": len(graph.Nodes), "edgeCount": len(graph.Edges)},
		})
	}

	// Step 11: Final completion event
	if !sink.send(domain.StreamEvent{Type: domain.EventCompleted, Payload: graph}) {
		return ctx.Err()
	}

	// Step 12: Persist the assistant turn with the canvas it produces, enabling "restore to here".
	if convID != "" {
		_ = s.conversationRepo.SaveMessage(ctx, domain.AIMessageDTO{
			ConversationID: convID,
			Role:           "assistant",
			Content:        graph.Explanation,
			Thinking:       graph.Thinking,
			Plan:           graph,
			Canvas:         canvasSnapshotFromGraph(graph),
			CreatedAt:      time.Now(),
		})
	}

	return nil
}

// loadConversationHistory rebuilds the model-facing conversation from persisted messages.
func (s *Service) loadConversationHistory(ctx context.Context, conversationID string) []domain.ChatMessage {
	stored, err := s.conversationRepo.GetConversationHistory(ctx, conversationID)
	if err != nil || len(stored) == 0 {
		return nil
	}

	if len(stored) > historyWindow {
		stored = stored[len(stored)-historyWindow:]
	}

	history := make([]domain.ChatMessage, 0, len(stored))
	for _, message := range stored {
		role := domain.ChatRole(message.Role)
		if role != domain.RoleUser && role != domain.RoleAssistant {
			continue
		}
		content := strings.TrimSpace(message.Content)
		if content == "" {
			continue
		}
		history = append(history, domain.ChatMessage{
			Role:    role,
			Content: content,
		})
	}

	return history
}

// generateValidatedPlan runs the single-shot generation/validation/repair loop.
func (s *Service) generateValidatedPlan(
	ctx context.Context,
	llmClient domain.ILLMClient,
	systemPrompt string,
	messages []domain.ChatMessage,
	planSchema map[string]any,
	session *planSession,
) (*domain.GeneratedWorkflowGraph, []domain.ValidationError) {
	var (
		graph   *domain.GeneratedWorkflowGraph
		issues  []domain.ValidationError
		lastRaw string
	)

	for attempt := 0; attempt < maxPlanAttempts; attempt++ {
		rawOutput, err := streamPlanCompletion(ctx, llmClient, systemPrompt, messages, planSchema, session.sink)
		session.run.attempts++
		if err != nil {
			session.run.lastErr = err
			session.sink.send(domain.StreamEvent{
				Type:    domain.EventError,
				Payload: fmt.Sprintf("Falha na geração com o modelo de IA: %v", err),
			})
			return nil, nil
		}
		lastRaw = rawOutput

		graph, issues = s.compileAssistantAnswer(rawOutput, session)
		blocking := domain.BlockingIssues(issues)
		if len(blocking) == 0 && graph != nil {
			return graph, issues
		}

		if attempt == maxPlanAttempts-1 {
			break
		}

		if !session.sink.send(domain.StreamEvent{
			Type: domain.EventThinking,
			Payload: map[string]any{
				"stage": "repairing_plan",
				"message": fmt.Sprintf(
					"A corrigir %d problema(s) detetado(s) na validação determinística...",
					len(blocking)),
			},
		}) {
			return graph, issues
		}

		messages = append(messages,
			domain.ChatMessage{Role: domain.RoleAssistant, Content: lastRaw},
			domain.ChatMessage{Role: domain.RoleUser, Content: llm.BuildRepairPrompt(lastRaw, blocking)},
		)
	}

	return graph, issues
}

// resolveToolCallingClient reports whether the agentic path is available for this client.
//
// The feature is gated twice: the provider must advertise support, and AI_COPILOT_TOOLS=false acts
// as a kill switch in production.
func resolveToolCallingClient(client domain.ILLMClient) (domain.IToolCallingClient, bool) {
	if !envFlagDefault("AI_COPILOT_TOOLS", true) {
		return nil, false
	}

	capable, ok := client.(domain.IToolCallingClient)
	if !ok || !capable.SupportsToolCalling() {
		return nil, false
	}

	return capable, true
}

// envFlag reports whether an environment variable is explicitly set to a truthy value.
func envFlag(name string) bool {
	value := strings.TrimSpace(os.Getenv(name))
	return strings.EqualFold(value, "true") || value == "1"
}

// envFlagDefault is envFlag with an explicit default when the variable is unset.
func envFlagDefault(name string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return strings.EqualFold(value, "true") || value == "1"
}

// generatePlanWithTools runs the agentic loop: the model may consult capabilities, read node
// schemas and validate drafts until it produces a plan the compiler accepts.
//
// Returns the compiled graph, the findings and whether the loop produced something usable. When it
// returns false the caller falls back to the single-shot path, so enabling tools can never make the
// copilot less reliable than before.
func (s *Service) generatePlanWithTools(
	ctx context.Context,
	client domain.IToolCallingClient,
	systemPrompt string,
	messages []domain.ChatMessage,
	planSchema map[string]any,
	session *planSession,
) (*domain.GeneratedWorkflowGraph, []domain.ValidationError, bool) {
	executor := tools.NewExecutor(session.req.WorkspaceID, s.db).WithWeb(s.web, session.webSearchEnabled)
	definitions := executor.Definitions()

	conversation := messages

	var (
		graph  *domain.GeneratedWorkflowGraph
		issues []domain.ValidationError
	)

	for turn := 0; turn < maxToolTurns; turn++ {
		text, calls, err := client.StreamCompletionWithTools(
			ctx, systemPrompt, conversation, definitions, thinkingChunkEmitter(session.sink))
		session.run.attempts++
		if err != nil {
			session.run.lastErr = err
			// The endpoint may reject the tools parameter; retry once with the plain JSON path so
			// the request still succeeds.
			if retryText, retryErr := streamPlanCompletion(
				ctx, toolAsBasicClient(client), systemPrompt, conversation, planSchema, session.sink); retryErr == nil {
				graph, issues = s.compileAssistantAnswer(retryText, session)
				session.run.attempts++
				return graph, issues, graph != nil
			}

			session.sink.send(domain.StreamEvent{
				Type:    domain.EventError,
				Payload: fmt.Sprintf("Falha na geração com o modelo de IA: %v", err),
			})
			return graph, issues, graph != nil
		}

		if len(calls) == 0 {
			graph, issues = s.compileAssistantAnswer(text, session)
			blocking := domain.BlockingIssues(issues)

			if graph != nil && len(blocking) == 0 {
				return graph, issues, true
			}

			if turn == maxToolTurns-1 {
				break
			}

			if !session.sink.send(domain.StreamEvent{
				Type: domain.EventThinking,
				Payload: map[string]any{
					"stage":   "repairing_plan",
					"message": fmt.Sprintf("A corrigir %d problema(s) detetado(s) na validação...", len(blocking)),
				},
			}) {
				return graph, issues, graph != nil
			}

			conversation = append(conversation,
				domain.ChatMessage{Role: domain.RoleAssistant, Content: text},
				domain.ChatMessage{Role: domain.RoleUser, Content: llm.BuildRepairPrompt(text, blocking)},
			)
			continue
		}

		session.run.toolTurns++
		conversation = append(conversation, domain.ChatMessage{
			Role:      domain.RoleAssistant,
			Content:   text,
			ToolCalls: calls,
		})

		for _, call := range calls {
			session.sink.send(domain.StreamEvent{
				Type: domain.EventToolActivity,
				Payload: map[string]any{
					"tool":    call.Name,
					"status":  "running",
					"summary": toolActivitySummary(call),
				},
			})

			payload, isError := executor.Execute(ctx, call)

			status := "done"
			if isError {
				status = "error"
			}
			session.sink.send(domain.StreamEvent{
				Type: domain.EventToolActivity,
				Payload: map[string]any{
					"tool":    call.Name,
					"status":  status,
					"summary": toolResultSummary(call.Name, payload),
				},
			})

			conversation = append(conversation, domain.ChatMessage{
				Role:       domain.RoleTool,
				ToolCallID: call.ID,
				ToolName:   call.Name,
				Content:    payload,
			})
		}
	}

	if graph == nil {
		return nil, issues, false
	}
	return graph, issues, true
}

// toolAsBasicClient adapts a tool-capable client back to the plain completion interface, used when
// a provider rejects the tools parameter mid-loop.
func toolAsBasicClient(client domain.IToolCallingClient) domain.ILLMClient {
	if basic, ok := client.(domain.ILLMClient); ok {
		return basic
	}
	return unsupportedClient{}
}

type unsupportedClient struct{}

func (unsupportedClient) StreamCompletion(
	_ context.Context,
	_ string,
	_ []domain.ChatMessage,
	_ func(chunk string) error,
	_ ...domain.CompletionOptions,
) (string, error) {
	return "", fmt.Errorf("cliente não suporta completions simples")
}

// compileAssistantAnswer parses the model's final answer and runs it through the deterministic
// compiler. A parse failure becomes a blocking finding, exactly like a validation failure.
func (s *Service) compileAssistantAnswer(
	text string,
	session *planSession,
) (*domain.GeneratedWorkflowGraph, []domain.ValidationError) {
	draft, parseErr := parsePlanDraft(text)
	if parseErr != nil {
		return nil, []domain.ValidationError{{
			Code:     domain.CodeInvalidJSON,
			Severity: domain.SeverityError,
			Message: fmt.Sprintf(
				"a resposta do modelo não é um JSON válido para o plano de workflow: %v",
				parseErr),
			Hint: "Devolve apenas o objeto JSON, sem markdown e sem texto fora dele.",
		}}
	}

	candidate, buildIssues := session.build(draft)
	if candidate == nil {
		return nil, buildIssues
	}

	s.validator.EnsureTrigger(candidate)
	if err := s.validator.ValidateAndHeal(candidate, session.req.WorkspaceID); err != nil {
		return nil, append(buildIssues, domain.ValidationError{
			Code:     domain.CodeInvalidJSON,
			Severity: domain.SeverityError,
			Message:  fmt.Sprintf("o grafo gerado é inválido: %v", err),
		})
	}

	return candidate, append(buildIssues, s.validator.Validate(candidate, session.req.WorkspaceID)...)
}

// thinkingChunkEmitter forwards model text to the UI as reasoning output.
func thinkingChunkEmitter(sink eventSink) func(chunk string) error {
	return func(chunk string) error {
		if !sink.send(domain.StreamEvent{Type: domain.EventThinkingChunk, Payload: chunk}) {
			return context.Canceled
		}
		return nil
	}
}

// toolActivitySummary renders a short description of a tool invocation for the UI.
func toolActivitySummary(call domain.ToolCall) string {
	switch call.Name {
	case tools.NameGetNodeSchema:
		return "A consultar o schema de " + argValue(call.Arguments, "type")
	case tools.NameListCapabilities:
		query := argValue(call.Arguments, "query")
		if query == "" {
			return "A listar capabilities disponíveis"
		}
		return "A procurar capability: " + query
	case tools.NameValidatePlan:
		return "A validar o plano com o compilador"
	case tools.NameFetchURL:
		return "A ler " + hostOf(argValue(call.Arguments, "url"))
	case tools.NameSearchWeb:
		return "A procurar na web: " + argValue(call.Arguments, "query")
	default:
		return "A executar " + call.Name
	}
}

// hostOf reduces a URL to its host, so a long link does not dominate the activity line.
func hostOf(raw string) string {
	if raw == "" {
		return "uma página"
	}
	if parsed, err := url.Parse(raw); err == nil && parsed.Host != "" {
		return parsed.Host
	}
	return raw
}

// toolResultSummary renders a short outcome for the UI.
//
// Devolve "" quando não há nada de concreto a dizer. O fallback era a palavra "concluído", que não
// informa nada e ainda ocupava o lugar do texto útil na linha: a UI mostrava "concluído" em vez do
// que a ferramenta tinha feito. Sem conteúdo, o frontend mostra só a descrição da ação.
func toolResultSummary(name string, payload string) string {
	var decoded map[string]any
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		return ""
	}

	if message, ok := decoded["error"].(string); ok && message != "" {
		return "erro: " + message
	}

	switch name {
	case tools.NameListCapabilities:
		if capabilities, ok := decoded["capabilities"].([]any); ok {
			return fmt.Sprintf("%d capability(ies) encontradas", len(capabilities))
		}
	case tools.NameValidatePlan:
		if issues, ok := decoded["issues"].([]any); ok {
			return fmt.Sprintf("validação concluída com %d observação(ões)", len(issues))
		}
	case tools.NameFetchURL:
		if chars, ok := decoded["chars"].(float64); ok {
			if truncated, _ := decoded["truncated"].(bool); truncated {
				return fmt.Sprintf("%d caracteres lidos (truncado)", int(chars))
			}
			return fmt.Sprintf("%d caracteres lidos", int(chars))
		}
	case tools.NameSearchWeb:
		if results, ok := decoded["results"].([]any); ok {
			return fmt.Sprintf("%d resultado(s) encontrados", len(results))
		}
	}

	return ""
}

func argValue(args map[string]any, key string) string {
	if value, ok := args[key].(string); ok {
		return value
	}
	return ""
}

// build compiles a draft through the deterministic plan builder.
// emitCredentialNotice surfaces a credential rejection to the user, when the client reports one.
func emitCredentialNotice(client domain.ILLMClient, sink eventSink) {
	notifier, ok := client.(domain.IFallbackNotifier)
	if !ok {
		return
	}
	if notice := notifier.FallbackNotice(); notice != "" {
		sink.send(domain.StreamEvent{Type: domain.EventWarning, Payload: notice})
	}
}

func (ps *planSession) build(draft *plan.Draft) (*domain.GeneratedWorkflowGraph, []domain.ValidationError) {
	builder := &plan.Builder{WorkspaceID: ps.req.WorkspaceID}
	return builder.Build(draft)
}

// recipeHint renders the matched recipe as a structural contract for the model.
// canvasIsEmpty reports whether the editor holds nothing but the placeholder initial node.
func canvasIsEmpty(req domain.AssistantChatRequest) bool {
	for _, node := range req.CurrentNodes {
		nodeType := strings.ToUpper(strings.TrimSpace(node.Type))
		if nodeType == "" || nodeType == "INITIAL" {
			continue
		}
		return false
	}
	return true
}

func recipeHint(recipe *recipes.Recipe) string {
	if recipe == nil {
		return ""
	}

	var b strings.Builder
	b.WriteString("RECEITA VALIDADA SUGERIDA PARA ESTE PEDIDO (")
	b.WriteString(recipe.Title)
	b.WriteString("):\n")
	b.WriteString("A estrutura abaixo já foi validada pelo compilador do Autoyetu. Reutiliza exatamente estes passos, ")
	b.WriteString("estas capabilities e estas ligações, e limita-te a preencher os parâmetros reais e a ajustar ")
	b.WriteString("o que o pedido do utilizador exigir.\n\n")
	b.WriteString(recipe.JSON())
	b.WriteString("\n")

	return b.String()
}

// streamPlanCompletion streams one LLM completion, forwarding thinking and tokens to the UI.
func streamPlanCompletion(
	ctx context.Context,
	llmClient domain.ILLMClient,
	systemPrompt string,
	messages []domain.ChatMessage,
	planSchema map[string]any,
	sink eventSink,
) (string, error) {
	var accumulated strings.Builder
	inThinkingBlock := false

	onChunk := func(chunk string) error {
		accumulated.WriteString(chunk)

		// The contract requires the answer to start with {"thinking":, so only the first few
		// chunks need to be inspected before the routing decision is stable.
		if !inThinkingBlock && accumulated.Len() <= 512 &&
			strings.Contains(accumulated.String(), "\"thinking\"") {
			inThinkingBlock = true
		}

		eventType := domain.EventToken
		if inThinkingBlock {
			eventType = domain.EventThinkingChunk
		}
		if !sink.send(domain.StreamEvent{Type: eventType, Payload: chunk}) {
			return context.Canceled
		}
		return nil
	}

	opts := make([]domain.CompletionOptions, 0, 1)
	if planSchema != nil {
		opts = append(opts, domain.CompletionOptions{JSONSchema: planSchema})
	}

	return llmClient.StreamCompletion(ctx, systemPrompt, messages, onChunk, opts...)
}

// cleanJSONResponse strips markdown fences and isolates the outermost JSON object.
func cleanJSONResponse(raw string) string {
	trimmed := strings.TrimSpace(raw)

	if strings.HasPrefix(trimmed, "```") {
		trimmed = strings.TrimPrefix(trimmed, "```json")
		trimmed = strings.TrimPrefix(trimmed, "```JSON")
		trimmed = strings.TrimPrefix(trimmed, "```")
		if idx := strings.LastIndex(trimmed, "```"); idx != -1 {
			trimmed = trimmed[:idx]
		}
		trimmed = strings.TrimSpace(trimmed)
	}

	// Tolerate prose before/after the JSON payload.
	if start := strings.Index(trimmed, "{"); start > 0 {
		trimmed = trimmed[start:]
	}
	if end := strings.LastIndex(trimmed, "}"); end != -1 && end < len(trimmed)-1 {
		trimmed = trimmed[:end+1]
	}

	return strings.TrimSpace(trimmed)
}

// parsePlanDraft parses (and tolerantly cleans) the LLM output into a plan draft.
func parsePlanDraft(rawOutput string) (*plan.Draft, error) {
	cleaned := cleanJSONResponse(rawOutput)
	if cleaned == "" {
		return nil, fmt.Errorf("resposta vazia")
	}

	var draft plan.Draft
	if err := json.Unmarshal([]byte(cleaned), &draft); err != nil {
		return nil, err
	}
	if len(draft.Steps) == 0 && len(draft.Nodes) == 0 {
		return nil, fmt.Errorf("o plano não contém passos")
	}

	return &draft, nil
}

// canvasSnapshotFromRequest captures the editor state the user had before sending the prompt.
func canvasSnapshotFromRequest(req domain.AssistantChatRequest) *domain.CanvasSnapshot {
	if len(req.CurrentNodes) == 0 && len(req.CurrentEdges) == 0 {
		return nil
	}
	return &domain.CanvasSnapshot{
		Nodes: req.CurrentNodes,
		Edges: req.CurrentEdges,
	}
}

// canvasSnapshotFromGraph captures the editor state produced by a plan.
func canvasSnapshotFromGraph(graph *domain.GeneratedWorkflowGraph) *domain.CanvasSnapshot {
	if graph == nil {
		return nil
	}

	nodes := make([]domain.CanvasNodeInput, 0, len(graph.Nodes))
	for _, node := range graph.Nodes {
		nodes = append(nodes, domain.CanvasNodeInput{
			ID:       node.ID,
			Type:     node.Type,
			Name:     node.Name,
			Data:     node.Data,
			Position: node.Position,
		})
	}

	edges := make([]domain.CanvasEdgeInput, 0, len(graph.Edges))
	for _, edge := range graph.Edges {
		edges = append(edges, domain.CanvasEdgeInput{
			ID:           edge.ID,
			Source:       edge.Source,
			Target:       edge.Target,
			SourceHandle: edge.SourceHandle,
			TargetHandle: edge.TargetHandle,
		})
	}

	return &domain.CanvasSnapshot{Nodes: nodes, Edges: edges}
}
