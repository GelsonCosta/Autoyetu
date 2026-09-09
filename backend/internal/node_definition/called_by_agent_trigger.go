package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

var CalledByAgentTriggerDescriptor = NodeDescriptor{
	Type:           "CALLED_BY_AGENT_TRIGGER",
	DisplayName:    "Ao ser chamado por Agente / Workflow",
	Description:    "Inicia este workflow quando invocado autonomamente como ferramenta por outro AI Agent ou por uma chamada de sub-workflow.",
	Icon:           "bot",
	Category:       "trigger",
	RootCategoryID: "triggers",
	IntegrationID:  "called_by_agent_trigger",
	GroupID:        "called_by_agent_trigger",
	Version:        1,
	IsTrigger:      true,
	TriggerType:    "agent",
	Inputs:         []PortDef{},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Default:     "Ao ser chamado por Agente",
			Description: "Nome descritivo para o gatilho deste sub-agente.",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "input",
			Description: "Nome para referenciar a instrução/query enviada pelo agente supervisor: {{input.query}} ou {{input.caller}}.",
		},
	},
}

func RegisterCalledByAgentTrigger(reg *NodeRegistry) {
	reg.Register(CalledByAgentTriggerDescriptor, executors.CalledByAgentTrigger)
}
