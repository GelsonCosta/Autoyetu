package ai_agent

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)


const (
	agentIconDefault = "bot"
)

// -----------------------------------------------------------------------------
// Descriptor for AI Agent
// -----------------------------------------------------------------------------

func GetAIAgentDescriptor(icon string) node_definition.NodeDescriptor {
	return node_definition.NodeDescriptor{
		Type:           "AI_AGENT",
		DisplayName:    "AI Agent",
		Description:    "Agente autônomo de inteligência artificial com ciclo de raciocínio e execução dinâmica de ferramentas (Tools).",
		Icon:           icon,
		Category:       "action",
		RootCategoryID: "ai",
		IntegrationID:  "ai_agent",
		GroupID:        "agents",
		Tags:           []string{"ai", "agent", "llm", "tools", "react", "openai", "gemini", "nvidia"},
		Version:        1,
		Inputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
			{Name: "model", Type: "ai_languageModel"},
			{Name: "tools", Type: "ai_tool"},
			{Name: "memory", Type: "ai_memory"},
		},
		Outputs: []node_definition.PortDef{
			{Name: "main", Type: "main"},
		},
		Properties: []node_definition.NodeProperty{
			{
				DisplayName: "System Instructions / Persona",
				Name:        "systemMessage",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 4},
				Default:     "Você é um assistente autônomo inteligente e prestativo. Use as ferramentas disponíveis para responder às solicitações dos usuários com precisão.",
				Description: "Diretrizes e personalidade do agente.",
			},
			{
				DisplayName: "User Prompt / Message",
				Name:        "userPrompt",
				Type:        "string",
				TypeOptions: map[string]any{"rows": 3},
				Required:    true,
				Default:     "{{ $json.text || $json.message || $json.body || $json.prompt }}",
				Placeholder: "e.g. Analise os dados de vendas e envie um resumo para o Telegram...",
				Description: "Mensagem ou comando que o agente irá processar.",
			},
			{
				DisplayName: "Max Iterations",
				Name:        "maxIterations",
				Type:        "number",
				Default:     10,
				Description: "Número máximo de passos de raciocínio e chamadas a ferramentas por execução.",
			},
			{
				DisplayName: "Return Intermediate Steps",
				Name:        "returnIntermediateSteps",
				Type:        "boolean",
				Default:     true,
				Description: "Se ativado, inclui o histórico detalhado de ferramentas chamadas na saída do nó.",
			},
			{
				DisplayName: "Timeout (Segundos)",
				Name:        "timeout",
				Type:        "number",
				Default:     300,
				Description: "Tempo limite em segundos para todo o ciclo de raciocínio do AI Agent (padrão: 300s / 5min).",
			},
			{
				DisplayName: "Variable Name",
				Name:        "variableName",
				Type:        "string",
				Default:     "aiAgent",
				Placeholder: "e.g. aiAgent",
				Description: "Referencie a resposta deste nó em nós subsequentes: {{aiAgent.output}}",
			},
		},
	}
}

func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getBool(data map[string]any, key string, def bool) bool {
	if v, ok := data[key].(bool); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
