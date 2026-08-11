package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

var CollectNodeDescriptor = NodeDescriptor{
	Type:           "COLLECT",
	DisplayName:    "Collect / Accumulate",
	Description:    "Accumulates values from incoming items across multiple runs (e.g., inside a Loop). Outputs an array of all collected items.",
	Icon:           "plus-circle",
	Category:       "flow",
	RootCategoryID: "data_transformation",
	IntegrationID:  "data_transform_combine",
	GroupID:        "combine_actions",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Placeholder: "e.g. Collect Order Items",
			Description: "Custom name for this node",
		},
		{
			DisplayName: "Variable Name (Output)",
			Name:        "variableName",
			Type:        "string",
			Default:     "collected",
			Description: "Name to store the final array in the context (e.g. use {{collected}} in next nodes).",
		},
		{
			DisplayName: "Field to Collect (Optional)",
			Name:        "fieldToCollect",
			Type:        "string",
			Placeholder: "e.g. id or httpResponse.data",
			Description: "JSONPath to extract a specific field from the incoming item. If empty, collects the entire item.",
		},
	},
}

func RegisterCollectNode(reg *NodeRegistry) {
	reg.Register(CollectNodeDescriptor, executors.CollectExecutor)
}
