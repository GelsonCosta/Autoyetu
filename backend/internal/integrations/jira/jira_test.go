package jira

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestJiraDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://jira.com/icon.svg")

	expectedTypes := []string{
		"JIRA_TRIGGER_ON_ISSUE_CREATED",
		"JIRA_TRIGGER_ON_ISSUE_UPDATED",
		"JIRA_CREATE_ISSUE",
		"JIRA_UPDATE_ISSUE",
		"JIRA_GET_ISSUE",
		"JIRA_DELETE_ISSUE",
		"JIRA_TRANSITION_ISSUE",
		"JIRA_ADD_COMMENT",
		"JIRA_GET_COMMENTS",
		"JIRA_SEARCH_ISSUES_JQL",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://jira.com/icon.svg" {
			t.Errorf("expected icon https://jira.com/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestTextToADF(t *testing.T) {
	adf := textToADF("Linha 1\nLinha 2")
	if adf["type"] != "doc" {
		t.Errorf("expected type doc, got %v", adf["type"])
	}
	content, ok := adf["content"].([]any)
	if !ok || len(content) != 2 {
		t.Errorf("expected 2 content paragraphs, got %d", len(content))
	}
}

func TestJiraCreateIssueExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": "10001", "key": "PROJ-1", "self": "https://test.atlassian.net/rest/api/3/issue/10001"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"email":         "dev@test.com",
			"apiToken":      "secret_token",
			"domain":        server.URL,
			"projectKey":    "PROJ",
			"summary":       "Nova tarefa de teste",
			"issueTypeName": "Task",
			"variableName":  "myJiraIssue",
		},
		Context: make(map[string]any),
	}

	auth, err := resolveJiraAuth(params)
	if err != nil {
		t.Fatalf("resolveJiraAuth failed: %v", err)
	}
	if auth.AuthHeader == "" {
		t.Fatalf("expected valid auth header")
	}
}
