package banzami

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestBanzamiDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://banzami.com/icon.svg")

	expectedTypes := []string{
		"BANZAMI_CREATE_TRANSACTION",
		"BANZAMI_GET_TRANSACTION",
		"BANZAMI_REFUND",
		"BANZAMI_CREATE_PAYMENT_LINK",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Fatalf("descritor %s não registado no registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("esperado type %s, obtido %s", nodeType, desc.Type)
		}
		if desc.IntegrationID != "banzami" {
			t.Errorf("esperado IntegrationID 'banzami', obtido %s", desc.IntegrationID)
		}
		if desc.Category != "action" || desc.RootCategoryID != "action" {
			t.Errorf("esperado category/rootCategoryId 'action' em %s", nodeType)
		}
		if desc.Version != 1 {
			t.Errorf("esperada Version 1 em %s, obtida %d", nodeType, desc.Version)
		}
		if desc.Icon != "https://banzami.com/icon.svg" {
			t.Errorf("esperado icon personalizado em %s, obtido %s", nodeType, desc.Icon)
		}
		if _, ok := r.GetExecutor(nodeType); !ok {
			t.Errorf("executor de %s não encontrado", nodeType)
		}
	}
}

// TestKwanzasToCents garante a conversão para a unidade menor (1 Kz = 100 cêntimos).
func TestKwanzasToCents(t *testing.T) {
	cases := []struct {
		kwanzas float64
		cents   int64
	}{
		{15000, 1500000},
		{1, 100},
		{0.01, 1},
		{10.5, 1050},
		{15000.75, 1500075},
		{0, 0},
	}

	for _, c := range cases {
		if got := kwanzasToCents(c.kwanzas); got != c.cents {
			t.Errorf("kwanzasToCents(%v) = %d, esperado %d", c.kwanzas, got, c.cents)
		}
	}
}

// TestBanzamiEnvironmentSelection garante que o prefixo da chave escolhe o ambiente.
func TestBanzamiEnvironmentSelection(t *testing.T) {
	cases := []struct {
		apiKey  string
		env     string
		baseURL string
	}{
		{"bz_test_1234567890", "sandbox", "https://sandbox-api.banzami.com/v1"},
		{"bz_live_abcdefghij", "live", "https://api.banzami.com/v1"},
		{"chave-sem-prefixo", "sandbox", "https://sandbox-api.banzami.com/v1"},
	}

	for _, c := range cases {
		env, base := banzamiEnvironmentForKey(c.apiKey)
		if env != c.env {
			t.Errorf("chave %q: esperado ambiente %s, obtido %s", c.apiKey, c.env, env)
		}

		params := orchestrator.ExecutorParams{
			Data:    map[string]any{"apiKey": c.apiKey},
			Context: map[string]any{},
		}
		cfg, err := resolveBanzamiConfig(params)
		if err != nil {
			t.Fatalf("resolveBanzamiConfig falhou para %q: %v", c.apiKey, err)
		}
		if cfg.Env != c.env {
			t.Errorf("chave %q: esperado cfg.Env %s, obtido %s", c.apiKey, c.env, cfg.Env)
		}
		if cfg.BaseURL != c.baseURL {
			t.Errorf("chave %q: esperada BaseURL %s, obtida %s", c.apiKey, c.baseURL, cfg.BaseURL)
		}
		_ = base
	}
}

func TestExecuteCreateTransaction(t *testing.T) {
	var gotPath, gotIdempotencyKey, gotAuth string
	var gotBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotIdempotencyKey = r.Header.Get("Idempotency-Key")
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"txn_123","status":"pending","amount":1500000,"currency":"AOA","reference":"PED-1"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		NodeID: "node-1",
		Data: map[string]any{
			"apiKey":      "bz_test_1234567890",
			"baseUrl":     server.URL,
			"amount":      float64(15000), // Kwanzas
			"currency":    "AOA",
			"description": "Pedido de teste",
			"reference":   "PED-1",
		},
		Context: map[string]any{},
	}

	result, err := ExecuteCreateTransaction(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteCreateTransaction falhou: %v", err)
	}

	if gotPath != "/v1/transactions" {
		t.Errorf("esperado path /v1/transactions, obtido %s", gotPath)
	}
	if gotIdempotencyKey == "" {
		t.Errorf("esperado header Idempotency-Key no POST")
	}
	if gotAuth != "Bearer bz_test_1234567890" {
		t.Errorf("esperado Authorization Bearer com a chave, obtido %q", gotAuth)
	}
	// 15000 Kz -> 1500000 cêntimos
	if gotBody["amount"] != float64(1500000) {
		t.Fatalf("esperado amount 1500000 cêntimos no payload, obtido %v", gotBody["amount"])
	}
	if gotBody["currency"] != "AOA" {
		t.Errorf("esperada currency AOA, obtida %v", gotBody["currency"])
	}
	if gotBody["reference"] != "PED-1" {
		t.Errorf("esperada reference PED-1, obtida %v", gotBody["reference"])
	}

	out, ok := result["banzamiPayment"].(map[string]any)
	if !ok {
		t.Fatalf("esperado resultado sob a chave 'banzamiPayment', obtido %v", result)
	}
	if out["transactionId"] != "txn_123" {
		t.Errorf("esperado transactionId txn_123, obtido %v", out["transactionId"])
	}
	if out["status"] != "pending" {
		t.Errorf("esperado status pending, obtido %v", out["status"])
	}
	if out["amountCents"] != int64(1500000) {
		t.Errorf("esperado amountCents 1500000, obtido %v", out["amountCents"])
	}
	if out["amount"] != float64(15000) {
		t.Errorf("esperado amount 15000 Kwanzas na saída, obtido %v", out["amount"])
	}
}

func TestBanzamiIdempotencyKeyIsStable(t *testing.T) {
	var keys []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"txn_1","status":"pending","amount":1500000,"currency":"AOA"}`))
	}))
	defer server.Close()

	newParams := func() orchestrator.ExecutorParams {
		return orchestrator.ExecutorParams{
			NodeID: "node-1",
			Data: map[string]any{
				"apiKey":      "bz_test_1234567890",
				"baseUrl":     server.URL,
				"amount":      float64(15000),
				"currency":    "AOA",
				"description": "Pedido de teste",
				"reference":   "PED-1",
			},
			Context: map[string]any{},
		}
	}

	if _, err := ExecuteCreateTransaction(context.Background(), newParams()); err != nil {
		t.Fatalf("primeira execução falhou: %v", err)
	}
	if _, err := ExecuteCreateTransaction(context.Background(), newParams()); err != nil {
		t.Fatalf("segunda execução falhou: %v", err)
	}

	if len(keys) != 2 {
		t.Fatalf("esperados 2 pedidos, obtidos %d", len(keys))
	}
	if keys[0] == "" {
		t.Fatalf("Idempotency-Key vazio")
	}
	if keys[0] != keys[1] {
		t.Errorf("esperada chave de idempotência estável, obtidas %q e %q", keys[0], keys[1])
	}
}

func TestExecuteCreateTransactionValidation(t *testing.T) {
	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":  "bz_test_1234567890",
			"baseUrl": "http://127.0.0.1:1",
			"amount":  float64(0),
		},
		Context: map[string]any{},
	}
	if _, err := ExecuteCreateTransaction(context.Background(), params); err == nil {
		t.Errorf("esperado erro quando o valor é 0")
	}

	semChave := orchestrator.ExecutorParams{
		Data:    map[string]any{"amount": float64(100)},
		Context: map[string]any{},
	}
	if _, err := ExecuteCreateTransaction(context.Background(), semChave); err == nil {
		t.Errorf("esperado erro quando a chave de API não existe")
	}
}

func TestExecuteGetTransaction(t *testing.T) {
	var gotPath, gotMethod string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"txn_999","status":"paid","amount":1500000,"currency":"AOA"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":        "bz_test_1234567890",
			"baseUrl":       server.URL,
			"transactionId": "txn_999",
		},
		Context: map[string]any{},
	}

	result, err := ExecuteGetTransaction(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteGetTransaction falhou: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("esperado GET, obtido %s", gotMethod)
	}
	if gotPath != "/v1/transactions/txn_999" {
		t.Errorf("esperado path /v1/transactions/txn_999, obtido %s", gotPath)
	}

	out, ok := result["banzamiTransaction"].(map[string]any)
	if !ok {
		t.Fatalf("esperado resultado sob a chave 'banzamiTransaction', obtido %v", result)
	}
	if out["status"] != "paid" {
		t.Errorf("esperado status paid, obtido %v", out["status"])
	}
	if out["amount"] != float64(15000) {
		t.Errorf("esperado amount 15000 Kwanzas, obtido %v", out["amount"])
	}
	if out["amountCents"] != int64(1500000) {
		t.Errorf("esperado amountCents 1500000, obtido %v", out["amountCents"])
	}

	// Sem transactionId
	semID := orchestrator.ExecutorParams{
		Data:    map[string]any{"apiKey": "bz_test_1234567890"},
		Context: map[string]any{},
	}
	if _, err := ExecuteGetTransaction(context.Background(), semID); err == nil {
		t.Errorf("esperado erro sem transactionId")
	}
}

func TestExecuteRefund(t *testing.T) {
	var gotPath, gotIdempotencyKey string
	var gotBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotIdempotencyKey = r.Header.Get("Idempotency-Key")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"ref_1","status":"processed","amount":500000}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":        "bz_test_1234567890",
			"baseUrl":       server.URL,
			"transactionId": "txn_999",
			"amount":        float64(5000), // Kwanzas
		},
		Context: map[string]any{},
	}

	result, err := ExecuteRefund(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteRefund falhou: %v", err)
	}

	if gotPath != "/v1/transactions/txn_999/refunds" {
		t.Errorf("esperado path /v1/transactions/txn_999/refunds, obtido %s", gotPath)
	}
	if gotIdempotencyKey == "" {
		t.Errorf("esperado header Idempotency-Key no POST de reembolso")
	}
	if gotBody["amount"] != float64(500000) {
		t.Fatalf("esperado amount 500000 cêntimos, obtido %v", gotBody["amount"])
	}

	out, ok := result["banzamiRefund"].(map[string]any)
	if !ok {
		t.Fatalf("esperado resultado sob a chave 'banzamiRefund', obtido %v", result)
	}
	if out["refundId"] != "ref_1" {
		t.Errorf("esperado refundId ref_1, obtido %v", out["refundId"])
	}
	if out["fullRefund"] != false {
		t.Errorf("esperado fullRefund false, obtido %v", out["fullRefund"])
	}
	if out["amount"] != float64(5000) {
		t.Errorf("esperado amount 5000 Kwanzas, obtido %v", out["amount"])
	}
}

func TestExecuteRefundTotal(t *testing.T) {
	var gotBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"ref_2","status":"processed"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":        "bz_live_abcdefghij",
			"baseUrl":       server.URL,
			"transactionId": "txn_999",
		},
		Context: map[string]any{},
	}

	result, err := ExecuteRefund(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteRefund (total) falhou: %v", err)
	}

	if _, exists := gotBody["amount"]; exists {
		t.Errorf("reembolso total não deve enviar 'amount' no payload: %v", gotBody)
	}

	out, ok := result["banzamiRefund"].(map[string]any)
	if !ok {
		t.Fatalf("esperado resultado sob a chave 'banzamiRefund', obtido %v", result)
	}
	if out["fullRefund"] != true {
		t.Errorf("esperado fullRefund true, obtido %v", out["fullRefund"])
	}
}

func TestExecuteCreatePaymentLink(t *testing.T) {
	var gotPath string
	var gotBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"lnk_1","url":"https://pay.banzami.com/lnk_1","status":"active","amount":1500000}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":      "bz_test_1234567890",
			"baseUrl":     server.URL,
			"amount":      float64(15000),
			"description": "Encomenda #1234",
		},
		Context: map[string]any{},
	}

	result, err := ExecuteCreatePaymentLink(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteCreatePaymentLink falhou: %v", err)
	}

	if gotPath != "/v1/payment-links" {
		t.Errorf("esperado path /v1/payment-links, obtido %s", gotPath)
	}
	if gotBody["amount"] != float64(1500000) {
		t.Fatalf("esperado amount 1500000 cêntimos, obtido %v", gotBody["amount"])
	}

	out, ok := result["banzamiLink"].(map[string]any)
	if !ok {
		t.Fatalf("esperado resultado sob a chave 'banzamiLink', obtido %v", result)
	}
	if out["url"] != "https://pay.banzami.com/lnk_1" {
		t.Errorf("esperado url do link, obtido %v", out["url"])
	}
	if out["openAmount"] != false {
		t.Errorf("esperado openAmount false, obtido %v", out["openAmount"])
	}
}

func TestExecuteCreatePaymentLinkOpenAmount(t *testing.T) {
	var gotBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"lnk_2","url":"https://pay.banzami.com/lnk_2","status":"active"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":      "bz_test_1234567890",
			"baseUrl":     server.URL,
			"amount":      "", // valor aberto
			"description": "Doação",
		},
		Context: map[string]any{},
	}

	result, err := ExecuteCreatePaymentLink(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteCreatePaymentLink (valor aberto) falhou: %v", err)
	}

	if _, exists := gotBody["amount"]; exists {
		t.Errorf("link de valor aberto não deve enviar 'amount' no payload: %v", gotBody)
	}

	out, ok := result["banzamiLink"].(map[string]any)
	if !ok {
		t.Fatalf("esperado resultado sob a chave 'banzamiLink', obtido %v", result)
	}
	if out["openAmount"] != true {
		t.Errorf("esperado openAmount true, obtido %v", out["openAmount"])
	}
	if out["url"] != "https://pay.banzami.com/lnk_2" {
		t.Errorf("esperado url do link, obtido %v", out["url"])
	}
}
