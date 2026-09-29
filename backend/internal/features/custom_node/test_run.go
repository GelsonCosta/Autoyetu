package custom_node

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"
	"gorm.io/gorm"
)

// TestNodeInput is a node definition as the editor currently holds it — possibly never saved, and
// certainly not published. Testing it is the whole point: a custom node only becomes a usable node
// type once published, so before this existed the only way to find out whether the code worked was
// to publish a version, wire the node into a workflow and read the execution logs.
type TestNodeInput struct {
	Type            model.CustomNodeType `json:"type"`
	ExecutionConfig json.RawMessage      `json:"executionConfig"`
	Descriptor      map[string]any       `json:"descriptor"`
	// Params are the values the node's form would have produced, keyed by property name.
	Params       map[string]any `json:"params"`
	CredentialID string         `json:"credentialId"`
	// Input is the item (or array of items) the node would have received from the previous node.
	Input     any   `json:"input"`
	TimeoutMs int64 `json:"timeoutMs"`
}

// NodeRunResult is what running a definition produced. The error travels as a value rather than as
// a Go error: a node that fails is an outcome to read, not a broken call.
type NodeRunResult struct {
	Output       any            `json:"output"`
	RawOutput    map[string]any `json:"rawOutput"`
	Logs         []string       `json:"logs"`
	DurationMs   int64          `json:"durationMs"`
	VariableName string         `json:"variableName"`
	Error        string         `json:"error,omitempty"`
}

// RunNodeDefinition runs a node definition outside any workflow.
//
// It goes through the same BuildExecutor the engine uses, so what is tested is what will run. It
// writes nothing: there is no node in a workflow to hang a log record from, and a test that left
// traces would make "just try it" more expensive than it should be.
func RunNodeDefinition(
	ctx context.Context,
	db *gorm.DB,
	workspaceID string,
	userID uint,
	input TestNodeInput,
) NodeRunResult {
	data := make(map[string]any, len(input.Params)+2)
	for k, v := range input.Params {
		data[k] = v
	}
	if input.CredentialID != "" {
		data["credentialId"] = input.CredentialID
	}
	if input.TimeoutMs > 0 {
		data["timeoutMs"] = input.TimeoutMs
	}

	// A runaway script must not hold the caller open. The sandbox has its own limit; this is the
	// backstop for the whole call, including the credential lookup and the HTTP bridge.
	ctx, cancel := context.WithTimeout(ctx, 65*time.Second)
	defer cancel()

	startedAt := time.Now()
	output, execErr := BuildExecutor(input.Type, input.ExecutionConfig)(ctx, orchestrator.ExecutorParams{
		NodeID:      "test-node",
		NodeType:    string(input.Type),
		Data:        data,
		InputItems:  []map[string]any{{"items": normaliseItems(input.Input)}},
		UserID:      userID,
		WorkspaceID: workspaceID,
		Context:     orchestrator.WorkflowContext{},
		DB:          db,
		Meta:        orchestrator.ExecutionMeta{Mode: "single"},
	})
	durationMs := time.Since(startedAt).Milliseconds()

	logs := []string{}
	if raw, ok := output["logs"].([]string); ok {
		logs = raw
	}

	// The value the next node would see, which is what the user actually wants to look at — not the
	// executor's whole bookkeeping context.
	//
	// The key is found rather than assumed: a node whose variableName is empty or unset writes its
	// output under whatever the executor fell back to, and reading a fixed key would report "no
	// output" for a node that ran perfectly.
	variableName := outputKey(output, stringParam(data, "variableName"))

	result := any(nil)
	if output != nil && variableName != "" {
		result = output[variableName]
	}

	run := NodeRunResult{
		Output:       result,
		RawOutput:    output,
		Logs:         logs,
		DurationMs:   durationMs,
		VariableName: variableName,
	}
	if execErr != nil {
		run.Error = execErr.Error()
	}
	return run
}

// outputKey finds the key the output was stored under.
//
// The declared name wins whenever it is actually there. Otherwise the key is inferred by
// elimination: everything the engine adds for itself is either `__`-prefixed or one of `count` and
// `logs`, so what is left is the node's output. When more than one candidate remains — a disabled
// node passes its input through alongside — the one holding a list wins, because every executor
// returns a list of items.
func outputKey(output map[string]any, declared string) string {
	if output == nil {
		return declared
	}
	if declared != "" {
		if _, ok := output[declared]; ok {
			return declared
		}
	}

	var candidates []string
	var listCandidates []string
	for key, value := range output {
		if strings.HasPrefix(key, "__") || key == "count" || key == "logs" {
			continue
		}
		candidates = append(candidates, key)
		if _, isList := value.([]any); isList {
			listCandidates = append(listCandidates, key)
		}
	}

	if len(candidates) == 1 {
		return candidates[0]
	}
	if len(listCandidates) == 1 {
		return listCandidates[0]
	}
	return declared
}

func stringParam(data map[string]any, key string) string {
	value, _ := data[key].(string)
	return strings.TrimSpace(value)
}

// TestNode is the HTTP surface over RunNodeDefinition.
func (h *Handler) TestNode(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userID := c.GetUint("userID")

	var input TestNodeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos", "details": err.Error()})
		return
	}

	if err := h.credentialBelongsToWorkspace(input.CredentialID, workspaceID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, RunNodeDefinition(c.Request.Context(), h.db, workspaceID, userID, input))
}

// credentialBelongsToWorkspace refuses a credential the caller cannot use.
//
// The executors already scope their lookup by workspace, but they swallow a miss: an unreadable
// credential reaches the code as an empty object and the user is left debugging their own script.
// Better to say so here, where the message is useful.
func (h *Handler) credentialBelongsToWorkspace(credentialID, workspaceID string) error {
	if credentialID == "" || h.db == nil {
		return nil
	}
	var cred model.Credential
	if err := h.db.Unscoped().
		Where("id = ? AND workspace_id = ?", credentialID, workspaceID).
		First(&cred).Error; err != nil {
		return errors.New("credencial não encontrada neste workspace")
	}
	return nil
}

// normaliseItems accepts either a single item or an array of them, which is what a user types into
// the input box without thinking about which one the node expects.
//
// Anything that is not an object is wrapped rather than dropped: a user who types `[1, 2]` meant
// two items, and handing the node nothing would look like the node is broken.
func normaliseItems(input any) []map[string]any {
	switch value := input.(type) {
	case nil:
		return []map[string]any{}
	case []any:
		items := make([]map[string]any, 0, len(value))
		for _, entry := range value {
			if m, ok := entry.(map[string]any); ok {
				items = append(items, m)
				continue
			}
			items = append(items, map[string]any{"value": entry})
		}
		return items
	case map[string]any:
		return []map[string]any{value}
	default:
		return []map[string]any{{"value": value}}
	}
}
