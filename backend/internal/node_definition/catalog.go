package node_definition

// === CATÁLOGO NÍVEL 0 (Categorias Raiz) ===
var RootCategoriesCatalog = map[string]RootCategory{
	"triggers": {
		ID: "triggers", DisplayName: "Triggers", Icon: "zap", Order: 0,
	},
	"app_trigger": {
		ID: "app_trigger", DisplayName: "App Triggers", Icon: "zap", Order: 1,
	},
	"core": {
		ID: "core", DisplayName: "Core", Icon: "cpu", Order: 2,
	},
	"action": {
		ID: "action", DisplayName: "Actions", Icon: "box", Order: 3,
	},
	"data_transformation": {
		ID: "data_transformation", DisplayName: "Data Transformation", Icon: "shuffle", Order: 4,
	},
	"human_review": {
		ID: "human_review", DisplayName: "Human Review", Icon: "user-check", Order: 5,
	},
	"custom": {
		ID: "custom", DisplayName: "Custom Nodes", Icon: "sparkles", Order: 6,
	},
}

// === CATÁLOGO NÍVEL 1 (Integrações) ===
// Adicionado o campo RootCategoryID em cada uma
var IntegrationsCatalog = map[string]Integration{
	// Triggers
	"webhook_trigger": {ID: "webhook_trigger", RootCategoryID: "triggers", DisplayName: "Webhook", Icon: "webhook", Color: "#F59E0B", Order: 0},
	"schedule":        {ID: "schedule", RootCategoryID: "triggers", DisplayName: "Schedule", Icon: "clock", Color: "#F59E0B", Order: 1},
	"polling":         {ID: "polling", RootCategoryID: "triggers", DisplayName: "Polling", Icon: "refresh-cw", Color: "#F59E0B", Order: 2},

	// App Triggers
	"google_gmail_trigger": {ID: "google_gmail_trigger", RootCategoryID: "app_trigger", DisplayName: "Google Gmail", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gmail-2026/default.svg", Color: "#EA4335", Order: 0},

	// Core
	"http_request":     {ID: "http_request", RootCategoryID: "core", DisplayName: "HTTP Request", Icon: "globe", Color: "#3B82F6", Order: 0},
	"manual":           {ID: "manual", RootCategoryID: "core", DisplayName: "Manual Trigger", Icon: "mouse-pointer", Color: "#6B7280", Order: 1},
	"core_flow":        {ID: "core_flow", RootCategoryID: "core", DisplayName: "Core Flow", Icon: "git-branch", Color: "#3B82F6", Order: 2},
	"core_subroutines": {ID: "core_subroutines", RootCategoryID: "core", DisplayName: "Core Subroutines", Icon: "workflow", Color: "#3B82F6", Order: 3},

	// Actions (Integrações de IA, APIs, etc)
	"google_gmail": {
		ID: "google_gmail", RootCategoryID: "action", DisplayName: "Google Gmail", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gmail-2026/default.svg", Color: "#EA4335", Order: 9,
	},
	"openai": {
		ID: "openai", RootCategoryID: "action", DisplayName: "OpenAI", Icon: "/logos/openai.svg", Color: "#10A37F", Order: 11, IsComingSoon: true,
	},

	// Data Transformation
	"data_transform_items":   {ID: "data_transform_items", RootCategoryID: "data_transformation", DisplayName: "Add or Remove Items", Icon: "filter", Color: "#8B5CF6", Order: 0},
	"data_transform_combine": {ID: "data_transform_combine", RootCategoryID: "data_transformation", DisplayName: "Combine Data", Icon: "git-merge", Color: "#8B5CF6", Order: 1},
	"data_transform_ops":     {ID: "data_transform_ops", RootCategoryID: "data_transformation", DisplayName: "Data Operations & Math", Icon: "calculator", Color: "#8B5CF6", Order: 2},

	// Human Review
	"approvals": {ID: "approvals", RootCategoryID: "human_review", DisplayName: "Approvals", Icon: "user-check", Color: "#EC4899", Order: 0},
}

// === CATÁLOGO NÍVEL 2 (Action Groups) ===
var ActionGroupsCatalog = map[string]ActionGroup{
	// Gmail Trigger Group (em App Triggers)
	"gmail_triggers": {ID: "gmail_triggers", IntegrationID: "google_gmail_trigger", DisplayName: "Gmail Trigger", Icon: "zap", Order: 0},

	// Gmail Action Groups por Recurso (Message, Draft, Attachment, Label, Thread)
	"gmail_messages":    {ID: "gmail_messages", IntegrationID: "google_gmail", DisplayName: "Message", Icon: "mail", Order: 0},
	"gmail_drafts":      {ID: "gmail_drafts", IntegrationID: "google_gmail", DisplayName: "Draft", Icon: "file-text", Order: 1},
	"gmail_attachments": {ID: "gmail_attachments", IntegrationID: "google_gmail", DisplayName: "Attachment", Icon: "paperclip", Order: 2},
	"gmail_labels":      {ID: "gmail_labels", IntegrationID: "google_gmail", DisplayName: "Label", Icon: "tag", Order: 3},
	"gmail_threads":     {ID: "gmail_threads", IntegrationID: "google_gmail", DisplayName: "Thread", Icon: "message-square", Order: 4},
	"gmail_actions":     {ID: "gmail_actions", IntegrationID: "google_gmail", DisplayName: "Actions", Icon: "mail", Order: 5},

	// Core / Flow Groups
	"http_requests":  {ID: "http_requests", IntegrationID: "http_request", DisplayName: "Requests", Icon: "globe", Order: 0},
	"manual_trigger": {ID: "manual_trigger", IntegrationID: "manual", DisplayName: "Manual", Icon: "mouse-pointer", Order: 0},
	"core_delays":    {ID: "core_delays", IntegrationID: "core_flow", DisplayName: "Delays", Icon: "clock", Order: 0},
	"core_logic":     {ID: "core_logic", IntegrationID: "core_flow", DisplayName: "Flow Control", Icon: "git-branch", Order: 1},
	"subroutines":    {ID: "subroutines", IntegrationID: "core_subroutines", DisplayName: "Subroutines", Icon: "workflow", Order: 0},

	// Data Transformation Groups
	"items_actions":   {ID: "items_actions", IntegrationID: "data_transform_items", DisplayName: "Items", Icon: "filter", Order: 0},
	"combine_actions": {ID: "combine_actions", IntegrationID: "data_transform_combine", DisplayName: "Combine", Icon: "git-merge", Order: 0},
	"ops_actions":     {ID: "ops_actions", IntegrationID: "data_transform_ops", DisplayName: "Operations", Icon: "calculator", Order: 0},

	// Human Review Groups
	"approval_actions": {ID: "approval_actions", IntegrationID: "approvals", DisplayName: "Actions", Icon: "user-check", Order: 0},
}

// SetIntegrationIcon dynamically updates the icon for an integration in the catalog.
func SetIntegrationIcon(integrationID, icon string) {
	if icon == "" {
		return
	}
	if integ, ok := IntegrationsCatalog[integrationID]; ok {
		integ.Icon = icon
		IntegrationsCatalog[integrationID] = integ
	}
}
