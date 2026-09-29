package executors

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
)

// A diagnosis of the platform's core nodes: flow control and data transformation.
//
// These are the nodes every workflow is built out of, and unlike an integration they have no
// external contract to fail against — a transform that silently drops a field or keeps the wrong
// rows looks exactly like one that works. So each is run here with representative data and its
// output is checked, not its source.
//
// Run with -v to see what each node actually produced.

type coreCase struct {
	node     string
	executor orchestrator.Executor
	data     map[string]any
	context  orchestrator.WorkflowContext
	// input overrides the input items; most nodes are handed the context itself, but the
	// accumulator-style ones act on the item they receive.
	input []map[string]any
	// check returns a complaint, or "" when the output is what it should be.
	check func(t *testing.T, out orchestrator.WorkflowContext) string
}

func TestCoreNodesDiagnosis(t *testing.T) {
	InitCodeSandboxPool(sandbox.DefaultPoolConfig(1))

	cases := []coreCase{
		{
			node:     "FILTER — keep rows above a threshold",
			executor: FilterExecutor,
			data:     map[string]any{"arrayPath": "orders", "condition": `item.total > 100`},
			context: orchestrator.WorkflowContext{"orders": []any{
				map[string]any{"id": "A", "total": 250},
				map[string]any{"id": "B", "total": 40},
				map[string]any{"id": "C", "total": 900},
			}},
			check: expectItems("orders", 2, func(items []any) string {
				if first, _ := items[0].(map[string]any); first["id"] != "A" {
					return fmt.Sprintf("primeira linha devia ser A, veio %v", first["id"])
				}
				if last, _ := items[1].(map[string]any); last["id"] != "C" {
					return fmt.Sprintf("segunda linha devia ser C, veio %v", last["id"])
				}
				return ""
			}),
		},
		{
			node:     "SORT — ascending by a numeric field",
			executor: SortExecutor,
			data:     map[string]any{"arrayPath": "orders", "sortField": "total", "order": "ascending"},
			context: orchestrator.WorkflowContext{"orders": []any{
				map[string]any{"id": "A", "total": 250},
				map[string]any{"id": "B", "total": 40},
				map[string]any{"id": "C", "total": 900},
			}},
			check: expectItems("orders", 3, func(items []any) string {
				want := []string{"B", "A", "C"}
				for i, id := range want {
					got, _ := items[i].(map[string]any)["id"]
					if got != id {
						return fmt.Sprintf("posição %d devia ser %s, veio %v", i, id, got)
					}
				}
				return ""
			}),
		},
		{
			node:     "LIMIT — first N rows",
			executor: LimitExecutor,
			data:     map[string]any{"arrayPath": "orders", "maxItems": float64(2)},
			context: orchestrator.WorkflowContext{"orders": []any{
				map[string]any{"id": "A"}, map[string]any{"id": "B"}, map[string]any{"id": "C"},
			}},
			check: expectItems("orders", 2, nil),
		},
		{
			node:     "REMOVE_DUPLICATES — by field",
			executor: RemoveDuplicatesExecutor,
			data:     map[string]any{"arrayPath": "clientes", "field": "nif"},
			context: orchestrator.WorkflowContext{"clientes": []any{
				map[string]any{"nif": "1", "nome": "Ana"},
				map[string]any{"nif": "2", "nome": "Bruno"},
				map[string]any{"nif": "1", "nome": "Ana repetida"},
			}},
			check: expectItems("clientes", 2, nil),
		},
		{
			node:     "AGGREGATE — sum a field",
			executor: AggregateExecutor,
			data:     map[string]any{"arrayPath": "orders", "fieldToAggregate": "total", "operation": "sum"},
			context: orchestrator.WorkflowContext{"orders": []any{
				map[string]any{"total": 100}, map[string]any{"total": 250},
			}},
			check: func(t *testing.T, out orchestrator.WorkflowContext) string {
				// The result is an object carrying the value alongside its own bookkeeping.
				result, _ := out["aggregateResult"].(map[string]any)
				if result == nil {
					return fmt.Sprintf("aggregateResult = %#v, esperava um objeto com sum/value", out["aggregateResult"])
				}
				if got := numeric(result["sum"]); got != 350 {
					return fmt.Sprintf("sum = %v, esperava 350 (objeto: %#v)", result["sum"], result)
				}
				return ""
			},
		},
		{
			node:     "COLLECT — gather a field from all rows",
			executor: CollectExecutor,
			data:     map[string]any{"fieldToCollect": "email"},
			context:  orchestrator.WorkflowContext{},
			input:    []map[string]any{{"email": "a@x.com"}},
			check: func(t *testing.T, out orchestrator.WorkflowContext) string {
				if collected := fmt.Sprint(out["collected"]); !strings.Contains(collected, "a@x.com") {
					return fmt.Sprintf("collected = %v, esperava o email do item", out["collected"])
				}
				return ""
			},
		},
		{
			node:     "IF — true branch on a context expression",
			executor: IfExecutor,
			data:     map[string]any{"condition": "quantidade > 10"},
			context:  orchestrator.WorkflowContext{"quantidade": 25},
			check:    expectPort("true"),
		},
		{
			node:     "IF — false branch",
			executor: IfExecutor,
			data:     map[string]any{"condition": "quantidade > 10"},
			context:  orchestrator.WorkflowContext{"quantidade": 3},
			check:    expectPort("false"),
		},
		{
			node:     "SWITCH — routes to a named case",
			executor: SwitchExecutor,
			data: map[string]any{
				// The selector is "switchValue"; each case carries its own "value".
				"switchValue": "B2C",
				"cases": []any{
					map[string]any{"name": "empresa", "value": "B2B"},
					map[string]any{"name": "particular", "value": "B2C"},
				},
			},
			context: orchestrator.WorkflowContext{"tipo": "B2C"},
			// Ports are positional — case_<index> — which is what the canvas draws too.
			check: expectPort("case_1"),
		},
		{
			node:     "EDIT_FIELDS — set a new field on every row",
			executor: EditFieldsExecutor,
			data: map[string]any{
				"arrayPath": "items",
				"fields":    []any{map[string]any{"name": "estado", "value": "novo"}},
			},
			context: orchestrator.WorkflowContext{"items": []any{
				map[string]any{"id": 1}, map[string]any{"id": 2},
			}},
			check: expectItems("items", 2, func(items []any) string {
				for i, raw := range items {
					row, _ := raw.(map[string]any)
					if row["estado"] != "novo" {
						return fmt.Sprintf("linha %d ficou sem o campo: %v", i, row)
					}
				}
				return ""
			}),
		},
		{
			node:     "CODE — sandbox runs and uses $params",
			executor: CodeExecutor,
			data: map[string]any{
				"code":          "const { multiplicador } = $params;\nreturn { total: 21 * multiplicador };",
				"multiplicador": 2,
				"variableName":  "resultado",
			},
			context: orchestrator.WorkflowContext{},
			check: expectItems("resultado", 1, func(items []any) string {
				row, _ := items[0].(map[string]any)
				if numeric(row["total"]) != 42 {
					return fmt.Sprintf("total = %v, esperava 42", row["total"])
				}
				return ""
			}),
		},
	}

	for _, c := range cases {
		t.Run(c.node, func(t *testing.T) {
			input := c.input
			if input == nil {
				input = []map[string]any{c.context}
			}

			out, err := c.executor(context.Background(), orchestrator.ExecutorParams{
				NodeID:      "diag",
				Data:        c.data,
				Context:     c.context,
				InputItems:  input,
				WorkspaceID: "ws-diag",
			})

			if err != nil {
				t.Fatalf("erro: %v", err)
			}

			if complaint := c.check(t, out); complaint != "" {
				t.Fatalf("%s\n  contexto devolvido: %s", complaint, keysOf(out))
			}

			t.Logf("ok — devolveu %s", keysOf(out))
		})
	}
}

// --- helpers ---

func expectItems(key string, count int, extra func([]any) string) func(*testing.T, orchestrator.WorkflowContext) string {
	return func(t *testing.T, out orchestrator.WorkflowContext) string {
		items := asItems(out[key])
		if items == nil {
			return fmt.Sprintf("%q não é uma lista (é %T); contexto: %s", key, out[key], keysOf(out))
		}
		if len(items) != count {
			return fmt.Sprintf("%q tem %d linhas, esperava %d", key, len(items), count)
		}
		if extra != nil {
			return extra(items)
		}
		return ""
	}
}

func expectPort(port string) func(*testing.T, orchestrator.WorkflowContext) string {
	return func(t *testing.T, out orchestrator.WorkflowContext) string {
		ports, _ := out["__activePorts"].([]string)
		for _, p := range ports {
			if p == port {
				return ""
			}
		}
		return fmt.Sprintf("porta ativa devia ser %q, veio %v", port, ports)
	}
}

func asItems(value any) []any {
	switch typed := value.(type) {
	case []any:
		return typed
	case []map[string]any:
		items := make([]any, len(typed))
		for i, v := range typed {
			items[i] = v
		}
		return items
	}
	return nil
}

func numeric(value any) float64 {
	switch typed := value.(type) {
	case float64:
		return typed
	case int:
		return float64(typed)
	case int64:
		return float64(typed)
	}
	return -1
}

func keysOf(out orchestrator.WorkflowContext) string {
	keys := make([]string, 0, len(out))
	for key := range out {
		keys = append(keys, key)
	}
	return "{" + strings.Join(keys, ", ") + "}"
}
