package resend

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestResendDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://resend.com/icon.svg")

	expectedTypes := []string{
		"RESEND_SEND_EMAIL",
		"RESEND_SEND_BATCH_EMAIL",
		"RESEND_GET_EMAIL",
		"RESEND_LIST_DOMAINS",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://resend.com/icon.svg" {
			t.Errorf("expected icon https://resend.com/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestResendSendEmailExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer re_test_123" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"name": "unauthorized", "message": "Invalid token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": "email_12345"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":       "re_test_123",
			"from":         "onboarding@resend.dev",
			"to":           "user@test.com",
			"subject":      "Teste",
			"html":         "<p>Olá</p>",
			"variableName": "myResendEmail",
		},
		Context: make(map[string]any),
	}

	token, err := getResendToken(params)
	if err != nil {
		t.Fatalf("getResendToken failed: %v", err)
	}
	if token != "re_test_123" {
		t.Fatalf("expected token re_test_123, got %s", token)
	}
}
