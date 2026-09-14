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

// This file covers the failure mode that costs the most: a field read inside a node whose published
// output shape nobody documented.
//
// The copilot is told the shape of six node types and nothing else. Every integration publishes
// whatever its provider returned, and the convention differs between them, so "<name>.data.amount"
// is a coin flip. Nothing catches it downstream: a template renders an unresolved expression as an
// empty string and a condition compares against nothing, both without an error — the workflow simply
// runs with a blank value. Warning at plan time is the only place where this can be said out loud.

// memberPaths collects, for each root identifier of an expression, the member chain read below it.
type memberPaths struct {
	paths map[string]string
}

func (c *memberPaths) Visit(node *ast.Node) {
	member, ok := (*node).(*ast.MemberNode)
	if !ok {
		return
	}

	root, path, ok := flattenMemberChain(member)
	if !ok || root == "" || path == "" {
		return
	}
	// The deepest chain per root is the one worth reporting.
	if current, seen := c.paths[root]; !seen || len(path) > len(current) {
		c.paths[root] = path
	}
}

// flattenMemberChain reduces a.b.c to ("a", "b.c"). Computed access (x[i]) is kept in the chain as
// "[…]" because the read is still deeper than the root, which is all this check cares about.
func flattenMemberChain(node ast.Node) (root string, path string, ok bool) {
	parts := make([]string, 0, 4)

	for {
		switch typed := node.(type) {
		case *ast.MemberNode:
			switch property := typed.Property.(type) {
			case *ast.StringNode:
				parts = append([]string{property.Value}, parts...)
			case *ast.IntegerNode:
				parts = append([]string{"[…]"}, parts...)
			default:
				parts = append([]string{"[…]"}, parts...)
			}
			node = typed.Node
		case *ast.IdentifierNode:
			return typed.Value, strings.Join(parts, "."), len(parts) > 0
		default:
			return "", "", false
		}
	}
}

// collectMemberPaths parses an expression and returns the member chain read on each root.
//
// A parse failure is not reported here: syntax is validated elsewhere, and this check must never be
// the reason a plan is rejected.
func collectMemberPaths(expression string) map[string]string {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return nil
	}

	tree, err := parser.Parse(expression)
	if err != nil {
		return nil
	}

	collector := &memberPaths{paths: make(map[string]string)}

	// ast.Walk panics on node types it does not know; a parser upgrade must never take down the API.
	func() {
		defer func() { _ = recover() }()
		root := ast.Node(tree.Node)
		ast.Walk(&root, collector)
	}()

	return collector.paths
}

// collectTemplatePaths merges the member paths of every {{ ... }} interpolation in a text field.
func collectTemplatePaths(text string) map[string]string {
	merged := make(map[string]string)

	for _, expression := range templateExpressions(text) {
		for root, path := range collectMemberPaths(expression) {
			if current, seen := merged[root]; !seen || len(path) > len(current) {
				merged[root] = path
			}
		}
	}

	return merged
}

// templateExpressions returns the text inside each {{ }} block.
func templateExpressions(text string) []string {
	expressions := make([]string, 0, 2)

	for offset := 0; offset < len(text); {
		open := strings.Index(text[offset:], "{{")
		if open < 0 {
			break
		}
		open += offset
		closeIndex := strings.Index(text[open:], "}}")
		if closeIndex < 0 {
			break
		}
		body := strings.TrimSpace(text[open+2 : open+closeIndex])
		if body != "" {
			expressions = append(expressions, body)
		}
		offset = open + closeIndex + 2
	}

	return expressions
}

// buildPublishers maps each variableName to the type of the node that publishes it. The compiler
// guarantees unique names per graph, so one flat map is enough.
func buildPublishers(graph *domain.GeneratedWorkflowGraph) map[string]string {
	publishers := make(map[string]string, len(graph.Nodes))
	for i := range graph.Nodes {
		node := &graph.Nodes[i]
		name, _ := node.Data["variableName"].(string)
		if name == "" {
			continue
		}
		publishers[name] = node.Type
	}
	return publishers
}

// unverifiedPathIssues warns about every field read inside a node whose shape is not documented.
func unverifiedPathIssues(
	node *domain.GeneratedNode,
	field string,
	paths map[string]string,
	publishers map[string]string,
) []domain.ValidationError {
	if len(paths) == 0 {
		return nil
	}

	roots := make([]string, 0, len(paths))
	for root := range paths {
		roots = append(roots, root)
	}
	sort.Strings(roots)

	issues := make([]domain.ValidationError, 0, len(roots))
	for _, root := range roots {
		publisherType, known := publishers[root]
		if !known || node_definition.DocumentsOutputShape(publisherType) {
			continue
		}

		issues = append(issues, domain.ValidationError{
			Code:     domain.CodeUnverifiedPath,
			Severity: domain.SeverityWarning,
			NodeID:   node.ID,
			NodeType: node.Type,
			Field:    field,
			Message: fmt.Sprintf(
				"não posso verificar \"%s.%s\": o nó que publica \"%s\" é do tipo %s, e as integrações "+
					"não declaram a forma da sua saída — cada uma embrulha a resposta do fornecedor à sua "+
					"maneira.",
				root, paths[root], root, publisherType),
			Hint: fmt.Sprintf(
				"Confirma numa execução (os valores reais aparecem no painel do nó) ou extrai o campo com "+
					"um nó Code que leia \"%s\". Se precisares do nó inteiro, escreve só \"%s\".",
				root, root),
		})
	}

	return issues
}

// validateTemplatePaths checks the {{ ... }} interpolations of every node's text fields.
func validateTemplatePaths(graph *domain.GeneratedWorkflowGraph) []domain.ValidationError {
	if graph == nil {
		return nil
	}

	publishers := buildPublishers(graph)
	issues := make([]domain.ValidationError, 0)

	for i := range graph.Nodes {
		node := &graph.Nodes[i]

		// A Code node's body is source code, not a template: braces there are the language's own.
		if node.Type == "CODE" || node.Type == "CUSTOM_CODE" {
			continue
		}

		fields := make([]string, 0, len(node.Data))
		for field := range node.Data {
			fields = append(fields, field)
		}
		sort.Strings(fields)

		for _, field := range fields {
			text, ok := node.Data[field].(string)
			if !ok || !strings.Contains(text, "{{") {
				continue
			}
			issues = append(issues,
				unverifiedPathIssues(node, field, collectTemplatePaths(text), publishers)...)
		}
	}

	return issues
}
