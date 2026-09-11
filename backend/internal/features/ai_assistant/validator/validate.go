package validator

import (
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// Validate inspects a healed graph without mutating it and returns machine-actionable findings.
//
// Findings with SeverityError must be repaired before the graph is applied; warnings are shown to
// the user. The output feeds both the review panel and the LLM self-repair prompt.
func (gv *GraphValidator) Validate(graph *domain.GeneratedWorkflowGraph, workspaceID string) []domain.ValidationError {
	issues := make([]domain.ValidationError, 0)
	if graph == nil || len(graph.Nodes) == 0 {
		return issues
	}

	// Without a populated registry we cannot judge types; skip type-level validation instead of
	// rejecting every node.
	registryReady := len(node_definition.AllowedNodeTypes(workspaceID)) > 0

	nodeTypes := make(map[string]string, len(graph.Nodes))
	seenVariables := make(map[string]string, len(graph.Nodes))

	// Collected up front: a dynamic-selector field must never contain a reference into another
	// node's output, and detecting that needs the full set of context keys.
	nodeVariables := make(map[string]bool, len(graph.Nodes))
	for i := range graph.Nodes {
		if name, ok := graph.Nodes[i].Data["variableName"].(string); ok && name != "" {
			nodeVariables[name] = true
		}
	}

	for i := range graph.Nodes {
		node := &graph.Nodes[i]
		nodeTypes[node.ID] = node.Type

		if registryReady && !node_definition.IsTypeAllowed(node.Type, workspaceID) {
			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeNodeTypeUnknown,
				Severity: domain.SeverityError,
				NodeID:   node.ID,
				NodeType: node.Type,
				Message: fmt.Sprintf(
					"o nó \"%s\" usa o tipo \"%s\", que não existe no catálogo de nós.",
					nodeDisplayName(node), node.Type),
				Hint:    "Substitui por um dos tipos permitidos.",
				Allowed: node_definition.SuggestNodeTypes(node.Type, workspaceID, 5),
			})
			continue
		}

		desc, hasDesc := node_definition.GetGlobalDescriptor(node.Type)
		if hasDesc {
			issues = append(issues, validateRequiredProperties(node, desc, nodeVariables)...)
		}

		if varName, ok := node.Data["variableName"].(string); ok && varName != "" {
			if firstNodeID, duplicated := seenVariables[varName]; duplicated {
				issues = append(issues, domain.ValidationError{
					Code:     domain.CodeDuplicateVariable,
					Severity: domain.SeverityError,
					NodeID:   node.ID,
					NodeType: node.Type,
					Field:    "variableName",
					Message: fmt.Sprintf(
						"o variableName \"%s\" do nó \"%s\" já é usado pelo nó %s.",
						varName, nodeDisplayName(node), firstNodeID),
					Hint: "Cada nó precisa de um variableName único.",
				})
			} else {
				seenVariables[varName] = node.ID
			}
		}
	}

	if registryReady && !hasTriggerNode(graph) {
		issues = append(issues, domain.ValidationError{
			Code:     domain.CodeTriggerMissing,
			Severity: domain.SeverityError,
			Message:  "o workflow não tem nenhum nó de trigger.",
			Hint:     "Todo workflow deve começar por MANUAL_TRIGGER, WEBHOOK_TRIGGER, CRON_TRIGGER ou equivalente.",
		})
	}

	issues = append(issues, gv.validateEdges(graph, nodeTypes, registryReady)...)
	issues = append(issues, validateCycles(graph)...)
	issues = append(issues, validateBranches(graph, nodeTypes)...)
	issues = append(issues, validateExpressions(graph, workspaceID)...)

	return issues
}

// validateRequiredProperties reports required properties that are still empty after healing.
// Properties with conditional visibility (DisplayOptions) are skipped: their applicability
// depends on other runtime values we cannot evaluate deterministically here.
func validateRequiredProperties(
	node *domain.GeneratedNode,
	desc node_definition.NodeDescriptor,
	nodeVariables map[string]bool,
) []domain.ValidationError {
	issues := make([]domain.ValidationError, 0)

	for _, prop := range desc.Properties {
		if !prop.Required || prop.Name == "variableName" || prop.Name == "aiDescription" {
			continue
		}
		// Credential fields are bound deterministically after validation by the credential
		// resolver, which reports its own warnings when nothing matches.
		if prop.Type == "credential" || prop.Name == "credentialId" {
			continue
		}
		if prop.DisplayOptions != nil {
			continue
		}
		if prop.Name == "condition" {
			// Handled with a richer message by the expression validator.
			continue
		}

		value, exists := node.Data[prop.Name]
		hasValue := exists && value != nil && value != ""

		label := prop.DisplayName
		if label == "" {
			label = prop.Name
		}

		// Dynamic selectors (spreadsheet, channel, board, ...) can only be chosen by the user from
		// a live list, so the model cannot fill them.
		//
		// A value the model invented is worse than an empty field: it looks configured, runs with
		// the wrong resource, and forces a manual fix. Inventing is therefore an error; leaving the
		// field pending is the expected behaviour and only an action item.
		if prop.LoadOptions != nil || prop.Type == "resourceLocator" {
			if hasValue && looksLikeInventedSelectorValue(value, nodeVariables) {
				issues = append(issues, domain.ValidationError{
					Code:     domain.CodeMissingRequired,
					Severity: domain.SeverityError,
					NodeID:   node.ID,
					NodeType: node.Type,
					Field:    prop.Name,
					Message: fmt.Sprintf(
						"o nó \"%s\" (%s) tem um valor inventado em '%s' (\"%v\"). Este campo escolhe-se a partir da conta do utilizador.",
						nodeDisplayName(node), node.Type, label, value),
					Hint: "Obtém o valor real com get_field_options ou omite o campo para o utilizador escolher no painel.",
				})
				continue
			}

			if hasValue {
				// A real chosen value, or a template resolved at runtime.
				continue
			}

			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeMissingRequired,
				Severity: domain.SeverityWarning,
				NodeID:   node.ID,
				NodeType: node.Type,
				Field:    prop.Name,
				Message: fmt.Sprintf(
					"o nó \"%s\" (%s) precisa que escolhas '%s'.",
					nodeDisplayName(node), node.Type, label),
				Hint: fmt.Sprintf("Seleciona data.%s no painel do nó antes de executar.", prop.Name),
			})
			continue
		}

		if hasValue {
			continue
		}

		issues = append(issues, domain.ValidationError{
			Code:     domain.CodeMissingRequired,
			Severity: domain.SeverityError,
			NodeID:   node.ID,
			NodeType: node.Type,
			Field:    prop.Name,
			Message: fmt.Sprintf(
				"o nó \"%s\" (%s) não tem o campo obrigatório '%s' definido.",
				nodeDisplayName(node), node.Type, label),
			Hint: fmt.Sprintf("Preenche data.%s com um valor real.", prop.Name),
		})
	}

	return issues
}

// validateEdges verifies that connections reference existing nodes and known output handles.
func (gv *GraphValidator) validateEdges(
	graph *domain.GeneratedWorkflowGraph,
	nodeTypes map[string]string,
	registryReady bool,
) []domain.ValidationError {
	issues := make([]domain.ValidationError, 0)

	for _, edge := range graph.Edges {
		sourceType, sourceOk := nodeTypes[edge.Source]
		targetType, targetOk := nodeTypes[edge.Target]

		if !sourceOk || !targetOk {
			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeEdgeInvalid,
				Severity: domain.SeverityError,
				Message: fmt.Sprintf(
					"a conexão %s -> %s referencia um nó inexistente.",
					edge.Source, edge.Target),
				Hint: "Todas as conexões devem ligar nós declarados na lista 'nodes'.",
			})
			continue
		}

		if !registryReady || sourceType == "" {
			continue
		}

		desc, ok := node_definition.GetGlobalDescriptor(sourceType)
		if !ok || len(desc.Outputs) == 0 {
			continue
		}

		handle := edge.SourceHandle
		if handle == "" {
			handle = "main"
		}

		if !portExists(desc.Outputs, handle) && !isSatelliteSubNode(sourceType) {
			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeEdgeInvalid,
				Severity: domain.SeverityWarning,
				NodeID:   edge.Source,
				NodeType: sourceType,
				Field:    "sourceHandle",
				Message: fmt.Sprintf(
					"a saída '%s' do nó %s não existe em %s.",
					handle, sourceType, targetType),
				Hint:    "Usa uma das saídas declaradas pelo nó.",
				Allowed: portNames(desc.Outputs),
			})
		}
	}

	return issues
}

// validateCycles detects execution cycles in the main flow (satellite sub-node edges excluded).
func validateCycles(graph *domain.GeneratedWorkflowGraph) []domain.ValidationError {
	nodeTypes := make(map[string]string, len(graph.Nodes))
	for i := range graph.Nodes {
		nodeTypes[graph.Nodes[i].ID] = graph.Nodes[i].Type
	}

	adjacency := make(map[string][]string, len(graph.Nodes))
	for _, edge := range graph.Edges {
		if _, ok := nodeTypes[edge.Source]; !ok {
			continue
		}
		if _, ok := nodeTypes[edge.Target]; !ok {
			continue
		}
		if isSatelliteSubNode(edge.Source) || isSatelliteSubNode(edge.Target) {
			continue
		}
		adjacency[edge.Source] = append(adjacency[edge.Source], edge.Target)
	}

	const (
		white = 0
		gray  = 1
		black = 2
	)
	colors := make(map[string]int, len(nodeTypes))

	var stack []string
	var cyclePath []string

	var visit func(string) bool
	visit = func(id string) bool {
		colors[id] = gray
		stack = append(stack, id)

		for _, next := range adjacency[id] {
			switch colors[next] {
			case gray:
				// Found a back edge: extract the cycle from the current stack.
				for i := len(stack) - 1; i >= 0; i-- {
					cyclePath = append([]string{stack[i]}, cyclePath...)
					if stack[i] == next {
						break
					}
				}
				cyclePath = append(cyclePath, next)
				return true
			case white:
				if visit(next) {
					return true
				}
			}
		}

		stack = stack[:len(stack)-1]
		colors[id] = black
		return false
	}

	for _, node := range graph.Nodes {
		if colors[node.ID] != white {
			continue
		}
		if visit(node.ID) {
			return []domain.ValidationError{{
				Code:     domain.CodeCycleDetected,
				Severity: domain.SeverityError,
				Message: fmt.Sprintf(
					"o grafo contém um ciclo de execução (%s).",
					strings.Join(cyclePath, " -> ")),
				Hint: "Automações devem ser um DAG sem retorno ao mesmo nó. Usa nó LOOP para iterações.",
			}}
		}
	}

	return nil
}

// validateBranches warns when a branching node leaves one of its declared outputs dangling.
func validateBranches(graph *domain.GeneratedWorkflowGraph, nodeTypes map[string]string) []domain.ValidationError {
	issues := make([]domain.ValidationError, 0)
	outgoing := make(map[string]map[string]bool)

	for _, edge := range graph.Edges {
		if isSatelliteSubNode(edge.Source) || isSatelliteSubNode(edge.Target) {
			continue
		}
		if outgoing[edge.Source] == nil {
			outgoing[edge.Source] = make(map[string]bool)
		}
		handle := edge.SourceHandle
		if handle == "" {
			handle = "main"
		}
		outgoing[edge.Source][handle] = true
	}

	for i := range graph.Nodes {
		node := &graph.Nodes[i]
		if node.Type != "IF" {
			continue
		}

		handles := outgoing[node.ID]
		missing := make([]string, 0, 2)
		if !handles["true"] {
			missing = append(missing, "true")
		}
		if !handles["false"] {
			missing = append(missing, "false")
		}
		if len(missing) == 0 {
			continue
		}

		issues = append(issues, domain.ValidationError{
			Code:     domain.CodeBranchMissing,
			Severity: domain.SeverityWarning,
			NodeID:   node.ID,
			NodeType: node.Type,
			Message: fmt.Sprintf(
				"o nó IF \"%s\" não tem ramo(s) ligado(s): %s.",
				nodeDisplayName(node), strings.Join(missing, ", ")),
			Hint: "Liga as saídas 'true' e 'false' a passos seguintes (ou deixa vazio de forma intencional).",
		})
	}

	return issues
}

// inventedSelectorWords are the placeholder wordings models reach for when they have to fill a
// dynamic selector they cannot know. They are a strong signal that the value was not chosen from
// the user's account.
var inventedSelectorWords = []string{
	"sample", "exemplo", "example", "placeholder", "preencher", "por_preencher",
	"your_", "your-", "seu_", "tua_", "teu_", "minha_", "meu_",
	"coloque", "coloca_", "insira", "insere_", "substitui", "replace_this",
	"todo", "fixme", "dummy", "xxx", "foo", "bar", "abc123",
	"id_do_", "id_da_", "nome_do_", "nome_da_",
}

// knownDocSampleIDs are credentials/ids copied straight out of provider documentation; they are
// never valid in a real account.
var knownDocSampleIDs = map[string]bool{
	"1bximvs0xra5nfmdkvbdbzjgmuuqptlbs74ogve2upms": true, // Google Sheets doc sample
	"c0123456789":         true, // Slack doc sample channel
	"your-spreadsheet-id": true,
}

// looksLikeInventedSelectorValue reports whether a value of a dynamic selector was made up by the
// model instead of chosen from the user's account.
//
// Three shapes count as invented: placeholder wording, an id copied from provider documentation,
// and a bare path into another node's output (e.g. "apiConsulta.data") — the latter is the most
// common, because the model tries to wire an upstream node into a field that is a picker.
// Templates ({{ ... }}) are left alone: wiring a genuinely dynamic value into a picker is a valid
// advanced use, and the user can still replace it in the panel.
func looksLikeInventedSelectorValue(value any, nodeVariables map[string]bool) bool {
	text, ok := value.(string)
	if !ok {
		return false
	}
	text = strings.TrimSpace(text)
	if text == "" || strings.Contains(text, "{{") {
		return false
	}

	lowered := strings.ToLower(text)
	if knownDocSampleIDs[lowered] {
		return true
	}
	for _, word := range inventedSelectorWords {
		if strings.Contains(lowered, word) {
			return true
		}
	}

	// A dotted path whose first segment is a node variable in this graph is a wiring attempt, not
	// a resource id.
	if root, _, found := strings.Cut(text, "."); found {
		if nodeVariables[strings.TrimSpace(root)] {
			return true
		}
	}

	return false
}

func hasTriggerNode(graph *domain.GeneratedWorkflowGraph) bool {
	for i := range graph.Nodes {
		nodeType := strings.ToUpper(graph.Nodes[i].Type)
		if strings.Contains(nodeType, "TRIGGER") {
			return true
		}
		if desc, ok := node_definition.GetGlobalDescriptor(graph.Nodes[i].Type); ok && desc.IsTrigger {
			return true
		}
	}
	return false
}

func portExists(ports []node_definition.PortDef, handle string) bool {
	for _, port := range ports {
		if strings.EqualFold(port.Name, handle) {
			return true
		}
	}
	return false
}

func portNames(ports []node_definition.PortDef) []string {
	names := make([]string, 0, len(ports))
	for _, port := range ports {
		names = append(names, port.Name)
	}
	return names
}
