package orchestrator

import "errors"

var ErrCycleDetected = errors.New("ciclo detectado no workflow")

type NodeData struct {
	ID   string         `json:"id"`
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}

type ConnectionData struct {
	FromNodeID string `json:"from_node_id"`
	ToNodeID   string `json:"to_node_id"`
}

// TopologicalSort ordena nodes baseado nas connections
// Retorna a ordem correta de execução
func TopologicalSort(nodes []NodeData, connections []ConnectionData) ([]NodeData, error) {
	if len(nodes) == 0 {
		return nil, nil
	}

	adjacency := make(map[string][]string)
	inDegree := make(map[string]int)

	for _, node := range nodes {
		adjacency[node.ID] = []string{}
		inDegree[node.ID] = 0
	}

	for _, conn := range connections {
		adjacency[conn.FromNodeID] = append(adjacency[conn.FromNodeID], conn.ToNodeID)
		inDegree[conn.ToNodeID]++
	}

	var queue []string
	for _, node := range nodes {
		if inDegree[node.ID] == 0 {
			queue = append(queue, node.ID)
		}
	}

	nodeMap := make(map[string]NodeData)
	for _, node := range nodes {
		nodeMap[node.ID] = node
	}

	var sorted []NodeData
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		sorted = append(sorted, nodeMap[current])

		for _, neighbor := range adjacency[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	if len(sorted) != len(nodes) {
		return nil, ErrCycleDetected
	}

	return sorted, nil
}
