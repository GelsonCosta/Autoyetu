package node_definition

import (
	"sort"
	"strings"
)

// NodeTypeAliases maps commonly hallucinated, abbreviated or semantically equivalent node
// identifiers produced by LLMs to their canonical registered type.
//
// Keys MUST be normalized with NormalizeTypeKey.
var NodeTypeAliases = map[string]string{
	"GEMINI":               "GEMINI_CHAT_MODEL",
	"GOOGLE_GEMINI":        "GEMINI_CHAT_MODEL",
	"GEMINI_MODEL":         "GEMINI_CHAT_MODEL",
	"GEMINI_CHAT":          "GEMINI_CHAT_MODEL",
	"OPENAI":               "OPENAI_CHAT_MODEL",
	"OPENAI_MODEL":         "OPENAI_CHAT_MODEL",
	"GPT4":                 "OPENAI_CHAT_MODEL",
	"GPT_4":                "OPENAI_CHAT_MODEL",
	"DEEPSEEK":             "DEEPSEEK_CHAT_MODEL",
	"DEEPSEEK_CHAT":        "DEEPSEEK_CHAT_MODEL",
	"MEMORY":               "AI_MEMORY_WINDOW_BUFFER",
	"BUFFER_MEMORY":        "AI_MEMORY_WINDOW_BUFFER",
	"WINDOW_MEMORY":        "AI_MEMORY_WINDOW_BUFFER",
	// Multi-agent is inline: a specialist is a plain AI_AGENT wired into the supervisor's tool
	// socket, so the old sub-agent vocabulary resolves to the agent node itself.
	"SUBAGENT":             "AI_AGENT",
	"SUB_AGENT":            "AI_AGENT",
	"AGENT_TOOL":           "AI_AGENT",
	"AI_TOOL_AGENT":        "AI_AGENT",
	"AI_AGENT_TOOL":        "AI_AGENT",
	"CONDITION":            "IF",
	"BRANCH":               "IF",
	"IF_CONDITION":         "IF",
	"WEBHOOK":              "WEBHOOK_TRIGGER",
	"SCHEDULE":             "CRON_TRIGGER",
	"CRON":                 "CRON_TRIGGER",
	"SCHEDULE_TRIGGER":     "CRON_TRIGGER",
	"MANUAL":               "MANUAL_TRIGGER",
	"CALLED_BY_AGENT":      "CALLED_BY_AGENT_TRIGGER",
	"SUBWORKFLOW_TRIGGER":  "CALLED_BY_AGENT_TRIGGER",
	"GOOGLE_SHEETS":        "GOOGLE_SHEETS_APPEND_ROW",
	"SHEETS":               "GOOGLE_SHEETS_APPEND_ROW",
	"GOOGLE_SHEETS_APPEND": "GOOGLE_SHEETS_APPEND_ROW",
	"SHEETS_APPEND":        "GOOGLE_SHEETS_APPEND_ROW",
	"GOOGLE_SHEETS_ROW":    "GOOGLE_SHEETS_APPEND_ROW",
	"SLACK":                "SLACK_SEND_MESSAGE",
	"SLACK_MESSAGE":        "SLACK_SEND_MESSAGE",
	"SLACK_SEND":           "SLACK_SEND_MESSAGE",
	"HTTP":                 "HTTP_REQUEST",
	"REST_API":             "HTTP_REQUEST",
	"API_REQUEST":          "HTTP_REQUEST",
}

// NormalizeTypeKey upper-cases a raw identifier and replaces separators with underscores,
// collapsing repeated underscores (e.g. "google sheets-append" -> "GOOGLE_SHEETS_APPEND").
func NormalizeTypeKey(raw string) string {
	raw = strings.ToUpper(strings.TrimSpace(raw))
	if raw == "" {
		return ""
	}

	var sb strings.Builder
	sb.Grow(len(raw))
	lastUnderscore := false
	for _, r := range raw {
		switch {
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			sb.WriteRune(r)
			lastUnderscore = false
		case r == '_' || r == ' ' || r == '-' || r == '.' || r == '/':
			if !lastUnderscore {
				sb.WriteRune('_')
				lastUnderscore = true
			}
		default:
			// Drop unsupported characters (accents, punctuation, emojis).
		}
	}

	return strings.Trim(sb.String(), "_")
}

// IsTypeAllowed reports whether a node type is registered and usable inside a workspace.
// Custom nodes are only valid inside their owning workspace.
func IsTypeAllowed(nodeType string, workspaceID string) bool {
	desc, exists := GetGlobalDescriptor(nodeType)
	if !exists {
		return false
	}
	return isDescriptorUsable(desc, workspaceID)
}

func isDescriptorUsable(desc NodeDescriptor, workspaceID string) bool {
	if desc.ComingSoon {
		return false
	}
	if desc.IsCustom && workspaceID != "" && desc.WorkspaceID != workspaceID {
		return false
	}
	return true
}

// ResolveNodeType maps a raw (possibly hallucinated) node type to a canonical registered type.
//
// The resolution ladder is deliberately conservative: anything that is not an exact match,
// a known alias or a high-confidence normalization match is rejected so the caller can trigger
// an explicit repair instead of guessing a wrong node.
func ResolveNodeType(raw string, workspaceID string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}

	// 1. Exact registry match (preserves custom node casing).
	if desc, ok := GetGlobalDescriptor(raw); ok && isDescriptorUsable(desc, workspaceID) {
		return desc.Type, true
	}

	key := NormalizeTypeKey(raw)
	if key == "" {
		return "", false
	}

	// 2. Known aliases, accepted only when the alias target is actually registered.
	if target, ok := NodeTypeAliases[key]; ok {
		if desc, ok := GetGlobalDescriptor(target); ok && isDescriptorUsable(desc, workspaceID) {
			return desc.Type, true
		}
	}

	// 3. Registry match after normalization.
	if desc, ok := GetGlobalDescriptor(key); ok && isDescriptorUsable(desc, workspaceID) {
		return desc.Type, true
	}

	// 4. Custom node prefix tolerance (LLM often drops the CUSTOM_ prefix).
	if !strings.HasPrefix(key, "CUSTOM_") {
		if desc, ok := GetGlobalDescriptor("CUSTOM_"+key); ok && isDescriptorUsable(desc, workspaceID) {
			return desc.Type, true
		}
	}

	// 5. Conservative containment match (e.g. GOOGLE_SHEETS_APPEND -> GOOGLE_SHEETS_APPEND_ROW).
	if best, ok := bestContainmentMatch(key, workspaceID); ok {
		return best, true
	}

	return "", false
}

// bestContainmentMatch accepts a candidate only when one normalized key fully contains the
// other and the shorter key covers at least 60% of the longer one. This keeps mappings such as
// GOOGLE_SHEETS_APPEND -> GOOGLE_SHEETS_APPEND_ROW while rejecting unrelated guesses.
func bestContainmentMatch(key string, workspaceID string) (string, bool) {
	bestType := ""
	bestRatio := 0.0

	for _, desc := range sortedAllowedDescriptors(workspaceID) {
		candidate := NormalizeTypeKey(desc.Type)
		if candidate == "" || candidate == key {
			continue
		}
		if !strings.Contains(candidate, key) && !strings.Contains(key, candidate) {
			continue
		}

		shorter, longer := len(key), len(candidate)
		if shorter > longer {
			shorter, longer = longer, shorter
		}
		if longer == 0 {
			continue
		}

		ratio := float64(shorter) / float64(longer)
		if ratio < 0.6 {
			continue
		}
		if ratio > bestRatio {
			bestRatio = ratio
			bestType = desc.Type
		}
	}

	return bestType, bestType != ""
}

// AllowedNodeTypes returns every usable node type for a workspace, sorted alphabetically.
// It is the source of truth for prompt enums and JSON Schemas.
func AllowedNodeTypes(workspaceID string) []string {
	descriptors := sortedAllowedDescriptors(workspaceID)
	types := make([]string, 0, len(descriptors))
	for _, desc := range descriptors {
		types = append(types, desc.Type)
	}
	return types
}

// AllowedOutputHandles returns every declared output port name in the workspace registry,
// plus the universal handles used by the engine. It is used to constrain edge handles so the
// model cannot invent outputs such as "success" or "output".
func AllowedOutputHandles(workspaceID string) []string {
	unique := map[string]bool{"main": true}
	for _, desc := range sortedAllowedDescriptors(workspaceID) {
		for _, port := range desc.Outputs {
			if port.Name != "" {
				unique[port.Name] = true
			}
		}
	}
	for _, fallback := range []string{"true", "false", "item", "done", "error"} {
		unique[fallback] = true
	}

	handles := make([]string, 0, len(unique))
	for handle := range unique {
		handles = append(handles, handle)
	}
	sort.Strings(handles)
	return handles
}

// sortedAllowedDescriptors returns usable descriptors sorted by type for deterministic output.
func sortedAllowedDescriptors(workspaceID string) []NodeDescriptor {
	descriptors := GetGlobalRegistryDescriptors(workspaceID)
	filtered := make([]NodeDescriptor, 0, len(descriptors))
	for _, desc := range descriptors {
		if desc.ComingSoon {
			continue
		}
		if !isDescriptorAllowedForWorkspace(desc, workspaceID) {
			continue
		}
		filtered = append(filtered, desc)
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Type < filtered[j].Type
	})
	return filtered
}

// SuggestNodeTypes returns the closest registered types for an unknown identifier.
// Used to build actionable validation messages and repair prompts.
func SuggestNodeTypes(raw string, workspaceID string, limit int) []string {
	key := NormalizeTypeKey(raw)
	if key == "" || limit <= 0 {
		return nil
	}

	keyTokens := strings.Split(key, "_")

	type scored struct {
		nodeType string
		score    float64
	}
	candidates := make([]scored, 0, 16)

	for _, desc := range sortedAllowedDescriptors(workspaceID) {
		candidate := NormalizeTypeKey(desc.Type)
		if candidate == "" {
			continue
		}

		score := 0.0
		if candidate == key {
			score = 10
		} else if strings.Contains(candidate, key) || strings.Contains(key, candidate) {
			score = 5
		} else {
			score = 3 * tokenOverlapRatio(keyTokens, strings.Split(candidate, "_"))
		}

		// Bonus for matching display name words (helps when the LLM invents a description-like type).
		display := NormalizeTypeKey(desc.DisplayName)
		if display != "" {
			score += 2 * tokenOverlapRatio(keyTokens, strings.Split(display, "_"))
		}

		if score > 0 {
			candidates = append(candidates, scored{nodeType: desc.Type, score: score})
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].score == candidates[j].score {
			return candidates[i].nodeType < candidates[j].nodeType
		}
		return candidates[i].score > candidates[j].score
	})

	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	suggestions := make([]string, 0, len(candidates))
	for _, c := range candidates {
		suggestions = append(suggestions, c.nodeType)
	}
	return suggestions
}

func tokenOverlapRatio(a []string, b []string) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}

	setB := make(map[string]bool, len(b))
	for _, token := range b {
		if token != "" {
			setB[token] = true
		}
	}

	matches := 0
	for _, token := range a {
		if token != "" && setB[token] {
			matches++
		}
	}

	return float64(matches) / float64(len(a))
}
