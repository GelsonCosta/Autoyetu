package notion

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestNotionDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://notion.so/icon.svg")

	expectedTypes := []string{
		"NOTION_TRIGGER_ON_DATABASE_ITEM_CREATED",
		"NOTION_TRIGGER_ON_DATABASE_ITEM_UPDATED",
		"NOTION_QUERY_DATABASE",
		"NOTION_GET_DATABASE",
		"NOTION_CREATE_DATABASE_ITEM",
		"NOTION_UPDATE_DATABASE_ITEM",
		"NOTION_CREATE_PAGE",
		"NOTION_GET_PAGE",
		"NOTION_ARCHIVE_PAGE",
		"NOTION_SEARCH",
		"NOTION_APPEND_BLOCK_CHILDREN",
		"NOTION_GET_BLOCK_CHILDREN",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://notion.so/icon.svg" {
			t.Errorf("expected icon https://notion.so/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestNotionQueryDatabaseExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret_test_123" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"code": "unauthorized", "message": "Invalid token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"results": [{"id": "page-123", "properties": {}}], "has_more": false}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"apiToken":     "secret_test_123",
			"databaseId":   "db-test-abc",
			"variableName": "myDbResult",
		},
		Context: make(map[string]any),
	}

	token, err := getNotionToken(params)
	if err != nil {
		t.Fatalf("getNotionToken failed: %v", err)
	}
	if token != "secret_test_123" {
		t.Fatalf("expected token secret_test_123, got %s", token)
	}
}

func TestExtractPageTitle(t *testing.T) {
	props := map[string]any{
		"Name": map[string]any{
			"type": "title",
			"title": []any{
				map[string]any{
					"plain_text": "Projeto Autoyetu",
				},
			},
		},
	}

	title := extractPageTitle(props)
	if title != "Projeto Autoyetu" {
		t.Errorf("expected 'Projeto Autoyetu', got '%s'", title)
	}

	emptyTitle := extractPageTitle(map[string]any{})
	if emptyTitle != "Página sem título" {
		t.Errorf("expected fallback 'Página sem título', got '%s'", emptyTitle)
	}
}
