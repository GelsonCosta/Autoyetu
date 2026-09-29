package executors

import (
	"context"
	"testing"

	"github.com/expr-lang/expr"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// O cache indexava apenas a string do script, então dois nós com a MESMA condição partilhavam um
// programa compilado. Este era o sintoma: o IF compilava a condição com as variáveis do contexto
// no env, o FILTER recebia esse programa pronto e rebentava ao correr com o env dele, onde essas
// variáveis não existem.
func TestExprCacheDoesNotLeakBetweenNodeTypes(t *testing.T) {
	const cond = "shared_probe_value > 18"

	// Um nó IF compila primeiro, com o contexto achatado no env.
	if _, err := IfExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "if-1",
		Context: orchestrator.WorkflowContext{"shared_probe_value": float64(30)},
		Data:    map[string]any{"mode": "expression", "condition": cond},
	}); err != nil {
		t.Fatalf("IF devolveu erro: %v", err)
	}

	// O FILTER usa a mesma condição. Antes falhava com "cannot fetch ... from <nil>".
	if _, err := FilterExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID: "filter-1",
		Context: orchestrator.WorkflowContext{
			"items": []any{map[string]any{"shared_probe_value": float64(30)}},
		},
		Data: map[string]any{"arrayPath": "items", "condition": cond},
	}); err == nil {
		t.Fatal("esperava erro: a condição refere-se a uma variável que o FILTER não expõe")
	}
}

// O env do FILTER expõe "item"; o do IF expõe as variáveis do contexto. Um script que só use
// "item" tem de continuar a compilar no FILTER mesmo depois de o IF ter compilado outro script.
func TestFilterStillCompilesAfterIfWithDifferentEnv(t *testing.T) {
	if _, err := IfExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "if-1",
		Context: orchestrator.WorkflowContext{"total": float64(5)},
		Data:    map[string]any{"mode": "expression", "condition": "total > 1"},
	}); err != nil {
		t.Fatalf("IF devolveu erro: %v", err)
	}

	out, err := FilterExecutor(context.Background(), orchestrator.ExecutorParams{
		NodeID: "filter-1",
		Context: orchestrator.WorkflowContext{
			"items": []any{
				map[string]any{"age": float64(30)},
				map[string]any{"age": float64(10)},
			},
		},
		Data: map[string]any{"arrayPath": "items", "condition": "item.age > 18"},
	})
	if err != nil {
		t.Fatalf("FILTER devolveu erro: %v", err)
	}
	if kept, _ := out["items"].([]any); len(kept) != 1 {
		t.Errorf("aprovados = %d, esperava 1", len(kept))
	}
}

// Dois envs com as mesmas variáveis não devem recompilar: o cache continua a servir.
func TestExprCacheReusesIdenticalEnv(t *testing.T) {
	env := map[string]any{"item": map[string]any{}}

	first, err := CompileCached("item.zz_reuse_probe == 1", env, expr.AsBool())
	if err != nil {
		t.Fatalf("primeira compilação falhou: %v", err)
	}
	second, err := CompileCached("item.zz_reuse_probe == 1", env, expr.AsBool())
	if err != nil {
		t.Fatalf("segunda compilação falhou: %v", err)
	}
	if first != second {
		t.Error("o mesmo script com o mesmo env devia reutilizar o programa compilado")
	}
}

// envShape distingue os formatos de environment que causavam a colisão.
func TestEnvShapeDistinguishesEnvironments(t *testing.T) {
	withItem := envShape(map[string]any{"$context": map[string]any{}, "item": map[string]any{}})
	withoutItem := envShape(map[string]any{"$context": map[string]any{}})

	if withItem == withoutItem {
		t.Fatalf("envs diferentes deviam ter assinaturas diferentes: %q", withItem)
	}

	// A ordem das chaves não pode mudar a assinatura, senão o cache nunca acerta.
	a := envShape(map[string]any{"b": 1, "a": "x"})
	b := envShape(map[string]any{"a": "x", "b": 1})
	if a != b {
		t.Errorf("a assinatura devia ser estável face à ordem: %q vs %q", a, b)
	}

	// O mesmo nome com tipos diferentes também separa.
	num := envShape(map[string]any{"v": float64(1)})
	str := envShape(map[string]any{"v": "1"})
	if num == str {
		t.Errorf("tipos diferentes deviam dar assinaturas diferentes: %q", num)
	}
}
