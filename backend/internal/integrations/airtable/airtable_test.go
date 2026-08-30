package airtable

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestAirtableDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://airtable.com/icon.svg")

	expectedTypes := []string{
		"AIRTABLE_TRIGGER_ON_RECORD_CREATED",
		"AIRTABLE_TRIGGER_ON_RECORD_UPDATED",
		"AIRTABLE_CREATE_RECORD",
		"AIRTABLE_UPDATE_RECORD",
		"AIRTABLE_GET_RECORD",
		"AIRTABLE_SEARCH_RECORDS",
		"AIRTABLE_DELETE_RECORD",
		"AIRTABLE_BATCH_CREATE_RECORDS",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://airtable.com/icon.svg" {
			t.Errorf("expected icon https://airtable.com/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestAirtableCreateRecordExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer pat_test_123" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error": {"type": "UNAUTHORIZED", "message": "Invalid token"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": "rec12345", "fields": {"Nome": "Test User"}}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":        "pat_test_123",
			"baseId":        "app12345",
			"tableIdOrName": "Tabela",
			"fieldsJson":    map[string]any{"Nome": "Test User"},
			"variableName":  "myAirtableRecord",
		},
		Context: make(map[string]any),
	}

	token, err := getAirtableToken(params)
	if err != nil {
		t.Fatalf("getAirtableToken failed: %v", err)
	}
	if token != "pat_test_123" {
		t.Fatalf("expected token pat_test_123, got %s", token)
	}
}
