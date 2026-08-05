package orchestrator

import (
	"errors"
	"strings"
)

var ErrCycleDetected = errors.New("ciclo detectado no workflow")

type NodeData struct {
    ID   string         `json:"id"`
    Type string         `json:"type"`
    Data map[string]any `json:"data"`
}

type ConnectionData struct {
    FromNodeID string `json:"from_node_id"`
    FromPort   string `json:"from_port"`   // e.g. "main", "true", "false", "case_0"
    ToNodeID   string `json:"to_node_id"`
    ToPort     string `json:"to_port"`     // e.g. "main"
}

// isTriggerNode retorna true se o tipo do node é um trigger.
func isTriggerNode(nodeType string) bool {
    if strings.HasSuffix(nodeType, "_TRIGGER") || strings.Contains(nodeType, "TRIGGER") {
        return true
    }
    switch nodeType {
    case "MANUAL_TRIGGER", "GOOGLE_FORM_TRIGGER", "STRIPE_TRIGGER",
        "SCHEDULE_TRIGGER", "WEBHOOK_TRIGGER", "EMAIL_TRIGGER",
        "POLLING_TRIGGER", "CRON_TRIGGER":
        return true
    }
    return false
}

// filterReachableNodes mantém apenas os nodes alcançáveis a partir de nodes trigger.
// Dois nodes conectados entre si mas desconectados de qualquer trigger
// são tratados como órfãos e ignorados.
func filterReachableNodes(nodes []NodeData, connections []ConnectionData) []NodeData {
    if len(nodes) == 0 || len(connections) == 0 {
        return nodes
    }

    adjacency := make(map[string][]string)
    inDegree := make(map[string]int)
    nodeSet := make(map[string]bool)

    for _, node := range nodes {
        nodeSet[node.ID] = true
        inDegree[node.ID] = 0
    }

    for _, conn := range connections {
        if nodeSet[conn.FromNodeID] && nodeSet[conn.ToNodeID] {
            adjacency[conn.FromNodeID] = append(adjacency[conn.FromNodeID], conn.ToNodeID)
            inDegree[conn.ToNodeID]++
        }
    }

    // BFS a partir apenas de nodes trigger
    visited := make(map[string]bool)
    var queue []string
    for _, node := range nodes {
        if isTriggerNode(node.Type) {
            queue = append(queue, node.ID)
        }
    }

    for len(queue) > 0 {
        current := queue[0]
        queue = queue[1:]
        if visited[current] {
            continue
        }
        visited[current] = true
        for _, neighbor := range adjacency[current] {
            if !visited[neighbor] {
                queue = append(queue, neighbor)
            }
        }
    }

    var filtered []NodeData
    for _, node := range nodes {
        if visited[node.ID] {
            filtered = append(filtered, node)
        }
    }
    return filtered
}

// TopologicalSort ordena nodes baseado nas connections.
// Nodes órfãos (sem conexões) são ignorados silenciosamente.
// Ciclos envolvendo nodes de LOOP são permitidos (back-edges para LOOP são ignorados na validação).
func TopologicalSort(nodes []NodeData, connections []ConnectionData) ([]NodeData, error) {
    if len(nodes) == 0 {
        return nil, nil
    }

    nodes = filterReachableNodes(nodes, connections)
    if len(nodes) == 0 {
        return nil, nil
    }

    adjacency := make(map[string][]string)
    inDegree := make(map[string]int)
    nodeTypes := make(map[string]string)

    for _, node := range nodes {
        adjacency[node.ID] = []string{}
        inDegree[node.ID] = 0
        nodeTypes[node.ID] = node.Type
    }

    for _, conn := range connections {
        if _, ok := adjacency[conn.FromNodeID]; ok {
            if _, ok2 := adjacency[conn.ToNodeID]; ok2 {
                // Ignora arestas que apontam de volta para um node de LOOP.
                // Isto permite ciclos controlados (loops) passarem na validação
                // topológica, enquanto ainda deteta ciclos acidentais.
                if nodeTypes[conn.ToNodeID] != "LOOP" {
                    adjacency[conn.FromNodeID] = append(adjacency[conn.FromNodeID], conn.ToNodeID)
                    inDegree[conn.ToNodeID]++
                }
            }
        }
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