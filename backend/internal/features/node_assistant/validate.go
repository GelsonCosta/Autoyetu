package node_assistant

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Issue is one disagreement between what the node declares and what it does.
type Issue struct {
	Kind     string `json:"kind"`
	Name     string `json:"name,omitempty"`
	Message  string `json:"message"`
	Blocking bool   `json:"blocking"`
}

// ValidateDraft checks a draft deterministically, because the model cannot be trusted to check
// itself — the whole reason the repair loop exists is that it confidently produces a descriptor and
// a piece of code that do not mention the same fields.
//
// This is the same rule set the editor lints with while the user types. Two implementations exist
// because they serve different moments (a live warning versus a generation loop), and they are kept
// deliberately small and identical in what they treat as a violation.
func ValidateDraft(draft Draft) []Issue {
	var issues []Issue

	issues = append(issues, validateDescriptorShape(draft.Descriptor)...)

	code := codeOf(draft.ExecutionConfig)
	if code != "" {
		issues = append(issues, validateCodeAgainstProperties(draft.Descriptor, code)...)
	}

	return issues
}

func validateDescriptorShape(descriptor map[string]any) []Issue {
	var issues []Issue

	for _, field := range []string{"displayName", "category", "properties"} {
		if _, ok := descriptor[field]; !ok {
			issues = append(issues, Issue{
				Kind:     "missing-field",
				Name:     field,
				Message:  fmt.Sprintf("o descriptor não tem %q", field),
				Blocking: true,
			})
		}
	}

	properties, _ := descriptor["properties"].([]any)
	if len(properties) == 0 {
		issues = append(issues, Issue{
			Kind:     "no-properties",
			Message:  "o descriptor não declara campos nenhuns",
			Blocking: true,
		})
	}

	seen := map[string]bool{}
	for index, raw := range properties {
		property, ok := raw.(map[string]any)
		if !ok {
			issues = append(issues, Issue{
				Kind:     "bad-property",
				Message:  fmt.Sprintf("properties[%d] não é um objeto", index),
				Blocking: true,
			})
			continue
		}
		name, _ := property["name"].(string)
		if name == "" {
			issues = append(issues, Issue{
				Kind:     "unnamed-property",
				Message:  fmt.Sprintf("properties[%d] não tem nome", index),
				Blocking: true,
			})
			continue
		}
		if seen[name] {
			issues = append(issues, Issue{
				Kind:     "duplicate-property",
				Name:     name,
				Message:  fmt.Sprintf("o campo %q está declarado duas vezes", name),
				Blocking: true,
			})
		}
		seen[name] = true
	}

	return issues
}

// A minimal reading of `$params.foo`, `$params["foo"]` and `const { a } = $params`. A regex is
// enough here for the same reason it is enough in the editor: the cost of a false "unused" is a
// line of noise, and the cost of a real miss is a node that silently reads undefined.
var (
	paramMember   = regexp.MustCompile(`\$params\s*(?:\?\.|\.)\s*([A-Za-z_$][\w$]*)`)
	paramIndex    = regexp.MustCompile(`\$params\s*\[\s*['"]([^'"]+)['"]\s*\]`)
	paramDestruct = regexp.MustCompile(`\{([^{}]*)\}\s*=\s*\$params\b`)
	// Every read *of a field*. Removed before asking whether a bare `$params` remains, because RE2
	// has no lookahead and "mentions $params but not as a field access" cannot be said in one pattern.
	paramFieldAccess = regexp.MustCompile(`\$params\s*(?:\?\.|\.)\s*[A-Za-z_$][\w$]*|\$params\s*\[\s*['"][^'"]+['"]\s*\]`)
)

// plumbingProperties are injected by the system and are not the node's own business.
var plumbingProperties = map[string]bool{"variableName": true, "credentialId": true}

func validateCodeAgainstProperties(descriptor map[string]any, code string) []Issue {
	var issues []Issue

	declared := map[string]bool{}
	declaresCredential := false
	properties, _ := descriptor["properties"].([]any)
	for _, raw := range properties {
		property, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name, _ := property["name"].(string)
		if name == "" {
			continue
		}
		declared[name] = true
		// The executor looks the credential up under the literal key "credentialId", so a field named
		// anything else renders, saves, and is then ignored at run time.
		if propertyType, _ := property["type"].(string); propertyType == "credential" || strings.Contains(strings.ToLower(name), "credential") {
			declaresCredential = true
		}
	}

	read := readParamNames(code)

	for name := range read {
		if !declared[name] {
			issues = append(issues, Issue{
				Kind: "unknown-param",
				Name: name,
				Message: fmt.Sprintf(
					"o código lê $params.%s mas o descriptor não declara esse campo — vai chegar undefined", name),
				Blocking: true,
			})
		}
	}

	if !readsEverything(code) {
		var unused []string
		for name := range declared {
			if plumbingProperties[name] || read[name] {
				continue
			}
			unused = append(unused, name)
		}
		sort.Strings(unused)
		for _, name := range unused {
			issues = append(issues, Issue{
				Kind:    "unused-param",
				Name:    name,
				Message: fmt.Sprintf("o descriptor declara %q mas o código nunca o lê", name),
			})
		}
	}

	if strings.Contains(code, "$credentials") && !declaresCredential {
		issues = append(issues, Issue{
			Kind: "credential-unbound",
			Name: "credentialId",
			Message: "o código usa $credentials mas o nó não declara um campo de credencial — " +
				`acrescenta {"name":"credentialId","type":"credential"}`,
			Blocking: true,
		})
	}

	return issues
}

func readParamNames(code string) map[string]bool {
	names := map[string]bool{}

	for _, match := range paramMember.FindAllStringSubmatch(code, -1) {
		names[match[1]] = true
	}
	for _, match := range paramIndex.FindAllStringSubmatch(code, -1) {
		names[match[1]] = true
	}
	for _, match := range paramDestruct.FindAllStringSubmatch(code, -1) {
		if strings.Contains(match[1], "...") {
			continue
		}
		for _, key := range destructuredKeys(match[1]) {
			names[key] = true
		}
	}

	return names
}

func readsEverything(code string) bool {
	if strings.Contains(code, "...$params") {
		return true
	}
	// Destructuring ends in `$params` too, so both it and every field read are removed before
	// looking for what is left — otherwise the shape the editor generates would switch the unused
	// check off, and a genuinely wholesale read would look like a field access.
	remaining := paramDestruct.ReplaceAllString(code, " ")
	remaining = paramFieldAccess.ReplaceAllString(remaining, " ")
	return strings.Contains(remaining, "$params")
}

func destructuredKeys(body string) []string {
	var keys []string
	depth := 0
	current := ""

	flush := func() {
		part := strings.TrimSpace(current)
		current = ""
		if part == "" {
			return
		}
		key := strings.TrimSpace(strings.Split(strings.Split(part, ":")[0], "=")[0])
		key = strings.Trim(key, `"'`)
		if key != "" {
			keys = append(keys, key)
		}
	}

	for _, char := range body {
		switch char {
		case '{', '[':
			depth++
		case '}', ']':
			depth--
		case ',':
			if depth == 0 {
				flush()
				continue
			}
		}
		current += string(char)
	}
	flush()

	return keys
}

// codeOf pulls the JavaScript out of an execution config, whichever of the shapes it arrived in.
func codeOf(config map[string]any) string {
	if config == nil {
		return ""
	}
	code, _ := config["code"].(string)
	return code
}

// Messages renders the issues for the repair prompt, blocking ones first.
func Messages(issues []Issue) []string {
	sorted := make([]Issue, len(issues))
	copy(sorted, issues)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Blocking && !sorted[j].Blocking
	})

	messages := make([]string, 0, len(sorted))
	for _, issue := range sorted {
		messages = append(messages, issue.Message)
	}
	return messages
}

// HasBlocking reports whether anything found must be fixed before the draft is worth showing.
func HasBlocking(issues []Issue) bool {
	for _, issue := range issues {
		if issue.Blocking {
			return true
		}
	}
	return false
}
