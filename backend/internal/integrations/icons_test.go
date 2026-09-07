package integrations

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

func TestIntegrationIconsCentralRegistry(t *testing.T) {
	if Icons.GoogleGmail == "" {
		t.Fatalf("Icons.GoogleGmail must not be empty")
	}
	if Icons.OpenAI == "" {
		t.Fatalf("Icons.OpenAI must not be empty")
	}

	registry := node_definition.NewNodeRegistry()
	RegisterAll(registry)

	// Verify catalog icons were synchronized from Icons struct
	if integ, ok := node_definition.IntegrationsCatalog["google_gmail"]; !ok || integ.Icon != Icons.GoogleGmail {
		t.Errorf("expected catalog icon for google_gmail to match Icons.GoogleGmail (%s), got %s", Icons.GoogleGmail, integ.Icon)
	}
	if integ, ok := node_definition.IntegrationsCatalog["google_gmail_trigger"]; !ok || integ.Icon != Icons.GoogleGmail {
		t.Errorf("expected catalog icon for google_gmail_trigger to match Icons.GoogleGmail (%s), got %s", Icons.GoogleGmail, integ.Icon)
	}

	// Verify Phase 3 node descriptor icons
	for _, tc := range []struct {
		nodeType string
		icon     string
	}{
		{"AIRTABLE_CREATE_RECORD", Icons.Airtable},
		{"JIRA_CREATE_ISSUE", Icons.Jira},
		{"TRELLO_CREATE_CARD", Icons.Trello},
		{"RESEND_SEND_EMAIL", Icons.Resend},
		{"TYPEFORM_TRIGGER_ON_SUBMISSION", Icons.Typeform},
		{"TALLY_TRIGGER_ON_SUBMISSION", Icons.Tally},
		{"WEB_SCRAPER", Icons.WebScraper},
		{"DEEPSEEK", Icons.DeepSeek},
		{"ELEVENLABS", Icons.ElevenLabs},
	} {
		d, ok := registry.GetDescriptor(tc.nodeType)
		if !ok || d.Icon != tc.icon {
			t.Errorf("expected %s icon to match %s, got %s (found: %t)", tc.nodeType, tc.icon, d.Icon, ok)
		}
	}
}
