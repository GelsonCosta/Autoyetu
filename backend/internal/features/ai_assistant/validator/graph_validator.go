package validator

import (
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/features/ai_assistant/domain"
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
		if !exists && node.Type == "" {
			node.Type = "CUSTOM_NODE"
		}

		if node.Name == "" {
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

		// Check required properties and populate warnings
		for _, prop := range desc.Properties {
			if prop.Required && prop.Name != "variableName" && prop.Name != "aiDescription" {
				val, exists := node.Data[prop.Name]
				if !exists || val == nil || val == "" {
					graph.Warnings = append(graph.Warnings, fmt.Sprintf("Nó '%s' (%s): campo obrigatório '%s' precisa ser configurado.", node.Name, desc.DisplayName, prop.DisplayName))
				}
			}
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

func healNodeType(t string) string {
	upper := strings.ToUpper(t)
	switch upper {
	case "GEMINI", "GOOGLE_GEMINI", "GEMINI_MODEL", "GEMINI_CHAT":
		return "GEMINI_CHAT_MODEL"
	case "OPENAI", "OPENAI_MODEL", "GPT4", "GPT-4":
		return "OPENAI_CHAT_MODEL"
	case "DEEPSEEK", "DEEPSEEK_CHAT":
		return "DEEPSEEK_CHAT_MODEL"
	case "MEMORY", "BUFFER_MEMORY", "WINDOW_MEMORY":
		return "AI_MEMORY_WINDOW_BUFFER"
	case "SUBAGENT", "SUB_AGENT", "AGENT_TOOL":
		return "AI_TOOL_AGENT"
	case "IF", "CONDITION", "BRANCH", "IF_CONDITION":
		return "IF"
	case "WEBHOOK", "WEBHOOK_TRIGGER":
		return "WEBHOOK_TRIGGER"
	case "SCHEDULE", "CRON", "CRON_TRIGGER", "SCHEDULE_TRIGGER":
		return "SCHEDULE_TRIGGER"
	case "MANUAL", "MANUAL_TRIGGER":
		return "MANUAL_TRIGGER"
	case "CALLED_BY_AGENT", "SUBWORKFLOW_TRIGGER":
		return "CALLED_BY_AGENT_TRIGGER"
	case "GOOGLE_SHEETS", "SHEETS", "GOOGLE_SHEETS_APPEND", "SHEETS_APPEND", "GOOGLE_SHEETS_ROW":
		return "GOOGLE_SHEETS_APPEND_ROW"
	case "SLACK", "SLACK_MESSAGE", "SLACK_SEND":
		return "SLACK_SEND_MESSAGE"
	case "HTTP", "REST_API", "API_REQUEST":
		return "HTTP_REQUEST"
	case "INITIAL":
		return "INITIAL"
	}
	return t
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
		if sourceType == "AI_TOOL_AGENT" || strings.HasPrefix(sourceType, "AI_TOOL_") || h == "tool" || h == "tools" {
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
