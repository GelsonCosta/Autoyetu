package recipes

import (
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/plan"
)

// leadCaptureRecipe: receive a form/webhook payload, validate it and persist it, then notify.
func leadCaptureRecipe() Recipe {
	return Recipe{
		ID:      "lead_capture_sheets",
		Title:   "Captura de leads: Webhook + validação + Google Sheets + Slack",
		Summary: "Recebe os dados por Webhook, valida que existe email, grava a linha no Google Sheets e notifica a equipa no Slack.",
		Keywords: []string{
			"webhook", "planilha", "google sheets", "sheets", "lead", "leads",
			"formulario", "form", "guardar", "salvar", "registar", "registrar",
			"notificar", "slack", "email de contacto",
		},
		Requires: []string{"TRIGGER_WEBHOOK", "DATA_SHEETS_APPEND"},
		Steps: []plan.Step{
			{
				ID:           "s1",
				Capability:   "TRIGGER_WEBHOOK",
				Purpose:      "Receber os dados do formulário",
				VariableName: "webhookTrigger1",
				Params: map[string]any{
					"path":       "receber-lead",
					"httpMethod": "POST",
				},
			},
			{
				ID:           "s2",
				Capability:   "LOGIC_IF",
				Purpose:      "Validar que o email foi enviado",
				VariableName: "checkLead",
				Params: map[string]any{
					"mode":      "expression",
					"condition": "webhook.body.email != nil",
				},
			},
			{
				ID:           "s3",
				Capability:   "DATA_SHEETS_APPEND",
				Purpose:      "Guardar o lead na planilha",
				VariableName: "guardarLead",
				Params: map[string]any{
					"values": map[string]any{
						"email":  "{{ webhook.body.email }}",
						"nome":   "{{ webhook.body.nome }}",
						"origem": "{{ webhook.body.origem }}",
					},
				},
			},
			{
				ID:           "s4",
				Capability:   "NOTIFY_SLACK",
				Purpose:      "Notificar a equipa comercial",
				VariableName: "notificarSlack",
				Params: map[string]any{
					"text": "Novo lead recebido: {{ webhook.body.email }}",
				},
			},
		},
		Connections: []plan.Connection{
			{From: "s1", To: "s2", Branch: "main"},
			{From: "s2", To: "s3", Branch: "true"},
			{From: "s2", To: "s4", Branch: "false"},
			{From: "s3", To: "s4", Branch: "main"},
		},
	}
}

// httpMonitorRecipe: periodically call an endpoint and alert when it is unhealthy.
func httpMonitorRecipe() Recipe {
	return Recipe{
		ID:      "http_monitor_alert",
		Title:   "Monitorização HTTP agendada com alerta no Slack",
		Summary: "Executa a cada intervalo definido, chama o endpoint, verifica o status HTTP e alerta no Slack quando falha.",
		Keywords: []string{
			"monitorizar", "monitorar", "monitorizacao", "monitoramento", "monitor",
			"a cada", "agendado", "agendada", "cron", "periodicamente", "verificar api",
			"verificar endpoint", "status", "alerta", "alertar", "slack", "uptime", "disponibilidade",
		},
		Requires: []string{"TRIGGER_SCHEDULE", "HTTP_REQUEST", "NOTIFY_SLACK"},
		Steps: []plan.Step{
			{
				ID:           "s1",
				Capability:   "TRIGGER_SCHEDULE",
				Purpose:      "Executar periodicamente",
				VariableName: "agendamento",
				Params: map[string]any{
					"interval": "15m",
				},
			},
			{
				ID:           "s2",
				Capability:   "HTTP_REQUEST",
				Purpose:      "Consultar o endpoint monitorizado",
				VariableName: "httpRequest",
				Params: map[string]any{
					"url":    "https://api.exemplo.com/health",
					"method": "GET",
				},
			},
			{
				ID:           "s3",
				Capability:   "LOGIC_IF",
				Purpose:      "Verificar se o serviço respondeu com erro",
				VariableName: "checkStatus",
				Params: map[string]any{
					"mode":      "expression",
					"condition": "httpRequest.httpResponse.status != 200",
				},
			},
			{
				ID:           "s4",
				Capability:   "NOTIFY_SLACK",
				Purpose:      "Alertar a equipa no Slack",
				VariableName: "alertaSlack",
				Params: map[string]any{
					"text": "Alerta: o endpoint respondeu com status {{ httpRequest.httpResponse.status }}",
				},
			},
		},
		Connections: []plan.Connection{
			{From: "s1", To: "s2", Branch: "main"},
			{From: "s2", To: "s3", Branch: "main"},
			{From: "s3", To: "s4", Branch: "true"},
		},
	}
}

// aiAgentRecipe: a single autonomous agent wired to a model and conversation memory.
func aiAgentRecipe() Recipe {
	return Recipe{
		ID:      "ai_agent_assistant",
		Title:   "Agente de IA com modelo e memória",
		Summary: "Cria um agente autónomo ligado a um modelo de linguagem e a memória de conversa, pronto a receber ferramentas.",
		Keywords: []string{
			"agente", "agentes", "agent", "assistente", "chatbot", "ia", "inteligencia artificial",
			"modelo de linguagem", "deepseek", "gemini", "gpt", "llm", "memoria", "conversa",
		},
		Requires: []string{"AI_AGENT", "AI_MODEL_DEEPSEEK"},
		Steps: []plan.Step{
			{
				ID:           "s1",
				Capability:   "TRIGGER_MANUAL",
				Purpose:      "Iniciar o agente manualmente",
				VariableName: "manualTrigger1",
			},
			{
				ID:           "s2",
				Capability:   "AI_AGENT",
				Purpose:      "Agente de IA",
				VariableName: "agente",
				Params: map[string]any{
					"userPrompt": "{{ items[0] }}",
				},
			},
			{
				ID:           "s3",
				Capability:   "AI_MODEL_DEEPSEEK",
				Purpose:      "Modelo de linguagem do agente",
				VariableName: "modeloDeepSeek",
			},
			{
				ID:           "s4",
				Capability:   "AI_MEMORY",
				Purpose:      "Memória de conversa",
				VariableName: "memoria",
				Params: map[string]any{
					"sessionId": "sessao-padrao",
				},
			},
		},
		Connections: []plan.Connection{
			{From: "s1", To: "s2", Branch: "main"},
			{From: "s3", To: "s2", Branch: "model"},
			{From: "s4", To: "s2", Branch: "memory"},
		},
	}
}

// multiAgentRecipe: a supervisor delegating to a specialist agent on the same canvas.
func multiAgentRecipe() Recipe {
	return Recipe{
		ID:      "multi_agent_supervisor",
		Title:   "Multi-agente: supervisor com sub-agente especialista",
		Summary: "Cria um agente supervisor e um sub-agente especialista no mesmo canvas, ligado à porta de ferramentas do supervisor.",
		Keywords: []string{
			"multi-agente", "multiagente", "multi agente", "supervisor", "sub-agente",
			"subagente", "especialista", "delegar", "delegacao", "equipa de agentes", "orquestrar",
		},
		Requires: []string{"AI_AGENT", "AI_MODEL_DEEPSEEK"},
		Steps: []plan.Step{
			{
				ID:           "s1",
				Capability:   "TRIGGER_MANUAL",
				Purpose:      "Iniciar o supervisor",
				VariableName: "manualTrigger1",
			},
			{
				ID:           "s2",
				Capability:   "AI_AGENT",
				Purpose:      "Agente supervisor",
				VariableName: "supervisor",
				Params: map[string]any{
					"userPrompt":    "{{ items[0] }}",
					"systemMessage": "És o agente supervisor. Analisa o pedido e delega as tarefas de investigação ao sub-agente especialista.",
				},
			},
			{
				ID:           "s3",
				Capability:   "AI_MODEL_DEEPSEEK",
				Purpose:      "Modelo do supervisor",
				VariableName: "modeloSupervisor",
			},
			{
				ID:           "s5",
				Capability:   "AI_MEMORY",
				Purpose:      "Memória do supervisor",
				VariableName: "memoriaSupervisor",
				Params: map[string]any{
					"sessionId": "sessao-supervisor",
				},
			},
			{
				// Multi-agent is inline: the specialist is a full AI_AGENT on the same canvas. Its
				// "description" is what the supervisor reads to decide when to delegate.
				ID:           "s4",
				Capability:   "AI_SUB_AGENT",
				Purpose:      "Sub-agente especialista",
				VariableName: "especialista",
				Params: map[string]any{
					"systemMessage": "És um especialista autónomo em investigação. Recolhe dados, cruza fontes e devolve conclusões sintetizadas com objetividade.",
					"description":   "Usa esta ferramenta quando precisares de investigar, recolher ou analisar informação em profundidade.",
					"maxIterations": 8,
				},
			},
			{
				ID:           "s6",
				Capability:   "AI_MODEL_DEEPSEEK",
				Purpose:      "Modelo do sub-agente especialista",
				VariableName: "modeloEspecialista",
			},
		},
		Connections: []plan.Connection{
			{From: "s1", To: "s2", Branch: "main"},
			{From: "s3", To: "s2", Branch: "model"},
			{From: "s5", To: "s2", Branch: "memory"},
			// The specialist attaches to the supervisor's tool socket, not to the main flow.
			{From: "s4", To: "s2", Branch: "tool"},
			{From: "s6", To: "s4", Branch: "model"},
		},
	}
}

// scheduledSyncRecipe: pull data from an API on a schedule and append it to a spreadsheet.
func scheduledSyncRecipe() Recipe {
	return Recipe{
		ID:      "scheduled_api_to_sheets",
		Title:   "Sincronização agendada de API para Google Sheets",
		Summary: "Consulta uma API em intervalo definido e acrescenta os registos devolvidos ao Google Sheets.",
		Keywords: []string{
			"sincronizar", "sincronizacao", "sincronizacao", "importar", "exportar",
			"atualizar planilha", "guardar dados", "recolher dados", "relatorio", "relatorios",
			"todos os dias", "diariamente", "hora a hora",
		},
		Requires: []string{"TRIGGER_SCHEDULE", "HTTP_REQUEST", "DATA_SHEETS_APPEND"},
		Steps: []plan.Step{
			{
				ID:           "s1",
				Capability:   "TRIGGER_SCHEDULE",
				Purpose:      "Executar diariamente",
				VariableName: "agendamento",
				Params: map[string]any{
					"interval": "0 0 * * *",
				},
			},
			{
				ID:           "s2",
				Capability:   "HTTP_REQUEST",
				Purpose:      "Consultar a API de origem",
				VariableName: "httpRequest",
				Params: map[string]any{
					"url":    "https://api.exemplo.com/v1/registos",
					"method": "GET",
				},
			},
			{
				ID:           "s3",
				Capability:   "DATA_SHEETS_APPEND",
				Purpose:      "Acrescentar os registos na planilha",
				VariableName: "guardarRegistos",
				Params: map[string]any{
					"values": "{{ httpRequest.httpResponse.data }}",
				},
			},
		},
		Connections: []plan.Connection{
			{From: "s1", To: "s2", Branch: "main"},
			{From: "s2", To: "s3", Branch: "main"},
		},
	}
}

func intPointer(value int) *int {
	return &value
}
