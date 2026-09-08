package executors

import (
	"context"
	"fmt"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// LoopItemsExecutor implements the LOOP_OVER_ITEMS executor which splits massive arrays
// into manageable batches (chunks) and iterates sequentially over each batch with optional delay,
// protecting memory and avoiding rate-limiting on downstream API services.
func LoopItemsExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	data := params.Data
	stateKey := "__loopItemsState_" + params.NodeID

	var state map[string]any
	if existingState, ok := params.Context[stateKey].(map[string]any); ok {
		state = existingState
	} else {
		// 1. Extração dos itens de entrada
		var arr []any
		if rawItems, ok := data["items"].([]any); ok && len(rawItems) > 0 {
			arr = rawItems
		} else {
			inputPath, _ := data["inputPath"].(string)
			if inputPath == "" {
				inputPath = "items"
			}
			resolvedArr, err := getArrayFromContext(params.Context, inputPath)
			if err == nil && resolvedArr != nil {
				arr = resolvedArr
			}
		}

		// 2. Parâmetros de chunking
		chunkSize := int(getFloat(data, "chunkSize", 50))
		if chunkSize <= 0 {
			chunkSize = 50
		}

		delayMs := int(getFloat(data, "delayBetweenBatchesMs", 0))
		if delayMs <= 0 {
			delayMs = int(getFloat(data, "delayMs", 0))
		}
		if delayMs < 0 {
			delayMs = 0
		}

		maxBatches := int(getFloat(data, "maxBatches", 1000))
		if maxBatches <= 0 {
			maxBatches = 1000
		}

		// Se o array estiver vazio, termina imediatamente pela porta "done"
		if len(arr) == 0 {
			return orchestrator.WorkflowContext{
				"__activePorts": []string{"done"},
				"currentBatch":  []any{},
				"batch":         []any{},
				"batchIndex":    0,
				"totalBatches":  0,
				"totalItems":    0,
				"batches":       []any{},
			}, nil
		}

		// 3. Fatiamento em lotes (Chunking)
		var batches [][]any
		for i := 0; i < len(arr); i += chunkSize {
			end := i + chunkSize
			if end > len(arr) {
				end = len(arr)
			}
			batchSlice := make([]any, end-i)
			copy(batchSlice, arr[i:end])
			batches = append(batches, batchSlice)
		}

		if len(batches) > maxBatches {
			return nil, fmt.Errorf("LOOP_OVER_ITEMS node: gerou %d lotes, excedendo o limite máximo de %d", len(batches), maxBatches)
		}

		state = map[string]any{
			"batches":      batches,
			"batchIndex":   0,
			"totalBatches": len(batches),
			"totalItems":   len(arr),
			"chunkSize":    chunkSize,
			"delayMs":      delayMs,
		}
	}

	// 4. Leitura do estado de iteração
	batchesRaw := state["batches"]
	var batches [][]any
	if typedBatches, ok := batchesRaw.([][]any); ok {
		batches = typedBatches
	} else if anySlice, ok := batchesRaw.([]any); ok {
		for _, b := range anySlice {
			if bArr, ok := b.([]any); ok {
				batches = append(batches, bArr)
			}
		}
	}

	var batchIndex int
	if f, ok := state["batchIndex"].(float64); ok {
		batchIndex = int(f)
	} else if i, ok := state["batchIndex"].(int); ok {
		batchIndex = i
	}

	totalItems := 0
	if f, ok := state["totalItems"].(float64); ok {
		totalItems = int(f)
	} else if i, ok := state["totalItems"].(int); ok {
		totalItems = i
	}

	delayMs := 0
	if f, ok := state["delayMs"].(float64); ok {
		delayMs = int(f)
	} else if i, ok := state["delayMs"].(int); ok {
		delayMs = i
	}

	// 5. Se ainda há lotes a processar
	if batchIndex < len(batches) {
		// Pausa respeitosa entre lotes (rate-limit / backpressure) a partir do segundo lote
		if delayMs > 0 && batchIndex > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(delayMs) * time.Millisecond):
			}
		}

		currentBatch := batches[batchIndex]
		isFirst := batchIndex == 0
		isLast := batchIndex == len(batches)-1

		state["batchIndex"] = batchIndex + 1

		return orchestrator.WorkflowContext{
			"__activePorts": []string{"loop", "batch"},
			"currentBatch":  currentBatch,
			"batch":         currentBatch,
			"batchIndex":    batchIndex,
			"totalBatches":  len(batches),
			"totalItems":    totalItems,
			"isFirstBatch":  isFirst,
			"isLastBatch":   isLast,
			"batches":       batches,
			stateKey:        state,
		}, nil
	}

	// 6. Concluído todos os lotes
	return orchestrator.WorkflowContext{
		"__activePorts": []string{"done"},
		"totalBatches":  len(batches),
		"totalItems":    totalItems,
	}, nil
}
