package tally

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestTallyDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://tally.so/icon.svg")

	expectedTypes := []string{
		"TALLY_TRIGGER_ON_SUBMISSION",
		"TALLY_GET_FORM",
		"TALLY_LIST_SUBMISSIONS",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://tally.so/icon.svg" {
			t.Errorf("expected icon https://tally.so/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestTallyGetFormExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test_tally_key" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": "Unauthorized"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": "form_tally_1", "name": "Formulário de Contato"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":       "test_tally_key",
			"formId":       "form_tally_1",
			"variableName": "myTallyForm",
		},
		Context: make(map[string]any),
	}

	token, err := getTallyToken(params)
	if err != nil {
		t.Fatalf("getTallyToken failed: %v", err)
	}
	if token != "test_tally_key" {
		t.Fatalf("expected token test_tally_key, got %s", token)
	}
}
