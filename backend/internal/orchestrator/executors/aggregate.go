package executors

import (
	"context"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// AggregateExecutor aggregates multiple items into an array or calculates numeric metrics.
func AggregateExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	operation, _ := params.Data["operation"].(string)
	if operation == "" {
		operation = "aggregateAllItemData"
	}

	fieldToAggregate, _ := params.Data["fieldToAggregate"].(string)

	items := params.InputItems
	if len(items) == 0 && params.Context != nil {
		items = []orchestrator.WorkflowContext{params.Context}
	}

	count := len(items)

	switch operation {
	case "count":
		return map[string]any{
			"count": count,
			"items": items,
		}, nil

	case "sum", "average", "min", "max":
		var sum float64
		var minVal, maxVal float64
		hasNumeric := false

		for idx, item := range items {
			if fieldToAggregate != "" {
				if val, ok := item[fieldToAggregate]; ok {
					var num float64
					switch v := val.(type) {
					case float64:
						num = v
					case int:
						num = float64(v)
					case int64:
						num = float64(v)
					default:
						continue
					}

					sum += num
					if !hasNumeric || num < minVal {
						minVal = num
					}
					if !hasNumeric || num > maxVal {
						maxVal = num
					}
					hasNumeric = true
				}
			} else {
				_ = idx
			}
		}

		resultVal := float64(0)
		switch operation {
		case "sum":
			resultVal = sum
		case "average":
			if count > 0 {
				resultVal = sum / float64(count)
			}
		case "min":
			resultVal = minVal
		case "max":
			resultVal = maxVal
		}

		return map[string]any{
			"value": resultVal,
			"count": count,
			"sum":   sum,
			"items": items,
		}, nil

	default: // aggregateAllItemData
		var aggregatedList []any
		for _, item := range items {
			if fieldToAggregate != "" {
				if v, ok := item[fieldToAggregate]; ok {
					aggregatedList = append(aggregatedList, v)
				}
			} else {
				aggregatedList = append(aggregatedList, item)
			}
		}
		return map[string]any{
			"aggregatedList": aggregatedList,
			"count":          count,
			"items":          items,
		}, nil
	}
}
