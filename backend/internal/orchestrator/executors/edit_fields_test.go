package executors

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestEditFieldsExecutor(t *testing.T) {
	ctx := context.Background()

	t.Run("ChainedFieldsAndGlobalContext", func(t *testing.T) {
		// Contexto global do workflow
		workflowCtx := orchestrator.WorkflowContext{
			"items": []any{
				map[string]any{"first_name": "Gelson", "id": 101},
			},
			"apiResponse": map[string]any{
				"status": 200,
			},
		}

		// Configuração do Node EDIT_FIELDS
		params := orchestrator.ExecutorParams{
			Context: workflowCtx,
			Data: map[string]any{
				"arrayPath": "items",
				"fields": []any{
					// Campo 1: Usa um valor do próprio item
					map[string]any{"name": "fullName", "value": "{{first_name}} Costa"},
					// Campo 2: Usa o Campo 1 que acabou de ser criado (encadeamento)
					map[string]any{"name": "greeting", "value": "Hello {{fullName}}!"},
					// Campo 3: Usa uma variável global do contexto
					map[string]any{"name": "apiStatus", "value": "API returned {{apiResponse.status}}"},
				},
			},
		}

		result, err := EditFieldsExecutor(ctx, params)
		if err != nil {
			t.Fatalf("EditFieldsExecutor falhou: %v", err)
		}

		itemsRaw, ok := result["items"].([]any)
		if !ok || len(itemsRaw) != 1 {
			t.Fatalf("Esperado 1 item no resultado, obteve %v", result["items"])
		}

		item, ok := itemsRaw[0].(map[string]any)
		if !ok {
			t.Fatalf("Item não é um map: %v", itemsRaw[0])
		}

		// Valida campo 1 (original + string append)
		if item["fullName"] != "Gelson Costa" {
			t.Errorf("Esperado fullName 'Gelson Costa', obteve %v", item["fullName"])
		}

		// Valida campo 2 (encadeamento: leu o campo 1 criado no mesmo node)
		if item["greeting"] != "Hello Gelson Costa!" {
			t.Errorf("Esperado greeting 'Hello Gelson Costa!', obteve %v", item["greeting"])
		}

		// Valida campo 3 (leu contexto global)
		if item["apiStatus"] != "API returned 200" {
			t.Errorf("Esperado apiStatus 'API returned 200', obteve %v", item["apiStatus"])
		}
	})
}
