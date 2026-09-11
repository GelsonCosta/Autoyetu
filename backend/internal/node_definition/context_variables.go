package node_definition

import (
	"strconv"
	"strings"
)

// ReservedContextVariables lists the identifiers the execution engine publishes itself. A node
// variableName must never collide with one of these, and expressions may always reference them.
var ReservedContextVariables = map[string]bool{
	"self": true, "items": true, "webhook": true, "index": true, "item": true,
	"merged": true, "ifResult": true, "switchValue": true, "matchedCase": true,
	"approved": true, "logs": true, "count": true, "response": true, "model": true,
	"prompt": true, "rawResponse": true, "timestamp": true, "execution_type": true,
	"httpResponse": true, "polling_empty": true, "aggregatedList": true, "value": true,
	"sum": true, "min": true, "max": true, "average": true, "formattedDate": true,
	"iso": true, "unix": true, "passed": true, "error": true, "errorMessage": true,
	"runIndex": true, "executionID": true, "resumeApproved": true, "childExecutionID": true,
}

// SanitizeVariableName reduces an arbitrary string to a safe context identifier
// (letters and digits only, at most 20 characters).
func SanitizeVariableName(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimLeft(value, "_")

	var sb strings.Builder
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			sb.WriteRune(r)
		}
	}

	result := sb.String()
	if len(result) > 20 {
		result = result[:20]
	}
	return result
}

// UniqueVariableName returns a context identifier that is neither reserved nor already taken.
// The used set is updated with the returned name.
func UniqueVariableName(requested string, fallbackBase string, used map[string]bool) string {
	base := SanitizeVariableName(requested)
	if base == "" || ReservedContextVariables[base] || strings.HasPrefix(base, "__") {
		base = SanitizeVariableName(fallbackBase)
	}
	if base == "" || strings.HasPrefix(base, "__") {
		base = "passo"
	}
	if ReservedContextVariables[base] {
		base = base + "Node"
	}

	name := base
	counter := 1
	for used[name] || ReservedContextVariables[name] {
		counter++
		name = base + strconv.Itoa(counter)
	}

	used[name] = true
	return name
}
