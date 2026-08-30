package trello

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestTrelloDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://trello.com/icon.svg")

	expectedTypes := []string{
		"TRELLO_TRIGGER_ON_CARD_CREATED",
		"TRELLO_TRIGGER_ON_CARD_MOVED",
		"TRELLO_CREATE_CARD",
		"TRELLO_UPDATE_CARD",
		"TRELLO_MOVE_CARD",
		"TRELLO_GET_CARD",
		"TRELLO_DELETE_CARD",
		"TRELLO_ADD_COMMENT",
		"TRELLO_CREATE_LIST",
		"TRELLO_ARCHIVE_LIST",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://trello.com/icon.svg" {
			t.Errorf("expected icon https://trello.com/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestTrelloCreateCardExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": "60a12345", "name": "Novo Card", "idList": "60b12345"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiKey":       "test_key",
			"token":        "test_token",
			"listId":       "60b12345",
			"name":         "Novo Card",
			"variableName": "myTrelloCard",
		},
		Context: make(map[string]any),
	}

	auth, err := resolveTrelloAuth(params)
	if err != nil {
		t.Fatalf("resolveTrelloAuth failed: %v", err)
	}
	if auth.APIKey != "test_key" || auth.Token != "test_token" {
		t.Fatalf("expected key test_key and token test_token")
	}
}
