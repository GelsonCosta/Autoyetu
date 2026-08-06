package executors

import (
	"context"
	"encoding/json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/tidwall/gjson"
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
		numericCount := 0

		for _, item := range items {
			var val any
			if fieldToAggregate != "" {
				itemBytes, _ := json.Marshal(item)
				res := gjson.GetBytes(itemBytes, fieldToAggregate)
				if res.Exists() {
					val = res.Value()
				}
			}

			if num, ok := toFloat64(val); ok {
				sum += num
				if numericCount == 0 || num < minVal {
					minVal = num
				}
				if numericCount == 0 || num > maxVal {
					maxVal = num
				}
				numericCount++
			}
		}

		resultVal := float64(0)
		switch operation {
		case "sum":
			resultVal = sum
		case "average":
			if numericCount > 0 {
				resultVal = sum / float64(numericCount)
			}
		case "min":
			resultVal = minVal
		case "max":
			resultVal = maxVal
		}

		return map[string]any{
			"value": resultVal,
			"count": numericCount,
			"sum":   sum,
			"items": items,
		}, nil

	default: // aggregateAllItemData
		var aggregatedList []any
		for _, item := range items {
			if fieldToAggregate != "" {
				itemBytes, _ := json.Marshal(item)
				res := gjson.GetBytes(itemBytes, fieldToAggregate)
				if res.Exists() {
					aggregatedList = append(aggregatedList, res.Value())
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
