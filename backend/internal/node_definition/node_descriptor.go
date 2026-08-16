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

	// NOVO CAMPO PARA RECURSOS DINÂMICOS
	LoadOptions *LoadOptions `json:"loadOptions,omitempty"`
}

// LoadOptions diz ao frontend como e onde buscar as opções dinâmicas
type LoadOptions struct {
	ResourceType string            `json:"resourceType"`          // ex: "gmail_labels", "gmail_drafts"
	DependsOn    map[string]string `json:"dependsOn,omitempty"` // ex: {"credentialId": "credentialId"}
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

// AIDescriptionProperty defines the standardized property for AI Agent tool context/instruction.
var AIDescriptionProperty = NodeProperty{
	DisplayName: "Instruções para o Agente de IA (Tool Context)",
	Name:        "aiDescription",
	Type:        "string",
	TypeOptions: map[string]any{"rows": 3},
	Placeholder: "Ex: Use esta ferramenta para enviar a notificação após o pedido ser pago...",
	Description: "Instruções específicas para o Agente de IA entender quando e como acionar este nó. O Agente tem acesso tanto à capacidade técnica padrão do nó quanto a estas instruções.",
	Group:       "setting",
}

// AIToolMetadata representa os metadados semânticos completos da Tool para o Agente de IA.
type AIToolMetadata struct {
	Type            string `json:"type"`
	DisplayName     string `json:"displayName"`
	BaseDescription string `json:"baseDescription"`       // Descrição técnica padrão do nó
	UserContext     string `json:"userContext,omitempty"` // Instruções e contexto específicos do usuário
	FullPrompt      string `json:"fullPrompt"`            // Prompt completo formatado para LLMs / AI Agents
}

// GetAIToolMetadata constrói os metadados enriquecidos para consumo direto por AI Agents.
func (d NodeDescriptor) GetAIToolMetadata(data map[string]any) AIToolMetadata {
	userCtx := ""
	if data != nil {
		if customDesc, ok := data["aiDescription"].(string); ok {
			userCtx = customDesc
		}
	}

	fullPrompt := d.Description
	if userCtx != "" {
		if d.Description != "" {
			fullPrompt = "Capacidade Padrão: " + d.Description + "\nInstruções do Workflow: " + userCtx
		} else {
			fullPrompt = userCtx
		}
	}

	return AIToolMetadata{
		Type:            d.Type,
		DisplayName:     d.DisplayName,
		BaseDescription: d.Description,
		UserContext:     userCtx,
		FullPrompt:      fullPrompt,
	}
}

// GetEffectiveToolDescription retorna o texto de prompt completo consolidando a descrição padrão e o contexto do usuário.
func (d NodeDescriptor) GetEffectiveToolDescription(data map[string]any) string {
	return d.GetAIToolMetadata(data).FullPrompt
}


