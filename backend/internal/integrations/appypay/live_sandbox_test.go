package appypay

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

func TestLiveAppyPaySandbox(t *testing.T) {
	ctx := context.Background()

	creds := map[string]any{
		"environment":  "sandbox",
		"clientId":     "9caa54ea-aaf4-4f9a-9497-d18b1f05d605",
		"clientSecret": "oEH8Q~XP1yfjyusAUEcYJLhvfg-1RZ0Qjws8idtY",
		"resource":     "2aed7612-de64-46b5-9e59-1f48f8902d14",
		"refKey":       "9381cba1-e104-4bbb-b317-d03b5fa79cb7",
		"gpoKey":       "c676be0c-8a66-46b5-86e7-0cc78a890fba",
	}

	txSuffix := time.Now().Unix() % 100000

	// -------------------------------------------------------------------------
	// 1. LIVE TEST: Criar Referência Multicaixa (REF)
	// -------------------------------------------------------------------------
	t.Run("LiveCreateMulticaixaReference", func(t *testing.T) {
		merchantTxID := fmt.Sprintf("REF%d", txSuffix)
		params := orchestrator.ExecutorParams{
			Data: map[string]any{
				"environment":           creds["environment"],
				"clientId":              creds["clientId"],
				"clientSecret":          creds["clientSecret"],
				"resource":              creds["resource"],
				"refKey":                creds["refKey"],
				"amount":                5000.0,
				"merchantTransactionId": merchantTxID,
				"description":           "Teste Autoyetu Live",
				"expiryMinutes":         1440,
				"variableName":          "refResult",
			},
			Context: make(orchestrator.WorkflowContext),
		}

		out, err := ExecuteCreateReference(ctx, params)
		if err != nil {
			t.Fatalf("❌ Falha na criação da Referência ao vivo: %v", err)
		}

		refData, ok := out["refResult"].(map[string]any)
		if !ok {
			t.Fatalf("❌ Resposta refResult inválida: %+v", out)
		}

		pretty, _ := json.MarshalIndent(refData, "", "  ")
		fmt.Printf("\n========================================\n")
		fmt.Printf("✅ SUCESSO: Referência Multicaixa Criada ao Vivo!\n")
		fmt.Printf("Entidade: %v\n", refData["entity"])
		fmt.Printf("Referência: %v\n", refData["referenceNumber"])
		fmt.Printf("Valor: %v AOA\n", refData["amount"])
		fmt.Printf("Validade: %v\n", refData["dueDate"])
		fmt.Printf("Transaction ID: %v\n", refData["transactionId"])
		fmt.Printf("Resposta Completa:\n%s\n", string(pretty))
		fmt.Printf("========================================\n\n")
	})

	// -------------------------------------------------------------------------
	// 2. LIVE TEST: Multicaixa Express Push (MCX GPO)
	// -------------------------------------------------------------------------
	t.Run("LiveSendMCXPush", func(t *testing.T) {
		merchantTxID := fmt.Sprintf("GPO%d", txSuffix)
		params := orchestrator.ExecutorParams{
			Data: map[string]any{
				"environment":           creds["environment"],
				"clientId":              creds["clientId"],
				"clientSecret":          creds["clientSecret"],
				"resource":              creds["resource"],
				"gpoKey":                creds["gpoKey"],
				"phone":                 "900000000", // Número Sandbox reservado
				"amount":                2500.0,
				"merchantTransactionId": merchantTxID,
				"description":           "Teste MCX Express",
				"variableName":          "mcxPushResult",
			},
			Context: make(orchestrator.WorkflowContext),
		}

		out, err := ExecuteSendMCXPush(ctx, params)
		if err != nil {
			t.Fatalf("❌ Falha no envio do MCX Push ao vivo: %v", err)
		}

		mcxData, ok := out["mcxPushResult"].(map[string]any)
		if !ok {
			t.Fatalf("❌ Resposta mcxPushResult inválida: %+v", out)
		}

		pretty, _ := json.MarshalIndent(mcxData, "", "  ")
		fmt.Printf("\n========================================\n")
		fmt.Printf("✅ SUCESSO: Notificação MCX Express Disparada ao Vivo!\n")
		fmt.Printf("Telefone: 900000000\n")
		fmt.Printf("Valor: %v AOA\n", mcxData["amount"])
		fmt.Printf("Status: %v\n", mcxData["status"])
		fmt.Printf("Transaction ID: %v\n", mcxData["transactionId"])
		fmt.Printf("Resposta Completa:\n%s\n", string(pretty))
		fmt.Printf("========================================\n\n")
	})
}
