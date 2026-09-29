package validator

import (
	"fmt"
	"strconv"
	"strings"

	json "github.com/goccy/go-json"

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

		healSwitchNode(&node)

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
		edge.SourceHandle = healSwitchBranch(sourceNode, edge.SourceHandle)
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

	validEdges = healLoopBackEdges(graph, validEdges)
	validEdges = healMultiInputTargetEdges(graph.Nodes, validEdges)

	graph.Edges = validEdges
	return nil
}

// healLoopBackEdges closes the loops the model left open.
//
// A loop is a cycle by definition: the body runs, and control comes back to the node that drives
// it. That return edge is not a choice the model makes — it is what makes the node a loop at all —
// and it was the one edge it never wrote. A LOOP with its body wired but nothing coming back runs
// once, stops, and looks finished on the canvas.
//
// This is the same move the zero-edge satellite healing above makes: when an edge is required by the
// shape of the graph rather than chosen by its author, the healer adds it.
//
// The edge is closed from every node the body ends at, not just one. A body that branches — an IF
// inside the loop — has more than one way to finish, and a path that does not return escapes the
// loop instead of iterating.
func healLoopBackEdges(graph *domain.GeneratedWorkflowGraph, edges []domain.GeneratedEdge) []domain.GeneratedEdge {
	if graph == nil {
		return edges
	}

	byID := make(map[string]*domain.GeneratedNode, len(graph.Nodes))
	for i := range graph.Nodes {
		byID[graph.Nodes[i].ID] = &graph.Nodes[i]
	}

	for i := range graph.Nodes {
		loopNode := &graph.Nodes[i]
		if !isLoopNode(loopNode.Type) {
			continue
		}

		// The body is whatever the `loop` port points at. Without it there is nothing to close, and
		// inventing a body would be guessing rather than healing.
		bodyEntry := ""
		for _, edge := range edges {
			if edge.Source == loopNode.ID && strings.EqualFold(edge.SourceHandle, "loop") {
				bodyEntry = edge.Target
				break
			}
		}
		if bodyEntry == "" {
			continue
		}

		for _, terminal := range loopBodyTerminals(byID, edges, loopNode.ID, bodyEntry) {
			edges = append(edges, domain.GeneratedEdge{
				ID:           uuid.New().String(),
				Source:       terminal,
				Target:       loopNode.ID,
				SourceHandle: "main",
				TargetHandle: "main",
			})
		}
	}

	return edges
}

// loopBodyTerminals finds where the body ends: the nodes reachable from its entry that have nowhere
// further to go. A node that already returns to the loop counts as finished, so a loop the model
// wired correctly is left exactly as it was.
func loopBodyTerminals(
	byID map[string]*domain.GeneratedNode,
	edges []domain.GeneratedEdge,
	loopID string,
	entry string,
) []string {
	// Only edges that stay inside the loop are followed. The `done` branch and anything past it are
	// what happens after the loop, not part of the body.
	next := make(map[string][]string)
	returns := make(map[string]bool)
	for _, edge := range edges {
		if edge.Source == loopID && !strings.EqualFold(edge.SourceHandle, "loop") {
			continue
		}
		if edge.Target == loopID {
			returns[edge.Source] = true
			continue
		}
		next[edge.Source] = append(next[edge.Source], edge.Target)
	}

	visited := map[string]bool{entry: true}
	queue := []string{entry}
	order := []string{entry}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, target := range next[current] {
			if visited[target] {
				continue
			}
			// Do not traverse into or past MERGE nodes: a MERGE consolidates parallel branches
			// or post-loop flows and is never an internal body step returning to the loop.
			if node, ok := byID[target]; ok && strings.EqualFold(node.Type, "MERGE") {
				continue
			}
			visited[target] = true
			queue = append(queue, target)
			order = append(order, target)
		}
	}

	terminals := make([]string, 0, 1)
	for _, nodeID := range order {
		if returns[nodeID] {
			// This path already comes back; the loop is closed on this side.
			continue
		}
		if node, ok := byID[nodeID]; ok && strings.EqualFold(node.Type, "MERGE") {
			continue
		}
		inside := false
		for _, target := range next[nodeID] {
			if visited[target] {
				inside = true
				break
			}
		}
		if !inside {
			terminals = append(terminals, nodeID)
		}
	}

	return terminals
}

func isLoopNode(nodeType string) bool {
	switch strings.ToUpper(strings.TrimSpace(nodeType)) {
	case "LOOP", "LOOP_OVER_ITEMS":
		return true
	}
	return false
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

	// FILTER tinha duas portas, "kept" e "discarded", e o handle é texto livre no schema — não um
	// enum — então o modelo pode continuar a escrevê-las. O nó passou a ter uma porta só, com os
	// dois conjuntos no mesmo contexto, e qualquer resquício desse vocabulário tem de ser
	// reancorado em "main" em vez de ficar gravado numa porta que o canvas já não desenha.
	// "error" fica de fora: é uma porta real do motor e não pode ser absorvida.
	if sourceType == "FILTER" {
		switch h {
		case "kept", "discarded", "true", "false":
			return "main"
		}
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

	if targetType == "MERGE" && (handle == "" || handle == "main" || handle == "input" || handle == "in") {
		return "input_0"
	}

	if handle == "" || handle == "input" || handle == "in" {
		return "main"
	}
	return handle
}

// healMultiInputTargetEdges ensures nodes with multiple main inputs (such as MERGE) have their
// incoming edges properly distributed across their ports ("input_0", "input_1", ...) without collision.
func healMultiInputTargetEdges(nodes []domain.GeneratedNode, edges []domain.GeneratedEdge) []domain.GeneratedEdge {
	if len(edges) == 0 || len(nodes) == 0 {
		return edges
	}

	nodeMap := make(map[string]*domain.GeneratedNode, len(nodes))
	for i := range nodes {
		nodeMap[nodes[i].ID] = &nodes[i]
	}

	targetAssignedPorts := make(map[string]map[string]bool)

	for i := range edges {
		edge := &edges[i]
		targetNode := nodeMap[edge.Target]
		if targetNode == nil {
			continue
		}

		desc, hasDesc := node_definition.GetGlobalDescriptor(targetNode.Type)
		if !hasDesc || len(desc.Inputs) == 0 {
			continue
		}

		// Filter main flow inputs (exclude satellite ports)
		mainInputs := make([]string, 0, len(desc.Inputs))
		for _, p := range desc.Inputs {
			if !isSatelliteTargetHandle(p.Name) && !strings.HasPrefix(p.Type, "ai_") {
				mainInputs = append(mainInputs, p.Name)
			}
		}

		if len(mainInputs) <= 1 {
			continue
		}

		// Target node has multiple main inputs (e.g. MERGE: ["input_0", "input_1"])
		if targetAssignedPorts[targetNode.ID] == nil {
			targetAssignedPorts[targetNode.ID] = make(map[string]bool)
		}
		assigned := targetAssignedPorts[targetNode.ID]

		current := strings.TrimSpace(edge.TargetHandle)
		isDeclared := false
		for _, port := range mainInputs {
			if strings.EqualFold(current, port) {
				isDeclared = true
				current = port
				break
			}
		}

		// If current port is not one of the declared inputs (e.g. "main"), or is already taken by another edge:
		if !isDeclared || assigned[current] {
			allocated := ""
			for _, port := range mainInputs {
				if !assigned[port] {
					allocated = port
					break
				}
			}
			if allocated == "" {
				allocated = fmt.Sprintf("input_%d", len(assigned))
			}
			edge.TargetHandle = allocated
			assigned[allocated] = true
		} else {
			edge.TargetHandle = current
			assigned[current] = true
		}
	}

	return edges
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

// healSwitchBranch resolves a SWITCH edge's branch to the case it means.
//
// A SWITCH's branches are named after the cases the node itself declares, so the correct handle is
// not knowable when the plan schema is built — and it is built once, per workspace, with no node in
// hand. A model that cannot see the list writes whatever it has: the same branch on every edge, or
// the positional `case_0` it was told about in an earlier version of the prompt. Either way the node
// routes everything down one path and nothing complains, which is what "always leaves by the same
// port" was.
//
// The cases are in the node's own params, so the branch is resolved against them here rather than
// asked for in prose: a name that matches a case becomes that case's name, a positional handle
// becomes the case at that index, and anything else falls to "default" — which is where a branch
// that matches no case belongs.
func healSwitchBranch(node *domain.GeneratedNode, handle string) string {
	if node == nil || !strings.EqualFold(strings.TrimSpace(node.Type), "SWITCH") {
		return handle
	}

	names := switchCaseNames(node)
	if len(names) == 0 {
		// Nothing to map onto; leave the branch as written.
		return handle
	}

	branch := strings.TrimSpace(handle)
	lowered := strings.ToLower(branch)

	if lowered == "" || lowered == "default" {
		return "default"
	}

	for _, name := range names {
		if strings.EqualFold(name, branch) {
			return name
		}
	}

	if index, err := strconv.Atoi(strings.TrimPrefix(lowered, "case_")); err == nil &&
		strings.HasPrefix(lowered, "case_") && index >= 0 && index < len(names) {
		return names[index]
	}

	return "default"
}

// switchCaseNames reads the case names a SWITCH declares, in order.
//
// The value arrives as a decoded array or as a JSON string depending on how the node was built.
// It resolves the primary identifier for each case index (checking "name", "value", and "output"),
// preserving the exact 1-to-1 positional correspondence so that "case_N" resolves to the Nth case.
func switchCaseNames(node *domain.GeneratedNode) []string {
	if node == nil || node.Data == nil {
		return nil
	}

	var cases []any
	if raw, ok := node.Data["cases"]; ok && raw != nil {
		switch c := raw.(type) {
		case []any:
			cases = c
		case string:
			_ = json.Unmarshal([]byte(c), &cases)
		}
	}

	// If cases is empty or default, check rules
	if len(cases) == 0 || (len(cases) == 1 && isDefaultCase(cases[0])) {
		if rawRules, ok := node.Data["rules"]; ok && rawRules != nil {
			var rules []any
			switch r := rawRules.(type) {
			case []any:
				rules = r
			case string:
				_ = json.Unmarshal([]byte(r), &rules)
			}
			for _, r := range rules {
				if rMap, ok := r.(map[string]any); ok {
					out, _ := rMap["output"].(string)
					if out == "" {
						out, _ = rMap["value"].(string)
					}
					out = strings.TrimSpace(out)
					if out != "" && !strings.EqualFold(out, "default") {
						cases = append(cases, map[string]any{"name": out, "value": out})
					}
				}
			}
		}
	}

	names := make([]string, 0, len(cases))
	for index, entry := range cases {
		parsed, ok := entry.(map[string]any)
		if !ok {
			names = append(names, fmt.Sprintf("case_%d", index))
			continue
		}

		name, _ := parsed["name"].(string)
		name = strings.TrimSpace(name)
		if name == "" {
			val, _ := parsed["value"].(string)
			name = strings.TrimSpace(val)
		}
		if name == "" {
			out, _ := parsed["output"].(string)
			name = strings.TrimSpace(out)
		}
		if name == "" {
			name = fmt.Sprintf("case_%d", index)
		}
		names = append(names, name)
	}

	return names
}

func isDefaultCase(c any) bool {
	if cMap, ok := c.(map[string]any); ok {
		val, _ := cMap["value"].(string)
		return val == "option1" && len(cMap) == 1
	}
	return false
}

// healSwitchNode normalizes SWITCH node properties:
// - Migrates any LLM-hallucinated 'rules' into the runtime-supported 'cases' array.
// - Ensures each case entry has both 'name' and 'value' so both display label and socket match.
func healSwitchNode(node *domain.GeneratedNode) {
	if node == nil || !strings.EqualFold(strings.TrimSpace(node.Type), "SWITCH") || node.Data == nil {
		return
	}

	// 1. If LLM generated rules instead of cases, migrate them into cases so SwitchExecutor can execute them
	if rulesRaw, hasRules := node.Data["rules"]; hasRules && rulesRaw != nil {
		var rules []any
		switch r := rulesRaw.(type) {
		case []any:
			rules = r
		case string:
			_ = json.Unmarshal([]byte(r), &rules)
		}

		casesRaw, hasCases := node.Data["cases"]
		isDefaultOrEmpty := !hasCases || casesRaw == nil
		if !isDefaultOrEmpty {
			if cList, ok := casesRaw.([]any); ok && len(cList) == 1 {
				if isDefaultCase(cList[0]) {
					isDefaultOrEmpty = true
				}
			}
		}

		if isDefaultOrEmpty && len(rules) > 0 {
			var migrated []any
			for _, item := range rules {
				rMap, ok := item.(map[string]any)
				if !ok {
					continue
				}
				out, _ := rMap["output"].(string)
				if out == "" {
					out, _ = rMap["value"].(string)
				}
				out = strings.TrimSpace(out)
				if out != "" && !strings.EqualFold(out, "default") {
					migrated = append(migrated, map[string]any{
						"name":  out,
						"value": out,
					})
				}
			}
			if len(migrated) > 0 {
				node.Data["cases"] = migrated
			}
		}
	}

	// 2. Ensure each case has both "name" and "value"
	if raw, ok := node.Data["cases"]; ok && raw != nil {
		var cases []any
		switch c := raw.(type) {
		case []any:
			cases = c
		case string:
			_ = json.Unmarshal([]byte(c), &cases)
		}

		modified := false
		for i, entry := range cases {
			cMap, ok := entry.(map[string]any)
			if !ok {
				continue
			}
			val, _ := cMap["value"].(string)
			name, _ := cMap["name"].(string)
			if name == "" && val != "" {
				cMap["name"] = val
				modified = true
			}
			if val == "" && name != "" {
				cMap["value"] = name
				modified = true
			}
			cases[i] = cMap
		}
		if modified {
			node.Data["cases"] = cases
		}
	}
}
