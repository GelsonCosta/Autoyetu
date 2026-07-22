package inngest

import (
	"context"
	"time"

	"github.com/inngest/inngestgo"
	"github.com/inngest/inngestgo/step"
)

func ExecuteWorkflow(ctx context.Context, input inngestgo.Input[any]) (any, error) {
step.Sleep(ctx,"test", 5 * time.Second)
return nil,nil	
}