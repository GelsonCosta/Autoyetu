package custom_node

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"

	"github.com/gelsoncosta/autoyetu/internal/model"
	json "github.com/goccy/go-json"
)

// The input box in the editor takes whatever the user types, and a node that expects one item is
// just as common as one that expects a list. Getting this wrong shows up as a node that quietly
// processes nothing rather than as an error, so the shapes are pinned.
//
// Compared as JSON rather than field by field: decoding gives float64 where the expectation is an
// int, and what matters is the value the node receives, not its Go type.
func TestNormaliseItems(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "a single object is one item",
			input: `{"invoiceId": "INV-1"}`,
			want:  `[{"invoiceId":"INV-1"}]`,
		},
		{
			name:  "an array is that many items",
			input: `[{"a": 1}, {"a": 2}]`,
			want:  `[{"a":1},{"a":2}]`,
		},
		{
			name:  "an empty array is no items, not one empty item",
			input: `[]`,
			want:  `[]`,
		},
		{
			name:  "missing input is no items",
			input: `null`,
			want:  `[]`,
		},
		{
			name:  "a bare value is wrapped rather than dropped",
			input: `"hello"`,
			want:  `[{"value":"hello"}]`,
		},
		{
			// A user who types a list of scalars meant that many items. Dropping them would leave the
			// node looking broken with nothing to explain why.
			name:  "scalars inside an array are wrapped too",
			input: `[{"a": 1}, "oops", 2]`,
			want:  `[{"a":1},{"value":"oops"},{"value":2}]`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var decoded any
			if err := json.Unmarshal([]byte(tc.input), &decoded); err != nil {
				t.Fatalf("unmarshal %s: %v", tc.input, err)
			}
			encoded, err := json.Marshal(normaliseItems(decoded))
			if err != nil {
				t.Fatalf("marshal result: %v", err)
			}
			if string(encoded) != tc.want {
				t.Fatalf("normaliseItems(%s) = %s, want %s", tc.input, encoded, tc.want)
			}
		})
	}
}

// Every custom node type resolves to an executor — the switch has a default — so the risk is not an
// unknown type erroring, it is a type silently getting the wrong executor.
func TestBuildExecutorPicksByType(t *testing.T) {
	for _, nodeType := range []string{"CODE", "EXPR", "HTTP", "WEBHOOK", "POLLING", "code", " something "} {
		t.Run(nodeType, func(t *testing.T) {
			if exec := BuildExecutor(model.CustomNodeType(nodeType), []byte(`{"code":"return {};"}`)); exec == nil {
				t.Fatalf("BuildExecutor(%q) returned nil", nodeType)
			}
		})
	}
}

// The output is stored under the node's variable name, but that name can be empty or absent — the
// field is editable and nothing stops it being cleared. Reading a fixed key reported "the node
// returned nothing" for a node that had in fact run perfectly, which is exactly what happened the
// first time this was used.
func TestOutputKeyFindsTheOutput(t *testing.T) {
	cases := []struct {
		name     string
		output   map[string]any
		declared string
		want     string
	}{
		{
			name:     "the declared name is there",
			output:   map[string]any{"__activePorts": []string{"main"}, "count": 1, "fatura": []any{}},
			declared: "fatura",
			want:     "fatura",
		},
		{
			// The real bug: the executor stored it under "items", the reader looked for "".
			name:     "declared name is empty, so the remaining key is the output",
			output:   map[string]any{"__activePorts": []string{"main"}, "count": 1, "logs": []string{}, "items": []any{}},
			declared: "",
			want:     "items",
		},
		{
			name:     "declared name is absent",
			output:   map[string]any{"__activePorts": []string{"main"}, "count": 2, "clientes": []any{}},
			declared: "customNode",
			want:     "clientes",
		},
		{
			// A disabled node passes its input through next to its output, so several keys are left;
			// the list is the one every executor returns.
			name: "several candidates, the list wins",
			output: map[string]any{
				"__activePorts": []string{"main", "true"},
				"count":         1,
				"invoiceId":     "INV-1",
				"items":         []any{map[string]any{"a": 1}},
			},
			declared: "",
			want:     "items",
		},
		{
			name:     "nothing but bookkeeping",
			output:   map[string]any{"__activePorts": []string{"main"}, "count": 0, "logs": []string{}},
			declared: "fatura",
			want:     "fatura",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := outputKey(tc.output, tc.declared); got != tc.want {
				t.Fatalf("outputKey(...) = %q, want %q", got, tc.want)
			}
		})
	}
}

// End to end through the sandbox: a node whose variableName arrives empty still reports its output.
func TestRunNodeDefinitionWithEmptyVariableName(t *testing.T) {
	executors.InitCodeSandboxPool(sandbox.DefaultPoolConfig(1))

	config, _ := json.Marshal(map[string]any{
		"code": "const { amount } = $params;\nreturn { total: amount * 2 };",
	})

	run := RunNodeDefinition(context.Background(), nil, "ws-1", 7, TestNodeInput{
		Type:            "CODE",
		ExecutionConfig: config,
		Params:          map[string]any{"amount": 5, "variableName": ""},
		Input:           map[string]any{},
	})

	if run.Error != "" {
		t.Fatalf("unexpected error: %s", run.Error)
	}
	items, ok := run.Output.([]map[string]any)
	if !ok || len(items) != 1 {
		t.Fatalf("output = %#v, want one item", run.Output)
	}
	if total, _ := items[0]["total"].(float64); total != 10 {
		t.Fatalf("total = %v, want 10", items[0]["total"])
	}
}
