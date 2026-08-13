package node_definition

// NodeDescriptor defines a node type declaratively — its UI, inputs, outputs, and configurable properties.
// This is the single source of truth for both backend validation and frontend rendering.
type NodeDescriptor struct {
	Type        string `json:"type"`        // e.g. "HTTP_REQUEST"
	DisplayName string `json:"displayName"` // e.g. "HTTP Request"
	Description string `json:"description"` // Human-readable description
	Icon        string `json:"icon"`        // Lucide icon name or path to SVG
	Category    string `json:"category"`    // "trigger" | "action" | "transform"
	Version     int    `json:"version"`     // Node version for migrations

	RootCategoryID string   `json:"rootCategoryId,omitempty"` // NÍVEL 0: ex: "action"
	IntegrationID  string   `json:"integrationId,omitempty"`  // NÍVEL 1: ex: "google_gemini"
	GroupID        string   `json:"groupId,omitempty"`        // NÍVEL 2: ex: "text_actions"
	Tags           []string `json:"tags,omitempty"`           // Para busca: ["ai","gemini","text"]

	// Campos auxiliares para UI
	Author           string          `json:"author,omitempty"`
	DocumentationURL string          `json:"documentationUrl,omitempty"`
	Beta             bool            `json:"beta,omitempty"`
	Inputs           []PortDef       `json:"inputs"`                // Input connection ports
	Outputs          []PortDef       `json:"outputs"`               // Output connection ports
	Credentials      []CredentialRef `json:"credentials,omitempty"` // Accepted credential types
	Properties       []NodeProperty  `json:"properties"`            // Configurable fields
	Defaults         map[string]any  `json:"defaults,omitempty"`    // Default data values
	ComingSoon       bool            `json:"comingSoon,omitempty"`  // Nodes shown but not yet functional
	IsCustom         bool            `json:"isCustom,omitempty"`    // True for user-created custom nodes
	WorkspaceID      string          `json:"workspaceId,omitempty"` // Workspace ID for custom node isolation

	// NOVOS CAMPOS PARA TRIGGERS DINÂMICOS
	IsTrigger   bool   `json:"isTrigger,omitempty"`
	TriggerType string `json:"triggerType,omitempty"`
}

// PortDef defines a connection port on a node.
type PortDef struct {
	Name string `json:"name"` // e.g. "main"
	Type string `json:"type"` // e.g. "main"
}

// CredentialRef references a credential type the node can use.
type CredentialRef struct {
	Name     string `json:"name"`     // e.g. "httpAuth"
	Required bool   `json:"required"` // Whether credential is mandatory
}

// NodeProperty defines a single configurable field in the node's settings panel.
type NodeProperty struct {
	DisplayName    string         `json:"displayName"`              // Label in UI
	Name           string         `json:"name"`                     // Key in data map
	Type           string         `json:"type"`                     // "string"|"number"|"boolean"|"options"|"json"|"keyValuePairs"|"collection"
	Default        any            `json:"default,omitempty"`        // Default value
	Required       bool           `json:"required,omitempty"`       // Required field
	Description    string         `json:"description,omitempty"`    // Help text
	Placeholder    string         `json:"placeholder,omitempty"`    // Input placeholder
	Options        []OptionValue  `json:"options,omitempty"`        // For type="options"
	TypeOptions    map[string]any `json:"typeOptions,omitempty"`    // For field-specific options (e.g. rows for textarea)
	DisplayOptions *DisplayRule   `json:"displayOptions,omitempty"` // Conditional visibility
	Properties     []NodeProperty `json:"properties,omitempty"`     // For type="collection" (nested)
	Group          string         `json:"group,omitempty"`          // "parameter" (default when empty) | "setting" — controls which tab renders this field
}

// OptionValue represents a selectable option.
type OptionValue struct {
	Name        string `json:"name"`                  // Display label
	Value       any    `json:"value"`                 // Actual value stored
	Description string `json:"description,omitempty"` // Optional hint
}

// DisplayRule defines when a property should be shown or hidden based on other property values.
type DisplayRule struct {
	Show map[string][]any `json:"show,omitempty"` // Show when: {"method": ["POST","PUT","PATCH"]}
	Hide map[string][]any `json:"hide,omitempty"` // Hide when
}
