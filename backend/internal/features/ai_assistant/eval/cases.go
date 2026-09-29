// Package eval provides a golden-prompt evaluation harness for the AI Copilot.
//
// It answers the only question that matters when tuning the copilot: does a real user prompt
// produce a workflow that the deterministic compiler accepts, and does it contain the steps the
// user asked for?
//
// Two families of assertions exist:
//   - structural: derived from the emitted graph alone (registered types, acyclic, unique context
//     keys, complete parameters). They run always, including with the rule-based mock client.
//   - content: whether the plan actually fulfils the intent. Those only make sense against a real
//     model and therefore run in live mode only.
package eval

// Case is a golden evaluation scenario.
type Case struct {
	// Name identifies the scenario in reports.
	Name string
	// Prompt is the raw user request, in Portuguese, exactly as a user would type it.
	Prompt string
	// WorkspaceID scopes credential and custom-node resolution.
	WorkspaceID string

	// ExpectAll lists node types that must be present in the resulting graph.
	ExpectAll []string
	// ExpectAny lists groups where at least one of the listed node types must be present.
	ExpectAny [][]string
	// Forbid lists node types that must never appear (typical hallucinations).
	Forbid []string
	// MaxAttempts bounds the LLM calls allowed for this case (0 = unlimited).
	MaxAttempts int
}

// Cases returns the golden dataset.
func Cases() []Case {
	return []Case{
		{
			Name:        "lead_webhook_to_sheets",
			Prompt:      "Crie um workflow com Webhook POST que valide se o payload contém email, salve na planilha Google Sheets e notifique a equipa no Slack.",
			WorkspaceID: "ws-eval",
			ExpectAll:   []string{"WEBHOOK_TRIGGER", "IF"},
			ExpectAny:   [][]string{{"GOOGLE_SHEETS_APPEND_ROW", "GOOGLE_SHEETS_UPDATE_ROW"}},
			Forbid:      []string{"IF_CONDITION", "SCHEDULE_TRIGGER"},
			MaxAttempts: 3,
		},
		{
			Name:        "http_monitor_with_alert",
			Prompt:      "Crie um workflow agendado a cada 15 minutos com nó HTTP Request que verifique uma API e, se o status não for 200, envie uma mensagem no Slack.",
			WorkspaceID: "ws-eval",
			ExpectAll:   []string{"HTTP_REQUEST"},
			ExpectAny:   [][]string{{"CRON_TRIGGER", "POLLING_TRIGGER"}},
			Forbid:      []string{"SCHEDULE_TRIGGER"},
			MaxAttempts: 3,
		},
		{
			Name:        "ai_agent_with_memory",
			Prompt:      "Monte um agente de IA com modelo Gemini, memória de conversa e um prompt de sistema que responda a pedidos de clientes.",
			WorkspaceID: "ws-eval",
			ExpectAll:   []string{"AI_AGENT"},
			ExpectAny:   [][]string{{"GEMINI_CHAT_MODEL", "OPENAI_CHAT_MODEL", "DEEPSEEK_CHAT_MODEL"}, {"AI_MEMORY_WINDOW_BUFFER", "AI_MEMORY_SUMMARY_BUFFER"}},
			MaxAttempts: 3,
		},
		{
			Name:        "multi_agent_supervisor",
			Prompt:      "Crie uma arquitetura multi-agente com um supervisor central e um especialista dedicado à análise de dados, tudo no mesmo canvas.",
			WorkspaceID: "ws-eval",
			ExpectAll:   []string{"AI_AGENT"},
			// A specialist must never be pushed into a child workflow: multi-agent is inline.
			Forbid:      []string{"AI_TOOL_AGENT"},
			MaxAttempts: 3,
		},
		{
			Name:        "scheduled_api_to_sheets",
			Prompt:      "Todos os dias, consulta esta API e acrescenta os registos recebidos a uma planilha do Google Sheets.",
			WorkspaceID: "ws-eval",
			ExpectAll:   []string{"HTTP_REQUEST"},
			ExpectAny:   [][]string{{"CRON_TRIGGER", "POLLING_TRIGGER"}, {"GOOGLE_SHEETS_APPEND_ROW", "GOOGLE_SHEETS_UPDATE_ROW"}},
			MaxAttempts: 3,
		},
		{
			Name:        "gmail_notification",
			Prompt:      "Sempre que chegar um novo email com um anexo, envia uma notificação para o Slack com o assunto.",
			WorkspaceID: "ws-eval",
			ExpectAny:   [][]string{{"GMAIL_SEND", "GMAIL_GET_MESSAGE", "GMAIL_TRIGGER_NEW_EMAIL"}, {"SLACK_SEND_MESSAGE"}},
			MaxAttempts: 3,
		},
		{
			Name:        "approval_before_publish",
			Prompt:      "Antes de publicar o resultado, pede aprovação humana e só continua depois de aprovado.",
			WorkspaceID: "ws-eval",
			ExpectAny:   [][]string{{"WAIT_APPROVAL"}},
			MaxAttempts: 3,
		},
		{
			Name:        "loop_over_items",
			Prompt:      "Percorre a lista de clientes recebida e envia um email individual a cada um deles.",
			WorkspaceID: "ws-eval",
			ExpectAny:   [][]string{{"LOOP_OVER_ITEMS", "LOOP"}},
			MaxAttempts: 3,
		},
	}
}
