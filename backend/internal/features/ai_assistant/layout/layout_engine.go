package layout

import (
	"sort"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
)

// LayoutEngine implements domain.ILayoutEngine
type LayoutEngine struct{}

// NewLayoutEngine creates a new layout engine instance
func NewLayoutEngine() *LayoutEngine {
	return &LayoutEngine{}
}

// ApplyLayout assigns harmonious (X, Y) positions preserving DAG flow and sub-node fan-outs.
// Workflows naturally flow horizontally (Left to Right) with balanced branch spacing.
func (le *LayoutEngine) ApplyLayout(
	nodes []domain.GeneratedNode,
	edges []domain.GeneratedEdge,
) ([]domain.GeneratedNode, error) {
	if len(nodes) == 0 {
		return nodes, nil
	}

	const (
		startX            = 100.0
		baseY             = 260.0
		horizontalSpacing = 190.0
		verticalSpacing   = 100.0
	)

	// 1. Identify which nodes are sub-nodes connected to an AI Agent's bottom sockets
	agentSubNodeMap := make(map[string]string) // subNodeID -> agentNodeID
	for _, e := range edges {
		h := strings.ToLower(e.TargetHandle)
		if h == "model" || h == "memory" || h == "tools" || h == "tool" || h == "vectorstore" || h == "embedding" {
			agentSubNodeMap[e.Source] = e.Target
		}
	}

	// 2. Separate main flow nodes from satellite sub-nodes
	mainNodes := make([]*domain.GeneratedNode, 0, len(nodes))
	nodeIndex := make(map[string]*domain.GeneratedNode, len(nodes))
	for i := range nodes {
		n := &nodes[i]
		nodeIndex[n.ID] = n
		if _, isSub := agentSubNodeMap[n.ID]; !isSub {
			mainNodes = append(mainNodes, n)
		}
	}

	if len(mainNodes) == 0 {
		return nodes, nil
	}

	// 3. Build adjacency list for main flow nodes
	adj := make(map[string][]domain.GeneratedEdge)
	inDegree := make(map[string]int)
	for _, n := range mainNodes {
		inDegree[n.ID] = 0
	}

	for _, e := range edges {
		if _, isSubSource := agentSubNodeMap[e.Source]; isSubSource {
			continue
		}
		if _, isSubTarget := agentSubNodeMap[e.Target]; isSubTarget {
			continue
		}
		if _, srcOk := nodeIndex[e.Source]; srcOk {
			if _, tgtOk := nodeIndex[e.Target]; tgtOk {
				adj[e.Source] = append(adj[e.Source], e)
				inDegree[e.Target]++
			}
		}
	}

	// 4. Compute topological layer (rank/column) for each main node
	layers := make(map[string]int)
	visited := make(map[string]bool)

	// Find root nodes: explicit triggers or inDegree == 0
	roots := make([]string, 0)
	for _, n := range mainNodes {
		if strings.Contains(strings.ToUpper(n.Type), "TRIGGER") || inDegree[n.ID] == 0 {
			roots = append(roots, n.ID)
		}
	}

	// Fallback to first main node if cycle or no root found
	if len(roots) == 0 && len(mainNodes) > 0 {
		roots = append(roots, mainNodes[0].ID)
	}

	// BFS topological rank assignment
	type queueItem struct {
		id    string
		layer int
	}
	queue := make([]queueItem, 0, len(mainNodes))
	for _, rID := range roots {
		queue = append(queue, queueItem{id: rID, layer: 0})
		layers[rID] = 0
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if visited[curr.id] {
			continue
		}
		visited[curr.id] = true

		for _, e := range adj[curr.id] {
			nextL := curr.layer + 1
			if currentL, exists := layers[e.Target]; !exists || nextL > currentL {
				layers[e.Target] = nextL
			}
			queue = append(queue, queueItem{id: e.Target, layer: layers[e.Target]})
		}
	}

	// Any unvisited / disconnected main nodes: place horizontally in subsequent columns
	maxLayer := 0
	for _, l := range layers {
		if l > maxLayer {
			maxLayer = l
		}
	}

	for _, n := range mainNodes {
		if !visited[n.ID] {
			maxLayer++
			layers[n.ID] = maxLayer
			visited[n.ID] = true
		}
	}

	// 5. Group main nodes by layer to calculate balanced horizontal and vertical positions
	layerGroups := make(map[int][]*domain.GeneratedNode)
	for _, n := range mainNodes {
		l := layers[n.ID]
		layerGroups[l] = append(layerGroups[l], n)
	}

	// Sort layer keys
	sortedLayers := make([]int, 0, len(layerGroups))
	for l := range layerGroups {
		sortedLayers = append(sortedLayers, l)
	}
	sort.Ints(sortedLayers)

	// Position main nodes
	for _, l := range sortedLayers {
		nodesInLayer := layerGroups[l]
		x := startX + float64(l)*horizontalSpacing
		count := len(nodesInLayer)

		if count == 1 {
			nodesInLayer[0].Position = domain.Position{X: x, Y: baseY}
		} else {
			// Symmetrically center nodes around baseY
			for idx, n := range nodesInLayer {
				offsetY := (float64(idx) - float64(count-1)/2.0) * verticalSpacing
				n.Position = domain.Position{X: x, Y: baseY + offsetY}
			}
		}
	}

	// 6. Position satellite sub-nodes directly under their respective AI Agent
	agentSubNodeGroups := make(map[string][]string)
	for subID, agentID := range agentSubNodeMap {
		agentSubNodeGroups[agentID] = append(agentSubNodeGroups[agentID], subID)
	}

	// An inline specialist is a satellite of the agent it serves and has satellites of its own, so
	// the groups are resolved from the agents that already hold a main-flow position outwards.
	// Placing them in map order reads a specialist's position before the supervisor's group has
	// assigned it, which drops the specialist's model and memory at the origin — far to the left of
	// the agent they belong to.
	depths := make(map[string]int, len(agentSubNodeMap))
	for subID := range agentSubNodeMap {
		satelliteDepth(subID, agentSubNodeMap, depths)
	}

	agents := make([]string, 0, len(agentSubNodeGroups))
	for agentID := range agentSubNodeGroups {
		agents = append(agents, agentID)
	}
	sort.Slice(agents, func(i, j int) bool {
		return depths[agents[i]] < depths[agents[j]]
	})

	for _, agentID := range agents {
		agentNode, exists := nodeIndex[agentID]
		if !exists {
			continue
		}
		placeSubNodes(agentNode, agentSubNodeGroups[agentID], nodeIndex)
	}

	return nodes, nil
}

// placeSubNodes lays a group of sub-nodes out under the agent they attach to, centred on it.
func placeSubNodes(agentNode *domain.GeneratedNode, subIDs []string, nodeIndex map[string]*domain.GeneratedNode) {
	count := len(subIDs)
	startOffsetX := -float64(count-1) * 50.0

	for i, subID := range subIDs {
		if subNode, ok := nodeIndex[subID]; ok {
			subNode.Position = domain.Position{
				X: agentNode.Position.X + startOffsetX + float64(i*100),
				Y: agentNode.Position.Y + 130,
			}
		}
	}
}

// satelliteDepth reports how far a node hangs from the main flow: 0 for a main-flow node, 1 for a
// sub-node of one, 2 for a sub-node of a sub-node (an inline specialist's own model), and so on.
func satelliteDepth(id string, subNodeAgent map[string]string, memo map[string]int) int {
	if depth, ok := memo[id]; ok {
		return depth
	}

	agentID, isSubNode := subNodeAgent[id]
	if !isSubNode {
		return 0
	}

	// A malformed graph could loop an agent back into itself; memoising the current node first
	// keeps the walk finite.
	memo[id] = 0
	depth := satelliteDepth(agentID, subNodeAgent, memo) + 1
	memo[id] = depth
	return depth
}
