package validator

import (
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/plan"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/google/uuid"
)

// GraphValidator implements domain.IGraphValidator
type GraphValidator struct{}

// NewGraphValidator creates a new validator instance
func NewGraphValidator() *GraphValidator {
	return &GraphValidator{}
}

// ValidateAndHeal validates node types, socket compatibility, heals edge directionality, and repairs LLM hallucinations
func (gv *GraphValidator) ValidateAndHeal(graph *domain.GeneratedWorkflowGraph, workspaceID string) error {
	if graph == nil {
		return fmt.Errorf("grafo vazio ou inválido")
	}

	idMap := make(map[string]string)
	usedVarNames := make(map[string]bool)
	filteredNodes := make([]domain.GeneratedNode, 0, len(graph.Nodes))

	// 1. Validate and normalize nodes (filter INITIAL, assign real UUIDs)
	for i := range graph.Nodes {
		node := graph.Nodes[i]
		healedType := healNodeType(node.Type)
		if healedType == "INITIAL" || healedType == "" {
			continue
		}
		node.Type = healedType

		oldID := node.ID
		if oldID == "" || !isValidUUID(oldID) {
			newID := uuid.New().String()
			node.ID = newID
			if oldID != "" {
				idMap[oldID] = newID
			}
		} else {
			idMap[oldID] = oldID
		}

		desc, exists := node_definition.GetGlobalDescriptor(node.Type)
		if !exists {
			// Unknown types are reported by Validate() with actionable suggestions. The node is
			// kept so the user can see what the model intended instead of losing it silently.
			desc = node_definition.NodeDescriptor{}
		}

		if node.Name == "" && desc.DisplayName != "" {
			node.Name = desc.DisplayName
		}

		if node.Data == nil {
			node.Data = make(map[string]any)
		}
		if _, ok := node.Data["status"]; !ok {
			node.Data["status"] = "initial"
		}
		if _, ok := node.Data["label"]; !ok {
			node.Data["label"] = node.Name
		}

		// Ensure strictly unique and valid variableName per node
		rawVar, _ := node.Data["variableName"].(string)
		cleanVar := sanitizeVarName(rawVar)
		if cleanVar == "" || reservedVariables[cleanVar] || strings.HasPrefix(cleanVar, "__") {
			cleanVar = fmt.Sprintf("%s%d", sanitizeVar(node.Type), len(filteredNodes)+1)
		}
		uniqueVar := cleanVar
		counter := 1
		for usedVarNames[uniqueVar] || reservedVariables[uniqueVar] {
			counter++
			uniqueVar = fmt.Sprintf("%s%d", cleanVar, counter)
		}
		usedVarNames[uniqueVar] = true
		node.Data["variableName"] = uniqueVar

		// Apply node definition defaults if not set
		for k, v := range desc.Defaults {
			if _, exists := node.Data[k]; !exists {
				node.Data[k] = v
			}
		}

		// Deterministically fill declared per-property defaults for values the model left empty.
		// This removes a whole class of avoidable LLM repair round-trips.
		for _, prop := range desc.Properties {
			if prop.Default == nil {
				continue
			}
			if val, ok := node.Data[prop.Name]; ok && val != nil && val != "" {
				continue
			}
			node.Data[prop.Name] = prop.Default
		}

		filteredNodes = append(filteredNodes, node)
	}
	graph.Nodes = filteredNodes

	// 2. Build quick lookup for nodes
	nodeMap := make(map[string]*domain.GeneratedNode)
	var firstAgentNode *domain.GeneratedNode

	for i := range graph.Nodes {
		n := &graph.Nodes[i]
		nodeMap[n.ID] = n
		if n.Type == "AI_AGENT" && firstAgentNode == nil {
			firstAgentNode = n
		}
	}

	// 3. Validate, re-map and heal edges
	validEdges := make([]domain.GeneratedEdge, 0, len(graph.Edges))
	connectedSatellites := make(map[string]bool) // subNodeID -> connected

	for _, edge := range graph.Edges {
		if !isValidUUID(edge.ID) {
			edge.ID = uuid.New().String()
		}

		// Re-map IDs if they were converted from LLM string labels (e.g. node_1 -> uuid)
		if mappedSrc, ok := idMap[edge.Source]; ok {
			edge.Source = mappedSrc
		}
		if mappedTgt, ok := idMap[edge.Target]; ok {
			edge.Target = mappedTgt
		}

		sourceNode, sourceOk := nodeMap[edge.Source]
		targetNode, targetOk := nodeMap[edge.Target]

		// Discard edges pointing to non-existent nodes
		if !sourceOk || !targetOk {
			continue
		}

		// Prevent self-connections
		if edge.Source == edge.Target {
			continue
		}

		// CRITICAL HEALING: Edge Polarity Inversion for Sub-nodes
		// In ReactFlow, sub-nodes (models, memory, tools) MUST be the SOURCE (top handle, type="source")
		// and the central AI Agent MUST be the TARGET (bottom handles, type="target").
		// If LLM connected Agent -> SubNode, flip it!
		if (sourceNode.Type == "AI_AGENT" || sourceNode.Type == "AI_TOOL_AGENT") && isSatelliteSubNode(targetNode.Type) {
			// Invert direction
			edge.Source, edge.Target = edge.Target, edge.Source
			sourceNode, targetNode = targetNode, sourceNode
		}

		// Heal handles according to source/target types
		edge.SourceHandle = healSourceHandle(sourceNode.Type, edge.SourceHandle)
		edge.TargetHandle = healTargetHandle(targetNode.Type, edge.TargetHandle, sourceNode.Type)

		// Make the two ends of a satellite edge agree. Multi-agent is inline, so an edge can have an
		// AI_AGENT at both ends and the node types alone cannot say which socket it uses: whichever
		// end already names a sub-node port decides the other.
		if isAgentNode(targetNode.Type) || isSatelliteSubNode(targetNode.Type) {
			if isSatelliteSourceHandle(edge.SourceHandle) && !isSatelliteTargetHandle(edge.TargetHandle) {
				edge.TargetHandle = plan.SatelliteTargetHandle(edge.SourceHandle)
			}
		}
		if isAgentNode(sourceNode.Type) || isSatelliteSubNode(sourceNode.Type) {
			if isSatelliteTargetHandle(edge.TargetHandle) && !isSatelliteSourceHandle(edge.SourceHandle) {
				edge.SourceHandle = satelliteSourceHandle(edge.TargetHandle)
			}
		}

		if isSatelliteSubNode(sourceNode.Type) {
			connectedSatellites[sourceNode.ID] = true
		}

		validEdges = append(validEdges, edge)
	}

	// 4. Zero-Edge Autonomous Satellite Healing
	// If an AI Agent exists and there are satellite nodes without connections, automatically connect them
	if firstAgentNode != nil {
		for i := range graph.Nodes {
			subNode := &graph.Nodes[i]
			if isSatelliteSubNode(subNode.Type) && !connectedSatellites[subNode.ID] {
				srcHandle := healSourceHandle(subNode.Type, "")
				tgtHandle := healTargetHandle(firstAgentNode.Type, "", subNode.Type)

				validEdges = append(validEdges, domain.GeneratedEdge{
					ID:           uuid.New().String(),
					Source:       subNode.ID,
					Target:       firstAgentNode.ID,
					SourceHandle: srcHandle,
					TargetHandle: tgtHandle,
				})
				connectedSatellites[subNode.ID] = true
			}
		}
	}

	graph.Edges = validEdges
	return nil
}

// EnsureTrigger guarantees that the generated workflow has a starting trigger node connected to the entry step
func (gv *GraphValidator) EnsureTrigger(graph *domain.GeneratedWorkflowGraph) {
	if graph == nil || len(graph.Nodes) == 0 {
		return
	}

	hasTrigger := false
	for _, n := range graph.Nodes {
		if strings.Contains(strings.ToUpper(n.Type), "TRIGGER") {
			hasTrigger = true
			break
		}
	}

	if hasTrigger {
		return
	}

	triggerID := uuid.New().String()
	triggerNode := domain.GeneratedNode{
		ID:   triggerID,
		Type: "MANUAL_TRIGGER",
		Name: "Disparo Manual",
		Data: map[string]any{
			"label":        "Disparo Manual",
			"variableName": "manualTrigger1",
			"status":       "initial",
		},
		Position: domain.Position{X: 100, Y: 220},
	}

	// Find the entry node to connect to (AI_AGENT first, or first non-satellite node)
	var targetEntryNodeID string
	for _, n := range graph.Nodes {
		if n.Type == "AI_AGENT" {
			targetEntryNodeID = n.ID
			break
		}
	}
	if targetEntryNodeID == "" {
		for _, n := range graph.Nodes {
			if !isSatelliteSubNode(n.Type) {
				targetEntryNodeID = n.ID
				break
			}
		}
	}

	// Prepend Trigger to nodes list
	graph.Nodes = append([]domain.GeneratedNode{triggerNode}, graph.Nodes...)

	if targetEntryNodeID != "" {
		graph.Edges = append(graph.Edges, domain.GeneratedEdge{
			ID:           uuid.New().String(),
			Source:       triggerID,
			Target:       targetEntryNodeID,
			SourceHandle: "main",
			TargetHandle: "main",
		})
	}
}

func isValidUUID(u string) bool {
	if u == "" {
		return false
	}
	_, err := uuid.Parse(u)
	return err == nil
}

// isAgentNode reports whether a node is an AI agent, with or without the retired "tool" variant.
func isAgentNode(nodeType string) bool {
	return nodeType == "AI_AGENT" || nodeType == "AI_TOOL_AGENT"
}

func isSatelliteSubNode(nodeType string) bool {
	upper := strings.ToUpper(nodeType)
	return strings.HasSuffix(upper, "_CHAT_MODEL") ||
		strings.HasPrefix(upper, "AI_MODEL_") ||
		strings.HasPrefix(upper, "AI_MEMORY_") ||
		strings.HasPrefix(upper, "AI_TOOL_") ||
		strings.HasPrefix(upper, "AI_VECTOR_STORE_") ||
		strings.HasPrefix(upper, "AI_EMBEDDINGS_") ||
		strings.HasPrefix(upper, "AI_DOCUMENT_LOADER_")
}

// isSatelliteEdge reports whether an edge plugs a sub-node into an agent socket instead of carrying
// the main flow.
//
// The socket decides it, not the node type: multi-agent is inline, so a specialist is an AI_AGENT
// exactly like the supervisor, and only the fact that it arrives through a "tool"/"model"/"memory"
// socket tells the two apart. Treating such an edge as main flow would invent cycles that do not
// exist at runtime.
func isSatelliteEdge(edge domain.GeneratedEdge) bool {
	return isSatelliteSubNode(edge.Source) ||
		isSatelliteSubNode(edge.Target) ||
		isSatelliteTargetHandle(edge.TargetHandle)
}

func isSatelliteTargetHandle(handle string) bool {
	switch strings.ToLower(strings.TrimSpace(handle)) {
	case "model", "memory", "tool", "tools", "vectorstore", "embedding", "document":
		return true
	default:
		return false
	}
}

// isSatelliteSourceHandle reports whether a source handle already leaves a sub-node port.
func isSatelliteSourceHandle(handle string) bool {
	return isSatelliteTargetHandle(handle) || strings.EqualFold(strings.TrimSpace(handle), "vectorstore")
}

// satelliteSourceHandle maps an agent socket onto the port the sub-node leaves from.
func satelliteSourceHandle(targetHandle string) string {
	switch strings.ToLower(strings.TrimSpace(targetHandle)) {
	case "tools":
		return "tool"
	case "model":
		return "model"
	case "memory":
		return "memory"
	case "vectorstore":
		return "vectorStore"
	case "embedding":
		return "embedding"
	case "document":
		return "document"
	default:
		return "main"
	}
}

func healNodeType(t string) string {
	trimmed := strings.TrimSpace(t)
	if trimmed == "" {
		return ""
	}

	if strings.EqualFold(trimmed, "INITIAL") {
		return "INITIAL"
	}

	// Resolve against the live registry: exact match, alias table, normalization, conservative
	// containment. Unknown identifiers fall through unchanged and are reported by Validate().
	if canonical, ok := node_definition.ResolveNodeType(trimmed, ""); ok {
		return canonical
	}

	// Registry-free fallback: still map well-known aliases so behaviour is stable when the
	// registry is not initialised (unit tests, workers bootstrapping).
	if target, ok := node_definition.NodeTypeAliases[node_definition.NormalizeTypeKey(trimmed)]; ok {
		return target
	}

	return trimmed
}

func healSourceHandle(sourceType string, handle string) string {
	h := strings.ToLower(handle)

	// IF Condition (in Autoyetu the type is strictly "IF")
	if sourceType == "IF" || sourceType == "IF_CONDITION" {
		if h == "yes" || h == "true_case" || h == "success" || h == "true" {
			return "true"
		}
		if h == "no" || h == "false_case" || h == "fail" || h == "false" {
			return "false"
		}
		return "true" // default branch
	}

	// AI Sub-nodes
	if strings.HasSuffix(sourceType, "_CHAT_MODEL") || strings.HasPrefix(sourceType, "AI_MODEL_") {
		return "model"
	}
	if strings.HasPrefix(sourceType, "AI_MEMORY_") {
		return "memory"
	}
	if sourceType == "AI_TOOL_AGENT" || strings.HasPrefix(sourceType, "AI_TOOL_") {
		return "tool"
	}
	if strings.HasPrefix(sourceType, "AI_VECTOR_STORE_") {
		return "vectorStore"
	}
	if strings.HasPrefix(sourceType, "AI_EMBEDDINGS_") {
		return "embedding"
	}

	if handle == "" || handle == "output" || handle == "out" {
		return "main"
	}
	return handle
}

func healTargetHandle(targetType string, handle string, sourceType string) string {
	h := strings.ToLower(handle)

	// AI Agent receiving sub-nodes
	if targetType == "AI_AGENT" || targetType == "AI_TOOL_AGENT" {
		if strings.HasSuffix(sourceType, "_CHAT_MODEL") || strings.HasPrefix(sourceType, "AI_MODEL_") || h == "model" {
			return "model"
		}
		if strings.HasPrefix(sourceType, "AI_MEMORY_") || h == "memory" {
			return "memory"
		}
		// A specialist is an AI_AGENT connected through the "tool" branch: multi-agent is inline,
		// so an agent may legitimately arrive at this socket.
		if sourceType == "AI_TOOL_AGENT" || strings.HasPrefix(sourceType, "AI_TOOL_") ||
			h == "tool" || h == "tools" {
			return "tools"
		}
		if strings.HasPrefix(sourceType, "AI_VECTOR_STORE_") || h == "vectorstore" {
			return "vectorStore"
		}
	}

	if handle == "" || handle == "input" || handle == "in" {
		return "main"
	}
	return handle
}

func sanitizeVar(t string) string {
	t = strings.ToLower(t)
	t = strings.ReplaceAll(t, "_", "")
	if len(t) > 12 {
		t = t[:12]
	}
	return t
}

func sanitizeVarName(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimLeft(v, "_")
	var sb strings.Builder
	for _, r := range v {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			sb.WriteRune(r)
		}
	}
	res := sb.String()
	if len(res) > 20 {
		res = res[:20]
	}
	return res
}

var reservedVariables = map[string]bool{
	"self": true, "items": true, "webhook": true, "index": true, "item": true,
	"merged": true, "ifResult": true, "switchValue": true, "matchedCase": true,
	"approved": true, "logs": true, "count": true, "response": true, "model": true,
	"prompt": true, "rawResponse": true, "timestamp": true, "execution_type": true,
	"httpResponse": true, "polling_empty": true, "aggregatedList": true, "value": true,
	"sum": true, "min": true, "max": true, "average": true, "formattedDate": true,
	"iso": true, "unix": true, "passed": true, "error": true, "errorMessage": true,
	"runIndex": true, "executionID": true, "resumeApproved": true, "childExecutionID": true,
}
