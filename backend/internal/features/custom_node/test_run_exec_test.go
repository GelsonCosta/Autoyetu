package custom_node

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator/executors"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator/sandbox"
	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"
)

// The point of the test endpoint is that it runs the real thing — the same executor and the same
// QuickJS sandbox the engine uses. A test that only proved the request shape would be worthless
// here, so this drives a real script through it.
func TestTestNodeRunsTheCode(t *testing.T) {
	executors.InitCodeSandboxPool(sandbox.DefaultPoolConfig(1))
	gin.SetMode(gin.TestMode)

	handler := &Handler{db: nil}

	body := map[string]any{
		"type":            "CODE",
		"executionConfig": map[string]any{"code": "console.log('a executar');\nreturn { total: $params.amount * 2 };"},
		"params":          map[string]any{"amount": 21, "variableName": "fatura"},
		"input":           map[string]any{"invoiceId": "INV-1"},
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/custom-nodes/test", bytes.NewReader(encoded))
	context.Request.Header.Set("Content-Type", "application/json")
	context.Set("workspaceID", "ws-1")
	context.Set("userID", uint(7))

	handler.TestNode(context)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}

	var response struct {
		Output       []map[string]any `json:"output"`
		Logs         []string         `json:"logs"`
		VariableName string           `json:"variableName"`
		Error        string           `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("unmarshal response %s: %v", recorder.Body.String(), err)
	}

	if response.Error != "" {
		t.Fatalf("unexpected execution error: %s", response.Error)
	}
	if response.VariableName != "fatura" {
		t.Fatalf("variableName = %q, want %q — the next node reads the output under this key", response.VariableName, "fatura")
	}
	if len(response.Output) != 1 {
		t.Fatalf("output = %v, want one item", response.Output)
	}
	// 21 * 2, through params and back out as JSON.
	if total, ok := response.Output[0]["total"].(float64); !ok || total != 42 {
		t.Fatalf("output[0][total] = %v, want 42", response.Output[0]["total"])
	}
	// console.log has to reach the caller; without it there is nothing to debug with.
	if len(response.Logs) != 1 || response.Logs[0] != "a executar" {
		t.Fatalf("logs = %v, want [\"a executar\"]", response.Logs)
	}
}

// A script that throws is an outcome to read, not a failed request: the editor renders it beside
// the output. Returning a 5xx here would send the user looking for a network problem.
func TestTestNodeReportsScriptErrorsAsResults(t *testing.T) {
	executors.InitCodeSandboxPool(sandbox.DefaultPoolConfig(1))
	gin.SetMode(gin.TestMode)

	handler := &Handler{db: nil}

	body := map[string]any{
		"type":            "CODE",
		"executionConfig": map[string]any{"code": "throw new Error('rebentou');"},
		"params":          map[string]any{},
		"input":           map[string]any{},
	}
	encoded, _ := json.Marshal(body)

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/custom-nodes/test", bytes.NewReader(encoded))
	context.Request.Header.Set("Content-Type", "application/json")
	context.Set("workspaceID", "ws-1")
	context.Set("userID", uint(7))

	handler.TestNode(context)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 with an error in the body", recorder.Code)
	}

	var response struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if response.Error == "" {
		t.Fatalf("expected the script's failure to be reported, body = %s", recorder.Body.String())
	}
}
