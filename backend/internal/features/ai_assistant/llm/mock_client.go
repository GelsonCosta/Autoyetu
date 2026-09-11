package llm

import (
	"context"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

// MockLLMClient provides realistic rule-based plan synthesis strictly for unit tests and local dev.
//
// Every fixture is written in the IR contract (steps/connections) and is guaranteed to satisfy the
// deterministic compiler, so tests fail loudly if the builder or the validator regress.
type MockLLMClient struct {
	calls int
}

// NewMockLLMClient creates a new mock LLM client
func NewMockLLMClient() *MockLLMClient {
	return &MockLLMClient{}
}

// Calls reports how many completions were requested. Tests use it to assert that a generated plan
// needed no deterministic repair round.
func (m *MockLLMClient) Calls() int {
	return m.calls
}

// StreamCompletion simulates an AI response based on keywords
func (m *MockLLMClient) StreamCompletion(
	_ context.Context,
	_ string,
	messages []domain.ChatMessage,
	onChunk func(chunk string) error,
	_ ...domain.CompletionOptions,
) (string, error) {
	m.calls++

	prompt := ""
	if len(messages) > 0 {
		prompt = strings.ToLower(messages[len(messages)-1].Content)
	}

	// Word-based matching: substring checks would classify "planilha" as an AI request because it
	// contains "ia".
	isMultiAgent := containsWord(prompt, "multi-agente", "multiagente", "multi", "sub-agente",
		"subagente", "supervisor")
	isAgentic := containsWord(prompt, "agente", "agentes", "agent", "chatbot", "ia", "assistente",
		"inteligencia artificial", "modelo de linguagem")

	var resultJSON string
	switch {
	case isMultiAgent:
		resultJSON = mockMultiAgentSubWorkflow
	case isAgentic:
		resultJSON = mockAgentic
	default:
		resultJSON = mockDeterministic
	}

	if onChunk != nil {
		_ = onChunk(resultJSON)
	}
	return resultJSON, nil
}

// containsWord reports whether any of the tokens appears as a whole word in the text.
func containsWord(text string, tokens ...string) bool {
	for _, token := range tokens {
		if token == "" {
			continue
		}
		searchFrom := 0
		for {
			index := strings.Index(text[searchFrom:], token)
			if index < 0 {
				break
			}
			start := searchFrom + index
			end := start + len(token)

			leftOK := start == 0 || !isWordRune(rune(text[start-1]))
			rightOK := end >= len(text) || !isWordRune(rune(text[end]))
			if leftOK && rightOK {
				return true
			}

			searchFrom = start + 1
		}
	}
	return false
}

func isWordRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
		r == '_' || r == '-' || r >= 0x80
}

const mockMultiAgentSubWorkflow = `{
  "thinking": "1. Identificada intenção de orquestração multi-agente modular.\n2. Planear sub-workflow dedicado para o especialista.\n3. Ligar o supervisor ao nó AI_TOOL_AGENT em modo sub-workflow.",
  "explanation": "Estruturei uma arquitetura multi-agente modular em modo sub-workflow: um agente supervisor no canvas principal ligado a um sub-agente especialista isolado no seu próprio fluxo.",
  "architectureType": "multi_agent_subworkflow",
  "subWorkflows": [
    {
      "name": "Sub-Agente: Especialista de Pesquisa e Análise",
      "description": "Especialista dedicado a recolher dados, pesquisar registos e produzir conclusões sintetizadas.",
      "specialistGoal": "Pesquisa e análise aprofundada de informação."
    }
  ],
  "steps": [
    {"id": "s1", "capability": "TRIGGER_MANUAL", "purpose": "Disparo manual", "variableName": "manualTrigger1"},
    {"id": "s2", "capability": "AI_AGENT", "purpose": "Agente supervisor", "variableName": "supervisorAgent1", "params": {"userPrompt": "{{ items[0] }}", "systemMessage": "És o agente supervisor. Delega as tarefas de investigação ao sub-agente especialista."}},
    {"id": "s3", "capability": "AI_MODEL_GEMINI", "purpose": "Modelo do supervisor", "variableName": "modeloSupervisor"},
    {"id": "s4", "capability": "AI_MEMORY", "purpose": "Memória do supervisor", "variableName": "memoriaSupervisor"},
    {"id": "s5", "capability": "AI_TOOL_AGENT", "purpose": "Sub-agente especialista", "variableName": "especialistaPesquisa", "subWorkflowIndex": 0, "params": {"name": "especialista_pesquisa", "description": "Usa esta ferramenta quando precisares de investigar e analisar informação em profundidade."}}
  ],
  "connections": [
    {"from": "s1", "to": "s2", "branch": "main"},
    {"from": "s3", "to": "s2", "branch": "model"},
    {"from": "s4", "to": "s2", "branch": "memory"},
    {"from": "s5", "to": "s2", "branch": "tool"}
  ]
}`

const mockAgentic = `{
  "thinking": "1. Identificada necessidade de inteligência agêntica autónoma.\n2. Ligar o AI_AGENT central a modelo de linguagem, memória e ferramentas.",
  "explanation": "Criei um agente autónomo completo, ligado a um modelo de linguagem de ponta, a memória de conversa e às ferramentas necessárias.",
  "architectureType": "agentic",
  "subWorkflows": [],
  "steps": [
    {"id": "s1", "capability": "TRIGGER_MANUAL", "purpose": "Disparo manual", "variableName": "manualTrigger1"},
    {"id": "s2", "capability": "AI_AGENT", "purpose": "Agente de IA", "variableName": "aiAgent1", "params": {"userPrompt": "{{ items[0] }}", "systemMessage": "És um assistente de IA altamente capacitado. Responde com precisão e objetividade."}},
    {"id": "s3", "capability": "AI_MODEL_GEMINI", "purpose": "Modelo de linguagem", "variableName": "modeloGemini"},
    {"id": "s4", "capability": "AI_MEMORY", "purpose": "Memória de conversa", "variableName": "memoriaConversa"},
    {"id": "s5", "capability": "AI_TOOL_MCP_GOOGLE_DRIVE", "purpose": "Ferramenta Google Drive", "variableName": "ferramentaDrive"}
  ],
  "connections": [
    {"from": "s1", "to": "s2", "branch": "main"},
    {"from": "s3", "to": "s2", "branch": "model"},
    {"from": "s4", "to": "s2", "branch": "memory"},
    {"from": "s5", "to": "s2", "branch": "tool"}
  ]
}`

const mockDeterministic = `{
  "thinking": "1. Analisar automação determinística passo a passo.\n2. Configurar Webhook de entrada com método POST.\n3. Adicionar nó IF de validação com ramos true/false e ações reais.",
  "explanation": "Montei um fluxo determinístico com disparador de entrada, validação lógica (IF) e ações funcionais nos ramos verdadeiro e alternativo.",
  "architectureType": "deterministic",
  "subWorkflows": [],
  "steps": [
    {"id": "s1", "capability": "TRIGGER_WEBHOOK", "purpose": "Receber os dados", "variableName": "webhookTrigger1", "params": {"path": "receber-dados", "httpMethod": "POST"}},
    {"id": "s2", "capability": "LOGIC_IF", "purpose": "Validar o payload", "variableName": "checkDados", "params": {"mode": "expression", "condition": "webhook.body.valido == true"}},
    {"id": "s3", "capability": "DATA_SHEETS_APPEND", "purpose": "Gravar no Google Sheets", "variableName": "gravarPlanilha", "params": {"sheetName": "Leads", "values": {"email": "{{ webhook.body.email }}"}}},
    {"id": "s4", "capability": "NOTIFY_SLACK", "purpose": "Notificar no Slack", "variableName": "notificarSlack", "params": {"text": "Lead registado com sucesso: {{ webhook.body.email }}"}},
    {"id": "s5", "capability": "HTTP_REQUEST", "purpose": "Registar o erro", "variableName": "registarErro", "params": {"url": "https://api.empresa.com/v1/error-log", "method": "POST"}}
  ],
  "connections": [
    {"from": "s1", "to": "s2", "branch": "main"},
    {"from": "s2", "to": "s3", "branch": "true"},
    {"from": "s3", "to": "s4", "branch": "main"},
    {"from": "s2", "to": "s5", "branch": "false"}
  ]
}`
