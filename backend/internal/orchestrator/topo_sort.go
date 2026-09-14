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

// ResolveDeprecatedNodeType maps a node type that no longer exists to the one that replaced it.
//
// AI_TOOL_AGENT used to be a distinct "AI Agent Tool" node that delegated to an isolated child
// workflow. Multi-agent is inline now — the specialist is a plain AI_AGENT wired into the
// supervisor's tool socket — so workflows saved before that change keep running instead of dying on
// an unknown node type.
func ResolveDeprecatedNodeType(nodeType string) string {
    if strings.EqualFold(nodeType, "AI_TOOL_AGENT") {
        return "AI_AGENT"
    }
    return nodeType
}

type ConnectionData struct {
    FromNodeID string `json:"from_node_id"`
    FromPort   string `json:"from_port"`   // e.g. "main", "true", "false", "case_0"
    ToNodeID   string `json:"to_node_id"`
    ToPort     string `json:"to_port"`     // e.g. "main"
}

// isTriggerNode retorna true se o tipo do node é um trigger.
func isTriggerNode(nodeType string) bool {
	u := strings.ToUpper(nodeType)
	if strings.Contains(u, "TRIGGER") ||
		strings.Contains(u, "_ON_") ||
		strings.HasPrefix(u, "ON_") ||
		strings.HasSuffix(u, "_WEBHOOK") ||
		strings.HasSuffix(u, "_POLLING") {
		return true
	}
	switch u {
	case "MANUAL_TRIGGER", "GOOGLE_FORM_TRIGGER", "STRIPE_TRIGGER",
		"SCHEDULE_TRIGGER", "WEBHOOK_TRIGGER", "EMAIL_TRIGGER",
		"POLLING_TRIGGER", "CRON_TRIGGER":
		return true
	}
	return false
}

// isSubConnection returns true if the connection is a semantic sub-node port (e.g., ai_languageModel, ai_tool, ai_memory, ai_embedding, ai_vectorStore, ai_document)
func isSubConnection(conn ConnectionData) bool {
    pTo := strings.ToLower(conn.ToPort)
    pFrom := strings.ToLower(conn.FromPort)
    return strings.HasPrefix(pTo, "ai_") || strings.HasPrefix(pFrom, "ai_") ||
        pTo == "model" || pTo == "tools" || pTo == "tool" || pTo == "memory" ||
        pTo == "embedding" || pTo == "vectorstore" || pTo == "document" || pTo == "outputparser" ||
        pFrom == "model" || pFrom == "tools" || pFrom == "tool" || pFrom == "memory" ||
        pFrom == "embedding" || pFrom == "vectorstore" || pFrom == "document" || pFrom == "outputparser"
}

// filterReachableNodes mantém apenas os nodes alcançáveis a partir de nodes trigger
// e preserva sub-nodes de IA (modelos, ferramentas, memórias) conectados a nós ativos.
func filterReachableNodes(nodes []NodeData, connections []ConnectionData) []NodeData {
    if len(nodes) == 0 {
        return nodes
    }
    if len(connections) == 0 {
        return nodes
    }

    adjacency := make(map[string][]string)
    reverseAdj := make(map[string][]string)
    nodeSet := make(map[string]bool)

    for _, node := range nodes {
        if node.Type == "STICKY_NOTE" || node.Type == "NOTE" {
            continue
        }
        nodeSet[node.ID] = true
    }

    for _, conn := range connections {
        if nodeSet[conn.FromNodeID] && nodeSet[conn.ToNodeID] {
            adjacency[conn.FromNodeID] = append(adjacency[conn.FromNodeID], conn.ToNodeID)
            reverseAdj[conn.ToNodeID] = append(reverseAdj[conn.ToNodeID], conn.FromNodeID)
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

        // Forward neighbors
        for _, neighbor := range adjacency[current] {
            if !visited[neighbor] {
                queue = append(queue, neighbor)
            }
        }

        // Sub-nodes connected into current node (models, tools, memories)
        for _, subNode := range reverseAdj[current] {
            if !visited[subNode] {
                queue = append(queue, subNode)
            }
        }
    }

    var filtered []NodeData
    for _, node := range nodes {
        if node.Type == "STICKY_NOTE" || node.Type == "NOTE" {
            continue
        }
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
                if nodeTypes[conn.ToNodeID] != "LOOP" && nodeTypes[conn.ToNodeID] != "LOOP_OVER_ITEMS" {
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