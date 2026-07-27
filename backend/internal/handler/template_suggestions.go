package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"gorm.io/gorm"
)

type TemplateSuggestionsHandler struct {
	db  *gorm.DB
	reg *node_definition.NodeRegistry
}

func NewTemplateSuggestionsHandler(db *gorm.DB, reg *node_definition.NodeRegistry) *TemplateSuggestionsHandler {
	return &TemplateSuggestionsHandler{db: db, reg: reg}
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

// GetSuggestions returns variables and functions available for intellisense
func (h *TemplateSuggestionsHandler) GetSuggestions(c *gin.Context) {
	workflowID := c.Query("workflowId")
	nodeID := c.Query("nodeId")

	variables := []VariableNode{
		{
			Path: "self",
			Type: "object",
			Children: []VariableNode{
				{Path: "self.name", Type: "string"},
			},
		},
		{
			Path: "webhookData",
			Type: "object",
			Children: []VariableNode{
				{Path: "webhookData.body", Type: "object"},
				{Path: "webhookData.headers", Type: "object"},
				{Path: "webhookData.method", Type: "string"},
				{Path: "webhookData.path", Type: "string"},
			},
		},
	}

	if workflowID != "" && nodeID != "" {
		// Load workflow connections
		var workflow model.Workflow
		if err := h.db.Preload("Nodes").Preload("Connections").First(&workflow, "id = ?", workflowID).Error; err == nil {
			var nodes []orchestrator.NodeData
			for _, n := range workflow.Nodes {
				nodes = append(nodes, orchestrator.NodeData{ID: n.ID, Type: n.Type, Data: n.Data})
			}
			var conns []orchestrator.ConnectionData
			for _, c := range workflow.Connections {
				conns = append(conns, orchestrator.ConnectionData{
					FromNodeID: c.FromNodeID,
					ToNodeID:   c.ToNodeID,
				})
			}

			// Do a BFS backwards from nodeId to find predecessors
			predecessors := getPredecessors(nodeID, conns)
			
			for _, predID := range predecessors {
				var predNode *model.Node
				for _, n := range workflow.Nodes {
					if n.ID == predID {
						predNode = &n
						break
					}
				}
				if predNode != nil {
					// Check if it's an action node with a variableName
					if predNode.Type == "HTTP_REQUEST" {
						varName := "httpRequest"
						if val, exists := predNode.Data["variableName"]; exists && val != "" {
							if strVal, ok := val.(string); ok && strVal != "" {
								varName = strVal
							}
						}
						
						variables = append(variables, VariableNode{
							Path: varName,
							Type: "object",
							Children: []VariableNode{
								{Path: varName + ".httpResponse", Type: "object", Children: []VariableNode{
									{Path: varName + ".httpResponse.data", Type: "any"},
									{Path: varName + ".httpResponse.status", Type: "number"},
									{Path: varName + ".httpResponse.headers", Type: "object"},
								}},
							},
						})
					}
				}
			}
		}
	}

	functions := []FunctionDef{
		{Name: "json", Signature: "json .value", Description: "Serializes to JSON string"},
		{Name: "toJSON", Signature: "toJSON .value", Description: "Serializes to JSON string"},
		{Name: "fromJSON", Signature: "fromJSON .str", Description: "Parses JSON string to object"},
		{Name: "default", Signature: "default fallback .value", Description: "Returns fallback if value is empty"},
		{Name: "upper", Signature: "upper .str", Description: "Converts to uppercase"},
		{Name: "lower", Signature: "lower .str", Description: "Converts to lowercase"},
		{Name: "join", Signature: "join \", \" .array", Description: "Joins array into string"},
		{Name: "contains", Signature: "contains .str \"substr\"", Description: "Checks if string contains substring"},
		{Name: "add", Signature: "add a b", Description: "Adds two numbers"},
		{Name: "sub", Signature: "sub a b", Description: "Subtracts two numbers"},
		{Name: "mul", Signature: "mul a b", Description: "Multiplies two numbers"},
		{Name: "div", Signature: "div a b", Description: "Divides two numbers"},
		{Name: "ternary", Signature: "ternary condition valTrue valFalse", Description: "Ternary operator"},
		{Name: "date", Signature: "date \"2006-01-02\"", Description: "Returns current formatted date"},
		{Name: "uuid", Signature: "uuid", Description: "Generates a new UUID"},
		{Name: "base64Encode", Signature: "base64Encode .str", Description: "Encodes string to Base64"},
		{Name: "base64Decode", Signature: "base64Decode .str", Description: "Decodes Base64 to string"},
		{Name: "urlEncode", Signature: "urlEncode .str", Description: "URL encodes a string"},
	}

	c.JSON(http.StatusOK, gin.H{
		"variables": variables,
		"functions": functions,
	})
}

// getPredecessors returns all upstream node IDs from the target node
func getPredecessors(targetNodeID string, conns []orchestrator.ConnectionData) []string {
	visited := make(map[string]bool)
	var queue []string
	
	// Find immediate predecessors
	for _, c := range conns {
		if c.ToNodeID == targetNodeID {
			queue = append(queue, c.FromNodeID)
		}
	}
	
	var result []string
	
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		
		if !visited[curr] {
			visited[curr] = true
			result = append(result, curr)
			
			for _, c := range conns {
				if c.ToNodeID == curr {
					queue = append(queue, c.FromNodeID)
				}
			}
		}
	}
	
	return result
}
