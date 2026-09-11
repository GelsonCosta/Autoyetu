package ai_assistant

import (
	"context"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/llm"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/validator"
	"github.com/gelsoncosta/autoyetu/internal/integrations"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// newTestRegistry builds a registry equivalent to the production one. RegisterAll also registers
// the core nodes, mirroring the application bootstrap.
func newTestRegistry() *node_definition.NodeRegistry {
	reg := node_definition.NewNodeRegistry()
	integrations.RegisterAll(reg)
	return reg
}

// completedValidator returns a validator bound to the freshly registered global registry.
func completedValidator(t *testing.T) domain.IGraphValidator {
	t.Helper()
	return validator.NewGraphValidator()
}

func TestServiceProcessChatStreamDeterministic(t *testing.T) {
	newTestRegistry()

	service := NewService(nil)
	mockClient := llm.NewMockLLMClient()
	service.clientFactory.SetClientOverride(mockClient)

	req := domain.AssistantChatRequest{
		Prompt:      "Criar automação que recebe webhook, valida no IF e salva no Google Sheets",
		WorkspaceID: "ws-test",
		AutoApply:   true,
	}

	eventChan := make(chan domain.StreamEvent, 100)
	err := service.ProcessChatStream(context.Background(), 1, req, eventChan)
	if err != nil {
		t.Fatalf("process chat stream error: %v", err)
	}

	events := make([]domain.StreamEvent, 0)
	for ev := range eventChan {
		events = append(events, ev)
	}

	if len(events) == 0 {
		t.Fatalf("expected stream events to be emitted, got 0")
	}

	// Verify that the progressive stages are emitted.
	//
	// node_added/edge_added were removed on purpose: the plan_ready payload is the single source of
	// truth for the canvas, so streaming each node separately duplicated the client-side assembly.
	hasThinking := false
	hasPlanReady := false
	hasConversation := false
	hasCompleted := false

	for _, ev := range events {
		switch ev.Type {
		case domain.EventThinking:
			hasThinking = true
		case domain.EventPlanReady:
			hasPlanReady = true
		case domain.EventConversation:
			hasConversation = true
		case domain.EventCompleted:
			hasCompleted = true
		}
	}

	if !hasThinking || !hasPlanReady || !hasConversation || !hasCompleted {
		t.Errorf("missing event types: thinking=%v, planReady=%v, conversation=%v, completed=%v",
			hasThinking, hasPlanReady, hasConversation, hasCompleted)
	}

	// Verify all nodes have unique, valid variable names
	varNameMap := make(map[string]bool)
	for _, ev := range events {
		if ev.Type == domain.EventCompleted {
			graph, ok := ev.Payload.(*domain.GeneratedWorkflowGraph)
			if !ok {
				continue
			}
			for _, node := range graph.Nodes {
				vName, ok := node.Data["variableName"].(string)
				if !ok || vName == "" {
					t.Errorf("node %s has empty variableName", node.Name)
				}
				if varNameMap[vName] {
					t.Errorf("duplicate variableName detected: %s", vName)
				}
				varNameMap[vName] = true
			}
		}
	}

	// The canonical deterministic fixture must satisfy the deterministic compiler on the first
	// attempt: no repair round-trip should be necessary.
	if mockClient.Calls() != 1 {
		t.Errorf("expected a single LLM call for a valid plan, got %d", mockClient.Calls())
	}
}

func TestServiceProcessChatStreamMultiAgent(t *testing.T) {
	newTestRegistry()

	service := NewService(nil)

	req := domain.AssistantChatRequest{
		Prompt:      "Criar sistema multi-agente com supervisor e sub-agente especialista",
		WorkspaceID: "ws-test",
	}

	eventChan := make(chan domain.StreamEvent, 100)
	err := service.ProcessChatStream(context.Background(), 1, req, eventChan)
	if err != nil {
		t.Fatalf("process multi-agent chat stream error: %v", err)
	}

	var completedGraph *domain.GeneratedWorkflowGraph
	for ev := range eventChan {
		if ev.Type == domain.EventCompleted {
			if g, ok := ev.Payload.(*domain.GeneratedWorkflowGraph); ok {
				completedGraph = g
			}
		}
	}

	if completedGraph == nil {
		t.Fatalf("expected EventCompleted with GeneratedWorkflowGraph")
	}

	if completedGraph.ArchitectureType != domain.ArchMultiAgentSubWorkflow {
		t.Errorf("expected multi-agent architecture, got %s", completedGraph.ArchitectureType)
	}
}

// scriptedLLMClient returns canned responses in order, recording the prompts it received.
type scriptedLLMClient struct {
	responses []string
	calls     int
	lastUser  []string
}

func (s *scriptedLLMClient) SupportsJSONSchema() bool { return true }

func (s *scriptedLLMClient) StreamCompletion(
	_ context.Context,
	_ string,
	messages []domain.ChatMessage,
	onChunk func(chunk string) error,
	_ ...domain.CompletionOptions,
) (string, error) {
	index := s.calls
	s.calls++
	if index >= len(s.responses) {
		index = len(s.responses) - 1
	}

	if len(messages) > 0 {
		s.lastUser = append(s.lastUser, messages[len(messages)-1].Content)
	}

	response := s.responses[index]
	if onChunk != nil {
		_ = onChunk(response)
	}
	return response, nil
}

const invalidPlanJSON = `{
  "thinking": "1. Criar fluxo com nó inexistente.",
  "explanation": "Plano com erros.",
  "architectureType": "deterministic",
  "subWorkflows": [],
  "nodes": [
    {"id": "n1", "type": "MANUAL_TRIGGER", "name": "Disparo Manual", "data": {"label": "Disparo", "variableName": "manualTrigger1"}},
    {"id": "n2", "type": "SEND_SLACK_MSG", "name": "Notificar", "data": {"label": "Notificar", "variableName": "notificar1"}}
  ],
  "edges": [
    {"id": "e1", "source": "n1", "target": "n2", "sourceHandle": "main", "targetHandle": "main"}
  ]
}`

const validPlanJSON = `{
  "thinking": "1. Fluxo corrigido com tipos registados.",
  "explanation": "Plano válido.",
  "architectureType": "deterministic",
  "subWorkflows": [],
  "nodes": [
    {"id": "n1", "type": "MANUAL_TRIGGER", "name": "Disparo Manual", "data": {"label": "Disparo", "variableName": "manualTrigger1"}},
    {"id": "n2", "type": "IF", "name": "Verificar", "data": {"label": "Verificar", "variableName": "checkRetorno", "mode": "expression", "condition": "manualTrigger1.body.valido == true"}},
    {"id": "n3", "type": "SLACK_SEND_MESSAGE", "name": "Notificar Slack", "data": {"label": "Notificar Slack", "variableName": "notificarSlack", "channelId": "C0A1B2C3D4E", "text": "Novo pedido recebido"}},
    {"id": "n4", "type": "HTTP_REQUEST", "name": "Fallback HTTP", "data": {"label": "Fallback HTTP", "variableName": "fallbackHttp", "url": "https://api.empresa.com/v1/log", "method": "POST"}}
  ],
  "edges": [
    {"id": "e1", "source": "n1", "target": "n2", "sourceHandle": "main", "targetHandle": "main"},
    {"id": "e2", "source": "n2", "target": "n3", "sourceHandle": "true", "targetHandle": "main"},
    {"id": "e3", "source": "n2", "target": "n4", "sourceHandle": "false", "targetHandle": "main"}
  ]
}`

// TestServiceRepairsUnknownNodeType verifies that a plan referencing a non-existent node type is
// rejected by the deterministic validator and repaired in a second LLM pass.
func TestServiceRepairsUnknownNodeType(t *testing.T) {
	newTestRegistry()
	service := NewService(nil)

	client := &scriptedLLMClient{responses: []string{invalidPlanJSON, validPlanJSON}}
	service.clientFactory.SetClientOverride(client)

	req := domain.AssistantChatRequest{Prompt: "Notifica o Slack", WorkspaceID: "ws-repair"}
	eventChan := make(chan domain.StreamEvent, 200)

	if err := service.ProcessChatStream(context.Background(), 1, req, eventChan); err != nil {
		t.Fatalf("process chat stream error: %v", err)
	}

	var completed *domain.GeneratedWorkflowGraph
	for ev := range eventChan {
		if ev.Type == domain.EventCompleted {
			if g, ok := ev.Payload.(*domain.GeneratedWorkflowGraph); ok {
				completed = g
			}
		}
	}

	if client.calls != 2 {
		t.Fatalf("expected exactly 2 LLM calls (generate + repair), got %d", client.calls)
	}
	if len(client.lastUser) != 2 {
		t.Fatalf("expected 2 recorded prompts, got %d", len(client.lastUser))
	}
	if !strings.Contains(client.lastUser[1], domain.CodeNodeTypeUnknown) {
		t.Errorf("repair prompt must mention the type problem, got: %s", client.lastUser[1])
	}
	if !strings.Contains(client.lastUser[1], "SLACK_SEND_MESSAGE") {
		t.Errorf("repair prompt must suggest the valid replacement type")
	}

	if completed == nil {
		t.Fatal("expected a completed graph")
	}

	// The healed graph must contain the repaired node type.
	foundSlack := false
	for _, node := range completed.Nodes {
		if node.Type == "SLACK_SEND_MESSAGE" {
			foundSlack = true
		}
		if node.Type == "SEND_SLACK_MSG" {
			t.Errorf("graph still contains the hallucinated node type")
		}
	}
	if !foundSlack {
		t.Errorf("expected the repaired graph to contain SLACK_SEND_MESSAGE")
	}
}

// TestServiceRepairsInvalidJSON verifies that a malformed LLM answer triggers a repair pass
// instead of aborting the whole request.
func TestServiceRepairsInvalidJSON(t *testing.T) {
	newTestRegistry()
	service := NewService(nil)

	client := &scriptedLLMClient{responses: []string{"Claro! Aqui está o workflow:", validPlanJSON}}
	service.clientFactory.SetClientOverride(client)

	req := domain.AssistantChatRequest{Prompt: "Cria um fluxo", WorkspaceID: "ws-json-repair"}
	eventChan := make(chan domain.StreamEvent, 200)

	if err := service.ProcessChatStream(context.Background(), 1, req, eventChan); err != nil {
		t.Fatalf("process chat stream error: %v", err)
	}
	for range eventChan {
	}

	if client.calls != 2 {
		t.Fatalf("expected 2 LLM calls, got %d", client.calls)
	}
	if !strings.Contains(client.lastUser[1], domain.CodeInvalidJSON) {
		t.Errorf("repair prompt must mention the invalid JSON, got: %s", client.lastUser[1])
	}
}

// TestServiceGivesUpAfterMaxAttempts verifies the loop is bounded and the failure is reported.
func TestServiceGivesUpAfterMaxAttempts(t *testing.T) {
	newTestRegistry()
	service := NewService(nil)

	client := &scriptedLLMClient{responses: []string{"não é json", "ainda não é json", "continuo sem json"}}
	service.clientFactory.SetClientOverride(client)

	req := domain.AssistantChatRequest{Prompt: "Cria um fluxo", WorkspaceID: "ws-give-up"}
	eventChan := make(chan domain.StreamEvent, 200)

	err := service.ProcessChatStream(context.Background(), 1, req, eventChan)
	if err == nil {
		t.Fatal("expected an error when every attempt is invalid")
	}
	for range eventChan {
	}

	if client.calls != 3 {
		t.Fatalf("expected the loop to stop after 3 attempts, got %d", client.calls)
	}
}

const irPlanJSON = `{
  "thinking": "1. Receber por webhook.\n2. Validar o email.\n3. Notificar no Slack.",
  "explanation": "Plano em IR.",
  "architectureType": "deterministic",
  "subWorkflows": [],
  "steps": [
    {"id": "s1", "capability": "TRIGGER_WEBHOOK", "purpose": "Receber o lead", "variableName": "webhookTrigger1", "params": {"path": "leads", "httpMethod": "POST"}},
    {"id": "s2", "capability": "LOGIC_IF", "purpose": "Validar email", "variableName": "checkLead", "params": {"mode": "expression", "condition": "webhook.body.email != nil"}},
    {"id": "s3", "capability": "NOTIFY_SLACK", "purpose": "Notificar a equipa", "variableName": "notificarSlack", "params": {"text": "Novo lead: {{ webhook.body.email }}"}}
  ],
  "connections": [
    {"from": "s1", "to": "s2", "branch": "main"},
    {"from": "s2", "to": "s3", "branch": "true"}
  ]
}`

// TestServiceCompilesIRPlan verifies the IR contract end to end: capabilities are resolved to node
// types, identifiers are generated and the plan validates on the first attempt.
func TestServiceCompilesIRPlan(t *testing.T) {
	newTestRegistry()
	service := NewService(nil)

	client := &scriptedLLMClient{responses: []string{irPlanJSON}}
	service.clientFactory.SetClientOverride(client)

	req := domain.AssistantChatRequest{Prompt: "Automação simples de leads", WorkspaceID: "ws-ir"}
	eventChan := make(chan domain.StreamEvent, 200)

	if err := service.ProcessChatStream(context.Background(), 1, req, eventChan); err != nil {
		t.Fatalf("process chat stream error: %v", err)
	}

	var completed *domain.GeneratedWorkflowGraph
	for ev := range eventChan {
		if ev.Type == domain.EventCompleted {
			if g, ok := ev.Payload.(*domain.GeneratedWorkflowGraph); ok {
				completed = g
			}
		}
	}

	if client.calls != 1 {
		t.Fatalf("a valid IR plan must compile without repair, got %d calls", client.calls)
	}
	if completed == nil {
		t.Fatal("expected a completed graph")
	}

	types := map[string]bool{}
	for _, node := range completed.Nodes {
		types[node.Type] = true
	}
	for _, expected := range []string{"WEBHOOK_TRIGGER", "IF", "SLACK_SEND_MESSAGE"} {
		if !types[expected] {
			t.Errorf("expected %s in the compiled graph, got %v", expected, types)
		}
	}
}

// TestServiceFallsBackToRecipe verifies that a matched recipe rescues the request when the model
// never produces a usable plan.
func TestServiceFallsBackToRecipe(t *testing.T) {
	newTestRegistry()
	service := NewService(nil)

	client := &scriptedLLMClient{responses: []string{"desculpa, não consigo", "ainda não", "não"}}
	service.clientFactory.SetClientOverride(client)

	req := domain.AssistantChatRequest{
		Prompt:      "Crie um workflow com Webhook POST que valide se o payload contém email, salve na planilha Google Sheets e notifique no Slack",
		WorkspaceID: "ws-fallback",
	}
	eventChan := make(chan domain.StreamEvent, 300)

	if err := service.ProcessChatStream(context.Background(), 1, req, eventChan); err != nil {
		t.Fatalf("recipe fallback must avoid a hard failure, got: %v", err)
	}

	var completed *domain.GeneratedWorkflowGraph
	for ev := range eventChan {
		if ev.Type == domain.EventCompleted {
			if g, ok := ev.Payload.(*domain.GeneratedWorkflowGraph); ok {
				completed = g
			}
		}
	}

	if client.calls != 3 {
		t.Fatalf("expected the loop to exhaust 3 attempts, got %d", client.calls)
	}
	if completed == nil {
		t.Fatal("expected the recipe fallback to produce a graph")
	}

	foundRecipeWarning := false
	for _, warning := range completed.Warnings {
		if strings.Contains(warning, "receita") {
			foundRecipeWarning = true
		}
	}
	if !foundRecipeWarning {
		t.Errorf("expected the graph to warn that a recipe was applied, got %v", completed.Warnings)
	}
}

// toolTurn is one scripted response of the agentic loop.
type toolTurn struct {
	text  string
	calls []domain.ToolCall
}

// scriptedToolClient drives the agentic loop deterministically, recording the conversations it
// receives so tests can assert what the model was told.
type scriptedToolClient struct {
	turns         []toolTurn
	fallbackTexts []string

	toolTurns  int
	fallbacks  int
	seenByTool [][]domain.ChatMessage
}

func (c *scriptedToolClient) SupportsToolCalling() bool { return true }

func (c *scriptedToolClient) StreamCompletion(
	_ context.Context,
	_ string,
	messages []domain.ChatMessage,
	onChunk func(chunk string) error,
	_ ...domain.CompletionOptions,
) (string, error) {
	c.fallbacks++
	if len(c.fallbackTexts) == 0 {
		return "não é json", nil
	}
	index := c.fallbacks - 1
	if index >= len(c.fallbackTexts) {
		index = len(c.fallbackTexts) - 1
	}
	text := c.fallbackTexts[index]
	if onChunk != nil && text != "" {
		_ = onChunk(text)
	}
	_ = messages
	return text, nil
}

func (c *scriptedToolClient) StreamCompletionWithTools(
	_ context.Context,
	_ string,
	messages []domain.ChatMessage,
	_ []domain.ToolDefinition,
	onChunk func(chunk string) error,
) (string, []domain.ToolCall, error) {
	c.seenByTool = append(c.seenByTool, messages)
	c.toolTurns++

	index := c.toolTurns - 1
	if index >= len(c.turns) {
		index = len(c.turns) - 1
	}
	turn := c.turns[index]
	if onChunk != nil && turn.text != "" {
		_ = onChunk(turn.text)
	}
	return turn.text, turn.calls, nil
}

func lastToolConversation(client *scriptedToolClient) []domain.ChatMessage {
	if len(client.seenByTool) == 0 {
		return nil
	}
	return client.seenByTool[len(client.seenByTool)-1]
}

// TestServiceToolLoopConsultsSchemaBeforeAnswering covers the main value of the agentic path: the
// model asks the server for a node schema and only then commits to a plan.
func TestServiceToolLoopConsultsSchemaBeforeAnswering(t *testing.T) {
	t.Setenv("AI_COPILOT_TOOLS", "true")
	newTestRegistry()

	client := &scriptedToolClient{
		turns: []toolTurn{
			{
				text: "Preciso do schema do Slack.",
				calls: []domain.ToolCall{{
					ID:        "call_1",
					Name:      "get_node_schema",
					Arguments: map[string]any{"type": "NOTIFY_SLACK"},
				}},
			},
			{text: irPlanJSON},
		},
		fallbackTexts: []string{irPlanJSON},
	}

	service := NewService(nil)
	service.clientFactory.SetClientOverride(client)

	eventChan := make(chan domain.StreamEvent, 300)
	if err := service.ProcessChatStream(context.Background(), 1, domain.AssistantChatRequest{
		Prompt:      "Processa isto num fluxo simples",
		WorkspaceID: "ws-tools",
	}, eventChan); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var (
		completed    *domain.GeneratedWorkflowGraph
		toolActivity int
	)
	for event := range eventChan {
		switch event.Type {
		case domain.EventCompleted:
			if graph, ok := event.Payload.(*domain.GeneratedWorkflowGraph); ok {
				completed = graph
			}
		case domain.EventToolActivity:
			toolActivity++
		}
	}

	if client.toolTurns != 2 {
		t.Fatalf("expected 2 tool turns, got %d", client.toolTurns)
	}
	if client.fallbacks != 0 {
		t.Errorf("the fallback path must not run when the agentic loop succeeds, got %d calls", client.fallbacks)
	}
	if toolActivity < 2 {
		t.Errorf("expected running/done activity events, got %d", toolActivity)
	}

	// The second turn must include the tool result produced by the server.
	conversation := lastToolConversation(client)
	if len(conversation) == 0 {
		t.Fatal("expected the tool conversation to be recorded")
	}
	toolMessages := 0
	for _, message := range conversation {
		if message.Role != domain.RoleTool {
			continue
		}
		toolMessages++
		if message.ToolName != "get_node_schema" {
			t.Errorf("tool result must carry the function name, got %q", message.ToolName)
		}
		if !strings.Contains(message.Content, "SLACK_SEND_MESSAGE") {
			t.Errorf("tool result must contain the schema payload, got %s", message.Content)
		}
	}
	if toolMessages != 1 {
		t.Errorf("expected exactly 1 tool result message, got %d", toolMessages)
	}

	if completed == nil || len(completed.Nodes) == 0 {
		t.Fatal("expected a compiled graph")
	}
	if issues := domain.BlockingIssues(completedValidator(t).Validate(completed, "ws-tools")); len(issues) > 0 {
		t.Errorf("compiled graph still has blocking issues: %v", issues)
	}
}

// TestServiceToolLoopRepairsRejectedPlan verifies that a plan rejected by the compiler is corrected
// inside the same agentic loop, without falling back to the single-shot path.
func TestServiceToolLoopRepairsRejectedPlan(t *testing.T) {
	t.Setenv("AI_COPILOT_TOOLS", "true")
	newTestRegistry()

	client := &scriptedToolClient{
		turns: []toolTurn{
			{text: invalidPlanJSON},
			{text: irPlanJSON},
		},
		fallbackTexts: []string{irPlanJSON},
	}

	service := NewService(nil)
	service.clientFactory.SetClientOverride(client)

	eventChan := make(chan domain.StreamEvent, 300)
	if err := service.ProcessChatStream(context.Background(), 1, domain.AssistantChatRequest{
		Prompt:      "Processa isto num fluxo simples",
		WorkspaceID: "ws-tools-repair",
	}, eventChan); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for range eventChan {
	}

	if client.toolTurns != 2 {
		t.Fatalf("expected the loop to repair in place, got %d turns", client.toolTurns)
	}
	if client.fallbacks != 0 {
		t.Errorf("expected no fallback calls, got %d", client.fallbacks)
	}

	var sawRepairPrompt bool
	for _, message := range lastToolConversation(client) {
		if message.Role == domain.RoleUser && strings.Contains(message.Content, "REJEITADA") {
			sawRepairPrompt = true
		}
	}
	if !sawRepairPrompt {
		t.Error("expected the compiler findings to be fed back to the model")
	}
}

// TestServiceToolLoopIsBoundedAndFallsBack guards the budget: an unproductive model must not loop
// forever, and the proven single-shot path must still run.
func TestServiceToolLoopIsBoundedAndFallsBack(t *testing.T) {
	t.Setenv("AI_COPILOT_TOOLS", "true")
	newTestRegistry()

	client := &scriptedToolClient{
		turns:         []toolTurn{{text: "não é json"}},
		fallbackTexts: []string{"também não é json"},
	}

	service := NewService(nil)
	service.clientFactory.SetClientOverride(client)

	eventChan := make(chan domain.StreamEvent, 400)
	err := service.ProcessChatStream(context.Background(), 1, domain.AssistantChatRequest{
		Prompt:      "Processa isto",
		WorkspaceID: "ws-tools-bounded",
	}, eventChan)
	for range eventChan {
	}

	if err == nil {
		t.Fatal("expected a failure when every attempt is unusable")
	}
	if client.toolTurns != 6 {
		t.Errorf("expected the agentic loop to stop after 6 turns, got %d", client.toolTurns)
	}
	if client.fallbacks != 3 {
		t.Errorf("expected the single-shot path to run 3 attempts, got %d", client.fallbacks)
	}
}

// TestServiceDoesNotPersistSubWorkflowsDuringGeneration is the regression guard for orphaned child
// workflows: a plan that the user never applies must leave nothing behind in the database.
func TestServiceDoesNotPersistSubWorkflowsDuringGeneration(t *testing.T) {
	t.Setenv("AI_COPILOT_TOOLS", "false")
	newTestRegistry()

	service := NewService(nil)
	client := &scriptedLLMClient{responses: []string{}} // unused, the mock drives the plan
	_ = client
	service.clientFactory.SetClientOverride(llm.NewMockLLMClient())

	eventChan := make(chan domain.StreamEvent, 300)
	if err := service.ProcessChatStream(context.Background(), 1, domain.AssistantChatRequest{
		Prompt:      "Crie uma arquitetura multi-agente em modo sub-workflow com supervisor e especialista",
		WorkspaceID: "ws-subwf",
	}, eventChan); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var completed *domain.GeneratedWorkflowGraph
	for event := range eventChan {
		if event.Type == domain.EventCompleted {
			if graph, ok := event.Payload.(*domain.GeneratedWorkflowGraph); ok {
				completed = graph
			}
		}
	}

	if completed == nil {
		t.Fatal("expected a completed graph")
	}
	if len(completed.SubWorkflowSpecs) == 0 {
		t.Fatal("the plan must carry the specialist specs for the client to materialize")
	}
	if len(completed.SubWorkflows) != 0 {
		t.Errorf("generation must not persist child workflows, got %+v", completed.SubWorkflows)
	}

	foundIndex := false
	for _, node := range completed.Nodes {
		if node.SubWorkflowIndex == nil {
			continue
		}
		foundIndex = true
		if node.WorkflowID != "" {
			t.Error("the node must not reference a workflow id before materialization")
		}
		if node.Data["mode"] != "subworkflow" {
			t.Errorf("expected the node to be configured for subworkflow mode, got %v", node.Data["mode"])
		}
	}
	if !foundIndex {
		t.Error("expected the specialist node to carry its subWorkflowIndex")
	}
}
