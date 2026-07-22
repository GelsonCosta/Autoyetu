package inngest

import "github.com/inngest/inngestgo"

var Client, _ = inngestgo.NewClient(inngestgo.ClientOpts{
	AppID: "autoyetu",
	Dev:   new(true),
})