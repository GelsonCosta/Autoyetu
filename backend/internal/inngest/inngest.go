package inngest

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/inngest/inngestgo"
)

var Client, _ = inngestgo.NewClient(inngestgo.ClientOpts{
	AppID: "autoyetu",
	Dev:   inngestgo.Ptr(true),
})

func HelloWorldHandler(ctx context.Context, input inngestgo.Input[any]) (any, error) {
	slog.Info("Inngest: Hello World function executed!", "event", input.Event.Name)
	return map[string]string{
		"status":  "success",
		"message": "Hello World from Inngest Go SDK!",
	}, nil
}

var HelloWorldFunction, _ = inngestgo.CreateFunction(
	Client,
	inngestgo.FunctionOpts{
		ID:   "hello-world",
		Name: "Hello World Function",
	},
	inngestgo.EventTrigger("test/hello.world", nil),
	HelloWorldHandler,
)

func Handler() http.Handler {
	return Client.Serve()
}
