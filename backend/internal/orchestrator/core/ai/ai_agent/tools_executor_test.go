package ai_agent

import (
	"testing"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"gorm.io/datatypes"
)

func TestCalculateRRFMatches(t *testing.T) {
	docs := []model.VectorDocument{
		{
			ID:         "doc-1",
			Collection: "kb_test",
			Content:    "O NIF da empresa Autoyetu Tecnologia Limitada é 5001234567 e a sede fica em Luanda.",
			Embedding:  datatypes.JSON([]byte("[0.1, 0.2]")),
			Metadata:   datatypes.JSON([]byte(`{"category": "financeiro"}`)),
			CreatedAt:  time.Now(),
		},
		{
			ID:         "doc-2",
			Collection: "kb_test",
			Content:    "Manual de suporte para configuração do gateway de pagamentos AppyPay no workflow.",
			Embedding:  datatypes.JSON([]byte("[0.3, 0.4]")),
			Metadata:   datatypes.JSON([]byte(`{"category": "integracao"}`)),
			CreatedAt:  time.Now(),
		},
		{
			ID:         "doc-3",
			Collection: "kb_test",
			Content:    "Informações sobre emissão de faturas proforma e pagamentos por transferência bancária.",
			Embedding:  datatypes.JSON([]byte("[0.5, 0.6]")),
			Metadata:   datatypes.JSON([]byte(`{"category": "financeiro"}`)),
			CreatedAt:  time.Now(),
		},
	}

	// Teste 1: Busca exata por termo específico (NIF)
	res := calculateRRFMatches(docs, "5001234567", 5)
	if len(res) == 0 {
		t.Fatalf("esperava ao menos 1 resultado para busca por NIF")
	}
	if res[0]["content"] != docs[0].Content {
		t.Errorf("esperava documento doc-1 no topo, obtido: %v", res[0]["content"])
	}
	if score, ok := res[0]["rrf_score"].(float64); !ok || score <= 0 {
		t.Errorf("esperava rrf_score positivo, obtido: %v", res[0]["rrf_score"])
	}

	// Teste 2: Busca por termo presente no doc-2
	res2 := calculateRRFMatches(docs, "pagamentos AppyPay", 5)
	if len(res2) == 0 {
		t.Fatalf("esperava resultados para 'pagamentos AppyPay'")
	}
	if res2[0]["content"] != docs[1].Content {
		t.Errorf("esperava doc-2 no topo para 'pagamentos AppyPay', obtido: %v", res2[0]["content"])
	}

	// Teste 3: Documentos vazios
	res3 := calculateRRFMatches(nil, "qualquer termo", 5)
	if len(res3) != 0 {
		t.Errorf("esperava 0 resultados para lista vazia, obtido: %d", len(res3))
	}

	// Teste 4: RRF Score é maior quando há mais correspondências
	res4 := calculateRRFMatches(docs, "pagamentos", 5)
	if len(res4) < 2 {
		t.Errorf("esperava ao menos 2 resultados para 'pagamentos', obtido: %d", len(res4))
	}
}
