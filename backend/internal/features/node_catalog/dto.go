package node_catalog

import "github.com/gelsoncosta/autoyetu/internal/node_definition"

type IntegrationWithRoot struct {
	node_definition.Integration
	RootCategoryID string `json:"rootCategoryId"`
}

type VariableNode struct {
	Path     string         `json:"path"`
	Type     string         `json:"type"`
	Children []VariableNode `json:"children,omitempty"`
}

type FunctionDef struct {
	Name        string `json:"name"`
	Signature   string `json:"signature"`
	Description string `json:"description"`
}
