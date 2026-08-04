package node_definition

// === NÍVEL 0 ===
// RootCategory define a divisão principal na sidebar.
type RootCategory struct {
	ID          string `json:"id"`          // ex: "triggers", "action", "core"
	DisplayName string `json:"displayName"` // ex: "Triggers", "Actions"
	Icon        string `json:"icon"`        // ex: "zap", "box"
	Order       int    `json:"order"`       // Ordem de exibição na sidebar
}

// === NÍVEL 1 ===
type Integration struct {
	ID             string `json:"id"`
	RootCategoryID string `json:"rootCategoryId"` // NOVO: Atrela a Integration a um Nível 0
	DisplayName    string `json:"displayName"`
	Description    string `json:"description"`
	Icon           string `json:"icon"`
	Color          string `json:"color"`
	Order          int    `json:"order"`
	IsComingSoon   bool   `json:"isComingSoon"`
}

// === NÍVEL 2 ===
type ActionGroup struct {
	ID            string `json:"id"`
	IntegrationID string `json:"integrationId"`
	DisplayName   string `json:"displayName"`
	Icon          string `json:"icon"`
	Order         int    `json:"order"`
}

// === ÁRVORE COMPLETA ===
type HierarchyTree struct {
	RootCategories []RootCategoryWithIntegrations `json:"rootCategories"`
}

type RootCategoryWithIntegrations struct {
	RootCategory
	Integrations []IntegrationWithGroups `json:"integrations"`
}

type IntegrationWithGroups struct {
	Integration
	Groups []GroupWithNodes `json:"groups"`
}

type GroupWithNodes struct {
	ActionGroup
	Nodes []NodeDescriptor `json:"nodes"`
}
