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
	Discord        string
	Email          string
	AIAgent        string
	OpenAI         string
	GoogleGemini   string
	Anthropic      string
	Nvidia         string
	DeepSeek       string
	Mistral        string
	Ollama         string
	Pinecone       string
	Redis          string
	JavaScript     string
	AITool         string
	AIMemory       string
	AIEmbeddings   string
	AIVectorStore  string
	AIDocuments    string
	Slack          string
	GitHub         string
	PostgreSQL     string
	Webhook        string
	HTTP           string
	AngolaAPI      string
	KambaSMS       string
	Shopify        string
	AppyPay        string
	MySQL          string
	AmazonS3       string
	Airtable       string
	Spreadsheet    string
	Notion         string
	HubSpot        string
	Jira           string
	Trello         string
	Resend         string
	Typeform       string
	Tally          string
	WebScraper     string
	ElevenLabs     string
	ESMS           string
	Banzami        string
}

// Icons is the global centralized repository of integration icons.
var Icons = IntegrationIcons{
	GoogleGmail:    "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gmail-2026/default.svg",
	GoogleSheets:   "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-sheets/default.svg",
	GoogleDrive:    "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-drive/default.svg",
	GoogleCalendar: "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/google-calendar/default.svg",
	Telegram:       "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/telegram/default.svg",
	WhatsApp:       "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/whatsapp/default.svg",
	Discord:        "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/discord/default.svg",
	Email:          "mail",
	AIAgent:        "bot",
	OpenAI:         "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/openai/default.svg",
	GoogleGemini:   "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/gemini/default.svg",
	Anthropic:      "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/anthropic/default.svg",
	Nvidia:         "https://cdn.jsdelivr.net/gh/simple-icons/simple-icons/icons/nvidia.svg",
	DeepSeek:       "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/deepseek/default.svg",
	Mistral:        "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/mistral/default.svg",
	Ollama:         "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/ollama/default.svg",
	Pinecone:       "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/pinecone/mono.svg",
	Redis:          "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/redis/default.svg",
	JavaScript:     "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/javascript/default.svg",
	AITool:         "wrench",
	AIMemory:       "database",
	AIEmbeddings:   "layers",
	AIVectorStore:  "database",
	AIDocuments:    "file-text",
	Slack:          "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/slack/default.svg",
	GitHub:         "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/github/default.svg",
	PostgreSQL:     "https://cdn.jsdelivr.net/gh/devicons/devicon@master/icons/postgresql/postgresql-original.svg",
	Webhook:        "webhook",
	HTTP:           "globe",
	AngolaAPI:      "https://flagcdn.com/ao.svg",
	KambaSMS:       "https://kambasms.ao/apple-touch-icon.png",
	Shopify:        "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/shopify/default.svg",
	AppyPay:        "https://images.squarespace-cdn.com/content/v1/655c8b45c20c8d668149b530/7038b369-81e2-4df7-ad45-0859e4feb9d8/favicon.ico",
	// Estes dois não têm ícone publicado num CDN conhecido. O serviço de favicons do
	// Google resolve o ícone real do domínio, em vez de eu inventar um caminho que
	// pode não existir e deixar o nó sem imagem.
	ESMS:        "https://www.google.com/s2/favicons?domain=esmsafrica.io&sz=128",
	Banzami:     "https://www.google.com/s2/favicons?domain=banzami.com&sz=128",
	MySQL:       "https://cdn.jsdelivr.net/gh/devicons/devicon@master/icons/mysql/mysql-original.svg",
	AmazonS3:    "https://cdn.jsdelivr.net/gh/simple-icons/simple-icons/icons/amazons3.svg",
	Airtable:    "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/airtable/default.svg",
	Spreadsheet: "table",
	Notion:      "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/notion/default.svg",
	HubSpot:     "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/hubspot/default.svg",
	Jira:        "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/jira/default.svg",
	Trello:      "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/trello/default.svg",
	Resend:      "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/resend/default.svg",
	Typeform:    "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/typeform/default.svg",
	Tally:       "https://tally.so/favicon.ico",
	WebScraper:  "globe",
	ElevenLabs:  "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/elevenlabs/default.svg",
}
