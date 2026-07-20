package inngest

import (
	"context"
	"testing"

	"github.com/inngest/inngestgo"
)

func TestHelloWorldHandler(t *testing.T) {
	ctx := context.Background()
	input := inngestgo.Input[any]{
		Event: inngestgo.GenericEvent[any]{
			Name: "test/hello.world",
		},
	}

	result, err := HelloWorldHandler(ctx, input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	resMap, ok := result.(map[string]string)
	if !ok {
		t.Fatalf("expected map[string]string result, got %T", result)
	}

	if resMap["status"] != "success" {
		t.Errorf("expected status 'success', got %s", resMap["status"])
	}

	if resMap["message"] != "Hello World from Inngest Go SDK!" {
		t.Errorf("unexpected message: %s", resMap["message"])
	}
}
