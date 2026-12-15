package esms

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestESMSDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://esmsafrica.io/icon.svg")

	expectedTypes := []string{
		"ESMS_SEND_SMS",
		"ESMS_SEND_BULK",
		"ESMS_CHECK_BALANCE",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Fatalf("descritor %s não registado no registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("esperado type %s, obtido %s", nodeType, desc.Type)
		}
		if desc.IntegrationID != "esms" {
			t.Errorf("esperado IntegrationID 'esms', obtido %s", desc.IntegrationID)
		}
		if desc.Category != "action" || desc.RootCategoryID != "action" {
			t.Errorf("esperado category/rootCategoryId 'action' em %s", nodeType)
		}
		if desc.Version != 1 {
			t.Errorf("esperada Version 1 em %s, obtida %d", nodeType, desc.Version)
		}
		if desc.Icon != "https://esmsafrica.io/icon.svg" {
			t.Errorf("esperado icon personalizado em %s, obtido %s", nodeType, desc.Icon)
		}
		if len(desc.Inputs) != 1 || desc.Inputs[0].Type != "main" {
			t.Errorf("esperado 1 porta de entrada main em %s", nodeType)
		}
		if len(desc.Outputs) != 1 || desc.Outputs[0].Type != "main" {
			t.Errorf("esperado 1 porta de saída main em %s", nodeType)
		}
		if _, ok := r.GetExecutor(nodeType); !ok {
			t.Errorf("executor de %s não encontrado", nodeType)
		}
	}
}

func TestNormalizeAngolaNumber(t *testing.T) {
	cases := map[string]string{
		"923000000":        "+244923000000",
		"244923000000":     "+244923000000",
		"+244923000000":    "+244923000000",
		"+244 923 000 000": "+244923000000",
		"244 923 000 000":  "+244923000000",
		"00244923000000":   "+244923000000",
		"923-000-000":      "+244923000000",
		" 924000111 ":      "+244924000111",
		"":                 "",
	}

	for input, expected := range cases {
		if got := normalizeAngolaNumber(input); got != expected {
			t.Errorf("normalizeAngolaNumber(%q) = %q, esperado %q", input, got, expected)
		}
	}
}

func TestExecuteSendSMS(t *testing.T) {
	var gotPath, gotMethod, gotAPIKey string
	var gotBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotAPIKey = r.Header.Get("X-API-Key")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","message_id":"msg_123","credits_used":1}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":   "esms_test_api_key",
			"baseUrl":  server.URL,
			"to":       "923000000",
			"message":  "Olá! O seu pedido foi confirmado.",
			"senderId": "MinhaMarca",
		},
		Context: map[string]any{},
	}

	result, err := ExecuteSendSMS(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteSendSMS falhou: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("esperado POST, obtido %s", gotMethod)
	}
	if gotPath != "/v1/sms/send" {
		t.Errorf("esperado path /v1/sms/send, obtido %s", gotPath)
	}
	if gotAPIKey != "esms_test_api_key" {
		t.Errorf("esperada chave de API no header X-API-Key, obtida %q", gotAPIKey)
	}
	if gotBody["to"] != "+244923000000" {
		t.Errorf("esperado número normalizado +244923000000, obtido %v", gotBody["to"])
	}
	if gotBody["message"] != "Olá! O seu pedido foi confirmado." {
		t.Errorf("mensagem enviada incorrecta: %v", gotBody["message"])
	}
	if gotBody["sender_id"] != "MinhaMarca" {
		t.Errorf("esperado sender_id MinhaMarca, obtido %v", gotBody["sender_id"])
	}

	out, ok := result["sendSMS"].(map[string]any)
	if !ok {
		t.Fatalf("esperado resultado sob a chave 'sendSMS', obtido %v", result)
	}
	if out["success"] != true {
		t.Errorf("esperado success true, obtido %v", out["success"])
	}
	if out["to"] != "+244923000000" {
		t.Errorf("esperado to +244923000000 na saída, obtido %v", out["to"])
	}
	// Campos devolvidos pela API ficam acessíveis directamente
	if out["message_id"] != "msg_123" {
		t.Errorf("esperado message_id msg_123 na saída, obtido %v", out["message_id"])
	}
}

func TestExecuteSendSMSValidations(t *testing.T) {
	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":  "esms_test_api_key",
			"message": "Texto",
		},
		Context: map[string]any{},
	}

	if _, err := ExecuteSendSMS(context.Background(), params); err == nil {
		t.Errorf("esperado erro quando 'to' está vazio")
	}

	delete(params.Data, "message") // sem mensagem
	params.Data["to"] = "923000000"
	if _, err := ExecuteSendSMS(context.Background(), params); err == nil {
		t.Errorf("esperado erro quando 'message' está vazio")
	}

	// Sem chave de API
	noKey := orchestrator.ExecutorParams{
		Data:    map[string]any{"to": "923000000", "message": "Texto"},
		Context: map[string]any{},
	}
	if _, err := ExecuteSendSMS(context.Background(), noKey); err == nil {
		t.Errorf("esperado erro quando a chave de API não existe")
	}
}

func TestExecuteSendBulk(t *testing.T) {
	var gotPath string
	var gotBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","accepted":3}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":     "esms_test_api_key",
			"baseUrl":    server.URL,
			"recipients": "923000001, 924000002\n+244925000003",
			"message":    "Campanha de teste",
		},
		Context: map[string]any{},
	}

	result, err := ExecuteSendBulk(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteSendBulk falhou: %v", err)
	}

	if gotPath != "/v1/sms/send-bulk" {
		t.Errorf("esperado path /v1/sms/send-bulk, obtido %s", gotPath)
	}

	sent, ok := gotBody["recipients"].([]any)
	if !ok {
		t.Fatalf("payload sem lista 'recipients': %v", gotBody)
	}
	if len(sent) != 3 {
		t.Fatalf("esperados 3 destinatários, obtidos %d (%v)", len(sent), sent)
	}
	expected := []string{"+244923000001", "+244924000002", "+244925000003"}
	for i, want := range expected {
		if sent[i] != want {
			t.Errorf("destinatário %d: esperado %s, obtido %v", i, want, sent[i])
		}
	}

	out, ok := result["sendBulk"].(map[string]any)
	if !ok {
		t.Fatalf("esperado resultado sob a chave 'sendBulk', obtido %v", result)
	}
	if out["total"] != 3 {
		t.Errorf("esperado total 3, obtido %v", out["total"])
	}
	if out["accepted"] != float64(3) {
		t.Errorf("esperado campo accepted da resposta, obtido %v", out["accepted"])
	}
}

func TestExecuteSendBulkValidations(t *testing.T) {
	base := map[string]any{
		"apiKey":  "esms_test_api_key",
		"baseUrl": "http://127.0.0.1:1",
		"message": "Campanha",
	}

	// Lista vazia
	empty := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":     "esms_test_api_key",
			"baseUrl":    "http://127.0.0.1:1",
			"message":    "Campanha",
			"recipients": " , ; \n ",
		},
		Context: map[string]any{},
	}
	if _, err := ExecuteSendBulk(context.Background(), empty); err == nil {
		t.Errorf("esperado erro com lista de destinatários vazia")
	}

	// Mais de 1000 destinatários
	var sb strings.Builder
	for i := 0; i < esmsMaxBulkRecipients+1; i++ {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString("923000")
		sb.WriteString(string(rune('0' + i%10)))
		sb.WriteString("00")
	}
	tooMany := map[string]any{"recipients": sb.String()}
	for k, v := range base {
		tooMany[k] = v
	}

	_, err := ExecuteSendBulk(context.Background(), orchestrator.ExecutorParams{Data: tooMany, Context: map[string]any{}})
	if err == nil {
		t.Fatalf("esperado erro com mais de %d destinatários", esmsMaxBulkRecipients)
	}
	if !strings.Contains(err.Error(), "1000") {
		t.Errorf("esperada mensagem de erro a mencionar o limite de 1000, obtida: %v", err)
	}
}

func TestExecuteCheckBalance(t *testing.T) {
	var gotPath, gotMethod string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"balance":2500,"currency":"SMS"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":  "esms_test_api_key",
			"baseUrl": server.URL,
		},
		Context: map[string]any{},
	}

	result, err := ExecuteCheckBalance(context.Background(), params)
	if err != nil {
		t.Fatalf("ExecuteCheckBalance falhou: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("esperado GET, obtido %s", gotMethod)
	}
	if gotPath != "/v1/account/balance" {
		t.Errorf("esperado path /v1/account/balance, obtido %s", gotPath)
	}

	out, ok := result["esmsBalance"].(map[string]any)
	if !ok {
		t.Fatalf("esperado resultado sob a chave 'esmsBalance', obtido %v", result)
	}
	if out["balance"] != float64(2500) {
		t.Errorf("esperado balance 2500, obtido %v", out["balance"])
	}
	if out["success"] != true {
		t.Errorf("esperado success true, obtido %v", out["success"])
	}
}

func TestExecuteSendSMSAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid api key"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":  "esms_test_api_key",
			"baseUrl": server.URL,
			"to":      "923000000",
			"message": "Texto",
		},
		Context: map[string]any{},
	}

	if _, err := ExecuteSendSMS(context.Background(), params); err == nil {
		t.Errorf("esperado erro quando a API devolve 401")
	}
}
