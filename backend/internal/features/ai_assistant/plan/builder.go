package plan

import (
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/google/uuid"
)

// Builder materializes a plan draft into a graph, deriving everything mechanical from the registry.
//
// The builder is pure: it never persists anything. Child workflows proposed by the plan are kept
// as specs plus an index on the referencing node, and are only created when the user applies the
// plan — so discarding a generated plan leaves no orphan workflows behind.
type Builder struct {
	WorkspaceID string
}

// variableNameBases gives readable, deterministic context keys per node type. Values must not
// collide with node_definition.ReservedContextVariables.
var variableNameBases = map[string]string{
	"MANUAL_TRIGGER":           "manualTrigger",
	"WEBHOOK_TRIGGER":          "webhookTrigger",
	"CRON_TRIGGER":             "scheduleTrigger",
	"POLLING_TRIGGER":          "pollingTrigger",
	"CHAT_TRIGGER":             "chatTrigger",
	"CALLED_BY_AGENT_TRIGGER":  "chamadoPorAgente",
	"HTTP_REQUEST":             "httpRequest",
	"IF":                       "condicao",
	"FILTER":                   "filtro",
	"SWITCH":                   "switchNode",
	"LOOP":                     "loopNode",
	"LOOP_OVER_ITEMS":          "loopItens",
	"MERGE":                    "merge",
	"EDIT_FIELDS":              "editFields",
	"AGGREGATE":                "agregado",
	"SORT":                     "ordenado",
	"LIMIT":                    "limitado",
	"REMOVE_DUPLICATES":        "semDuplicados",
	"AI_AGENT":                 "agente",
	"AI_TOOL_AGENT":            "subAgente",
	"AI_MEMORY_WINDOW_BUFFER":  "memoria",
	"AI_MEMORY_SUMMARY_BUFFER": "memoria",
	"GOOGLE_SHEETS_APPEND_ROW": "planilha",
	"GOOGLE_SHEETS_UPDATE_ROW": "planilha",
	"SLACK_SEND_MESSAGE":       "slack",
	"GMAIL_SEND":               "gmail",
	"TELEGRAM_SEND_MESSAGE":    "telegram",
	"WHATSAPP_SEND_MESSAGE":    "whatsapp",
	"DISCORD_SEND_MESSAGE":     "discord",
	"RESPOND_WEBHOOK":          "resposta",
	"WAIT":                     "espera",
	"WAIT_APPROVAL":            "aprovacao",
	"CODE":                     "codigo",
	"CUSTOM_CODE":              "codigo",
}

// Build compiles a draft into a materialized graph plus any blocking findings detected while
// resolving capabilities and connections.
func (b *Builder) Build(draft *Draft) (*domain.GeneratedWorkflowGraph, []domain.ValidationError) {
	if draft == nil {
		return nil, nil
	}

	if len(draft.Steps) == 0 {
		return b.buildLegacy(draft), nil
	}

	issues := make([]domain.ValidationError, 0)
	usedVariables := make(map[string]bool, len(draft.Steps))
	seenIDs := make(map[string]bool, len(draft.Steps))
	nodes := make([]domain.GeneratedNode, 0, len(draft.Steps))

	for index, step := range draft.Steps {
		stepID := strings.TrimSpace(step.ID)
		if stepID == "" {
			stepID = fmt.Sprintf("step_%d", index+1)
		}
		if seenIDs[stepID] {
			duplicate := stepID
			stepID = fmt.Sprintf("%s_%d", stepID, index+1)
			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeEdgeInvalid,
				Severity: domain.SeverityWarning,
				NodeID:   duplicate,
				Field:    "id",
				Message: fmt.Sprintf(
					"o identificador de passo '%s' estava duplicado e foi renomeado para '%s'.",
					duplicate, stepID),
			})
		}
		seenIDs[stepID] = true

		nodeType := b.resolveStepType(step, stepID, &issues)

		desc, hasDescriptor := node_definition.GetGlobalDescriptor(nodeType)
		data := make(map[string]any, len(step.Params)+4)
		for key, value := range step.Params {
			data[key] = value
		}

		label := firstNonEmpty(step.Label, step.Purpose)
		if label == "" && hasDescriptor {
			label = desc.DisplayName
		}
		if label == "" {
			label = nodeType
		}
		if _, exists := data["label"]; !exists {
			data["label"] = label
		}
		if _, exists := data["status"]; !exists {
			data["status"] = "initial"
		}

		// Deterministic defaults: descriptor-wide first, then per-property declarations.
		if hasDescriptor {
			for key, value := range desc.Defaults {
				if _, exists := data[key]; !exists {
					data[key] = value
				}
			}
			for _, prop := range desc.Properties {
				if prop.Default == nil {
					continue
				}
				if value, exists := data[prop.Name]; exists && value != nil && value != "" {
					continue
				}
				data[prop.Name] = prop.Default
			}
		}

		data["variableName"] = node_definition.UniqueVariableName(
			step.VariableName, variableNameBase(nodeType), usedVariables)

		subWorkflowIndex := step.SubWorkflowIndex
		if subWorkflowIndex != nil {
			if *subWorkflowIndex < 0 || *subWorkflowIndex >= len(draft.SubWorkflows) {
				issues = append(issues, domain.ValidationError{
					Code:     domain.CodeEdgeInvalid,
					Severity: domain.SeverityError,
					NodeID:   stepID,
					Field:    "subWorkflowIndex",
					Message: fmt.Sprintf(
						"o passo '%s' referencia o sub-workflow %d, que não existe em 'subWorkflows'.",
						stepID, *subWorkflowIndex),
					Hint: "O índice tem de apontar para uma entrada do array 'subWorkflows'.",
				})
				subWorkflowIndex = nil
			} else {
				data["mode"] = "subworkflow"
			}
		}

		nodes = append(nodes, domain.GeneratedNode{
			ID:               stepID,
			Type:             nodeType,
			Name:             label,
			Data:             data,
			IsSubAgent:       nodeType == "AI_TOOL_AGENT",
			SubWorkflowIndex: subWorkflowIndex,
		})
	}

	edges, edgeIssues := b.buildEdges(draft.Connections, nodes, len(draft.Steps))
	issues = append(issues, edgeIssues...)

	graph := &domain.GeneratedWorkflowGraph{
		Thinking:         draft.Thinking,
		Explanation:      draft.Explanation,
		ArchitectureType: draft.ArchitectureType,
		SubWorkflowSpecs: draft.SubWorkflows,
		Nodes:            nodes,
		Edges:            edges,
		Warnings:         make([]string, 0),
	}
	graph.ArchitectureType = defaultArchitecture(graph.ArchitectureType, len(draft.SubWorkflows))

	return graph, issues
}

// resolveStepType maps a capability (or a literal type) to a registered node type. Unresolvable
// capabilities are reported as blocking findings while the node keeps its declared name so the
// repair prompt and the user can see what was intended.
func (b *Builder) resolveStepType(
	step Step,
	stepID string,
	issues *[]domain.ValidationError,
) string {
	capability := strings.TrimSpace(step.EffectiveCapability())
	if capability == "" {
		*issues = append(*issues, domain.ValidationError{
			Code:     domain.CodeNodeTypeUnknown,
			Severity: domain.SeverityError,
			NodeID:   stepID,
			Message:  "um passo do plano não declara 'capability'.",
			Hint:     "Cada passo precisa de uma capability (ex: HTTP_REQUEST, NOTIFY_SLACK, LOGIC_IF).",
		})
		return "CUSTOM_NODE"
	}

	if nodeType, ok := ResolveCapability(capability, b.WorkspaceID); ok {
		return nodeType
	}

	*issues = append(*issues, domain.ValidationError{
		Code:     domain.CodeNodeTypeUnknown,
		Severity: domain.SeverityError,
		NodeID:   stepID,
		NodeType: capability,
		Message: fmt.Sprintf(
			"o passo '%s' usa a capability '%s', que não corresponde a nenhum nó disponível neste workspace.",
			stepID, capability),
		Hint:    "Usa uma capability da lista permitida ou o identificador exato de um tipo de nó.",
		Allowed: SuggestCapabilities(capability, b.WorkspaceID, 6),
	})

	return capability
}

// buildEdges materializes connections. When the model omits them entirely, a linear chain over the
// non-satellite steps is inferred, which removes the "model forgot the edges" failure class.
func (b *Builder) buildEdges(
	connections []Connection,
	nodes []domain.GeneratedNode,
	stepCount int,
) ([]domain.GeneratedEdge, []domain.ValidationError) {
	exists := make(map[string]bool, len(nodes))
	for _, node := range nodes {
		exists[node.ID] = true
	}

	issues := make([]domain.ValidationError, 0)
	edges := make([]domain.GeneratedEdge, 0, len(connections))

	if len(connections) == 0 && stepCount > 1 {
		previous := ""
		for _, node := range nodes {
			if IsSatelliteNodeType(node.Type) {
				continue
			}
			if previous != "" {
				edges = append(edges, domain.GeneratedEdge{
					ID:           uuid.New().String(),
					Source:       previous,
					Target:       node.ID,
					SourceHandle: "main",
					TargetHandle: "main",
				})
			}
			previous = node.ID
		}

		if len(edges) > 0 {
			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeEdgeInvalid,
				Severity: domain.SeverityWarning,
				Message:  "o plano não declarou ligações; foi inferida uma sequência linear pela ordem dos passos.",
				Hint:     "Declara explicitamente o campo 'connections' para controlar ramificações.",
			})
		}
		return edges, issues
	}

	for _, connection := range connections {
		from := strings.TrimSpace(connection.From)
		to := strings.TrimSpace(connection.To)

		if !exists[from] || !exists[to] {
			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeEdgeInvalid,
				Severity: domain.SeverityError,
				Message: fmt.Sprintf(
					"a ligação '%s' -> '%s' referencia um passo inexistente.",
					from, to),
				Hint: "As ligações só podem usar os 'id' declarados em 'steps'.",
			})
			continue
		}

		handle := strings.TrimSpace(connection.Branch)
		if handle == "" {
			handle = "main"
		}

		edges = append(edges, domain.GeneratedEdge{
			ID:           uuid.New().String(),
			Source:       from,
			Target:       to,
			SourceHandle: handle,
			TargetHandle: "main",
		})
	}

	return edges, issues
}

// buildLegacy compiles the pre-IR contract (already materialized nodes and edges).
func (b *Builder) buildLegacy(draft *Draft) *domain.GeneratedWorkflowGraph {
	usedVariables := make(map[string]bool, len(draft.Nodes))
	nodes := make([]domain.GeneratedNode, 0, len(draft.Nodes))

	for _, node := range draft.Nodes {
		data := node.Data
		if data == nil {
			data = make(map[string]any)
		}

		requested, _ := data["variableName"].(string)
		if requested != "" {
			usedVariables[requested] = true
		}

		if node.SubWorkflowIndex != nil {
			data["mode"] = "subworkflow"
		}

		nodes = append(nodes, domain.GeneratedNode{
			ID:               node.ID,
			Type:             node.Type,
			Name:             node.Name,
			Data:             data,
			IsSubAgent:       node.Type == "AI_TOOL_AGENT",
			SubWorkflowIndex: node.SubWorkflowIndex,
		})
	}

	graph := &domain.GeneratedWorkflowGraph{
		Thinking:         draft.Thinking,
		Explanation:      draft.Explanation,
		ArchitectureType: draft.ArchitectureType,
		SubWorkflowSpecs: draft.SubWorkflows,
		Nodes:            nodes,
		Edges:            draft.Edges,
		Warnings:         make([]string, 0),
	}
	graph.ArchitectureType = defaultArchitecture(graph.ArchitectureType, len(draft.SubWorkflows))

	return graph
}

// IsSatelliteNodeType reports whether a node type attaches to an AI Agent instead of flowing
// linearly (models, memory, tools, vector stores, document loaders, embeddings).
func IsSatelliteNodeType(nodeType string) bool {
	if desc, ok := node_definition.GetGlobalDescriptor(nodeType); ok {
		switch desc.RootCategoryID {
		case "ai_models", "ai_memory", "ai_tools", "ai_vector_stores", "ai_documents", "ai_embeddings":
			return true
		}
	}

	upper := strings.ToUpper(nodeType)
	return strings.HasSuffix(upper, "_CHAT_MODEL") ||
		strings.HasPrefix(upper, "AI_MODEL_") ||
		strings.HasPrefix(upper, "AI_MEMORY_") ||
		strings.HasPrefix(upper, "AI_TOOL_") ||
		strings.HasPrefix(upper, "AI_VECTOR_STORE_") ||
		strings.HasPrefix(upper, "AI_EMBEDDINGS_") ||
		strings.HasPrefix(upper, "AI_DOCUMENT_LOADER_")
}

func variableNameBase(nodeType string) string {
	if base, ok := variableNameBases[nodeType]; ok {
		return base
	}
	if desc, ok := node_definition.GetGlobalDescriptor(nodeType); ok {
		if base, ok := variableNameBases[desc.Type]; ok {
			return base
		}
		return desc.DisplayName
	}
	return nodeType
}

func defaultArchitecture(current domain.ArchitectureType, subWorkflowCount int) domain.ArchitectureType {
	// "multi_agent_inline" was removed from the product: specialists always live in an isolated
	// sub-workflow. Older prompts or stored plans may still carry the value, so it is normalised
	// instead of leaking into the canvas.
	if current == "multi_agent_inline" {
		return domain.ArchMultiAgentSubWorkflow
	}
	if current != "" {
		return current
	}
	if subWorkflowCount > 0 {
		return domain.ArchMultiAgentSubWorkflow
	}
	return domain.ArchDeterministic
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
