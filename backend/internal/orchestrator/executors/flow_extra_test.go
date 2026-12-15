package executors

import (
	"context"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// runRawNode executa um executor de fluxo e devolve o contexto inteiro. Ao
// contrário de runNode, não procura um mapa sob uma variável: estes nós publicam
// arrays e chaves soltas, não um objeto com nome próprio.
func runRawNode(
	t *testing.T,
	exec func(context.Context, orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error),
	data map[string]any,
	ctx orchestrator.WorkflowContext,
) orchestrator.WorkflowContext {
	t.Helper()
	if ctx == nil {
		ctx = orchestrator.WorkflowContext{}
	}
	out, err := exec(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "flow-1",
		Context: ctx,
		Data:    data,
	})
	if err != nil {
		t.Fatalf("executor devolveu erro: %v", err)
	}
	return out
}

// ─── NO_OP ────────────────────────────────────────────────────────────────────

func TestNoOpReturnsContextUnchanged(t *testing.T) {
	ctx := orchestrator.WorkflowContext{
		"items": []any{"a", "b"},
		"api":   map[string]any{"id": float64(7)},
	}
	expected := orchestrator.WorkflowContext{
		"items": []any{"a", "b"},
		"api":   map[string]any{"id": float64(7)},
	}

	out := runRawNode(t, NoOpExecutor, map[string]any{}, ctx)

	if !deepEqualJSON(out, expected) {
		t.Errorf("o contexto devia sair intacto:\n  antes:  %v\n  depois: %v", expected, out)
	}
	if len(out) != len(expected) {
		t.Errorf("o nó não devia acrescentar nem tirar chaves: %v", keysOf(out))
	}
}

func TestNoOpAcceptsEmptyContextAndNoConfiguration(t *testing.T) {
	out, err := NoOpExecutor(context.Background(), orchestrator.ExecutorParams{NodeID: "sem-dados"})
	if err != nil {
		t.Fatalf("um nó sem operação não pode falhar: %v", err)
	}
	if out == nil {
		t.Fatal("esperava um contexto, mesmo vazio")
	}
	if len(out) != 0 {
		t.Errorf("o contexto vazio devia continuar vazio: %v", out)
	}
}

// ─── STOP_AND_ERROR ───────────────────────────────────────────────────────────

// Devolver erro é o mecanismo: o motor marca a execução como falhada e não
// continua o ramo. O teste garante que o nó não inventa outro caminho (como
// devolver um contexto com uma flag) que o motor não trataria.
func TestStopAndErrorReturnsError(t *testing.T) {
	_, err := StopAndErrorExecutor(context.Background(), orchestrator.ExecutorParams{
		Data: map[string]any{"message": "O pagamento foi recusado pelo banco"},
	})
	if err == nil {
		t.Fatal("esperava um erro a interromper o workflow")
	}
	if !strings.Contains(err.Error(), "O pagamento foi recusado pelo banco") {
		t.Errorf("a mensagem perdeu-se no erro: %v", err)
	}
}

func TestStopAndErrorRendersTemplateAndIncludesCode(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"json": map[string]any{"id": "TX-9"}}

	_, err := StopAndErrorExecutor(context.Background(), orchestrator.ExecutorParams{
		Context: ctx,
		Data: map[string]any{
			"message":   "O pagamento {{ $json.id }} foi recusado",
			"errorCode": "PAGAMENTO_RECUSADO",
		},
	})
	if err == nil {
		t.Fatal("esperava um erro")
	}
	for _, expected := range []string{"TX-9", "PAGAMENTO_RECUSADO"} {
		if !strings.Contains(err.Error(), expected) {
			t.Errorf("falta %q na mensagem do erro: %v", expected, err)
		}
	}
}

func TestStopAndErrorRequiresMessage(t *testing.T) {
	runNodeErr(t, StopAndErrorExecutor, map[string]any{})
	runNodeErr(t, StopAndErrorExecutor, map[string]any{"message": "   "})
}

// ─── SPLIT_OUT ────────────────────────────────────────────────────────────────

func TestSplitOutExpandsArrayField(t *testing.T) {
	// Referência para o objeto de entrada: no fim verifica-se que não foi mexido.
	original := map[string]any{
		"id": "P1",
		"linhas": []any{
			map[string]any{"artigo": "A"},
			map[string]any{"artigo": "B"},
		},
	}
	ctx := orchestrator.WorkflowContext{"pedidos": []any{
		original,
		map[string]any{"id": "P2", "linhas": []any{map[string]any{"artigo": "C"}}},
	}}

	out := runRawNode(t, SplitOutExecutor, map[string]any{
		"arrayPath": "pedidos",
		"field":     "linhas",
	}, ctx)

	rows, ok := out["pedidos"].([]any)
	if !ok {
		t.Fatalf("esperava o array achatado em 'pedidos', veio %T", out["pedidos"])
	}
	if len(rows) != 3 {
		t.Fatalf("esperava 3 objetos depois de achatar, vieram %d", len(rows))
	}
	if out["pedidos_count"] != 3 {
		t.Errorf("a contagem devia ser publicada com o sufixo _count: %v", out["pedidos_count"])
	}

	first := rows[0].(map[string]any)
	if first["id"] != "P1" {
		t.Errorf("os outros campos do objeto têm de sobreviver: %v", first)
	}
	if linha, isObject := first["linhas"].(map[string]any); !isObject || linha["artigo"] != "A" {
		t.Errorf("o campo separado devia ter ficado com um elemento só: %v", first["linhas"])
	}
	if second := rows[1].(map[string]any); second["linhas"].(map[string]any)["artigo"] != "B" {
		t.Errorf("o segundo elemento do array devia dar um segundo objeto: %v", second)
	}
	if third := rows[2].(map[string]any); third["id"] != "P2" {
		t.Errorf("os objetos seguintes deviam ser processados: %v", third)
	}

	if len(original["linhas"].([]any)) != 2 {
		t.Error("o objeto de entrada foi alterado em vez de copiado")
	}
}

// Objetos cujo campo não seja um array, ou que nem tenham o campo, passam
// inalterados: este nó achata estrutura, não é um filtro.
func TestSplitOutKeepsObjectsWithoutArrayField(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"items": []any{
		map[string]any{"id": "A", "tags": []any{"x", "y"}},
		map[string]any{"id": "B", "tags": "uma string"},
		map[string]any{"id": "C"},
		"escalar solto",
	}}

	out := runRawNode(t, SplitOutExecutor, map[string]any{
		"arrayPath": "items",
		"field":     "tags",
	}, ctx)

	rows, ok := out["items"].([]any)
	if !ok {
		t.Fatalf("esperava o array em 'items', veio %T", out["items"])
	}
	// A expande-se em 2 objetos; B, C e o escalar ficam como estavam.
	if len(rows) != 5 {
		t.Fatalf("esperava 5 itens, vieram %d", len(rows))
	}
	if rows[0].(map[string]any)["tags"] != "x" || rows[1].(map[string]any)["tags"] != "y" {
		t.Errorf("os dois elementos do array deviam dar dois objetos: %v", rows[:2])
	}
	if rows[2].(map[string]any)["tags"] != "uma string" {
		t.Errorf("um campo que não é array passa inalterado: %v", rows[2])
	}
	if _, exists := rows[3].(map[string]any)["tags"]; exists {
		t.Errorf("um objeto sem o campo passa inalterado: %v", rows[3])
	}
	if rows[4] != "escalar solto" {
		t.Errorf("um item que não é objeto devia ficar como está: %v", rows[4])
	}
	if out["items_count"] != 5 {
		t.Errorf("a contagem é o total de itens depois de achatar: %v", out["items_count"])
	}
}

func TestSplitOutWritesToCustomOutputPath(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"api": map[string]any{
		"lista": []any{
			map[string]any{"id": "A", "tags": []any{"x", "y"}},
			map[string]any{"id": "B", "tags": []any{"z"}},
		},
	}}

	out := runRawNode(t, SplitOutExecutor, map[string]any{
		"arrayPath":  "api.lista",
		"field":      "tags",
		"outputPath": "api.achatado",
	}, ctx)

	api, ok := out["api"].(map[string]any)
	if !ok {
		t.Fatalf("esperava 'api' no contexto, veio %T", out["api"])
	}
	rows, ok := api["achatado"].([]any)
	if !ok {
		t.Fatalf("esperava o resultado em api.achatado, veio %T", api["achatado"])
	}
	if len(rows) != 3 {
		t.Errorf("esperava 3 itens, vieram %d", len(rows))
	}
	if api["achatado_count"] != 3 {
		t.Errorf("a contagem devia seguir o caminho de saída: %v", api["achatado_count"])
	}
	// Com um caminho de saída próprio, o array de origem fica intacto.
	if len(api["lista"].([]any)) != 2 {
		t.Errorf("o array de origem devia ficar intacto: %v", api["lista"])
	}
}

func TestSplitOutAcceptsEmptyArray(t *testing.T) {
	out := runRawNode(t, SplitOutExecutor, map[string]any{
		"arrayPath": "items",
		"field":     "tags",
	}, orchestrator.WorkflowContext{"items": []any{}})

	rows, ok := out["items"].([]any)
	if !ok {
		t.Fatalf("esperava o array em 'items', veio %T", out["items"])
	}
	if len(rows) != 0 {
		t.Errorf("um array vazio não deve ganhar itens: %v", rows)
	}
	if out["items_count"] != 0 {
		t.Errorf("a contagem devia ser 0: %v", out["items_count"])
	}
}

func TestSplitOutRequiresArrayPathAndField(t *testing.T) {
	runNodeErr(t, SplitOutExecutor, map[string]any{"field": "tags"})
	runNodeErr(t, SplitOutExecutor, map[string]any{"arrayPath": "items"})
}

func TestSplitOutRejectsMissingOrNonArrayPath(t *testing.T) {
	runNodeErr(t, SplitOutExecutor, map[string]any{"arrayPath": "naoExiste", "field": "tags"})

	runNodeErrCtx(t, SplitOutExecutor, map[string]any{"arrayPath": "obj", "field": "tags"},
		orchestrator.WorkflowContext{"obj": map[string]any{"a": "1"}})
}
