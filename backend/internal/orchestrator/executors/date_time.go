package executors

import (
	"context"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/template"
)

// DateTimeExecutor performs date and time operations, formatting, and duration math.
func DateTimeExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	action, _ := params.Data["action"].(string)
	if action == "" {
		action = "getCurrentDate"
	}

	dateStr, _ := params.Data["date"].(string)

	// Renderiza template se existir
	if dateStr != "" {
		if rendered, err := template.Render(dateStr, params.Context); err == nil {
			dateStr = rendered
		}
	}

	formatStr, _ := params.Data["format"].(string)
	if formatStr == "" {
		formatStr = time.RFC3339
	}

	targetTime := time.Now()
	if dateStr != "" {
		if t, err := time.Parse(time.RFC3339, dateStr); err == nil {
			targetTime = t
		} else if t, err := time.Parse("2006-01-02 15:04:05", dateStr); err == nil {
			targetTime = t
		} else if t, err := time.Parse("2006-01-02", dateStr); err == nil {
			targetTime = t
		}
	}

	magnitude := 0
	if rawMag, ok := params.Data["magnitude"]; ok {
		if m, ok := rawMag.(float64); ok {
			magnitude = int(m)
		} else if m, ok := rawMag.(int); ok {
			magnitude = m
		}
	}

	timeUnit, _ := params.Data["timeUnit"].(string)

	switch action {
	case "addToDate":
		targetTime = addDuration(targetTime, magnitude, timeUnit)
	case "subtractFromDate":
		targetTime = addDuration(targetTime, -magnitude, timeUnit)
	case "getCurrentDate":
		targetTime = time.Now()
	}

	formatted := targetTime.Format(formatStr)

	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "dateTime"
	}

	return setPathInContext(map[string]any{}, varName, map[string]any{
		"formattedDate": formatted,
		"iso":           targetTime.Format(time.RFC3339),
		"unix":          targetTime.Unix(),
	}), nil
}

// addDuration adiciona ou subtrai tempo de acordo com a unidade
func addDuration(t time.Time, magnitude int, unit string) time.Time {
	switch unit {
	case "seconds":
		return t.Add(time.Duration(magnitude) * time.Second)
	case "minutes":
		return t.Add(time.Duration(magnitude) * time.Minute)
	case "hours":
		return t.Add(time.Duration(magnitude) * time.Hour)
	case "days":
		return t.AddDate(0, 0, magnitude)
	case "months":
		return t.AddDate(0, magnitude, 0)
	case "years":
		return t.AddDate(magnitude, 0, 0)
	default:
		return t.Add(time.Duration(magnitude) * time.Hour)
	}
}
