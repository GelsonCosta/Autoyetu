package model

import "time"

type Connection struct {
	ID         string    `json:"id"`
	WorkflowID string    `json:"workflow_id"`
	FromNodeID string    `json:"from_node_id"`
	FromNode   *Node     `json:"from_node,omitempty"`
	ToNodeID   string    `json:"to_node_id"`
	ToNode     *Node     `json:"to_node,omitempty"`
	FromOutput string    `json:"from_output"`
	ToInput    string    `json:"to_input"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
