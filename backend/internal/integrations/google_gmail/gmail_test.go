package google_gmail

import (
	"context"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
)

func TestGmailNodesRegistration(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	Register(registry)

	expectedNodeTypes := []string{
		// 1 Trigger
		"GMAIL_TRIGGER",

		// 9 Message Actions
		"GMAIL_SEND_EMAIL",
		"GMAIL_REPLY_EMAIL",
		"GMAIL_GET_MESSAGE",
		"GMAIL_GET_MANY_MESSAGES",
		"GMAIL_DELETE_MESSAGE",
		"GMAIL_MARK_AS_READ",
		"GMAIL_MARK_AS_UNREAD",
		"GMAIL_ADD_LABEL_MESSAGE",
		"GMAIL_REMOVE_LABEL_MESSAGE",

		// 4 Draft Actions
		"GMAIL_CREATE_DRAFT",
		"GMAIL_GET_DRAFT",
		"GMAIL_GET_MANY_DRAFTS",
		"GMAIL_DELETE_DRAFT",

		// 1 Attachment Action
		"GMAIL_GET_ATTACHMENT",

		// 5 Label Actions
		"GMAIL_CREATE_LABEL",
		"GMAIL_GET_LABEL",
		"GMAIL_GET_MANY_LABELS",
		"GMAIL_UPDATE_LABEL",
		"GMAIL_DELETE_LABEL",

		// 7 Thread Actions
		"GMAIL_GET_THREAD",
		"GMAIL_GET_MANY_THREADS",
		"GMAIL_DELETE_THREAD",
		"GMAIL_ADD_LABEL_THREAD",
		"GMAIL_REMOVE_LABEL_THREAD",
		"GMAIL_TRASH_THREAD",
		"GMAIL_UNTRASH_THREAD",
		// 1 AI Agent Tool (MCP)
		"AI_TOOL_MCP_GMAIL",
	}

	if len(expectedNodeTypes) != 28 {
		t.Fatalf("expected exactly 28 Gmail nodes (1 trigger + 26 actions + 1 MCP tool), got %d in test list", len(expectedNodeTypes))
	}

	for _, nodeType := range expectedNodeTypes {
		desc, ok := registry.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("expected descriptor for node type %q to be registered", nodeType)
			continue
		}

		// Ensure every descriptor has an icon, displayName, and group
		if desc.DisplayName == "" {
			t.Errorf("node %q missing DisplayName", nodeType)
		}
		if desc.Icon == "" {
			t.Errorf("node %q missing Icon", nodeType)
		}
		if desc.GroupID == "" {
			t.Errorf("node %q missing GroupID", nodeType)
		}

		// Ensure every Gmail node has the Google Account credential property
		hasCredProp := false
		for _, prop := range desc.Properties {
			if prop.Name == "credentialId" && prop.Type == "credential" {
				hasCredProp = true
				break
			}
		}
		if !hasCredProp {
			t.Errorf("node %q missing credentialId property of type 'credential'", nodeType)
		}

		// Ensure executor is registered
		exec, ok := registry.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("node %q missing Executor function", nodeType)
		}
	}
}

func TestGmailHierarchyTree(t *testing.T) {
	registry := node_definition.NewNodeRegistry()
	Register(registry)

	tree := registry.GetHierarchyTree()
	if len(tree.RootCategories) == 0 {
		t.Fatalf("expected non-empty hierarchy tree")
	}

	// Verify app_trigger has google_gmail_trigger
	foundAppTrigger := false
	foundActionGmail := false

	for _, rc := range tree.RootCategories {
		if rc.ID == "app_trigger" {
			for _, integ := range rc.Integrations {
				if integ.ID == "google_gmail_trigger" {
					foundAppTrigger = true
					if len(integ.Groups) == 0 || len(integ.Groups[0].Nodes) == 0 {
						t.Errorf("expected nodes inside google_gmail_trigger group")
					}
				}
			}
		}
		if rc.ID == "action" {
			for _, integ := range rc.Integrations {
				if integ.ID == "google_gmail" {
					foundActionGmail = true
					// Should have 5 groups: Message, Draft, Attachment, Label, Thread
					if len(integ.Groups) < 5 {
						t.Errorf("expected at least 5 action groups in google_gmail, got %d", len(integ.Groups))
					}
				}
			}
		}
	}

	if !foundAppTrigger {
		t.Errorf("google_gmail_trigger not found in app_trigger root category")
	}
	if !foundActionGmail {
		t.Errorf("google_gmail not found in action root category")
	}
}

func TestBuildMimeMessage(t *testing.T) {
	ctx := context.Background()

	// 1. Text Message without attachments
	encoded, err := buildMimeMessage(ctx, EmailMessageOptions{
		To:      "test@example.com",
		Subject: "Hello Autoyetu",
		Body:    "This is a test plain text email.",
		IsHTML:  false,
	})
	if err != nil {
		t.Fatalf("buildMimeMessage failed: %v", err)
	}
	if encoded == "" {
		t.Fatalf("expected non-empty base64 string")
	}

	// 2. HTML Message with attachment from $binary
	wfCtx := orchestrator.WorkflowContext{
		"$binary": map[string]any{
			"relatorio": storage.BinaryObject{
				ID:          "bin_test_1",
				FileName:    "relatorio.pdf",
				MimeType:    "application/pdf",
				StoragePath: "test/relatorio.pdf",
				FileSize:    1024,
			},
		},
	}

	encodedHTML, err := buildMimeMessage(ctx, EmailMessageOptions{
		To:          "client@example.com",
		Subject:     "Seu Relatório",
		Body:        "<h1>Relatório Disponível</h1><p>Segue em anexo.</p>",
		IsHTML:      true,
		Attachments: []string{"relatorio"},
		WfContext:   wfCtx,
	})
	if err != nil {
		t.Fatalf("buildMimeMessage with attachment failed: %v", err)
	}
	if encodedHTML == "" {
		t.Fatalf("expected non-empty base64 string")
	}
}

func TestGmailExecutorsMissingCredential(t *testing.T) {
	ctx := context.Background()

	// Running SendEmail without credentialId should return a clear validation error
	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"to":      "test@example.com",
			"subject": "Test",
			"message": "Body",
		},
	}

	_, err := SendEmailExecutor(ctx, params)
	if err == nil || !strings.Contains(err.Error(), "credentialId obrigatório") {
		t.Errorf("expected credentialId validation error, got: %v", err)
	}
}

func TestParseGmailMessageDetail(t *testing.T) {
	sampleMsg := map[string]any{
		"id":       "msg_12345",
		"threadId": "th_67890",
		"snippet":  "Hello, this is a test email snippet",
		"labelIds": []any{"INBOX", "UNREAD"},
		"payload": map[string]any{
			"headers": []any{
				map[string]any{"name": "Subject", "value": "Fatura do Mês"},
				map[string]any{"name": "From", "value": "financeiro@empresa.com"},
				map[string]any{"name": "To", "value": "cliente@teste.com"},
				map[string]any{"name": "Date", "value": "Fri, 14 Aug 2026 15:00:00 +0000"},
			},
		},
	}

	parsed := parseGmailMessageDetail(sampleMsg)
	if parsed.Subject != "Fatura do Mês" {
		t.Errorf("expected subject 'Fatura do Mês', got %q", parsed.Subject)
	}
	if parsed.From != "financeiro@empresa.com" {
		t.Errorf("expected from 'financeiro@empresa.com', got %q", parsed.From)
	}
	if parsed.ThreadID != "th_67890" {
		t.Errorf("expected threadId 'th_67890', got %q", parsed.ThreadID)
	}
	if len(parsed.Labels) != 2 || parsed.Labels[0] != "INBOX" {
		t.Errorf("expected 2 labels with INBOX, got %v", parsed.Labels)
	}
}
