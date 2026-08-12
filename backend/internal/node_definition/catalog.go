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

	// Core
	"http_request":     {ID: "http_request", RootCategoryID: "core", DisplayName: "HTTP Request", Icon: "globe", Color: "#3B82F6", Order: 0},
	"manual":           {ID: "manual", RootCategoryID: "core", DisplayName: "Manual Trigger", Icon: "mouse-pointer", Color: "#6B7280", Order: 1},
	"core_flow":        {ID: "core_flow", RootCategoryID: "core", DisplayName: "Core Flow", Icon: "git-branch", Color: "#3B82F6", Order: 2},
	"core_subroutines": {ID: "core_subroutines", RootCategoryID: "core", DisplayName: "Core Subroutines", Icon: "workflow", Color: "#3B82F6", Order: 3},

	// Actions (Integrações de IA, APIs, etc)
	"google_gemini": {
		ID: "google_gemini", RootCategoryID: "action", DisplayName: "Google Gemini", Icon: "/logos/gemini.svg", Color: "#4285F4", Order: 10,
	},
	"openai": {
		ID: "openai", RootCategoryID: "action", DisplayName: "OpenAI", Icon: "/logos/openai.svg", Color: "#10A37F", Order: 11, IsComingSoon: true,
	},
	"slack": {
		ID: "slack", RootCategoryID: "action", DisplayName: "Slack", Icon: "/logos/slack.svg", Color: "#4A154B", Order: 20, IsComingSoon: true,
	},
	"discord": {
		ID: "discord", RootCategoryID: "action", DisplayName: "Discord", Icon: "/logos/discord.svg", Color: "#5865F2", Order: 21, IsComingSoon: true,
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
	// Gemini Groups
	"gemini_text_actions":        {ID: "gemini_text_actions", IntegrationID: "google_gemini", DisplayName: "Text Actions", Icon: "file-text", Order: 0},
	"gemini_image_actions":       {ID: "gemini_image_actions", IntegrationID: "google_gemini", DisplayName: "Image Actions", Icon: "image", Order: 1},
	"gemini_audio_actions":       {ID: "gemini_audio_actions", IntegrationID: "google_gemini", DisplayName: "Audio Actions", Icon: "music", Order: 2},
	"gemini_video_actions":       {ID: "gemini_video_actions", IntegrationID: "google_gemini", DisplayName: "Video Actions", Icon: "video", Order: 3},
	"gemini_document_actions":    {ID: "gemini_document_actions", IntegrationID: "google_gemini", DisplayName: "Document Actions", Icon: "file", Order: 4},
	"gemini_file_search_actions": {ID: "gemini_file_search_actions", IntegrationID: "google_gemini", DisplayName: "File Search Actions", Icon: "search", Order: 5},
	"gemini_media_file_actions":  {ID: "gemini_media_file_actions", IntegrationID: "google_gemini", DisplayName: "Media File Actions", Icon: "film", Order: 6},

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
