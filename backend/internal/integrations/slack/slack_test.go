package slack

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestSlackDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://slack.com/icon.svg")

	expectedTypes := []string{
		"SLACK_TRIGGER_ON_MESSAGE",
		"SLACK_TRIGGER_ON_REACTION",
		"SLACK_TRIGGER_ON_MEMBER_JOINED",
		"SLACK_SEND_MESSAGE",
		"SLACK_SEND_DIRECT_MESSAGE",
		"SLACK_SEND_EPHEMERAL_MESSAGE",
		"SLACK_UPDATE_MESSAGE",
		"SLACK_DELETE_MESSAGE",
		"SLACK_ADD_REACTION",
		"SLACK_GET_MESSAGE",
		"SLACK_CREATE_CHANNEL",
		"SLACK_ARCHIVE_CHANNEL",
		"SLACK_LIST_CHANNELS",
		"SLACK_INVITE_TO_CHANNEL",
		"SLACK_GET_USER",
		"SLACK_LIST_USERS",
		"SLACK_SET_USER_STATUS",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://slack.com/icon.svg" {
			t.Errorf("expected icon https://slack.com/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestSlackSendMessageExecution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer xoxb-test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"ok": false, "error": "invalid_auth"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok": true, "channel": "C123456", "ts": "1600000000.123456"}`))
	}))
	defer server.Close()

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"botToken":     "xoxb-test-token",
			"channelId":    "C123456",
			"text":         "Hello Slack!",
			"variableName": "mySlackMsg",
		},
		Context: make(map[string]any),
	}

	token, err := getSlackToken(params)
	if err != nil {
		t.Fatalf("getSlackToken failed: %v", err)
	}
	if token != "xoxb-test-token" {
		t.Fatalf("expected token xoxb-test-token, got %s", token)
	}
}
