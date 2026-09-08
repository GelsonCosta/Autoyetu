package execution

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/model"
)

func TestReconstructRetryContext(t *testing.T) {
	targetNodeID := "node-3"

	// Simula registros de node_io_data de passos anteriores
	ioRecords := []model.NodeIOData{
		{
			NodeID:     "node-1",
			OutputData: model.JSON{"customer": "Carlos", "score": 95},
		},
		{
			NodeID:     "node-2",
			OutputData: model.JSON{"invoiceId": "INV-101", "amount": 25000},
		},
		{
			NodeID:     targetNodeID,
			OutputData: model.JSON{"failedStep": true}, // Este nó falhou e NÃO deve entrar no contexto anterior
		},
	}

	accumulated := make(map[string]any)
	for _, rec := range ioRecords {
		if rec.NodeID == targetNodeID {
			continue
		}
		for k, v := range rec.OutputData {
			accumulated[k] = v
		}
	}

	if accumulated["customer"] != "Carlos" {
		t.Errorf("esperava customer=Carlos, obtido %v", accumulated["customer"])
	}
	if accumulated["invoiceId"] != "INV-101" {
		t.Errorf("esperava invoiceId=INV-101, obtido %v", accumulated["invoiceId"])
	}
	if _, exists := accumulated["failedStep"]; exists {
		t.Errorf("o nó alvo não deveria ter seus dados no contexto reconstruído")
	}
}
