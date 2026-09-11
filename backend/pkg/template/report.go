package template

import (
	"fmt"
	"log"
	"sort"
	"strings"
)

// Reporter renders templates and remembers which expressions produced no value.
//
// Go templates run with missingkey=zero, so a path that does not exist in the context silently
// becomes an empty string: an email, a Slack message or an HTTP body is sent with blank holes and
// nothing in the logs. The reporter makes that visible — the value still renders empty (behaviour is
// unchanged) but the node logs which expressions came out blank, which is what turns "the email
// arrived empty" into "these three variables were missing".
type Reporter struct {
	findings map[string]string
	context  map[string]any
}

// NewReporter creates an empty reporter.
func NewReporter() *Reporter {
	return &Reporter{findings: make(map[string]string)}
}

// Render renders a template and records every expression that resolved to nothing.
func (r *Reporter) Render(templateStr string, context map[string]any) string {
	if r != nil && r.context == nil {
		r.context = context
	}

	rendered, err := Render(templateStr, context)
	if err != nil {
		// Rendering errors were already swallowed by callers before; keep the behaviour but make the
		// failure traceable.
		log.Printf("[template] falha ao renderizar (%v): %s", err, truncateForLog(templateStr))
		return ""
	}

	if r != nil {
		for expression, reason := range unresolvedExpressions(templateStr, context) {
			r.findings[expression] = reason
		}
	}

	return rendered
}

// Missing returns a human-readable finding per expression that produced no value, sorted for stable
// output. Expressions that failed outright (an index out of range on an empty array, a type error)
// carry their reason, because "the template errored" and "the variable was empty" need different
// fixes.
func (r *Reporter) Missing() []string {
	if r == nil || len(r.findings) == 0 {
		return nil
	}

	findings := make([]string, 0, len(r.findings))
	for expression, reason := range r.findings {
		if reason == "" {
			findings = append(findings, expression)
			continue
		}
		findings = append(findings, expression+" ("+reason+")")
	}
	sort.Strings(findings)
	return findings
}

// LogMissing writes a single warning line naming the node, if anything was unresolved.
func (r *Reporter) LogMissing(component string, nodeID string) {
	missing := r.Missing()
	if len(missing) == 0 {
		return
	}

	// Group by cause: four fields failing for the same reason should read as one line, not four.
	byCause := make(map[string][]string)
	causes := make([]string, 0)
	for expression, reason := range r.findings {
		if _, seen := byCause[reason]; !seen {
			causes = append(causes, reason)
		}
		byCause[reason] = append(byCause[reason], expression)
	}
	sort.Strings(causes)

	details := make([]string, 0, len(causes))
	for _, cause := range causes {
		expressions := byCause[cause]
		sort.Strings(expressions)

		shown := expressions
		suffix := ""
		if len(shown) > 3 {
			suffix = fmt.Sprintf(" (+%d)", len(shown)-3)
			shown = shown[:3]
		}

		label := strings.Join(shown, ", ") + suffix
		if cause == "" {
			details = append(details, label)
			continue
		}
		details = append(details, label+" — "+cause)
	}

	log.Printf(
		"[%s] nó %s: %d expressão(ões) sem valor. %s | chaves no contexto: %s",
		component, nodeID, len(missing), strings.Join(details, " / "), strings.Join(r.contextKeys(), ", "))
}

// contextKeys lists the top-level context symbols, without the engine's internal ones. Their presence
// is what tells "the node never published this" apart from "the path inside it is wrong".
func (r *Reporter) contextKeys() []string {
	if r == nil || len(r.context) == 0 {
		return []string{"(contexto vazio)"}
	}

	keys := make([]string, 0, len(r.context))
	for key := range r.context {
		if strings.HasPrefix(key, "__") || strings.HasPrefix(key, "$") {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	if len(keys) == 0 {
		return []string{"(só chaves internas)"}
	}
	return keys
}

// RenderReporting is the stateless variant, for callers that render a single template.
func RenderReporting(templateStr string, context map[string]any) (string, []string, error) {
	rendered, err := Render(templateStr, context)
	if err != nil {
		return "", nil, err
	}

	reporter := NewReporter()
	reporter.context = context
	for expression, reason := range unresolvedExpressions(templateStr, context) {
		reporter.findings[expression] = reason
	}
	return rendered, reporter.Missing(), nil
}

// unresolvedExpressions renders each "{{ ... }}" of a template on its own and returns the ones that
// came out empty, with the reason they did.
func unresolvedExpressions(templateStr string, context map[string]any) map[string]string {
	if !strings.Contains(templateStr, "{{") {
		return nil
	}

	seen := make(map[string]bool)
	unresolved := make(map[string]string)

	for _, match := range exprRegex.FindAllStringSubmatch(templateStr, -1) {
		if len(match) < 2 {
			continue
		}
		expression := strings.TrimSpace(match[1])
		if expression == "" || isTemplateDirective(expression) || seen[expression] {
			continue
		}
		seen[expression] = true

		value, err := Render("{{ "+expression+" }}", context)
		if err != nil {
			// A template that errors is not "empty": it is broken (an index on an empty array, a
			// comparison between incompatible types...). Reporting it is what turns a silently blank
			// email into an actionable message.
			unresolved[expression] = shortReason(err)
			continue
		}
		if strings.TrimSpace(value) != "" {
			continue
		}
		unresolved[expression] = reasonForEmpty(expression, context)
	}

	return unresolved
}

// reasonForEmpty explains why an expression produced nothing. The distinction matters: a missing root
// means the node that should publish it never ran (or ran without data), while an existing root that
// still resolves to nothing means the path inside it is wrong or the list was empty at that moment.
func reasonForEmpty(expression string, context map[string]any) string {
	root := firstPathSegment(expression)
	if root == "" {
		return ""
	}

	value, exists := context[root]
	if !exists {
		return "a raiz '" + root + "' não existe no contexto: o nó que a publica não correu ou não produziu dados"
	}

	// Some nodes (the Code node, for instance) publish their output map under their own variableName,
	// and that map *itself* carries the variableName as the key holding the payload. So the items end
	// up at "<var>.<var>[...]" and indexing "<var>[0]" finds nothing. This trap costs real debugging
	// time, so the report spells out the path that does work.
	if nested, ok := value.(map[string]any); ok {
		if _, hasNested := nested[root]; hasNested && !strings.HasPrefix(strings.TrimSpace(expression), root+"."+root) {
			return fmt.Sprintf(
				"a raiz '%s' existe, mas este caminho não devolveu valor. Este nó publica os itens em '%s.%s[...]' — usa esse caminho",
				root, root, root)
		}
	}

	return "a raiz '" + root + "' existe, mas este caminho não devolveu valor (lista vazia ou campo ausente)"
}

// firstPathSegment extracts the root symbol of a path such as "a.b[0].c" -> "a".
func firstPathSegment(expression string) string {
	trimmed := strings.TrimSpace(expression)
	if trimmed == "" {
		return ""
	}

	cut := strings.IndexAny(trimmed, ".[ ")
	if cut < 0 {
		return trimmed
	}
	return trimmed[:cut]
}

// shortReason keeps the first line of a template error, which is the descriptive one.
func shortReason(err error) string {
	message := err.Error()
	if index := strings.IndexByte(message, '\n'); index != -1 {
		message = message[:index]
	}
	return "erro: " + strings.TrimSpace(message)
}

// isTemplateDirective reports whether an expression is control flow rather than a value, so it is not
// mistaken for a missing variable.
func isTemplateDirective(expression string) bool {
	head := expression
	if index := strings.IndexAny(head, " \t"); index != -1 {
		head = head[:index]
	}
	switch strings.TrimPrefix(head, "-") {
	case "if", "else", "end", "range", "with", "define", "template", "block", "break", "continue":
		return true
	default:
		return false
	}
}

func truncateForLog(value string) string {
	const maxLength = 120
	trimmed := strings.TrimSpace(value)
	if len(trimmed) <= maxLength {
		return trimmed
	}
	return trimmed[:maxLength] + "..."
}
