package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func runFilter(t *testing.T, ctx orchestrator.WorkflowContext, data map[string]any) orchestrator.WorkflowContext {
	t.Helper()
	out, err := FilterExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "filter-1",
		Context: ctx,
		Data:    data,
	})
	if err != nil {
		t.Fatalf("FilterExecutor devolveu erro: %v", err)
	}
	return out
}

func asList(t *testing.T, out orchestrator.WorkflowContext, key string) []any {
	t.Helper()
	raw, ok := out[key]
	if !ok {
		t.Fatalf("chave %q ausente do output; chaves: %v", key, keysOf(out))
	}
	list, ok := raw.([]any)
	if !ok {
		t.Fatalf("%q devia ser uma lista, veio %T", key, raw)
	}
	return list
}

func names(list []any) []string {
	out := make([]string, 0, len(list))
	for _, entry := range list {
		if m, ok := entry.(map[string]any); ok {
			out = append(out, m["name"].(string))
		}
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// O caso que motivou a mudança: itens aprovados e reprovados têm de sobreviver os dois. Antes,
// bastava uma linha passar para os reprovados serem destruídos em silêncio.
func TestFilterSplitKeepsBothSets(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{
			map[string]any{"name": "a", "age": float64(30)},
			map[string]any{"name": "b", "age": float64(10)},
			map[string]any{"name": "c", "age": float64(25)},
		},
	}, map[string]any{"arrayPath": "items", "condition": "item.age > 18"})

	if got := names(asList(t, out, "items")); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("aprovados = %v, esperava [a c]", got)
	}
	if got := names(asList(t, out, "items_discarded")); !equalStrings(got, []string{"b"}) {
		t.Errorf("reprovados = %v, esperava [b]", got)
	}
}

// Quando nada passa, o array filtrado fica vazio e todos vão para os reprovados.
func TestFilterSplitAllRejected(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{
			map[string]any{"name": "a", "age": float64(30)},
			map[string]any{"name": "b", "age": float64(10)},
		},
	}, map[string]any{"arrayPath": "items", "condition": "item.age > 100"})

	if got := asList(t, out, "items"); len(got) != 0 {
		t.Errorf("aprovados deviam ser 0, veio %v", names(got))
	}
	if got := names(asList(t, out, "items_discarded")); !equalStrings(got, []string{"a", "b"}) {
		t.Errorf("reprovados = %v, esperava [a b]", got)
	}
}

// Uma porta só, com "kept" mantido para os ramos gravados antes desta mudança.
func TestFilterAnnouncesSinglePortWithLegacyKept(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{map[string]any{"name": "a", "age": float64(30)}},
	}, map[string]any{"arrayPath": "items", "condition": "item.age > 18"})

	ports, _ := out["__activePorts"].([]string)
	if !equalStrings(ports, []string{"main", "kept"}) {
		t.Errorf("portas = %v, esperava [main kept]", ports)
	}
}

// Um caminho aninhado escreve os reprovados num irmão do mesmo nível.
func TestFilterNestedSiblingPath(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"api": map[string]any{
			"data": map[string]any{
				"users": []any{
					map[string]any{"name": "a", "active": true},
					map[string]any{"name": "b", "active": false},
				},
			},
		},
	}, map[string]any{"arrayPath": "api.data.users", "condition": "item.active == true"})

	users := getValueByPath(out, "api.data.users")
	discarded := getValueByPath(out, "api.data.users_discarded")

	keptList, _ := users.([]any)
	discardedList, _ := discarded.([]any)

	if got := names(keptList); !equalStrings(got, []string{"a"}) {
		t.Errorf("aprovados = %v, esperava [a]", got)
	}
	if got := names(discardedList); !equalStrings(got, []string{"b"}) {
		t.Errorf("reprovados = %v, esperava [b]", got)
	}
}

// O caminho dos reprovados pode ser escolhido à mão.
func TestFilterExplicitDiscardedPath(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{
			map[string]any{"name": "a", "age": float64(30)},
			map[string]any{"name": "b", "age": float64(10)},
		},
	}, map[string]any{
		"arrayPath":     "items",
		"condition":     "item.age > 18",
		"discardedPath": "rejeitados",
	})

	if got := names(asList(t, out, "rejeitados")); !equalStrings(got, []string{"b"}) {
		t.Errorf("rejeitados = %v, esperava [b]", got)
	}
}

// Apontar os reprovados para o mesmo caminho dos aprovados perderia um dos conjuntos.
func TestFilterRejectsDiscardedPathEqualToArrayPath(t *testing.T) {
	_, err := FilterExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "filter-1",
		Context: orchestrator.WorkflowContext{"items": []any{map[string]any{"age": float64(30)}}},
		Data:    map[string]any{"arrayPath": "items", "condition": "item.age > 18", "discardedPath": "items"},
	})
	if err == nil {
		t.Fatal("esperava erro quando os dois caminhos coincidem")
	}
}

// Este era o bug que derrubava o nó inteiro: um item sem o campo da condição abortava o filtro.
// Agora conta como reprovado.
func TestFilterItemMissingFieldIsRejectedNotFatal(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{
			map[string]any{"name": "a", "age": float64(30)},
			map[string]any{"name": "sem-idade"},
			map[string]any{"name": "c", "age": float64(25)},
		},
	}, map[string]any{"arrayPath": "items", "condition": "item.age > 18"})

	if got := names(asList(t, out, "items")); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("aprovados = %v, esperava [a c]", got)
	}
	if got := names(asList(t, out, "items_discarded")); !equalStrings(got, []string{"sem-idade"}) {
		t.Errorf("reprovados = %v, esperava [sem-idade]", got)
	}
}

// Falhar em todos os itens é expressão errada, não filtro agressivo: tem de falhar alto em vez de
// esvaziar o array e deixar o workflow seguir como se tivesse corrido bem.
func TestFilterConditionFailingOnEveryItemIsAnError(t *testing.T) {
	_, err := FilterExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID: "filter-1",
		Context: orchestrator.WorkflowContext{
			"items": []any{map[string]any{"name": "a"}, map[string]any{"name": "b"}},
		},
		Data: map[string]any{"arrayPath": "items", "condition": "item.age > 18"},
	})
	if err == nil {
		t.Fatal("esperava erro quando a condição falha em todos os itens")
	}
}

// Um filtro sem condição tem de falhar mesmo com o array vazio — senão devolve dois arrays vazios
// que parecem um filtro a funcionar.
func TestFilterEmptyConditionFailsEvenOnEmptyArray(t *testing.T) {
	_, err := FilterExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "filter-1",
		Context: orchestrator.WorkflowContext{"items": []any{}},
		Data:    map[string]any{"arrayPath": "items", "condition": ""},
	})
	if err == nil {
		t.Fatal("esperava erro para condição vazia")
	}
}

// Um array vazio é legítimo: os dois conjuntos ficam vazios, sem erro.
func TestFilterEmptyArrayIsFine(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{"items": []any{}},
		map[string]any{"arrayPath": "items", "condition": "item.age > 18"})

	if got := asList(t, out, "items"); len(got) != 0 {
		t.Errorf("aprovados deviam ser 0, veio %d", len(got))
	}
	if got := asList(t, out, "items_discarded"); len(got) != 0 {
		t.Errorf("reprovados deviam ser 0, veio %d", len(got))
	}
}

// O caminho por omissão é "items", como em SORT e LIMIT.
func TestFilterDefaultsToItemsPath(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{
			map[string]any{"name": "a", "age": float64(30)},
			map[string]any{"name": "b", "age": float64(10)},
		},
	}, map[string]any{"condition": "item.age > 18"})

	if got := names(asList(t, out, "items")); !equalStrings(got, []string{"a"}) {
		t.Errorf("aprovados = %v, esperava [a]", got)
	}
	if got := names(asList(t, out, "items_discarded")); !equalStrings(got, []string{"b"}) {
		t.Errorf("reprovados = %v, esperava [b]", got)
	}
}

// Apontar para um caminho que não é um array tem de falhar com uma mensagem clara.
func TestFilterNonArrayPathFails(t *testing.T) {
	_, err := FilterExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "filter-1",
		Context: orchestrator.WorkflowContext{"foo": "bar"},
		Data:    map[string]any{"arrayPath": "foo", "condition": "item == 1"},
	})
	if err == nil {
		t.Fatal("esperava erro para um caminho que não é array")
	}
}

// O resto do contexto não se perde no output do nó — antes só saíam o array e a porta.
func TestFilterOutputCarriesWholeContext(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{map[string]any{"name": "a", "age": float64(30)}},
		"user":  map[string]any{"id": float64(7)},
	}, map[string]any{"arrayPath": "items", "condition": "item.age > 18"})

	if _, ok := out["user"]; !ok {
		t.Errorf("o output devia preservar o resto do contexto; chaves: %v", keysOf(out))
	}
	if _, ok := out["__activePorts"]; !ok {
		t.Error("o output devia anunciar as portas ativas")
	}
}

// A condição pode olhar para o resto do fluxo através de $context — é a forma de comparar cada
// item com um valor que não está dentro dele.
func TestFilterConditionCanReadOuterContext(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"minAge": float64(20),
		"items": []any{
			map[string]any{"name": "a", "age": float64(30)},
			map[string]any{"name": "b", "age": float64(10)},
		},
	}, map[string]any{"arrayPath": "items", "condition": "item.age > $context.minAge"})

	if got := names(asList(t, out, "items")); !equalStrings(got, []string{"a"}) {
		t.Errorf("aprovados = %v, esperava [a]", got)
	}
}

// "index" é a posição no array original. O validador do copilot já dizia ao modelo que o FILTER o
// expõe, mas o executor nunca o injetava — a condição não compilava e o nó falhava.
func TestFilterConditionCanUseIndex(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{
			map[string]any{"name": "a"},
			map[string]any{"name": "b"},
			map[string]any{"name": "c"},
		},
	}, map[string]any{"arrayPath": "items", "condition": "index != 1"})

	if got := names(asList(t, out, "items")); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("aprovados = %v, esperava [a c]", got)
	}
	if got := names(asList(t, out, "items_discarded")); !equalStrings(got, []string{"b"}) {
		t.Errorf("reprovados = %v, esperava [b]", got)
	}
}

// ── Modo "rules" ──────────────────────────────────────────────────────────────
// Estava declarado no descriptor e nunca era lido: quem escolhesse "Rules" na UI não via efeito.

func TestFilterRulesMode(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{
			map[string]any{"name": "a", "age": float64(30)},
			map[string]any{"name": "b", "age": float64(10)},
			map[string]any{"name": "c", "age": float64(25)},
		},
	}, map[string]any{
		"arrayPath": "items",
		"mode":      "rules",
		"rules": []any{
			map[string]any{"field": "age", "operator": "gt", "value": "18"},
		},
	})

	if got := names(asList(t, out, "items")); !equalStrings(got, []string{"a", "c"}) {
		t.Errorf("aprovados = %v, esperava [a c]", got)
	}
	if got := names(asList(t, out, "items_discarded")); !equalStrings(got, []string{"b"}) {
		t.Errorf("reprovados = %v, esperava [b]", got)
	}
}

// Todas as regras têm de passar (AND), como no IF.
func TestFilterRulesModeRequiresAllRules(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{
			map[string]any{"name": "a", "age": float64(30), "active": true},
			map[string]any{"name": "b", "age": float64(30), "active": false},
		},
	}, map[string]any{
		"arrayPath": "items",
		"mode":      "rules",
		"rules": []any{
			map[string]any{"field": "age", "operator": "gt", "value": "18"},
			map[string]any{"field": "active", "operator": "eq", "value": "true"},
		},
	})

	if got := names(asList(t, out, "items")); !equalStrings(got, []string{"a"}) {
		t.Errorf("aprovados = %v, esperava [a]", got)
	}
}

// Uma regra pode olhar para um campo aninhado, e um campo ausente conta como vazio.
func TestFilterRulesModeNestedFieldAndMissingField(t *testing.T) {
	out := runFilter(t, orchestrator.WorkflowContext{
		"items": []any{
			map[string]any{"name": "a", "address": map[string]any{"city": "Luanda"}},
			map[string]any{"name": "b", "address": map[string]any{"city": "Benguela"}},
			map[string]any{"name": "c"},
		},
	}, map[string]any{
		"arrayPath": "items",
		"mode":      "rules",
		"rules": []any{
			map[string]any{"field": "address.city", "operator": "eq", "value": "Luanda"},
		},
	})

	if got := names(asList(t, out, "items")); !equalStrings(got, []string{"a"}) {
		t.Errorf("aprovados = %v, esperava [a]", got)
	}
	if got := names(asList(t, out, "items_discarded")); !equalStrings(got, []string{"b", "c"}) {
		t.Errorf("reprovados = %v, esperava [b c]", got)
	}
}

// Sem regras, o modo "rules" tem de falhar em vez de aprovar tudo.
func TestFilterRulesModeWithoutRulesFails(t *testing.T) {
	_, err := FilterExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "filter-1",
		Context: orchestrator.WorkflowContext{"items": []any{map[string]any{"age": float64(30)}}},
		Data:    map[string]any{"arrayPath": "items", "mode": "rules"},
	})
	if err == nil {
		t.Fatal("esperava erro para o modo rules sem regras")
	}
}
