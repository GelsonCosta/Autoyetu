package integrations

import (
	"github.com/gelsoncosta/autoyetu/internal/integrations/airtable"
	"github.com/gelsoncosta/autoyetu/internal/integrations/angola_api"
	"github.com/gelsoncosta/autoyetu/internal/integrations/appypay"
	"github.com/gelsoncosta/autoyetu/internal/integrations/banzami"
	"github.com/gelsoncosta/autoyetu/internal/integrations/core"
	"github.com/gelsoncosta/autoyetu/internal/integrations/deepseek"
	"github.com/gelsoncosta/autoyetu/internal/integrations/discord"
	"github.com/gelsoncosta/autoyetu/internal/integrations/elevenlabs"
	"github.com/gelsoncosta/autoyetu/internal/integrations/email"
	"github.com/gelsoncosta/autoyetu/internal/integrations/esms"
	"github.com/gelsoncosta/autoyetu/internal/integrations/google_calendar"
	"github.com/gelsoncosta/autoyetu/internal/integrations/google_drive"
	"github.com/gelsoncosta/autoyetu/internal/integrations/google_gmail"
	"github.com/gelsoncosta/autoyetu/internal/integrations/google_sheets"
	"github.com/gelsoncosta/autoyetu/internal/integrations/hubspot"
	"github.com/gelsoncosta/autoyetu/internal/integrations/jira"
	"github.com/gelsoncosta/autoyetu/internal/integrations/kamba_sms"
	"github.com/gelsoncosta/autoyetu/internal/integrations/mysql"
	"github.com/gelsoncosta/autoyetu/internal/integrations/notion"
	"github.com/gelsoncosta/autoyetu/internal/integrations/postgresql"
	"github.com/gelsoncosta/autoyetu/internal/integrations/redis"
	"github.com/gelsoncosta/autoyetu/internal/integrations/resend"
	"github.com/gelsoncosta/autoyetu/internal/integrations/s3"
	"github.com/gelsoncosta/autoyetu/internal/integrations/shopify"
	"github.com/gelsoncosta/autoyetu/internal/integrations/slack"
	"github.com/gelsoncosta/autoyetu/internal/integrations/tally"
	"github.com/gelsoncosta/autoyetu/internal/integrations/telegram"
	"github.com/gelsoncosta/autoyetu/internal/integrations/trello"
	"github.com/gelsoncosta/autoyetu/internal/integrations/typeform"
	"github.com/gelsoncosta/autoyetu/internal/integrations/web_scraper"
	"github.com/gelsoncosta/autoyetu/internal/integrations/whatsapp"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_documents"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_embeddings"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_memory"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_models"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_tools"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_vector_stores"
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
	node_definition.SetIntegrationIcon("discord", Icons.Discord)
	node_definition.SetIntegrationIcon("discord_trigger", Icons.Discord)
	node_definition.SetIntegrationIcon("email", Icons.Email)
	node_definition.SetIntegrationIcon("email_trigger", Icons.Email)
	node_definition.SetIntegrationIcon("angola_api", Icons.AngolaAPI)
	node_definition.SetIntegrationIcon("kamba_sms", Icons.KambaSMS)
	node_definition.SetIntegrationIcon("shopify", Icons.Shopify)
	node_definition.SetIntegrationIcon("shopify_trigger", Icons.Shopify)
	node_definition.SetIntegrationIcon("appypay", Icons.AppyPay)
	node_definition.SetIntegrationIcon("appypay_trigger", Icons.AppyPay)
	node_definition.SetIntegrationIcon("esms", Icons.ESMS)
	node_definition.SetIntegrationIcon("banzami", Icons.Banzami)
	node_definition.SetIntegrationIcon("notion", Icons.Notion)
	node_definition.SetIntegrationIcon("notion_trigger", Icons.Notion)
	node_definition.SetIntegrationIcon("slack", Icons.Slack)
	node_definition.SetIntegrationIcon("slack_trigger", Icons.Slack)
	node_definition.SetIntegrationIcon("hubspot", Icons.HubSpot)
	node_definition.SetIntegrationIcon("hubspot_trigger", Icons.HubSpot)
	node_definition.SetIntegrationIcon("airtable", Icons.Airtable)
	node_definition.SetIntegrationIcon("airtable_trigger", Icons.Airtable)
	node_definition.SetIntegrationIcon("jira", Icons.Jira)
	node_definition.SetIntegrationIcon("jira_trigger", Icons.Jira)
	node_definition.SetIntegrationIcon("trello", Icons.Trello)
	node_definition.SetIntegrationIcon("trello_trigger", Icons.Trello)
	node_definition.SetIntegrationIcon("resend", Icons.Resend)
	node_definition.SetIntegrationIcon("typeform", Icons.Typeform)
	node_definition.SetIntegrationIcon("typeform_trigger", Icons.Typeform)
	node_definition.SetIntegrationIcon("tally", Icons.Tally)
	node_definition.SetIntegrationIcon("tally_trigger", Icons.Tally)
	node_definition.SetIntegrationIcon("postgresql", Icons.PostgreSQL)
	node_definition.SetIntegrationIcon("mysql", Icons.MySQL)
	node_definition.SetIntegrationIcon("s3", Icons.AmazonS3)
	node_definition.SetIntegrationIcon("redis", Icons.Redis)
	node_definition.SetIntegrationIcon("ai_agent", Icons.AIAgent)
	node_definition.SetIntegrationIcon("ai_models", Icons.OpenAI)
	node_definition.SetIntegrationIcon("ai_tools", Icons.AITool)
	node_definition.SetIntegrationIcon("ai_memory", Icons.AIMemory)
	node_definition.SetIntegrationIcon("ai_embeddings", Icons.AIEmbeddings)
	node_definition.SetIntegrationIcon("ai_vector_stores", Icons.AIVectorStore)
	node_definition.SetIntegrationIcon("ai_documents", Icons.AIDocuments)
	node_definition.SetIntegrationIcon("openai", Icons.OpenAI)
	node_definition.SetIntegrationIcon("google_gemini", Icons.GoogleGemini)
	node_definition.SetIntegrationIcon("pinecone", Icons.Pinecone)
	node_definition.SetIntegrationIcon("web_scraper", Icons.WebScraper)
	node_definition.SetIntegrationIcon("deepseek", Icons.DeepSeek)
	node_definition.SetIntegrationIcon("elevenlabs", Icons.ElevenLabs)

	// 2. Core platform nodes (Triggers, Logic, Sandbox, Data Transform)
	core.Register(r)

	// 3. App Integrations (propagating centralized icon from Icons)
	google_gmail.RegisterWithIcon(r, Icons.GoogleGmail)
	google_sheets.RegisterWithIcon(r, Icons.GoogleSheets)
	google_drive.RegisterWithIcon(r, Icons.GoogleDrive)
	google_calendar.RegisterWithIcon(r, Icons.GoogleCalendar)
	telegram.RegisterWithIcon(r, Icons.Telegram)
	whatsapp.RegisterWithIcon(r, Icons.WhatsApp)
	discord.RegisterWithIcon(r, Icons.Discord)
	email.RegisterWithIcon(r, Icons.Email)
	angola_api.RegisterWithIcon(r, Icons.AngolaAPI)
	kamba_sms.RegisterWithIcon(r, Icons.KambaSMS)
	shopify.RegisterWithIcon(r, Icons.Shopify)
	appypay.RegisterWithIcon(r, Icons.AppyPay)
	esms.RegisterWithIcon(r, Icons.ESMS)
	banzami.RegisterWithIcon(r, Icons.Banzami)
	notion.RegisterWithIcon(r, Icons.Notion)
	slack.RegisterWithIcon(r, Icons.Slack)
	hubspot.RegisterWithIcon(r, Icons.HubSpot)
	airtable.RegisterWithIcon(r, Icons.Airtable)
	jira.RegisterWithIcon(r, Icons.Jira)
	trello.RegisterWithIcon(r, Icons.Trello)
	resend.RegisterWithIcon(r, Icons.Resend)
	typeform.RegisterWithIcon(r, Icons.Typeform)
	tally.RegisterWithIcon(r, Icons.Tally)
	postgresql.RegisterWithIcon(r, Icons.PostgreSQL)
	mysql.RegisterWithIcon(r, Icons.MySQL)
	s3.RegisterWithIcon(r, Icons.AmazonS3)
	redis.RegisterWithIcon(r, Icons.Redis)
	web_scraper.Register(r, Icons.WebScraper)
	deepseek.Register(r, Icons.DeepSeek)
	elevenlabs.Register(r, Icons.ElevenLabs)

	// 4. Advanced AI Agent & Sub-Nodes
	ai_agent.RegisterWithIcon(r, Icons.AIAgent)
	ai_models.RegisterWithIcons(r, Icons.OpenAI, Icons.GoogleGemini, Icons.DeepSeek)
	ai_tools.RegisterWithIcon(r, Icons.AITool)
	ai_memory.RegisterWithIcon(r, Icons.AIMemory)
	ai_embeddings.RegisterWithIcon(r, Icons.AIEmbeddings)
	ai_vector_stores.RegisterWithIcon(r, Icons.AIVectorStore)
	ai_documents.RegisterWithIcon(r, Icons.AIDocuments)
}
