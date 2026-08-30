package typeform

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestTypeformDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://typeform.com/icon.svg")

	expectedTypes := []string{
		"TYPEFORM_TRIGGER_ON_SUBMISSION",
		"TYPEFORM_GET_FORM",
		"TYPEFORM_LIST_RESPONSES",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://typeform.com/icon.svg" {
			t.Errorf("expected icon https://typeform.com/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestTypeformGetFormExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test_tf_token" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"code": "UNAUTHORIZED", "description": "Invalid token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": "form123", "title": "Pesquisa de Satisfação"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":       "test_tf_token",
			"formId":       "form123",
			"variableName": "myTypeform",
		},
		Context: make(map[string]any),
	}

	token, err := getTypeformToken(params)
	if err != nil {
		t.Fatalf("getTypeformToken failed: %v", err)
	}
	if token != "test_tf_token" {
		t.Fatalf("expected token test_tf_token, got %s", token)
	}
}
