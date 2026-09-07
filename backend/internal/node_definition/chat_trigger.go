package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

var ChatTriggerDescriptor = NodeDescriptor{
	Type:           "CHAT_TRIGGER",
	DisplayName:    "Chat Trigger",
	Description:    "Inicia o workflow quando uma mensagem de chat é enviada via interface nativa, widget ou API de chat com suporte a streaming em tempo real.",
	Icon:           "message-square",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "chat_trigger",
	GroupID:        "chat_trigger",
	Version:        1,
	IsTrigger:      true,
	TriggerType:    "chat",
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Chat Trigger",
			Description: "Nome personalizado para o gatilho de chat.",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "chat",
			Description: "Nome para referenciar a mensagem no contexto: {{chat.message}} ou {{chat.sessionId}}.",
		},
		{
			DisplayName: "Stream Response",
			Name:        "streaming",
			Type:        "boolean",
			Default:     true,
			Description: "Transmite as respostas da IA token por token (Server-Sent Events) em tempo real.",
		},
		{
			DisplayName: "Mensagem Inicial (Boas-vindas)",
			Name:        "welcomeMessage",
			Type:        "string",
			Default:     "Olá! Como posso ajudar você hoje?",
			Placeholder: "e.g. Olá! Sou o assistente virtual da empresa...",
			Description: "Mensagem apresentada ao utilizador quando o chat é aberto pela primeira vez.",
		},
	},
}

func RegisterChatTrigger(reg *NodeRegistry) {
	reg.Register(ChatTriggerDescriptor, executors.ChatTrigger)
}
