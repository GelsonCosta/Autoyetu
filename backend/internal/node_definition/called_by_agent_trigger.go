package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

// CalledByAgentTriggerDescriptor starts a sub-workflow invoked by an AI Agent (or by another
// workflow's "Call Workflow" node). Display names are kept in English for consistency with the rest
// of the catalog; the copilot's own narrative stays in Portuguese.
var CalledByAgentTriggerDescriptor = NodeDescriptor{
	Type:           "CALLED_BY_AGENT_TRIGGER",
	DisplayName:    "Called by Agent",
	Description:    "Starts this workflow when another AI Agent invokes it as a tool, or when another workflow calls it as a sub-workflow.",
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
			Default:     "Called by Agent",
			Description: "Descriptive name for this sub-agent trigger.",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "input",
			Description: "Key used to reference the instruction sent by the supervisor agent: {{input.query}} or {{input.caller}}.",
		},
	},
}

func RegisterCalledByAgentTrigger(reg *NodeRegistry) {
	reg.Register(CalledByAgentTriggerDescriptor, executors.CalledByAgentTrigger)
}
