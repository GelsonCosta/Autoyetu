package eval

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/plan"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/validator"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// Outcome is the result of evaluating a single case.
type Outcome struct {
	Case     Case
	Graph    *domain.GeneratedWorkflowGraph
	Issues   []domain.ValidationError
	Attempts int
	Err      error

	// StructuralFailures lists invariant violations of the emitted graph.
	StructuralFailures []string
	// ContentFailures lists intent violations (live mode only).
	ContentFailures []string
}

// Clean reports whether the case produced a graph that satisfies every structural invariant.
func (o Outcome) Clean() bool {
	return o.Err == nil && len(o.StructuralFailures) == 0
}

// Report aggregates the outcomes of a run.
type Report struct {
	Live     bool
	Outcomes []Outcome
}

// StructuralFailures counts cases whose emitted graph violates an invariant.
func (r Report) StructuralFailures() int {
	count := 0
	for _, outcome := range r.Outcomes {
		if outcome.Err != nil || len(outcome.StructuralFailures) > 0 {
			count++
		}
	}
	return count
}

// ContentFailures counts cases that compiled cleanly but did not fulfil the request.
func (r Report) ContentFailures() int {
	count := 0
	for _, outcome := range r.Outcomes {
		if len(outcome.ContentFailures) > 0 {
			count++
		}
	}
	return count
}

// FirstAttemptClean counts cases solved with a single model call.
func (r Report) FirstAttemptClean() int {
	count := 0
	for _, outcome := range r.Outcomes {
		if outcome.Clean() && outcome.Attempts == 1 {
			count++
		}
	}
	return count
}

// TotalAttempts sums the model calls used across the run.
func (r Report) TotalAttempts() int {
	total := 0
	for _, outcome := range r.Outcomes {
		total += outcome.Attempts
	}
	return total
}

// Summary renders a compact human-readable report.
func (r Report) Summary() string {
	var b strings.Builder
	mode := "mock (structural only)"
	if r.Live {
		mode = "live (structural + content)"
	}

	total := len(r.Outcomes)
	b.WriteString(fmt.Sprintf(
		"copilot eval [%s]: %d cases | structural failures %d | content failures %d | clean on first attempt %d | total model calls %d\n",
		mode, total, r.StructuralFailures(), r.ContentFailures(), r.FirstAttemptClean(), r.TotalAttempts()))

	for _, outcome := range r.Outcomes {
		status := "ok"
		switch {
		case outcome.Err != nil:
			status = "error"
		case len(outcome.StructuralFailures) > 0:
			status = "invalid"
		case len(outcome.ContentFailures) > 0:
			status = "mismatch"
		}

		b.WriteString(fmt.Sprintf(
			"  - %-28s %-8s attempts=%d nodes=%d edges=%d\n",
			outcome.Case.Name, status, outcome.Attempts, nodeCount(outcome), edgeCount(outcome)))

		if outcome.Err != nil {
			b.WriteString(fmt.Sprintf("      erro: %v\n", outcome.Err))
		}
		for _, failure := range outcome.StructuralFailures {
			b.WriteString(fmt.Sprintf("      estrutural: %s\n", failure))
		}
		for _, failure := range outcome.ContentFailures {
			b.WriteString(fmt.Sprintf("      conteudo: %s\n", failure))
		}
	}

	return b.String()
}

// Run executes every case against a service bound to the given client and returns the report.
//
// The same harness runs in unit mode (rule-based mock) and in live mode (real provider); only the
// content assertions are gated by the live flag.
func Run(ctx context.Context, client domain.ILLMClient, cases []Case, live bool) Report {
	counter := &countingClient{inner: client}
	service := ai_assistant.NewServiceWithClient(nil, counter)

	graphValidator := validator.NewGraphValidator()
	report := Report{Live: live}

	for _, testCase := range cases {
		before := counter.Calls()

		eventChan := make(chan domain.StreamEvent, 512)
		err := service.ProcessChatStream(ctx, 1, domain.AssistantChatRequest{
			Prompt:      testCase.Prompt,
			WorkspaceID: testCase.WorkspaceID,
			WorkflowID:  "",
		}, eventChan)

		var graph *domain.GeneratedWorkflowGraph
		for event := range eventChan {
			if event.Type == domain.EventCompleted {
				if completed, ok := event.Payload.(*domain.GeneratedWorkflowGraph); ok {
					graph = completed
				}
			}
		}

		outcome := Outcome{
			Case:     testCase,
			Graph:    graph,
			Attempts: counter.Calls() - before,
			Err:      err,
		}

		if graph != nil {
			outcome.Issues = graphValidator.Validate(graph, testCase.WorkspaceID)
			outcome.StructuralFailures = CheckStructure(graph, outcome.Issues, testCase.WorkspaceID)
			if live {
				outcome.ContentFailures = CheckContent(graph, testCase)
			}
		} else if err == nil {
			outcome.StructuralFailures = append(outcome.StructuralFailures, "nenhum grafo foi emitido")
		}

		report.Outcomes = append(report.Outcomes, outcome)
	}

	return report
}

// CheckStructure verifies the invariants every emitted workflow must satisfy.
func CheckStructure(graph *domain.GeneratedWorkflowGraph, issues []domain.ValidationError, workspaceID string) []string {
	failures := make([]string, 0)
	if graph == nil {
		return append(failures, "grafo nulo")
	}

	// 1. No blocking finding from the deterministic validator.
	blocking := domain.BlockingIssues(issues)
	sort.Slice(blocking, func(i, j int) bool { return blocking[i].Code < blocking[j].Code })
	for _, issue := range blocking {
		failures = append(failures, fmt.Sprintf("%s: %s", issue.Code, issue.Message))
	}

	// 2. Every node type must be registered (independent of the validator).
	for _, node := range graph.Nodes {
		if !node_definition.IsTypeAllowed(node.Type, workspaceID) {
			failures = append(failures, fmt.Sprintf("tipo não registado: %s", node.Type))
		}
	}

	// 3. Exactly one trigger.
	triggers := 0
	for _, node := range graph.Nodes {
		if strings.Contains(strings.ToUpper(node.Type), "TRIGGER") {
			triggers++
		}
	}
	if triggers == 0 {
		failures = append(failures, "nenhum nó de trigger")
	}

	// 4. Unique, non-empty context keys.
	seen := make(map[string]bool, len(graph.Nodes))
	for _, node := range graph.Nodes {
		name, _ := node.Data["variableName"].(string)
		if name == "" {
			failures = append(failures, fmt.Sprintf("nó sem variableName: %s", node.Type))
			continue
		}
		if seen[name] {
			failures = append(failures, fmt.Sprintf("variableName duplicado: %s", name))
		}
		seen[name] = true
	}

	// 5. Edges must reference existing nodes.
	exists := make(map[string]bool, len(graph.Nodes))
	for _, node := range graph.Nodes {
		exists[node.ID] = true
	}
	for _, edge := range graph.Edges {
		if !exists[edge.Source] || !exists[edge.Target] {
			failures = append(failures, fmt.Sprintf("ligação órfã: %s -> %s", edge.Source, edge.Target))
		}
	}

	// 6. Every step of a multi-node flow must participate in the flow.
	//
	// Satellite nodes (models, memory, tools) are sources, so they are never targets of a forward
	// traversal; they are validated by requiring that the node they feed is itself reachable.
	if len(graph.Nodes) > 1 {
		reachable := reachableFromTrigger(graph)
		targets := make(map[string][]string, len(graph.Nodes))
		for _, edge := range graph.Edges {
			targets[edge.Source] = append(targets[edge.Source], edge.Target)
		}

		for _, node := range graph.Nodes {
			if reachable[node.ID] || strings.Contains(strings.ToUpper(node.Type), "TRIGGER") {
				continue
			}

			if plan.IsSatelliteNodeType(node.Type) {
				attached := false
				for _, target := range targets[node.ID] {
					if reachable[target] {
						attached = true
						break
					}
				}
				if attached {
					continue
				}
				failures = append(failures, fmt.Sprintf(
					"nó satélite não ligado a um agente alcançável: %s (%s)", node.Name, node.Type))
				continue
			}

			failures = append(failures, fmt.Sprintf("nó inalcançável: %s (%s)", node.Name, node.Type))
		}
	}

	return failures
}

// CheckContent verifies that the emitted graph fulfils the request (live mode only).
func CheckContent(graph *domain.GeneratedWorkflowGraph, testCase Case) []string {
	failures := make([]string, 0)
	if graph == nil {
		return append(failures, "grafo nulo")
	}

	present := make(map[string]bool, len(graph.Nodes))
	for _, node := range graph.Nodes {
		present[node.Type] = true
	}

	for _, expected := range testCase.ExpectAll {
		if !present[expected] {
			failures = append(failures, fmt.Sprintf("esperado nó %s", expected))
		}
	}

	for _, group := range testCase.ExpectAny {
		found := false
		for _, candidate := range group {
			if present[candidate] {
				found = true
				break
			}
		}
		if !found {
			failures = append(failures, fmt.Sprintf("esperado pelo menos um de %v", group))
		}
	}

	for _, forbidden := range testCase.Forbid {
		if present[forbidden] {
			failures = append(failures, fmt.Sprintf("nó proibido presente: %s", forbidden))
		}
	}

	return failures
}

func reachableFromTrigger(graph *domain.GeneratedWorkflowGraph) map[string]bool {
	adjacency := make(map[string][]string, len(graph.Nodes))
	for _, edge := range graph.Edges {
		adjacency[edge.Source] = append(adjacency[edge.Source], edge.Target)
	}

	reachable := make(map[string]bool, len(graph.Nodes))
	queue := make([]string, 0, len(graph.Nodes))

	for _, node := range graph.Nodes {
		if strings.Contains(strings.ToUpper(node.Type), "TRIGGER") {
			reachable[node.ID] = true
			queue = append(queue, node.ID)
		}
	}

	// Sub-node sockets run backwards relative to the flow: a model, a memory or an inline
	// specialist feeds an agent, so its edge points into the agent instead of out of it. A node
	// plugged into an agent the flow already reaches belongs to the automation, so it is marked
	// reachable and the forward walk resumes from it.
	//
	// The two steps feed each other (a specialist's own model is another sub-node socket), so this
	// runs to a fixed point.
	for changed := true; changed; {
		changed = false

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			for _, next := range adjacency[current] {
				if reachable[next] {
					continue
				}
				reachable[next] = true
				queue = append(queue, next)
				changed = true
			}
		}

		for _, edge := range graph.Edges {
			if reachable[edge.Source] || !reachable[edge.Target] {
				continue
			}
			if plan.SatelliteTargetHandle(edge.TargetHandle) == "main" {
				continue
			}
			reachable[edge.Source] = true
			queue = append(queue, edge.Source)
			changed = true
		}
	}

	return reachable
}

func nodeCount(outcome Outcome) int {
	if outcome.Graph == nil {
		return 0
	}
	return len(outcome.Graph.Nodes)
}

func edgeCount(outcome Outcome) int {
	if outcome.Graph == nil {
		return 0
	}
	return len(outcome.Graph.Edges)
}

// countingClient wraps any client to count model calls and to forward optional capabilities.
type countingClient struct {
	inner domain.ILLMClient
	calls int
}

// Calls reports how many completions were requested.
func (c *countingClient) Calls() int { return c.calls }

// SupportsJSONSchema forwards schema support to the wrapped client when available.
func (c *countingClient) SupportsJSONSchema() bool {
	if capable, ok := c.inner.(domain.IJSONSchemaCapable); ok {
		return capable.SupportsJSONSchema()
	}
	return false
}

// SupportsToolCalling forwards tool-calling support to the wrapped client when available.
func (c *countingClient) SupportsToolCalling() bool {
	if capable, ok := c.inner.(domain.IToolCallingClient); ok {
		return capable.SupportsToolCalling()
	}
	return false
}

func (c *countingClient) StreamCompletion(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	onChunk func(chunk string) error,
	opts ...domain.CompletionOptions,
) (string, error) {
	c.calls++
	return c.inner.StreamCompletion(ctx, systemPrompt, messages, onChunk, opts...)
}

func (c *countingClient) StreamCompletionWithTools(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	tools []domain.ToolDefinition,
	onChunk func(chunk string) error,
) (string, []domain.ToolCall, error) {
	capable, ok := c.inner.(domain.IToolCallingClient)
	if !ok {
		return "", nil, fmt.Errorf("cliente não suporta tool calling")
	}
	c.calls++
	return capable.StreamCompletionWithTools(ctx, systemPrompt, messages, tools, onChunk)
}
