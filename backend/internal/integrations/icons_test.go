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

	// Verify node descriptor icons were synchronized from Icons struct
	desc, ok := registry.GetDescriptor("GMAIL_SEND_EMAIL")
	if !ok || desc.Icon != Icons.GoogleGmail {
		t.Errorf("expected GMAIL_SEND_EMAIL icon to match Icons.GoogleGmail, got %s", desc.Icon)
	}
	descTrigger, ok := registry.GetDescriptor("GMAIL_TRIGGER")
	if !ok || descTrigger.Icon != Icons.GoogleGmail {
		t.Errorf("expected GMAIL_TRIGGER icon to match Icons.GoogleGmail, got %s", descTrigger.Icon)
	}
}
