package model

import "time"

type NodeType string

const (
	NodeTypeInitial NodeType = "INITIAL"
)

type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Node struct {
	ID                string       `json:"id"`
	WorkflowID        string       `json:"workflow_id"`
	Name              string       `json:"name"`
	Type              NodeType     `json:"type"`
	Position          Position     `json:"position"`
	Data              map[string]any `json:"data"`
	OutputConnections []Connection `json:"output_connections,omitempty"`
	InputConnections  []Connection `json:"input_connections,omitempty"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
}
