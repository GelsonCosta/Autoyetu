package executors

import (
	"context"
	"encoding/json"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func AggregateExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath, _ := params.Data["arrayPath"].(string)
	if arrayPath == "" {
		arrayPath = "items"
	}
	varName, _ := params.Data["variableName"].(string)
	if varName == "" {
		varName = "aggregateResult"
	}

	operation, _ := params.Data["operation"].(string)
	if operation == "" {
		operation = "aggregateAllItemData"
	}
	fieldToAggregate, _ := params.Data["fieldToAggregate"].(string)

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil {
		return params.Context, nil
	}

	count := len(arr)

	switch operation {
	case "count":
		return setPathInContext(params.Context, varName, map[string]any{
			"count": count,
		}), nil

	case "sum", "average", "min", "max":
		var sum float64
		var minVal, maxVal float64
		numericCount := 0

		for _, itemRes := range arr {
			var val any
			if fieldToAggregate != "" {
				val = itemRes.Get(fieldToAggregate).Value()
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

		return setPathInContext(params.Context, varName, map[string]any{
			"value": resultVal,
			"count": numericCount,
			"sum":   sum,
		}), nil

	default: // aggregateAllItemData
		var aggregatedList []any
		for _, itemRes := range arr {
			if fieldToAggregate != "" {
				val := itemRes.Get(fieldToAggregate).Value()
				aggregatedList = append(aggregatedList, val)
			} else {
				var rawVal any
				json.Unmarshal([]byte(itemRes.Raw), &rawVal)
				aggregatedList = append(aggregatedList, rawVal)
			}
		}
		return setPathInContext(params.Context, varName, map[string]any{
			"aggregatedList": aggregatedList,
			"count":          count,
		}), nil
	}
}
