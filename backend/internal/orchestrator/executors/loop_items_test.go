package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestLoopItemsExecutor_Chunking(t *testing.T) {
	// Cria 105 itens
	items := make([]any, 105)
	for i := 0; i < 105; i++ {
		items[i] = map[string]any{"id": i + 1}
	}

	nodeID := "chunk-node-1"
	params := orchestrator.ExecutorParams{
		NodeID: nodeID,
		Data: map[string]any{
			"chunkSize": float64(50),
			"items":     items,
		},
		Context: orchestrator.WorkflowContext{},
	}

	// Lote 1
	res1, err := LoopItemsExecutor(context.Background(), params)
	if err != nil {
		t.Fatalf("erro inesperado no lote 1: %v", err)
	}
	if bIdx := res1["batchIndex"].(int); bIdx != 0 {
		t.Errorf("esperava batchIndex 0, obtido %d", bIdx)
	}
	if tot := res1["totalBatches"].(int); tot != 3 {
		t.Errorf("esperava 3 totalBatches, obtido %d", tot)
	}
	b1 := res1["currentBatch"].([]any)
	if len(b1) != 50 {
		t.Errorf("esperava 50 itens no lote 1, obtido %d", len(b1))
	}
	if isFirst := res1["isFirstBatch"].(bool); !isFirst {
		t.Errorf("lote 1 deveria ter isFirstBatch=true")
	}

	// Lote 2
	params.Context = res1
	res2, err := LoopItemsExecutor(context.Background(), params)
	if err != nil {
		t.Fatalf("erro inesperado no lote 2: %v", err)
	}
	b2 := res2["currentBatch"].([]any)
	if len(b2) != 50 {
		t.Errorf("esperava 50 itens no lote 2, obtido %d", len(b2))
	}
	if bIdx := res2["batchIndex"].(int); bIdx != 1 {
		t.Errorf("esperava batchIndex 1, obtido %d", bIdx)
	}

	// Lote 3 (restante: 5 itens)
	params.Context = res2
	res3, err := LoopItemsExecutor(context.Background(), params)
	if err != nil {
		t.Fatalf("erro inesperado no lote 3: %v", err)
	}
	b3 := res3["currentBatch"].([]any)
	if len(b3) != 5 {
		t.Errorf("esperava 5 itens no lote 3, obtido %d", len(b3))
	}
	if isLast := res3["isLastBatch"].(bool); !isLast {
		t.Errorf("lote 3 deveria ter isLastBatch=true")
	}

	// Finalização (porta done)
	params.Context = res3
	resDone, err := LoopItemsExecutor(context.Background(), params)
	if err != nil {
		t.Fatalf("erro inesperado ao concluir: %v", err)
	}
	activePorts := resDone["__activePorts"].([]string)
	if len(activePorts) != 1 || activePorts[0] != "done" {
		t.Errorf("esperava porta ativa 'done', obtido %v", activePorts)
	}
}

func TestLoopItemsExecutor_EmptyArray(t *testing.T) {
	params := orchestrator.ExecutorParams{
		NodeID: "empty-node",
		Data: map[string]any{
			"chunkSize": float64(10),
			"items":     []any{},
		},
		Context: orchestrator.WorkflowContext{},
	}

	res, err := LoopItemsExecutor(context.Background(), params)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	activePorts := res["__activePorts"].([]string)
	if len(activePorts) != 1 || activePorts[0] != "done" {
		t.Errorf("array vazio deveria ativar imediatamente 'done', obtido %v", activePorts)
	}
}
