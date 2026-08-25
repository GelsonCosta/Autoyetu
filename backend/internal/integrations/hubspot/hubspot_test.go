package hubspot

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestHubspotDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://hubspot.com/icon.svg")

	expectedTypes := []string{
		"HUBSPOT_TRIGGER_ON_CONTACT_CREATED",
		"HUBSPOT_TRIGGER_ON_CONTACT_UPDATED",
		"HUBSPOT_TRIGGER_ON_DEAL_CREATED",
		"HUBSPOT_TRIGGER_ON_DEAL_STAGE_CHANGED",
		"HUBSPOT_CREATE_CONTACT",
		"HUBSPOT_UPDATE_CONTACT",
		"HUBSPOT_GET_CONTACT",
		"HUBSPOT_SEARCH_CONTACTS",
		"HUBSPOT_DELETE_CONTACT",
		"HUBSPOT_CREATE_COMPANY",
		"HUBSPOT_UPDATE_COMPANY",
		"HUBSPOT_GET_COMPANY",
		"HUBSPOT_SEARCH_COMPANIES",
		"HUBSPOT_CREATE_DEAL",
		"HUBSPOT_UPDATE_DEAL",
		"HUBSPOT_GET_DEAL",
		"HUBSPOT_ASSOCIATE_OBJECTS",
		"HUBSPOT_CREATE_TICKET",
		"HUBSPOT_CREATE_TASK",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://hubspot.com/icon.svg" {
			t.Errorf("expected icon https://hubspot.com/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestHubspotCreateContactExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer pat-test-123" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"message": "Invalid token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": "101", "properties": {"email": "lead@test.com"}}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"accessToken":  "pat-test-123",
			"email":        "lead@test.com",
			"firstname":    "Lead",
			"lastname":     "Test",
			"variableName": "myContact",
		},
		Context: make(map[string]any),
	}

	token, err := getHubspotToken(params)
	if err != nil {
		t.Fatalf("getHubspotToken failed: %v", err)
	}
	if token != "pat-test-123" {
		t.Fatalf("expected token pat-test-123, got %s", token)
	}
}
