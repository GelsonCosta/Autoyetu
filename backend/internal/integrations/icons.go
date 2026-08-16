package integrations

// IntegrationIcons defines the centralized struct containing icons for all integrations in Autoyetu.
// Whenever an icon URL or SVG path needs to be updated, editing it here updates both the
// integration catalog (Root Categories / App Triggers / Actions) and all individual node descriptors.
type IntegrationIcons struct {
	GoogleGmail    string
	GoogleSheets   string
	GoogleDrive    string
	GoogleCalendar string
	Telegram       string
	WhatsApp       string
	OpenAI         string
	Slack          string
	GitHub         string
	PostgreSQL     string
	Webhook        string
	HTTP           string
}

// Icons is the global centralized repository of integration icons.
var Icons = IntegrationIcons{
	GoogleGmail:    "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gmail-2026/default.svg",
	GoogleSheets:   "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-sheets/default.svg",
	GoogleDrive:    "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-drive/default.svg",
	GoogleCalendar: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-calendar/default.svg",
	Telegram:       "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/telegram/default.svg",
	WhatsApp:       "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/whatsapp/default.svg",
	OpenAI:         "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/openai/default.svg",
	Slack:          "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/slack/default.svg",
	GitHub:         "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/github/default.svg",
	PostgreSQL:     "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/postgresql/default.svg",
	Webhook:        "webhook",
	HTTP:           "globe",
}





