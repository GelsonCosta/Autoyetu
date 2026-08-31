package metrics

import (
	"context"
	"testing"
)

func TestMetricsDTOStructure(t *testing.T) {
	u := UserMetricsResponse{
		Role:              "user",
		UserWorkflows:     7,
		UserExecutions:    44017,
		SuccessExecutions: 43865,
		FailedExecutions:  152,
		QueueWaiting:      5,
		QueueProcessing:   2,
		QueueTotal:        7,
		Workers:           10,
		LoadPercentage:    20.0,
	}

	if u.UserWorkflows != 7 || u.UserExecutions != 44017 || u.SuccessExecutions != 43865 || u.FailedExecutions != 152 {
		t.Errorf("UserMetricsResponse fields mismatch")
	}
	if u.QueueTotal != 7 || u.Workers != 10 {
		t.Errorf("Queue fields mismatch")
	}

	svc := NewService(nil, nil)
	metrics := svc.GetUserMetrics(context.Background(), "ws-test")
	if metrics.Role != "user" {
		t.Errorf("expected role user, got %s", metrics.Role)
	}
}
