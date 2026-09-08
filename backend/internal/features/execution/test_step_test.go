package execution

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestParsePinnedData(t *testing.T) {
	// Test map input
	rawMap := map[string]any{"user": "alice", "id": 123}
	parsed, ok := orchestrator.ParsePinnedData(rawMap)
	if !ok || parsed["user"] != "alice" {
		t.Errorf("expected parsed map with user=alice, got %v", parsed)
	}

	// Test json string input
	jsonStr := `{"total": 450, "currency": "AOA"}`
	parsedStr, ok := orchestrator.ParsePinnedData(jsonStr)
	if !ok || parsedStr["total"] != float64(450) {
		t.Errorf("expected parsed json string with total=450, got %v", parsedStr)
	}

	// Test empty or null input
	_, ok = orchestrator.ParsePinnedData("")
	if ok {
		t.Errorf("expected false for empty string")
	}

	_, ok = orchestrator.ParsePinnedData(nil)
	if ok {
		t.Errorf("expected false for nil")
	}
}

func TestResolveSingleNodeInput(t *testing.T) {
	nodeID := "node-2"
	parentID := "node-1"

	nodes := []model.Node{
		{
			ID:   parentID,
			Type: "WEBHOOK",
			Data: map[string]any{
				"pinnedData": map[string]any{
					"orderId": "ORD-999",
					"amount":  5000,
				},
			},
		},
		{
			ID:   nodeID,
			Type: "CODE",
			Data: map[string]any{
				"code": "return $json.amount * 2;",
			},
		},
	}

	connections := []model.Connection{
		{
			FromNodeID: parentID,
			ToNodeID:   nodeID,
		},
	}

	// Verify parent discovery
	var incomingNodeIDs []string
	for _, conn := range connections {
		if conn.ToNodeID == nodeID {
			incomingNodeIDs = append(incomingNodeIDs, conn.FromNodeID)
		}
	}

	if len(incomingNodeIDs) != 1 || incomingNodeIDs[0] != parentID {
		t.Fatalf("expected incoming node %s, got %v", parentID, incomingNodeIDs)
	}

	// Verify pinned data resolution
	resolvedInput := make(map[string]any)
	for _, pID := range incomingNodeIDs {
		for _, n := range nodes {
			if n.ID == pID {
				if pinned, ok := n.Data["pinnedData"]; ok && pinned != nil {
					if parsed, ok := orchestrator.ParsePinnedData(pinned); ok {
						for k, v := range parsed {
							resolvedInput[k] = v
						}
					}
				}
				break
			}
		}
	}

	if resolvedInput["orderId"] != "ORD-999" {
		t.Errorf("expected orderId ORD-999, got %v", resolvedInput["orderId"])
	}
}
