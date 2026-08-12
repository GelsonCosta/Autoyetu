package node_definition

import "github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"

var CodeNodeDescriptor = NodeDescriptor{
	Type:           "CODE",
	DisplayName:    "Code",
	Description:    "Run custom JavaScript code to transform data or implement custom logic. Sandboxed and resource-limited.",
	Icon:           "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/javascript/default.svg",
	Category:       "flow",
	RootCategoryID: "core",
	IntegrationID:  "core_flow",
	GroupID:        "core_logic",
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}, {Name: "error", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Node Name",
			Name:        "name",
			Type:        "string",
			Placeholder: "e.g. Transform Data",
			Description: "Custom name for this code node",
		},
		{
			DisplayName: "Variable Name",
			Name:        "variableName",
			Type:        "string",
			Default:     "items", // Padrão para manter compatibilidade
			Description: "The name to store the result in the workflow context (e.g. use {{processedUsers[0]}} in next nodes).",
		},
		{
			DisplayName: "Execution Mode",
			Name:        "mode",
			Type:        "options",
			Default:     "once",
			Required:    true,
			Options: []OptionValue{
				{Name: "Run Once for All Items", Value: "once"},
				{Name: "Run Once for Each Item", Value: "item"},
			},
			Description: "In 'Once' mode, $input.all() returns all items. In 'Each Item' mode, the code runs N times with $input.first() being the current item.",
		},

		{
			DisplayName: "JavaScript Code",
			Name:        "code",
			Type:        "javascript", // Frontend renders as Monaco code editor
			Required:    true,
			Placeholder: `// Available: $input, $context, $workflow, $execution, console
// Use 'return' to output items
const items = $input.all();
return items.map(item => ({
  ...item,
  processed: true,
  timestamp: new Date().toISOString()
}));`,
			Description: "Your JavaScript code. Must `return` an array of objects (or a single object).",
		},
		{
			DisplayName: "Timeout (ms)",
			Name:        "timeoutMs",
			Type:        "number",
			Default:     float64(10000),
			Group:       "setting",
			Description: "Maximum execution time. Hard cap: 60 seconds.",
		},
		{
			DisplayName: "Memory Limit (MB)",
			Name:        "memoryLimitMB",
			Type:        "number",
			Default:     float64(128),
			Group:       "setting",
			Description: "Maximum memory usage. Hard cap: 256 MB.",
		},
		{
			DisplayName: "Cleaned Output",
			Name:        "cleanedOutput",
			Type:        "boolean",
			Default:     true,
			Group:       "setting",
			Description: "Simplify output visualization by stripping system metadata. Turn off for debugging.",
		},
	},
}

// RegisterCodeNode deve ser chamado em RegisterBuiltinNodes
func RegisterCodeNode(reg *NodeRegistry) {
	reg.Register(CodeNodeDescriptor, executors.CodeExecutor)
}
