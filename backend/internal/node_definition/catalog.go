package node_definition

// === CATÁLOGO NÍVEL 0 (Categorias Raiz) ===
var RootCategoriesCatalog = map[string]RootCategory{
	"ai": {
		ID: "ai", DisplayName: "AI", Icon: "bot", Order: 0,
	},
	"triggers": {
		ID: "triggers", DisplayName: "Triggers", Icon: "zap", Order: 1,
	},
	"app_trigger": {
		ID: "app_trigger", DisplayName: "App Triggers", Icon: "zap", Order: 2,
	},
	"core": {
		ID: "core", DisplayName: "Core", Icon: "cpu", Order: 3,
	},
	"action": {
		ID: "action", DisplayName: "Actions", Icon: "box", Order: 4,
	},
	"data_transformation": {
		ID: "data_transformation", DisplayName: "Data Transformation", Icon: "shuffle", Order: 5,
	},
	"human_review": {
		ID: "human_review", DisplayName: "Human Review", Icon: "user-check", Order: 6,
	},
	"custom": {
		ID: "custom", DisplayName: "Custom Nodes", Icon: "puzzle", Order: 7,
	},
}

// === CATÁLOGO NÍVEL 1 (Integrações) ===
var IntegrationsCatalog = map[string]Integration{
	// AI (Categoria Zero)
	"ai_agent":         {ID: "ai_agent", RootCategoryID: "ai", DisplayName: "Agents", Icon: "bot", Color: "#8B5CF6", Order: 0},
	"ai_models":        {ID: "ai_models", RootCategoryID: "ai", DisplayName: "Language Models", Icon: "cpu", Color: "#8B5CF6", Order: 1},
	"ai_tools":         {ID: "ai_tools", RootCategoryID: "ai", DisplayName: "Tools", Icon: "wrench", Color: "#F59E0B", Order: 2},
	"ai_memory":        {ID: "ai_memory", RootCategoryID: "ai", DisplayName: "Memory", Icon: "database", Color: "#3B82F6", Order: 3},
	"ai_embeddings":    {ID: "ai_embeddings", RootCategoryID: "ai", DisplayName: "Embeddings", Icon: "layers", Color: "#10B981", Order: 4},
	"ai_vector_stores": {ID: "ai_vector_stores", RootCategoryID: "ai", DisplayName: "Vector Stores", Icon: "database", Color: "#06B6D4", Order: 5},
	"ai_documents":     {ID: "ai_documents", RootCategoryID: "ai", DisplayName: "Document Loaders", Icon: "file-text", Color: "#EC4899", Order: 6},

	// Triggers
	"webhook_trigger":         {ID: "webhook_trigger", RootCategoryID: "triggers", DisplayName: "Webhook", Icon: "webhook", Color: "#F59E0B", Order: 0},
	"chat_trigger":            {ID: "chat_trigger", RootCategoryID: "triggers", DisplayName: "Chat", Icon: "message-square", Color: "#8B5CF6", Order: 1},
	"called_by_agent_trigger": {ID: "called_by_agent_trigger", RootCategoryID: "triggers", DisplayName: "Sub-Workflow Trigger", Icon: "bot", Color: "#8B5CF6", Order: 2},
	"schedule":                {ID: "schedule", RootCategoryID: "triggers", DisplayName: "Schedule", Icon: "clock", Color: "#F59E0B", Order: 3},
	"polling":                 {ID: "polling", RootCategoryID: "triggers", DisplayName: "Polling", Icon: "refresh-cw", Color: "#F59E0B", Order: 4},

	// App Triggers
	"google_gmail_trigger":    {ID: "google_gmail_trigger", RootCategoryID: "app_trigger", DisplayName: "Google Gmail", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gmail-2026/default.svg", Color: "#EA4335", Order: 0},
	"google_sheets_trigger":   {ID: "google_sheets_trigger", RootCategoryID: "app_trigger", DisplayName: "Google Sheets", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-sheets/default.svg", Color: "#0F9D58", Order: 1},
	"google_drive_trigger":    {ID: "google_drive_trigger", RootCategoryID: "app_trigger", DisplayName: "Google Drive", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-drive/default.svg", Color: "#4285F4", Order: 2},
	"google_calendar_trigger": {ID: "google_calendar_trigger", RootCategoryID: "app_trigger", DisplayName: "Google Calendar", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-calendar/default.svg", Color: "#4285F4", Order: 3},
	"slack_trigger":           {ID: "slack_trigger", RootCategoryID: "app_trigger", DisplayName: "Slack", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/slack/default.svg", Color: "#4A154B", Order: 4},
	"notion_trigger":          {ID: "notion_trigger", RootCategoryID: "app_trigger", DisplayName: "Notion", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/notion/default.svg", Color: "#000000", Order: 5},
	"hubspot_trigger":         {ID: "hubspot_trigger", RootCategoryID: "app_trigger", DisplayName: "HubSpot", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/hubspot/default.svg", Color: "#FF7A59", Order: 6},
	"telegram_trigger":        {ID: "telegram_trigger", RootCategoryID: "app_trigger", DisplayName: "Telegram", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/telegram/default.svg", Color: "#26A5E4", Order: 7},
	"whatsapp_trigger":        {ID: "whatsapp_trigger", RootCategoryID: "app_trigger", DisplayName: "WhatsApp", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/whatsapp/default.svg", Color: "#25D366", Order: 8},
	"discord_trigger":         {ID: "discord_trigger", RootCategoryID: "app_trigger", DisplayName: "Discord", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/discord/default.svg", Color: "#5865F2", Order: 9},
	"email_trigger":           {ID: "email_trigger", RootCategoryID: "app_trigger", DisplayName: "Email (IMAP)", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/mail/default.svg", Color: "#6B7280", Order: 10},
	"shopify_trigger":         {ID: "shopify_trigger", RootCategoryID: "app_trigger", DisplayName: "Shopify Trigger", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/shopify/default.svg", Color: "#95BF47", Order: 11},
	"appypay_trigger":         {ID: "appypay_trigger", RootCategoryID: "app_trigger", DisplayName: "AppyPay Trigger", Icon: "https://images.squarespace-cdn.com/content/v1/655c8b45c20c8d668149b530/7038b369-81e2-4df7-ad45-0859e4feb9d8/favicon.ico", Color: "#0066CC", Order: 12},
	"airtable_trigger":        {ID: "airtable_trigger", RootCategoryID: "app_trigger", DisplayName: "Airtable", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/airtable/default.svg", Color: "#18BFFF", Order: 13},
	"jira_trigger":            {ID: "jira_trigger", RootCategoryID: "app_trigger", DisplayName: "Jira", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/jira/default.svg", Color: "#0052CC", Order: 14},
	"trello_trigger":          {ID: "trello_trigger", RootCategoryID: "app_trigger", DisplayName: "Trello", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/trello/default.svg", Color: "#0079BF", Order: 15},
	"typeform_trigger":        {ID: "typeform_trigger", RootCategoryID: "app_trigger", DisplayName: "Typeform", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/typeform/default.svg", Color: "#262627", Order: 16},
	"tally_trigger":           {ID: "tally_trigger", RootCategoryID: "app_trigger", DisplayName: "Tally", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/tally/default.svg", Color: "#000000", Order: 17},
	"rss_trigger":             {ID: "rss_trigger", RootCategoryID: "app_trigger", DisplayName: "RSS Feed", Icon: "rss", Color: "#F97316", Order: 18},

	// Core
	"http_request":     {ID: "http_request", RootCategoryID: "core", DisplayName: "HTTP Request", Icon: "globe", Color: "#3B82F6", Order: 0},
	"manual":           {ID: "manual", RootCategoryID: "core", DisplayName: "Manual Trigger", Icon: "mouse-pointer", Color: "#6B7280", Order: 1},
	"core_flow":        {ID: "core_flow", RootCategoryID: "core", DisplayName: "Core Flow", Icon: "git-branch", Color: "#3B82F6", Order: 2},
	"core_subroutines": {ID: "core_subroutines", RootCategoryID: "core", DisplayName: "Core Subroutines", Icon: "workflow", Color: "#3B82F6", Order: 3},

	// Actions (Produtividade, CRM, Google, Mensageria, Bancos de Dados)
	"notion": {
		ID: "notion", RootCategoryID: "action", DisplayName: "Notion", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/notion/default.svg", Color: "#000000", Order: 0,
	},
	"slack": {
		ID: "slack", RootCategoryID: "action", DisplayName: "Slack", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/slack/default.svg", Color: "#4A154B", Order: 1,
	},
	"hubspot": {
		ID: "hubspot", RootCategoryID: "action", DisplayName: "HubSpot", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/hubspot/default.svg", Color: "#FF7A59", Order: 2,
	},
	"airtable": {
		ID: "airtable", RootCategoryID: "action", DisplayName: "Airtable", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/airtable/default.svg", Color: "#18BFFF", Order: 3,
	},
	"jira": {
		ID: "jira", RootCategoryID: "action", DisplayName: "Jira Software", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/jira/default.svg", Color: "#0052CC", Order: 4,
	},
	"trello": {
		ID: "trello", RootCategoryID: "action", DisplayName: "Trello", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/trello/default.svg", Color: "#0079BF", Order: 5,
	},
	"resend": {
		ID: "resend", RootCategoryID: "action", DisplayName: "Resend", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/resend/default.svg", Color: "#000000", Order: 6,
	},
	"typeform": {
		ID: "typeform", RootCategoryID: "action", DisplayName: "Typeform", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/typeform/default.svg", Color: "#262627", Order: 7,
	},
	"tally": {
		ID: "tally", RootCategoryID: "action", DisplayName: "Tally", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/tally/default.svg", Color: "#000000", Order: 8,
	},
	"google_drive": {
		ID: "google_drive", RootCategoryID: "action", DisplayName: "Google Drive", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-drive/default.svg", Color: "#4285F4", Order: 9,
	},
	"google_sheets": {
		ID: "google_sheets", RootCategoryID: "action", DisplayName: "Google Sheets", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-sheets/default.svg", Color: "#0F9D58", Order: 10,
	},
	"google_gmail": {
		ID: "google_gmail", RootCategoryID: "action", DisplayName: "Google Gmail", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gmail-2026/default.svg", Color: "#EA4335", Order: 11,
	},
	"google_calendar": {
		ID: "google_calendar", RootCategoryID: "action", DisplayName: "Google Calendar", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-calendar/default.svg", Color: "#4285F4", Order: 12,
	},
	"telegram": {
		ID: "telegram", RootCategoryID: "action", DisplayName: "Telegram", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/telegram/default.svg", Color: "#26A5E4", Order: 13,
	},
	"whatsapp": {
		ID: "whatsapp", RootCategoryID: "action", DisplayName: "WhatsApp", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/whatsapp/default.svg", Color: "#25D366", Order: 14,
	},
	"discord": {
		ID: "discord", RootCategoryID: "action", DisplayName: "Discord", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/discord/default.svg", Color: "#5865F2", Order: 15,
	},
	"email": {
		ID: "email", RootCategoryID: "action", DisplayName: "Email (SMTP)", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/mail/default.svg", Color: "#6B7280", Order: 16,
	},
	"postgresql": {
		ID: "postgresql", RootCategoryID: "action", DisplayName: "PostgreSQL", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/postgresql/default.svg", Color: "#336791", Order: 17,
	},
	"mysql": {
		ID: "mysql", RootCategoryID: "action", DisplayName: "MySQL", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/mysql/default.svg", Color: "#4479A1", Order: 18,
	},
	"s3": {
		ID: "s3", RootCategoryID: "action", DisplayName: "Amazon S3", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/aws-s3/default.svg", Color: "#569A31", Order: 19,
	},
	"redis": {
		ID: "redis", RootCategoryID: "action", DisplayName: "Redis", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/redis/default.svg", Color: "#DC382D", Order: 20,
	},
	"angola_api": {
		ID: "angola_api", RootCategoryID: "action", DisplayName: "Angola API", Icon: "https://flagcdn.com/ao.svg", Color: "#DC2626", Order: 21,
	},
	"kamba_sms": {
		ID: "kamba_sms", RootCategoryID: "action", DisplayName: "KambaSMS", Icon: "https://kambasms.ao/apple-touch-icon.png", Color: "#F59E0B", Order: 22,
	},
	"shopify": {
		ID: "shopify", RootCategoryID: "action", DisplayName: "Shopify", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/shopify/default.svg", Color: "#95BF47", Order: 23,
	},
	"appypay": {
		ID: "appypay", RootCategoryID: "action", DisplayName: "AppyPay", Icon: "https://images.squarespace-cdn.com/content/v1/655c8b45c20c8d668149b530/7038b369-81e2-4df7-ad45-0859e4feb9d8/favicon.ico", Color: "#0066CC", Order: 24,
	},
	"esms": {
		ID: "esms", RootCategoryID: "action", DisplayName: "eSMS Africa", Icon: "https://www.google.com/s2/favicons?domain=esmsafrica.io&sz=128", Color: "#0EA5E9", Order: 27,
	},
	"banzami": {
		ID: "banzami", RootCategoryID: "action", DisplayName: "Banzami", Icon: "https://www.google.com/s2/favicons?domain=banzami.com&sz=128", Color: "#7C3AED", Order: 28,
	},
	"openai": {
		ID: "openai", RootCategoryID: "action", DisplayName: "OpenAI", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/openai/default.svg", Color: "#10A37F", Order: 25, IsComingSoon: true,
	},
	"web_scraper": {
		ID: "web_scraper", RootCategoryID: "action", DisplayName: "Web Scraper", Icon: "globe", Color: "#06B6D4", Order: 26,
	},
	"deepseek": {
		ID: "deepseek", RootCategoryID: "action", DisplayName: "DeepSeek", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/deepseek/default.svg", Color: "#4D6BFE", Order: 27,
	},
	"elevenlabs": {
		ID: "elevenlabs", RootCategoryID: "action", DisplayName: "ElevenLabs", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/elevenlabs/default.svg", Color: "#111111", Order: 28,
	},

	// Data Transformation
	"data_transform_items":   {ID: "data_transform_items", RootCategoryID: "data_transformation", DisplayName: "Add or Remove Items", Icon: "filter", Color: "#8B5CF6", Order: 0},
	"data_transform_combine": {ID: "data_transform_combine", RootCategoryID: "data_transformation", DisplayName: "Combine Data", Icon: "git-merge", Color: "#8B5CF6", Order: 1},
	"data_transform_ops":     {ID: "data_transform_ops", RootCategoryID: "data_transformation", DisplayName: "Data Operations & Math", Icon: "calculator", Color: "#8B5CF6", Order: 2},
	"crypto_ops":             {ID: "crypto_ops", RootCategoryID: "data_transformation", DisplayName: "Crypto & Signatures", Icon: "shield-check", Color: "#6366F1", Order: 3},
	"xml_ops":                {ID: "xml_ops", RootCategoryID: "data_transformation", DisplayName: "XML", Icon: "code-xml", Color: "#0EA5E9", Order: 4},
	"csv_ops":                {ID: "csv_ops", RootCategoryID: "data_transformation", DisplayName: "CSV", Icon: "table", Color: "#16A34A", Order: 5},
	"xlsx_ops":               {ID: "xlsx_ops", RootCategoryID: "data_transformation", DisplayName: "Excel", Icon: "file-spreadsheet", Color: "#15803D", Order: 6},
	"pdf_ops":                {ID: "pdf_ops", RootCategoryID: "data_transformation", DisplayName: "PDF", Icon: "file-text", Color: "#DC2626", Order: 7},
	"rss_ops":                {ID: "rss_ops", RootCategoryID: "data_transformation", DisplayName: "RSS", Icon: "rss", Color: "#F97316", Order: 8},
	"transfer_ops":           {ID: "transfer_ops", RootCategoryID: "data_transformation", DisplayName: "SFTP & FTP", Icon: "server", Color: "#64748B", Order: 9},
	"flow_ops":               {ID: "flow_ops", RootCategoryID: "data_transformation", DisplayName: "Flow Utilities", Icon: "split", Color: "#8B5CF6", Order: 10},

	// Human Review
	"approvals": {ID: "approvals", RootCategoryID: "human_review", DisplayName: "Approvals", Icon: "user-check", Color: "#EC4899", Order: 0},
}

// === CATÁLOGO NÍVEL 2 (Action Groups) ===
var ActionGroupsCatalog = map[string]ActionGroup{
	// Chat Trigger Groups
	"chat_triggers":            {ID: "chat_triggers", IntegrationID: "chat_trigger", DisplayName: "Chat Triggers", Icon: "message-square", Order: 0},
	"called_by_agent_triggers": {ID: "called_by_agent_triggers", IntegrationID: "called_by_agent_trigger", DisplayName: "Sub-Workflow Triggers", Icon: "bot", Order: 0},

	// Notion Action Groups
	"notion_triggers":  {ID: "notion_triggers", IntegrationID: "notion_trigger", DisplayName: "Notion Triggers", Icon: "zap", Order: 0},
	"notion_databases": {ID: "notion_databases", IntegrationID: "notion", DisplayName: "Databases", Icon: "database", Order: 0},
	"notion_pages":     {ID: "notion_pages", IntegrationID: "notion", DisplayName: "Pages", Icon: "file-text", Order: 1},
	"notion_blocks":    {ID: "notion_blocks", IntegrationID: "notion", DisplayName: "Blocks & Content", Icon: "layers", Order: 2},

	// Slack Action Groups
	"slack_triggers": {ID: "slack_triggers", IntegrationID: "slack_trigger", DisplayName: "Slack Triggers", Icon: "zap", Order: 0},
	"slack_messages": {ID: "slack_messages", IntegrationID: "slack", DisplayName: "Messages & Chat", Icon: "message-square", Order: 0},
	"slack_channels": {ID: "slack_channels", IntegrationID: "slack", DisplayName: "Channels", Icon: "hash", Order: 1},
	"slack_users":    {ID: "slack_users", IntegrationID: "slack", DisplayName: "Users & Presence", Icon: "users", Order: 2},

	// HubSpot Action Groups
	"hubspot_triggers":  {ID: "hubspot_triggers", IntegrationID: "hubspot_trigger", DisplayName: "HubSpot Triggers", Icon: "zap", Order: 0},
	"hubspot_contacts":  {ID: "hubspot_contacts", IntegrationID: "hubspot", DisplayName: "Contacts & Leads", Icon: "users", Order: 0},
	"hubspot_companies": {ID: "hubspot_companies", IntegrationID: "hubspot", DisplayName: "Companies", Icon: "briefcase", Order: 1},
	"hubspot_deals":     {ID: "hubspot_deals", IntegrationID: "hubspot", DisplayName: "Deals & Pipelines", Icon: "dollar-sign", Order: 2},
	"hubspot_tickets":   {ID: "hubspot_tickets", IntegrationID: "hubspot", DisplayName: "Tickets & Tasks", Icon: "check-square", Order: 3},

	// Airtable Action Groups
	"airtable_triggers": {ID: "airtable_triggers", IntegrationID: "airtable_trigger", DisplayName: "Airtable Triggers", Icon: "zap", Order: 0},
	"airtable_records":  {ID: "airtable_records", IntegrationID: "airtable", DisplayName: "Records & Rows", Icon: "table", Order: 0},

	// Jira Action Groups
	"jira_triggers": {ID: "jira_triggers", IntegrationID: "jira_trigger", DisplayName: "Jira Triggers", Icon: "zap", Order: 0},
	"jira_issues":   {ID: "jira_issues", IntegrationID: "jira", DisplayName: "Issues & Workflow", Icon: "check-circle", Order: 0},

	// Trello Action Groups
	"trello_triggers": {ID: "trello_triggers", IntegrationID: "trello_trigger", DisplayName: "Trello Triggers", Icon: "zap", Order: 0},
	"trello_cards":    {ID: "trello_cards", IntegrationID: "trello", DisplayName: "Cards & Tasks", Icon: "trello", Order: 0},
	"trello_lists":    {ID: "trello_lists", IntegrationID: "trello", DisplayName: "Lists & Columns", Icon: "columns", Order: 1},

	// Resend Action Groups
	"resend_emails":  {ID: "resend_emails", IntegrationID: "resend", DisplayName: "Emails & Delivery", Icon: "mail", Order: 0},
	"resend_domains": {ID: "resend_domains", IntegrationID: "resend", DisplayName: "Domains & DNS", Icon: "globe", Order: 1},

	// Typeform Action Groups
	"typeform_triggers": {ID: "typeform_triggers", IntegrationID: "typeform_trigger", DisplayName: "Typeform Triggers", Icon: "zap", Order: 0},
	"typeform_forms":    {ID: "typeform_forms", IntegrationID: "typeform", DisplayName: "Forms & Responses", Icon: "file-text", Order: 0},

	// Tally Action Groups
	"tally_triggers": {ID: "tally_triggers", IntegrationID: "tally_trigger", DisplayName: "Tally Triggers", Icon: "zap", Order: 0},
	"tally_forms":    {ID: "tally_forms", IntegrationID: "tally", DisplayName: "Forms & Submissions", Icon: "file-text", Order: 0},

	// Google Drive Groups
	"drive_triggers":      {ID: "drive_triggers", IntegrationID: "google_drive_trigger", DisplayName: "Drive Triggers", Icon: "zap", Order: 0},
	"drive_files":         {ID: "drive_files", IntegrationID: "google_drive", DisplayName: "Files & Documents", Icon: "file", Order: 0},
	"drive_folders":       {ID: "drive_folders", IntegrationID: "google_drive", DisplayName: "Folders", Icon: "folder", Order: 1},
	"drive_permissions":   {ID: "drive_permissions", IntegrationID: "google_drive", DisplayName: "Permissions & Sharing", Icon: "lock", Order: 2},
	"drive_shared_drives": {ID: "drive_shared_drives", IntegrationID: "google_drive", DisplayName: "Shared Drives", Icon: "hard-drive", Order: 3},
	"drive_search":        {ID: "drive_search", IntegrationID: "google_drive", DisplayName: "Search", Icon: "search", Order: 4},

	// Google Sheets Groups
	"sheets_triggers": {ID: "sheets_triggers", IntegrationID: "google_sheets_trigger", DisplayName: "Sheets Triggers", Icon: "zap", Order: 0},
	"sheets_actions":  {ID: "sheets_actions", IntegrationID: "google_sheets", DisplayName: "Spreadsheets & Rows", Icon: "grid", Order: 0},

	// Google Calendar Groups
	"calendar_triggers": {ID: "calendar_triggers", IntegrationID: "google_calendar_trigger", DisplayName: "Calendar Triggers", Icon: "zap", Order: 0},
	"calendar_actions":  {ID: "calendar_actions", IntegrationID: "google_calendar", DisplayName: "Events & Schedules", Icon: "calendar", Order: 0},

	// Gmail Trigger Group (em App Triggers)
	"gmail_triggers": {ID: "gmail_triggers", IntegrationID: "google_gmail_trigger", DisplayName: "Gmail Trigger", Icon: "zap", Order: 0},

	// Shopify Trigger Group (em App Triggers)
	"shopify_triggers": {ID: "shopify_triggers", IntegrationID: "shopify_trigger", DisplayName: "Shopify Triggers", Icon: "zap", Order: 0},

	// AppyPay Trigger Group (em App Triggers)
	"appypay_triggers": {ID: "appypay_triggers", IntegrationID: "appypay_trigger", DisplayName: "AppyPay Triggers", Icon: "zap", Order: 0},

	// Telegram, WhatsApp, Discord, Email Groups
	"telegram_triggers": {ID: "telegram_triggers", IntegrationID: "telegram_trigger", DisplayName: "Telegram Triggers", Icon: "zap", Order: 0},
	"telegram_messages": {ID: "telegram_messages", IntegrationID: "telegram", DisplayName: "Messages & Media", Icon: "send", Order: 0},
	"whatsapp_triggers": {ID: "whatsapp_triggers", IntegrationID: "whatsapp_trigger", DisplayName: "WhatsApp Triggers", Icon: "zap", Order: 0},
	"whatsapp_messages": {ID: "whatsapp_messages", IntegrationID: "whatsapp", DisplayName: "Messages & Chats", Icon: "message-circle", Order: 0},
	"discord_triggers":  {ID: "discord_triggers", IntegrationID: "discord_trigger", DisplayName: "Discord Triggers", Icon: "zap", Order: 0},
	"discord_messages":  {ID: "discord_messages", IntegrationID: "discord", DisplayName: "Webhooks & Channels", Icon: "hash", Order: 0},
	"email_triggers":    {ID: "email_triggers", IntegrationID: "email_trigger", DisplayName: "Email Triggers", Icon: "zap", Order: 0},
	"email_actions":     {ID: "email_actions", IntegrationID: "email", DisplayName: "Send & Manage", Icon: "mail", Order: 0},

	// Databases Action Groups
	"postgres_actions": {ID: "postgres_actions", IntegrationID: "postgresql", DisplayName: "Queries & Transactions", Icon: "database", Order: 0},
	"mysql_actions":    {ID: "mysql_actions", IntegrationID: "mysql", DisplayName: "Queries & Transactions", Icon: "database", Order: 0},
	"s3_actions":       {ID: "s3_actions", IntegrationID: "s3", DisplayName: "Buckets & Objects", Icon: "archive", Order: 0},
	"redis_actions":    {ID: "redis_actions", IntegrationID: "redis", DisplayName: "Cache & Keys", Icon: "zap", Order: 0},

	// Gmail Action Groups por Recurso (Message, Draft, Attachment, Label, Thread)
	"gmail_messages":    {ID: "gmail_messages", IntegrationID: "google_gmail", DisplayName: "Message", Icon: "mail", Order: 0},
	"gmail_drafts":      {ID: "gmail_drafts", IntegrationID: "google_gmail", DisplayName: "Draft", Icon: "file-text", Order: 1},
	"gmail_attachments": {ID: "gmail_attachments", IntegrationID: "google_gmail", DisplayName: "Attachment", Icon: "paperclip", Order: 2},
	"gmail_labels":      {ID: "gmail_labels", IntegrationID: "google_gmail", DisplayName: "Label", Icon: "tag", Order: 3},
	"gmail_threads":     {ID: "gmail_threads", IntegrationID: "google_gmail", DisplayName: "Thread", Icon: "message-square", Order: 4},
	"gmail_actions":     {ID: "gmail_actions", IntegrationID: "google_gmail", DisplayName: "Actions", Icon: "mail", Order: 5},

	// Angola API Groups (Validação, Finanças/BNA, Geografia/Divisão Territorial)
	"angola_validation": {ID: "angola_validation", IntegrationID: "angola_api", DisplayName: "Validação de Documentos", Icon: "check-circle", Order: 0},
	"angola_finance":    {ID: "angola_finance", IntegrationID: "angola_api", DisplayName: "Finanças & Câmbio BNA", Icon: "dollar-sign", Order: 1},
	"angola_geography":  {ID: "angola_geography", IntegrationID: "angola_api", DisplayName: "Geografia & Localidades", Icon: "map-pin", Order: 2},

	// KambaSMS Groups
	"kamba_messages": {ID: "kamba_messages", IntegrationID: "kamba_sms", DisplayName: "Mensagens & SMS", Icon: "message-square", Order: 0},

	// Shopify Action Groups
	"shopify_orders":   {ID: "shopify_orders", IntegrationID: "shopify", DisplayName: "Orders", Icon: "shopping-bag", Order: 0},
	"shopify_products": {ID: "shopify_products", IntegrationID: "shopify", DisplayName: "Products", Icon: "box", Order: 1},

	// AppyPay Action Groups
	"appypay_mcx":        {ID: "appypay_mcx", IntegrationID: "appypay", DisplayName: "Multicaixa Express (MCX)", Icon: "smartphone", Order: 0},
	"appypay_ref":        {ID: "appypay_ref", IntegrationID: "appypay", DisplayName: "Referências Multicaixa", Icon: "file-text", Order: 1},
	"appypay_management": {ID: "appypay_management", IntegrationID: "appypay", DisplayName: "Gestão & Estornos", Icon: "sliders", Order: 2},

	// Web Scraper Groups
	"scraping_tools": {ID: "scraping_tools", IntegrationID: "web_scraper", DisplayName: "Web Scraping & Parsers", Icon: "globe", Order: 0},

	// DeepSeek Action Groups
	"deepseek_actions": {ID: "deepseek_actions", IntegrationID: "deepseek", DisplayName: "Ações de IA & LLM", Icon: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/deepseek/default.svg", Order: 0},

	// Core / Flow Groups
	"http_requests":  {ID: "http_requests", IntegrationID: "http_request", DisplayName: "Requests", Icon: "globe", Order: 0},
	"manual_trigger": {ID: "manual_trigger", IntegrationID: "manual", DisplayName: "Manual", Icon: "mouse-pointer", Order: 0},
	"core_delays":    {ID: "core_delays", IntegrationID: "core_flow", DisplayName: "Delays", Icon: "clock", Order: 0},
	"core_logic":     {ID: "core_logic", IntegrationID: "core_flow", DisplayName: "Flow Control", Icon: "git-branch", Order: 1},
	"subroutines":    {ID: "subroutines", IntegrationID: "core_subroutines", DisplayName: "Subroutines", Icon: "workflow", Order: 0},

	// Data Transformation Groups
	"items_actions":    {ID: "items_actions", IntegrationID: "data_transform_items", DisplayName: "Items", Icon: "filter", Order: 0},
	"combine_actions":  {ID: "combine_actions", IntegrationID: "data_transform_combine", DisplayName: "Combine", Icon: "git-merge", Order: 0},
	"ops_actions":      {ID: "ops_actions", IntegrationID: "data_transform_ops", DisplayName: "Operations", Icon: "calculator", Order: 0},
	"crypto_actions":   {ID: "crypto_actions", IntegrationID: "crypto_ops", DisplayName: "Hashing & Signatures", Icon: "shield-check", Order: 0},
	"xml_actions":      {ID: "xml_actions", IntegrationID: "xml_ops", DisplayName: "Conversion", Icon: "code-xml", Order: 0},
	"csv_actions":      {ID: "csv_actions", IntegrationID: "csv_ops", DisplayName: "Conversão", Icon: "table", Order: 0},
	"xlsx_actions":     {ID: "xlsx_actions", IntegrationID: "xlsx_ops", DisplayName: "Folhas de Cálculo", Icon: "file-spreadsheet", Order: 0},
	"pdf_actions":      {ID: "pdf_actions", IntegrationID: "pdf_ops", DisplayName: "Documentos", Icon: "file-text", Order: 0},
	"rss_actions":      {ID: "rss_actions", IntegrationID: "rss_ops", DisplayName: "Feeds", Icon: "rss", Order: 0},
	"transfer_actions": {ID: "transfer_actions", IntegrationID: "transfer_ops", DisplayName: "Servidores de Ficheiros", Icon: "server", Order: 0},
	"flow_actions":     {ID: "flow_actions", IntegrationID: "flow_ops", DisplayName: "Utilitários", Icon: "split", Order: 0},
	"rss_triggers":     {ID: "rss_triggers", IntegrationID: "rss_trigger", DisplayName: "Feeds", Icon: "rss", Order: 0},

	// Grupos de serviços
	"esms_messages":         {ID: "esms_messages", IntegrationID: "esms", DisplayName: "Mensagens", Icon: "message-square", Order: 0},
	"esms_account":          {ID: "esms_account", IntegrationID: "esms", DisplayName: "Conta", Icon: "user", Order: 1},
	"banzami_transactions":  {ID: "banzami_transactions", IntegrationID: "banzami", DisplayName: "Transações", Icon: "dollar-sign", Order: 0},
	"banzami_payment_links": {ID: "banzami_payment_links", IntegrationID: "banzami", DisplayName: "Links de Pagamento", Icon: "globe", Order: 1},

	// Human Review Groups
	"approval_actions": {ID: "approval_actions", IntegrationID: "approvals", DisplayName: "Actions", Icon: "user-check", Order: 0},

	// AI MCP Tools Groups
	"mcp_google_tools":   {ID: "mcp_google_tools", IntegrationID: "ai_tools", DisplayName: "Google MCP Tools", Icon: "wrench", Order: 0},
	"mcp_notion_tools":   {ID: "mcp_notion_tools", IntegrationID: "ai_tools", DisplayName: "Notion MCP", Icon: "book-open", Order: 1},
	"mcp_slack_tools":    {ID: "mcp_slack_tools", IntegrationID: "ai_tools", DisplayName: "Slack MCP", Icon: "message-square", Order: 2},
	"mcp_discord_tools":  {ID: "mcp_discord_tools", IntegrationID: "ai_tools", DisplayName: "Discord MCP", Icon: "message-circle", Order: 3},
	"mcp_telegram_tools": {ID: "mcp_telegram_tools", IntegrationID: "ai_tools", DisplayName: "Telegram MCP", Icon: "send", Order: 4},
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
