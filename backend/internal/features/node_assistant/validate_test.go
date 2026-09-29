package node_assistant

import (
	"strings"
	"testing"
)

func property(name string, extra ...map[string]any) map[string]any {
	p := map[string]any{"displayName": name, "name": name, "type": "string"}
	for _, e := range extra {
		for k, v := range e {
			p[k] = v
		}
	}
	return p
}

func descriptorWith(properties ...map[string]any) map[string]any {
	items := make([]any, 0, len(properties))
	for _, p := range properties {
		items = append(items, p)
	}
	return map[string]any{
		"type":        "CUSTOM_TEST",
		"displayName": "Teste",
		"category":    "action",
		"properties":  items,
	}
}

// The copilot's whole reason to exist is that the descriptor and the code agree. This is the check
// that decides whether a draft is shown or sent back, so the rules are pinned rather than trusted.
func TestValidateDraftFindsNameMismatches(t *testing.T) {
	cases := []struct {
		name         string
		descriptor   map[string]any
		code         string
		wantKinds    []string
		wantBlocking bool
		wantNoIssues bool
	}{
		{
			name:         "descriptor and code agree",
			descriptor:   descriptorWith(property("invoiceId"), property("amount")),
			code:         "const { invoiceId, amount } = $params;\nreturn { invoiceId, total: amount * 2 };",
			wantNoIssues: true,
		},
		{
			// The failure this whole feature exists to catch: it runs, and quietly reads undefined.
			name:         "code reads a field nobody declared",
			descriptor:   descriptorWith(property("invoiceId")),
			code:         "const { invoiceId, total } = $params;\nreturn { invoiceId };",
			wantKinds:    []string{"unknown-param"},
			wantBlocking: true,
		},
		{
			name:       "declared but never read is a note, not a blocker",
			descriptor: descriptorWith(property("invoiceId"), property("sobra")),
			code:       "const { invoiceId } = $params;\nreturn { invoiceId };",
			wantKinds:  []string{"unused-param"},
		},
		{
			name:         "index access with an awkward name counts as a read",
			descriptor:   descriptorWith(property("valor-total")),
			code:         `const v = $params["valor-total"];` + "\nreturn { v };",
			wantNoIssues: true,
		},
		{
			// `$credentials` is filled from the field named credentialId. Without that field the code
			// gets an empty object, which is worse than an error because the request just goes out
			// unauthenticated.
			name:         "credentials used without a credential field",
			descriptor:   descriptorWith(property("url")),
			code:         "const { url } = $params;\nreturn await $http({ url, headers: { Authorization: $credentials.token } });",
			wantKinds:    []string{"credential-unbound"},
			wantBlocking: true,
		},
		{
			name: "credentials declared",
			descriptor: descriptorWith(
				property("url"),
				property("credentialId", map[string]any{"type": "credential"}),
			),
			code:         "const { url } = $params;\nreturn await $http({ url, headers: { Authorization: $credentials.token } });",
			wantNoIssues: true,
		},
		{
			// Reading the whole object means every declared field is used; flagging them would be
			// noise the model then wastes a repair round on.
			name:         "reading $params wholesale silences the unused check",
			descriptor:   descriptorWith(property("a"), property("b")),
			code:         "return { tudo: JSON.stringify($params) };",
			wantNoIssues: true,
		},
		{
			name:         "a descriptor with no fields at all",
			descriptor:   map[string]any{"type": "CUSTOM_X", "displayName": "X", "category": "action"},
			code:         "return {};",
			wantKinds:    []string{"no-properties"},
			wantBlocking: true,
		},
		{
			name:         "the same field declared twice",
			descriptor:   descriptorWith(property("a"), property("a")),
			code:         "const { a } = $params;\nreturn { a };",
			wantKinds:    []string{"duplicate-property"},
			wantBlocking: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			issues := ValidateDraft(Draft{
				Descriptor:      tc.descriptor,
				ExecutionConfig: map[string]any{"code": tc.code},
			})

			if tc.wantNoIssues {
				if len(issues) != 0 {
					t.Fatalf("expected no issues, got %v", Messages(issues))
				}
				return
			}

			kinds := make([]string, 0, len(issues))
			for _, issue := range issues {
				kinds = append(kinds, issue.Kind)
			}
			for _, want := range tc.wantKinds {
				if !contains(kinds, want) {
					t.Fatalf("expected a %q issue, got %v", want, kinds)
				}
			}
			if HasBlocking(issues) != tc.wantBlocking {
				t.Fatalf("HasBlocking = %v, want %v (issues: %v)", HasBlocking(issues), tc.wantBlocking, Messages(issues))
			}
			for _, issue := range issues {
				if strings.TrimSpace(issue.Message) == "" {
					t.Fatalf("issue %q has no message — it would be invisible in the repair prompt", issue.Kind)
				}
			}
		})
	}
}

// The repair prompt is built from these, so blocking findings have to come first.
func TestMessagesPutsBlockingFirst(t *testing.T) {
	messages := Messages([]Issue{
		{Kind: "unused-param", Message: "nota"},
		{Kind: "unknown-param", Message: "problema", Blocking: true},
	})
	if len(messages) != 2 || messages[0] != "problema" {
		t.Fatalf("messages = %v, want the blocking one first", messages)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
