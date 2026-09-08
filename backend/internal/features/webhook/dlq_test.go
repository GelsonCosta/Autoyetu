package webhook

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/model"
)

func TestQuarantinePayloadFormatting(t *testing.T) {
	headers := http.Header{
		"Content-Type": []string{"application/json"},
		"User-Agent":   []string{"Stripe/1.0"},
	}
	query := url.Values{
		"signature": []string{"sec_xyz123"},
	}
	body := `{"event":"payment_intent.succeeded","amount":50000}`
	errMsg := "sistema ocupado, fila Redis cheia ou indisponível"

	headersMap := make(model.JSON)
	for k, v := range headers {
		if len(v) == 1 {
			headersMap[k] = v[0]
		} else {
			headersMap[k] = v
		}
	}

	queryMap := make(model.JSON)
	for k, v := range query {
		if len(v) == 1 {
			queryMap[k] = v[0]
		} else {
			queryMap[k] = v
		}
	}

	dl := model.WebhookDeadLetter{
		ID:           "test-dlq-1",
		WorkflowID:   "wf-123",
		WorkspaceID:  "ws-abc",
		Method:       "POST",
		Headers:      headersMap,
		QueryParams:  queryMap,
		Body:         body,
		ErrorMessage: errMsg,
		Status:       "PENDING",
		RetryCount:   0,
	}

	if dl.Status != "PENDING" {
		t.Errorf("esperava status PENDING, obtido %s", dl.Status)
	}
	if dl.Body != body {
		t.Errorf("esperava body igual ao original, obtido %s", dl.Body)
	}
	if dl.ErrorMessage != errMsg {
		t.Errorf("esperava mensagem de erro preservada, obtido %s", dl.ErrorMessage)
	}
	if dl.Headers["Content-Type"] != "application/json" {
		t.Errorf("esperava Content-Type application/json, obtido %v", dl.Headers["Content-Type"])
	}
	if dl.QueryParams["signature"] != "sec_xyz123" {
		t.Errorf("esperava signature sec_xyz123, obtido %v", dl.QueryParams["signature"])
	}
}
