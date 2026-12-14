package kernel

import (
	"context"
	"runtime/trace"

	"ncl4/engine/kernel/boundary"
)

// composer is the Kernel's one loop over the Reaction table, depth-first so each module's raised requests finish before the row's next module (one-ordered-reaction).
type composer struct {
	rows    map[string][]string
	before  func(boundary.Request) bool
	handler func(name string) (moduleCall, bool)
	back    func(name string) bool
	step    func(boundary.Request)
	// calls keeps each module's call for the composer's life, as a Reaction delivers hundreds of requests to the same few modules.
	calls map[string]moduleCall
}

type moduleCall func(context.Context, boundary.Request) []boundary.Request

func (c *composer) deliver(ctx context.Context, pending []boundary.Request) {
	for _, req := range pending {
		c.deliverOne(ctx, req)
	}
}

func (c *composer) deliverOne(ctx context.Context, req boundary.Request) {
	if c.before != nil && c.before(req) {
		return
	}
	for _, name := range c.rows[req.Name()] {
		c.callModule(ctx, name, req)
	}
}

func (c *composer) callModule(ctx context.Context, name string, req boundary.Request) {
	handle, owned := c.callFor(name)
	if !owned {
		if c.back != nil && c.back(name) {
			c.step(req)
		}
		return
	}
	var raised []boundary.Request
	trace.WithRegion(ctx, name, func() { raised = handle(ctx, req) })
	for _, next := range raised {
		c.deliverOne(ctx, next)
	}
}

func (c *composer) callFor(name string) (moduleCall, bool) {
	if handle, ok := c.calls[name]; ok {
		return handle, true
	}
	handle, owned := c.handler(name)
	if owned {
		if c.calls == nil {
			c.calls = map[string]moduleCall{}
		}
		c.calls[name] = handle
	}
	return handle, owned
}
