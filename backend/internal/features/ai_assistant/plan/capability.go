package plan

import (
	"sort"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// CapabilityAliases maps intent-oriented capability identifiers to the node types that can fulfil
// them, ordered by preference. Resolution always checks the live registry, so listing a type that
// is not installed in a given deployment is safe.
var CapabilityAliases = map[string][]string{
	// Triggers
	"TRIGGER_MANUAL":   {"MANUAL_TRIGGER"},
	"TRIGGER_WEBHOOK":  {"WEBHOOK_TRIGGER"},
	"TRIGGER_SCHEDULE": {"CRON_TRIGGER", "POLLING_TRIGGER", "SCHEDULE_TRIGGER"},
	"TRIGGER_POLLING":  {"POLLING_TRIGGER", "CRON_TRIGGER"},
	"TRIGGER_CHAT":     {"CHAT_TRIGGER"},
	"TRIGGER_AGENT":    {"CALLED_BY_AGENT_TRIGGER"},

	// Logic
	"LOGIC_IF":        {"IF"},
	"LOGIC_CONDITION": {"IF"},
	"LOGIC_SWITCH":    {"SWITCH"},
	"LOGIC_FILTER":    {"FILTER"},
	"LOGIC_LOOP":      {"LOOP_OVER_ITEMS", "LOOP"},
	"LOGIC_MERGE":     {"MERGE"},
	"LOGIC_WAIT":      {"WAIT"},
	"LOGIC_APPROVAL":  {"WAIT_APPROVAL"},

	// Data
	"HTTP_REQUEST":           {"HTTP_REQUEST"},
	"HTTP_CALL":              {"HTTP_REQUEST"},
	"DATA_SHEETS_APPEND":     {"GOOGLE_SHEETS_APPEND_ROW", "GOOGLE_SHEETS_UPDATE_ROW", "GOOGLE_SHEETS"},
	"DATA_SHEETS_READ":       {"GOOGLE_SHEETS_READ", "GOOGLE_SHEETS_GET_ROWS", "GOOGLE_SHEETS"},
	"DATA_EDIT_FIELDS":       {"EDIT_FIELDS"},
	"DATA_AGGREGATE":         {"AGGREGATE"},
	"DATA_SORT":              {"SORT"},
	"DATA_LIMIT":             {"LIMIT"},
	"DATA_REMOVE_DUPLICATES": {"REMOVE_DUPLICATES"},
	"DATA_CODE":              {"CODE", "CUSTOM_CODE"},

	// Notifications
	"NOTIFY_SLACK":    {"SLACK_SEND_MESSAGE"},
	"NOTIFY_EMAIL":    {"GMAIL_SEND", "EMAIL_SEND", "RESEND_SEND_EMAIL", "RESEND_SEND"},
	"NOTIFY_TELEGRAM": {"TELEGRAM_SEND_MESSAGE", "TELEGRAM_SEND"},
	"NOTIFY_WHATSAPP": {"WHATSAPP_SEND_MESSAGE", "WHATSAPP_SEND_TEXT"},
	"NOTIFY_DISCORD":  {"DISCORD_SEND_MESSAGE", "DISCORD_SEND"},
	"NOTIFY_SMS":      {"KAMBA_SMS_SEND_SMS", "KAMBA_SEND_SMS"},

	// AI
	"AI_AGENT": {"AI_AGENT"},
	// A specialist is an AI_AGENT used as a tool of another agent: same node, wired into the
	// supervisor's "tool" socket instead of the main flow.
	"AI_SUB_AGENT":      {"AI_AGENT"},
	"AI_AGENT_TOOL":     {"AI_AGENT"},
	"AI_MODEL_DEEPSEEK": {"DEEPSEEK_CHAT_MODEL"},
	"AI_MODEL_GEMINI":   {"GEMINI_CHAT_MODEL"},
	"AI_MODEL_OPENAI":   {"OPENAI_CHAT_MODEL"},
	"AI_MEMORY":         {"AI_MEMORY_WINDOW_BUFFER", "AI_MEMORY_SUMMARY_BUFFER"},

	// Documents / CRM helpers frequently requested
	"DOC_DRIVE_UPLOAD":           {"GOOGLE_DRIVE_UPLOAD_FILE"},
	"DOC_DRIVE_SEARCH":           {"GOOGLE_DRIVE_SEARCH"},
	"CRM_NOTION_CREATE_PAGE":     {"NOTION_CREATE_PAGE"},
	"CRM_HUBSPOT_CREATE_CONTACT": {"HUBSPOT_CREATE_CONTACT"},
	"RESPOND_WEBHOOK":            {"RESPOND_WEBHOOK", "RESPOND_TO_WEBHOOK"},
}

// capabilityOverrides carries curated, human-friendly titles for the most used capabilities.
var capabilityOverrides = map[string]string{
	"TRIGGER_MANUAL":     "Disparo manual",
	"TRIGGER_WEBHOOK":    "Receber dados por Webhook",
	"TRIGGER_SCHEDULE":   "Executar em horário agendado",
	"LOGIC_IF":           "Bifurcar com condição (IF)",
	"LOGIC_FILTER":       "Filtrar itens de uma lista",
	"LOGIC_LOOP":         "Iterar sobre itens",
	"HTTP_REQUEST":       "Chamar uma API HTTP",
	"DATA_SHEETS_APPEND": "Adicionar linha no Google Sheets",
	"DATA_SHEETS_READ":   "Ler dados do Google Sheets",
	"NOTIFY_SLACK":       "Enviar mensagem no Slack",
	"NOTIFY_EMAIL":       "Enviar email",
	"NOTIFY_TELEGRAM":    "Enviar mensagem no Telegram",
	"NOTIFY_WHATSAPP":    "Enviar mensagem no WhatsApp",
	"AI_AGENT":           "Agente de IA autónomo",
	"AI_SUB_AGENT":       "Sub-agente especialista (ferramenta do supervisor)",
	"AI_MODEL_GEMINI":    "Modelo de linguagem Gemini",
	"AI_MODEL_OPENAI":    "Modelo de linguagem OpenAI",
	"AI_MODEL_DEEPSEEK":  "Modelo de linguagem DeepSeek",
	"AI_MEMORY":          "Memória de conversa do agente",
	"RESPOND_WEBHOOK":    "Responder ao pedido recebido",
}

// Capability is a resolvable capability advertised to the LLM.
type Capability struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	NodeType    string `json:"nodeType"`
	Description string `json:"description,omitempty"`
}

// ResolveCapability maps a capability identifier to a registered node type.
//
// Resolution ladder:
//  1. curated intent alias (NOTIFY_SLACK -> SLACK_SEND_MESSAGE)
//  2. exact registered type used directly as a capability
//  3. the node-type resolver (normalization, aliases, conservative matching)
func ResolveCapability(capability string, workspaceID string) (string, bool) {
	key := node_definition.NormalizeTypeKey(capability)
	if key == "" {
		return "", false
	}

	if candidates, ok := CapabilityAliases[key]; ok {
		for _, candidate := range candidates {
			if node_definition.IsTypeAllowed(candidate, workspaceID) {
				return candidate, true
			}
		}
	}

	if node_definition.IsTypeAllowed(capability, workspaceID) {
		return capability, true
	}

	return node_definition.ResolveNodeType(capability, workspaceID)
}

// CapabilityCatalog returns the capabilities that can actually be fulfilled in a workspace,
// sorted by identifier so prompts and tests stay deterministic.
func CapabilityCatalog(workspaceID string) []Capability {
	ids := make([]string, 0, len(CapabilityAliases))
	for id := range CapabilityAliases {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	catalog := make([]Capability, 0, len(ids))
	for _, id := range ids {
		nodeType, ok := ResolveCapability(id, workspaceID)
		if !ok {
			continue
		}

		title := capabilityOverrides[id]
		description := ""
		if desc, exists := node_definition.GetGlobalDescriptor(nodeType); exists {
			if title == "" {
				title = desc.DisplayName
			}
			description = strings.TrimSpace(desc.Description)
		}
		if title == "" {
			title = nodeType
		}

		catalog = append(catalog, Capability{
			ID:          id,
			Title:       title,
			NodeType:    nodeType,
			Description: description,
		})
	}

	return catalog
}

// SuggestCapabilities returns the closest capability identifiers for an unknown one.
func SuggestCapabilities(capability string, workspaceID string, limit int) []string {
	key := node_definition.NormalizeTypeKey(capability)
	if key == "" || limit <= 0 {
		return nil
	}

	type scored struct {
		id    string
		score int
	}
	candidates := make([]scored, 0, len(CapabilityAliases))

	for _, entry := range CapabilityCatalog(workspaceID) {
		score := 0
		entryKey := entry.ID
		switch {
		case entryKey == key:
			score = 100
		case strings.Contains(entryKey, key) || strings.Contains(key, entryKey):
			score = 50
		default:
			score = 10 * sharedTokenCount(strings.Split(key, "_"), strings.Split(entryKey, "_"))
		}
		if score > 0 {
			candidates = append(candidates, scored{id: entryKey, score: score})
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].score == candidates[j].score {
			return candidates[i].id < candidates[j].id
		}
		return candidates[i].score > candidates[j].score
	})

	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	suggestions := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		suggestions = append(suggestions, candidate.id)
	}
	return suggestions
}

func sharedTokenCount(a []string, b []string) int {
	set := make(map[string]bool, len(b))
	for _, token := range b {
		if token != "" {
			set[token] = true
		}
	}
	count := 0
	for _, token := range a {
		if token != "" && set[token] {
			count++
		}
	}
	return count
}
