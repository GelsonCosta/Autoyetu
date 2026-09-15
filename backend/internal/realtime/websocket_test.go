package realtime

import (
	"encoding/json"
	"strings"
	"testing"
)

// The editor reads these field names verbatim off the socket. Renaming one here would not break the
// build — it would silently stop the canvas from showing run times and failure messages — so the
// wire names are pinned.
func TestEventJSONFieldNames(t *testing.T) {
	payload, err := json.Marshal(Event{
		Type:         "node-status",
		ExecutionID:  "exec-1",
		NodeID:       "node-1",
		Status:       "error",
		DurationMs:   4008,
		ErrorMessage: "falha após 3 tentativas",
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	for _, want := range []string{`"durationMs":4008`, `"errorMessage":"falha após 3 tentativas"`} {
		if !strings.Contains(string(payload), want) {
			t.Fatalf("payload %s does not contain %s", payload, want)
		}
	}
}

// A node that succeeds carries a time but no error, and the empty field stays out of the payload
// rather than travelling as a misleading "".
func TestEventOmitsEmptyRunFacts(t *testing.T) {
	payload, err := json.Marshal(Event{Type: "node-status", NodeID: "node-1", Status: "success"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, unwanted := range []string{"durationMs", "errorMessage"} {
		if strings.Contains(string(payload), unwanted) {
			t.Fatalf("payload %s unexpectedly contains %s", payload, unwanted)
		}
	}
}
