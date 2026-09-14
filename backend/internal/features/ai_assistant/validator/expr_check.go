package validator

import (
	"fmt"
	"sort"
	"strings"

	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/parser"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// identifierCollector accumulates the free identifiers of an expression AST.
//
// Note that in expr-lang a "$name" token is parsed as a regular identifier whose value keeps the
// sigil, which is why "$codigoRegistos" shows up as an unknown name at runtime instead of a syntax
// error.
type identifierCollector struct {
	names map[string]bool
}

func (c *identifierCollector) Visit(node *ast.Node) {
	if identifier, ok := (*node).(*ast.IdentifierNode); ok {
		c.names[identifier.Value] = true
	}
}

// validExpressionPointers are the $-prefixed identifiers the engine exposes to expressions.
// if_node.go builds its environment with "$context" plus every plain context key.
var validExpressionPointers = map[string]bool{
	"$context": true,
}

// extractExpressionSymbols returns the free identifiers of an expression.
func extractExpressionSymbols(expression string) (map[string]bool, error) {
	tree, err := parser.Parse(expression)
	if err != nil {
		return nil, err
	}

	collector := &identifierCollector{names: make(map[string]bool)}

	// ast.Walk panics on unknown node types; a parser upgrade must never take down the API.
	func() {
		defer func() { _ = recover() }()
		root := ast.Node(tree.Node)
		ast.Walk(&root, collector)
	}()

	return collector.names, nil
}

// extractIdentifiers is the simple entry point used by tests and callers that only need the names.
func extractIdentifiers(expression string) (map[string]bool, error) {
	return extractExpressionSymbols(expression)
}

// stripTemplateBraces mirrors the runtime's cleanExpr so generation-time validation sees
// exactly the expression the engine will compile.
func stripTemplateBraces(expression string) string {
	expression = strings.TrimSpace(expression)
	if strings.Contains(expression, "{{") {
		expression = strings.ReplaceAll(expression, "{{", "")
		expression = strings.ReplaceAll(expression, "}}", "")
		expression = strings.TrimSpace(expression)
	}

	// The runtime also unwraps a fully back-quoted expression.
	if len(expression) >= 2 && strings.HasPrefix(expression, "`") && strings.HasSuffix(expression, "`") {
		expression = strings.TrimSpace(expression[1 : len(expression)-1])
	}

	return expression
}

// expressionCapableTypes lists node types whose "condition" property is evaluated as an
// expr-lang expression at runtime.
var expressionCapableTypes = map[string]bool{
	"IF":     true,
	"FILTER": true,
}

// nodeLocalSymbols returns identifiers injected by the executor itself for a node type.
func nodeLocalSymbols(nodeType string) map[string]bool {
	switch nodeType {
	case "FILTER":
		return map[string]bool{"item": true, "index": true}
	case "LOOP", "LOOP_OVER_ITEMS":
		return map[string]bool{"item": true, "index": true}
	default:
		return nil
	}
}

// buildAncestorSymbols computes, for every node, the identifiers that can exist in the runtime
// context when that node executes (trigger-provided names plus every upstream variableName).
func buildAncestorSymbols(graph *domain.GeneratedWorkflowGraph) map[string]map[string]bool {
	nodeByID := make(map[string]*domain.GeneratedNode, len(graph.Nodes))
	for i := range graph.Nodes {
		nodeByID[graph.Nodes[i].ID] = &graph.Nodes[i]
	}

	// Reverse flow adjacency (satellite sub-node edges are not execution flow).
	incoming := make(map[string][]string, len(graph.Nodes))
	for _, edge := range graph.Edges {
		if isSatelliteEdge(edge) {
			continue
		}
		if _, ok := nodeByID[edge.Source]; !ok {
			continue
		}
		if _, ok := nodeByID[edge.Target]; !ok {
			continue
		}
		incoming[edge.Target] = append(incoming[edge.Target], edge.Source)
	}

	base := make(map[string]bool, len(reservedVariables))
	for name := range reservedVariables {
		base[name] = true
	}

	symbols := make(map[string]map[string]bool, len(graph.Nodes))
	for id := range nodeByID {
		available := make(map[string]bool, 16)
		for name := range base {
			available[name] = true
		}

		// Walk upstream breadth-first, guarding against cycles.
		visited := map[string]bool{id: true}
		queue := append([]string{}, incoming[id]...)
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			if visited[current] {
				continue
			}
			visited[current] = true

			if upstream, ok := nodeByID[current]; ok {
				if varName, ok := upstream.Data["variableName"].(string); ok && varName != "" {
					available[varName] = true
				}
				if upstream.Type == "MANUAL_TRIGGER" {
					available["manualTrigger"] = true
				}
			}

			queue = append(queue, incoming[current]...)
		}

		symbols[id] = available
	}

	return symbols
}

// validateExpressions pre-compiles every expr-lang expression of the graph and verifies that the
// identifiers it references are actually available at that point of the execution flow.
// This is what turns runtime failures (e.g. "steps.x is not defined") into generation-time errors.
func validateExpressions(graph *domain.GeneratedWorkflowGraph, workspaceID string) []domain.ValidationError {
	if graph == nil {
		return nil
	}

	issues := make([]domain.ValidationError, 0)
	symbolsByNode := buildAncestorSymbols(graph)
	publishers := buildPublishers(graph)

	for i := range graph.Nodes {
		node := &graph.Nodes[i]

		desc, hasDesc := node_definition.GetGlobalDescriptor(node.Type)
		if !hasDesc {
			if !expressionCapableTypes[node.Type] {
				continue
			}
		} else if !descriptorHasExpressionField(desc) {
			continue
		}

		// Rule-based IF/FILTER nodes compare plain field paths, not expressions.
		if mode, ok := node.Data["mode"].(string); ok && mode == "rules" {
			continue
		}

		rawCondition, _ := node.Data["condition"].(string)
		rawCondition = strings.TrimSpace(rawCondition)

		if rawCondition == "" {
			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeMissingRequired,
				Severity: domain.SeverityError,
				NodeID:   node.ID,
				NodeType: node.Type,
				Field:    "condition",
				Message: fmt.Sprintf(
					"o nó \"%s\" (%s) não tem condição definida.",
					nodeDisplayName(node), node.Type),
				Hint: "Define data.condition com uma expressão que devolva verdadeiro/falso.",
			})
			continue
		}

		expression := stripTemplateBraces(rawCondition)
		identifiers, err := extractExpressionSymbols(expression)
		available := symbolsByNode[node.ID]
		locals := nodeLocalSymbols(node.Type)

		if err != nil {
			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeExprSyntax,
				Severity: domain.SeverityError,
				NodeID:   node.ID,
				NodeType: node.Type,
				Field:    "condition",
				Message: fmt.Sprintf(
					"a condição do nó \"%s\" não é uma expressão válida: %s",
					nodeDisplayName(node), err.Error()),
				Hint: "Usa sintaxe expr-lang: variável.campo operador valor (ex: apiConsulta.status == 200).",
			})
			continue
		}

		// $-prefixed names are a template habit leaking into an expression. expr-lang parses
		// "$codigoRegistos" as an identifier, so the failure only appears at runtime as
		// "unknown name $codigoRegistos".
		invalidPointers := make([]string, 0, len(identifiers))
		for name := range identifiers {
			if strings.HasPrefix(name, "$") && !validExpressionPointers[name] {
				invalidPointers = append(invalidPointers, name)
			}
		}
		sort.Strings(invalidPointers)
		if len(invalidPointers) > 0 {
			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeUnknownVariable,
				Severity: domain.SeverityError,
				NodeID:   node.ID,
				NodeType: node.Type,
				Field:    "condition",
				Message: fmt.Sprintf(
					"a condição do nó \"%s\" usa %s. Em expressões de condição não se usa o prefixo '$' — "+
						"referencia a variável pelo nome, sem chavetas e sem '$'.",
					nodeDisplayName(node), quoteList(invalidPointers)),
				Hint:    "Ex.: codigoRegistos.count > 5 ou codigoRegistos.codigoRegistos[0].total > 5.",
				Allowed: limitedSymbols(available, locals, 20),
			})
			continue
		}

		unknown := make([]string, 0, len(identifiers))
		for name := range identifiers {
			if locals[name] || available[name] || validExpressionPointers[name] {
				continue
			}
			unknown = append(unknown, name)
		}
		sort.Strings(unknown)

		if len(unknown) > 0 {
			issues = append(issues, domain.ValidationError{
				Code:     domain.CodeUnknownVariable,
				Severity: domain.SeverityError,
				NodeID:   node.ID,
				NodeType: node.Type,
				Field:    "condition",
				Message: fmt.Sprintf(
					"a condição do nó \"%s\" usa %s, que não existe no contexto de execução.",
					nodeDisplayName(node), quoteList(unknown)),
				Hint:    "Referencia diretamente o variableName de um nó anterior, sem prefixo 'steps.'.",
				Allowed: limitedSymbols(available, locals, 20),
			})
		}

		// The roots are known; whether the fields below them exist is another matter entirely.
		issues = append(issues,
			unverifiedPathIssues(node, "condition", collectMemberPaths(expression), publishers)...)
	}

	return issues
}

// descriptorHasExpressionField reports whether a descriptor declares a "condition" property.
func descriptorHasExpressionField(desc node_definition.NodeDescriptor) bool {
	for _, prop := range desc.Properties {
		if prop.Name == "condition" {
			return true
		}
	}
	return false
}

func nodeDisplayName(node *domain.GeneratedNode) string {
	if node.Name != "" {
		return node.Name
	}
	if label, ok := node.Data["label"].(string); ok && label != "" {
		return label
	}
	return node.ID
}

func quoteList(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		quoted = append(quoted, "'"+value+"'")
	}
	return strings.Join(quoted, ", ")
}

// limitedSymbols returns a deterministic, sorted snapshot of the usable identifiers.
func limitedSymbols(available map[string]bool, locals map[string]bool, limit int) []string {
	names := make([]string, 0, len(available))
	for name := range available {
		if strings.HasPrefix(name, "__") || strings.HasPrefix(name, "$") {
			continue
		}
		names = append(names, name)
	}
	for name := range locals {
		names = append(names, name)
	}
	sort.Strings(names)

	if limit > 0 && len(names) > limit {
		names = names[:limit]
	}
	return names
}
