package integrations

import (
	"github.com/gelsoncosta/autoyetu/internal/integrations/core"
	"github.com/gelsoncosta/autoyetu/internal/integrations/google_calendar"
	"github.com/gelsoncosta/autoyetu/internal/integrations/google_drive"
	"github.com/gelsoncosta/autoyetu/internal/integrations/google_gmail"
	"github.com/gelsoncosta/autoyetu/internal/integrations/google_sheets"
	"github.com/gelsoncosta/autoyetu/internal/integrations/telegram"
	"github.com/gelsoncosta/autoyetu/internal/integrations/whatsapp"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterAll registers all built-in native integration packages into the central NodeRegistry.
// All integration icons are synchronized from the centralized Icons struct.
func RegisterAll(r *node_definition.NodeRegistry) {
	// 1. Sync global integration catalog icons from the central Icons struct
	node_definition.SetIntegrationIcon("google_gmail", Icons.GoogleGmail)
	node_definition.SetIntegrationIcon("google_gmail_trigger", Icons.GoogleGmail)
	node_definition.SetIntegrationIcon("google_sheets", Icons.GoogleSheets)
	node_definition.SetIntegrationIcon("google_sheets_trigger", Icons.GoogleSheets)
	node_definition.SetIntegrationIcon("google_drive", Icons.GoogleDrive)
	node_definition.SetIntegrationIcon("google_drive_trigger", Icons.GoogleDrive)
	node_definition.SetIntegrationIcon("google_calendar", Icons.GoogleCalendar)
	node_definition.SetIntegrationIcon("google_calendar_trigger", Icons.GoogleCalendar)
	node_definition.SetIntegrationIcon("telegram", Icons.Telegram)
	node_definition.SetIntegrationIcon("telegram_trigger", Icons.Telegram)
	node_definition.SetIntegrationIcon("whatsapp", Icons.WhatsApp)
	node_definition.SetIntegrationIcon("whatsapp_trigger", Icons.WhatsApp)
	node_definition.SetIntegrationIcon("openai", Icons.OpenAI)

	// 2. Core platform nodes (Triggers, Logic, Sandbox, Data Transform)
	core.Register(r)

	// 3. App Integrations (propagating centralized icon from Icons)
	google_gmail.RegisterWithIcon(r, Icons.GoogleGmail)
	google_sheets.RegisterWithIcon(r, Icons.GoogleSheets)
	google_drive.RegisterWithIcon(r, Icons.GoogleDrive)
	google_calendar.RegisterWithIcon(r, Icons.GoogleCalendar)
	telegram.RegisterWithIcon(r, Icons.Telegram)
	whatsapp.RegisterWithIcon(r, Icons.WhatsApp)
}





