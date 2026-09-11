package llm

import (
	"context"
	"os"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/model"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// ClientFactory resolves or creates an ILLMClient
type ClientFactory struct {
	db *gorm.DB
}

// NewClientFactory creates a new ClientFactory
func NewClientFactory(db *gorm.DB) *ClientFactory {
	return &ClientFactory{db: db}
}

// ResolveClient finds the best available LLM client for the workspace, supporting requestedModel
func (f *ClientFactory) ResolveClient(ctx context.Context, workspaceID string, requestedModel string) domain.ILLMClient {
	// For testing workspaces or mock requests, return mock client immediately
	if workspaceID == "ws-test" || workspaceID == "mock" || requestedModel == "mock" {
		return NewMockLLMClient()
	}

	modelName := strings.TrimSpace(requestedModel)
	if modelName == "" {
		modelName = os.Getenv("DEEPSEEK_MODEL")
	}
	if modelName == "" {
		modelName = "deepseek-v4-flash"
	}

	// 1. Check DeepSeek (Primary Default)
	deepseekKey := os.Getenv("DEEPSEEK_API_KEY")
	if deepseekKey == "" {
		// Default configured key
		deepseekKey = "sk-33ba82a00e5140d1927cec3dcd3d3513"
	}
	baseURL := os.Getenv("DEEPSEEK_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.deepseek.com"
	}

	if deepseekKey != "" {
		return NewOpenAIClient(deepseekKey, baseURL, modelName)
	}

	// 2. Check workspace credentials in DB
	if f.db != nil && workspaceID != "" {
		var creds []model.Credential
		if err := f.db.WithContext(ctx).Where("workspace_id = ?", workspaceID).Find(&creds).Error; err == nil {
			for _, c := range creds {
				t := strings.ToLower(c.Type)
				if strings.Contains(t, "deepseek") {
					apiKey := extractCredentialSecret(c.Value)
					if apiKey != "" {
						return NewOpenAIClient(apiKey, "https://api.deepseek.com", modelName)
					}
				}
				if strings.Contains(t, "gemini") || strings.Contains(t, "google") {
					apiKey := extractCredentialSecret(c.Value)
					if apiKey != "" {
						return NewGeminiClient(apiKey, "gemini-2.5-flash")
					}
				}
				if strings.Contains(t, "openai") {
					apiKey := extractCredentialSecret(c.Value)
					if apiKey != "" {
						return NewOpenAIClient(apiKey, "https://api.openai.com/v1", "gpt-4.1")
					}
				}
			}
		}
	}

	// 3. Check other environment variables
	if geminiKey := os.Getenv("GEMINI_API_KEY"); geminiKey != "" {
		model := os.Getenv("GEMINI_MODEL")
		if model == "" {
			model = "gemini-2.5-flash"
		}
		return NewGeminiClient(geminiKey, model)
	}

	if openaiKey := os.Getenv("OPENAI_API_KEY"); openaiKey != "" {
		oBaseURL := os.Getenv("OPENAI_BASE_URL")
		oModel := os.Getenv("OPENAI_MODEL")
		return NewOpenAIClient(openaiKey, oBaseURL, oModel)
	}

	// In test mode or when specifically allowed, allow MockLLMClient
	if os.Getenv("ENV") == "test" || os.Getenv("ALLOW_MOCK_LLM") == "true" {
		return NewMockLLMClient()
	}

	return nil
}

func extractCredentialSecret(val string) string {
	val = strings.TrimSpace(val)
	if strings.HasPrefix(val, "{") {
		var m map[string]any
		if err := json.Unmarshal([]byte(val), &m); err == nil {
			if apiKey, ok := m["apiKey"].(string); ok && apiKey != "" {
				return apiKey
			}
			if key, ok := m["key"].(string); ok && key != "" {
				return key
			}
			if secret, ok := m["secret"].(string); ok && secret != "" {
				return secret
			}
		}
	}
	return val
}

// MockLLMClient provides realistic rule-based graph synthesis strictly for unit tests and local dev
type MockLLMClient struct{}

// NewMockLLMClient creates a new mock LLM client
func NewMockLLMClient() *MockLLMClient {
	return &MockLLMClient{}
}

// StreamCompletion simulates an AI response based on keywords
func (m *MockLLMClient) StreamCompletion(
	ctx context.Context,
	systemPrompt string,
	messages []domain.ChatMessage,
	onChunk func(chunk string) error,
) (string, error) {
	prompt := ""
	if len(messages) > 0 {
		prompt = strings.ToLower(messages[len(messages)-1].Content)
	}

	isMultiAgent := strings.Contains(prompt, "multi-agente") || strings.Contains(prompt, "multiagente") || strings.Contains(prompt, "sub-agente") || strings.Contains(prompt, "subagente") || strings.Contains(prompt, "supervisor")
	isAgentic := strings.Contains(prompt, "agente") || strings.Contains(prompt, "agent") || strings.Contains(prompt, "ia") || strings.Contains(prompt, "ai")

	var resultJSON string

	if isMultiAgent {
		if strings.Contains(prompt, "inline") {
			resultJSON = `{
  "thinking": "1. Identificada solicitação multi-agente inline.\n2. Criando Supervisor e Especialista no mesmo canvas com ferramentas dedicadas.\n3. Estabelecendo portas de modelo e ferramentas.",
  "explanation": "Configurei uma arquitetura Multi-Agente em Modo Inline, contendo um Agente Supervisor central e um Sub-Agente Especialista conectado como ferramenta no mesmo canvas.",
  "architectureType": "multi_agent_inline",
  "subWorkflows": [],
  "nodes": [
    {"id": "node_trigger", "type": "MANUAL_TRIGGER", "name": "Disparo Manual", "data": {"label": "Disparo Manual", "variableName": "manualTrigger1"}},
    {"id": "node_supervisor", "type": "AI_AGENT", "name": "Agente Supervisor", "data": {"label": "Agente Supervisor", "variableName": "supervisorAgent1", "systemPrompt": "Você é o Agente Supervisor. Coordene o sub-agente especialista para resolver a solicitação."}},
    {"id": "node_sup_model", "type": "GEMINI_CHAT_MODEL", "name": "Gemini 3.8 Flash (Supervisor)", "data": {"label": "Gemini 3.8 Flash", "model": "gemini-3.8-flash"}},
    {"id": "node_sub_agent", "type": "AI_TOOL_AGENT", "name": "Sub-Agente Especialista", "data": {"label": "Sub-Agente Especialista", "mode": "inline", "systemPrompt": "Você é o especialista inline. Execute tarefas analíticas aprofundadas."}},
    {"id": "node_sub_model", "type": "GEMINI_CHAT_MODEL", "name": "Gemini 3.8 Flash (Sub-Agente)", "data": {"label": "Gemini 3.8 Flash", "model": "gemini-3.8-flash"}}
  ],
  "edges": [
    {"id": "edge_1", "source": "node_trigger", "target": "node_supervisor", "sourceHandle": "main", "targetHandle": "main"},
    {"id": "edge_2", "source": "node_sup_model", "target": "node_supervisor", "sourceHandle": "model", "targetHandle": "model"},
    {"id": "edge_3", "source": "node_sub_agent", "target": "node_supervisor", "sourceHandle": "tool", "targetHandle": "tools"},
    {"id": "edge_4", "source": "node_sub_model", "target": "node_sub_agent", "sourceHandle": "model", "targetHandle": "model"}
  ]
}`
		} else {
			resultJSON = `{
  "thinking": "1. Identificada intenção de orquestração multi-agente modular.\n2. Planejando sub-workflow dedicado para o especialista de pesquisa.\n3. Conectando supervisor ao nó AI_TOOL_AGENT no modo sub-workflow.",
  "explanation": "Estruturei uma arquitetura Multi-Agente modular no Modo Sub-Workflow (Clean UI): um Agente Supervisor no canvas principal vinculado ao Sub-Agente Especialista isolado em seu próprio fluxo.",
  "architectureType": "multi_agent_subworkflow",
  "subWorkflows": [
    {
      "name": "Sub-Agente: Especialista de Pesquisa e Análise",
      "description": "Especialista dedicado a coletar dados, pesquisar registros e gerar conclusões sintetizadas.",
      "specialistGoal": "Pesquisa e análise aprofundada de informações."
    }
  ],
  "nodes": [
    {"id": "node_trigger", "type": "MANUAL_TRIGGER", "name": "Disparo Manual", "data": {"label": "Disparo Manual", "variableName": "manualTrigger1"}},
    {"id": "node_supervisor", "type": "AI_AGENT", "name": "Agente Supervisor", "data": {"label": "Agente Supervisor", "variableName": "supervisorAgent1", "systemPrompt": "Você é o Agente Supervisor. Delegue tarefas analíticas ao Sub-Agente Especialista."}},
    {"id": "node_model", "type": "GEMINI_CHAT_MODEL", "name": "Gemini 3.8 Flash", "data": {"label": "Gemini 3.8 Flash", "model": "gemini-3.8-flash"}},
    {"id": "node_memory", "type": "AI_MEMORY_WINDOW_BUFFER", "name": "Memória Buffer", "data": {"label": "Memória Buffer"}},
    {"id": "node_sub_tool", "type": "AI_TOOL_AGENT", "name": "Sub-Agente Especialista (Tool)", "data": {"label": "Sub-Agente Especialista", "mode": "subworkflow"}, "subWorkflowIndex": 0}
  ],
  "edges": [
    {"id": "edge_1", "source": "node_trigger", "target": "node_supervisor", "sourceHandle": "main", "targetHandle": "main"},
    {"id": "edge_2", "source": "node_model", "target": "node_supervisor", "sourceHandle": "model", "targetHandle": "model"},
    {"id": "edge_3", "source": "node_memory", "target": "node_supervisor", "sourceHandle": "memory", "targetHandle": "memory"},
    {"id": "edge_4", "source": "node_sub_tool", "target": "node_supervisor", "sourceHandle": "tool", "targetHandle": "tools"}
  ]
}`
		}
	} else if isAgentic {
		resultJSON = `{
  "thinking": "1. Identificada demanda por inteligência agêntica autônoma.\n2. Conectando AI_AGENT central com LLM, memória de histórico e ferramentas externas.",
  "explanation": "Criei um Agente Autônomo completo conectado a modelo de linguagem de ponta, buffer de memória para conversação e ferramentas necessárias.",
  "architectureType": "agentic",
  "subWorkflows": [],
  "nodes": [
    {"id": "node_trigger", "type": "MANUAL_TRIGGER", "name": "Disparo Manual", "data": {"label": "Disparo Manual", "variableName": "manualTrigger1"}},
    {"id": "node_agent", "type": "AI_AGENT", "name": "Agente de IA", "data": {"label": "Agente de IA", "variableName": "aiAgent1", "systemPrompt": "Você é um assistente de IA altamente capacitado."}},
    {"id": "node_model", "type": "GEMINI_CHAT_MODEL", "name": "Google Gemini 3.8 Flash", "data": {"label": "Gemini 3.8 Flash", "model": "gemini-3.8-flash"}},
    {"id": "node_memory", "type": "AI_MEMORY_WINDOW_BUFFER", "name": "Memória de Conversa", "data": {"label": "Memória de Conversa", "windowSize": 10}},
    {"id": "node_tool_drive", "type": "AI_TOOL_MCP_GOOGLE_DRIVE", "name": "Google Drive MCP Tool", "data": {"label": "Google Drive MCP", "isTool": true}}
  ],
  "edges": [
    {"id": "edge_1", "source": "node_trigger", "target": "node_agent", "sourceHandle": "main", "targetHandle": "main"},
    {"id": "edge_2", "source": "node_model", "target": "node_agent", "sourceHandle": "model", "targetHandle": "model"},
    {"id": "edge_3", "source": "node_memory", "target": "node_agent", "sourceHandle": "memory", "targetHandle": "memory"},
    {"id": "edge_4", "source": "node_tool_drive", "target": "node_agent", "sourceHandle": "tool", "targetHandle": "tools"}
  ]
}`
	} else {
		// Deterministic automation
		resultJSON = `{
  "thinking": "1. Analisando automação determinística passo a passo.\n2. Configurando Webhook de entrada com método POST.\n3. Adicionando nó 'IF' com condição de validação e ramificações true/false com parâmetros reais.",
  "explanation": "Montei um fluxo determinístico com disparador de entrada, nó condicional de validação lógica (IF) e ações funcionais nos ramos verdadeiro e alternativo.",
  "architectureType": "deterministic",
  "subWorkflows": [],
  "nodes": [
    {"id": "node_webhook", "type": "WEBHOOK_TRIGGER", "name": "Webhook de Entrada", "data": {"label": "Webhook de Entrada", "variableName": "webhookTrigger1", "httpMethod": "POST", "path": "receber-dados"}},
    {"id": "node_if", "type": "IF", "name": "Validar Condição", "data": {"label": "Validar Condição", "variableName": "checkData", "mode": "expression", "condition": "steps.webhookTrigger1.body.valid == true"}},
    {"id": "node_sheets", "type": "GOOGLE_SHEETS_APPEND_ROW", "name": "Gravar no Google Sheets", "data": {"label": "Gravar Planilha", "variableName": "googleSheets1", "spreadsheetId": "sample_spreadsheet_id", "sheetName": "Leads"}},
    {"id": "node_slack", "type": "SLACK_SEND_MESSAGE", "name": "Notificar no Slack", "data": {"label": "Notificar Slack", "variableName": "slackSend1", "channel": "#alertas", "message": "Lead registrado com sucesso!"}},
    {"id": "node_http", "type": "HTTP_REQUEST", "name": "Requisição HTTP (Fallback)", "data": {"label": "HTTP Request", "variableName": "httpRequest1", "url": "https://api.empresa.com/v1/error-log", "method": "POST"}}
  ],
  "edges": [
    {"id": "edge_1", "source": "node_webhook", "target": "node_if", "sourceHandle": "main", "targetHandle": "main"},
    {"id": "edge_2", "source": "node_if", "target": "node_sheets", "sourceHandle": "true", "targetHandle": "main"},
    {"id": "edge_3", "source": "node_sheets", "target": "node_slack", "sourceHandle": "main", "targetHandle": "main"},
    {"id": "edge_4", "source": "node_if", "target": "node_http", "sourceHandle": "false", "targetHandle": "main"}
  ]
}`
	}

	if onChunk != nil {
		_ = onChunk(resultJSON)
	}
	return resultJSON, nil
}
