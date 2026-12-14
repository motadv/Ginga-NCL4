package presentation

import (
	"errors"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

func (c *Control) publish(e boundary.DomainEvent) { c.raised = append(c.raised, e) }
func (c *Control) ask(r boundary.RequestToOwner)  { c.raised = append(c.raised, r) }
func (c *Control) answer(a boundary.Answer)       { c.raised = append(c.raised, a) }

func (c *Control) publishScheduled(e boundary.DomainEvent) {
	c.step(boundary.ReserveWork{})
	c.publish(e)
}

func (c *Control) askScheduled(r boundary.RequestToOwner) {
	c.step(boundary.ReserveWork{})
	c.ask(r)
}

// step takes a request with no category, as no other module acts on Presentation control's own steps.
func (c *Control) step(req boundary.Request) { c.raised = append(c.raised, req) }

func (c *Control) stepApplied(a boundary.Applied) {
	c.unsettled++
	c.step(a)
}

func (c *Control) raise(d diagnostic.Diagnostic) { c.publish(boundary.Diagnosed{Diagnostic: d}) }
func (c *Control) fail(err error) {
	if err != nil {
		c.failure = errors.Join(c.failure, err)
	}
}
func (c *Control) runtimeChanged(path string) { c.publish(boundary.RuntimeChanged{Path: path}) }
func (c *Control) runtimeGroupChanged(n *document.Node) {
	if n == nil {
		return
	}
	c.runtimeChanged(n.Path)
	if n.Group != nil {
		for _, m := range n.Group.Members {
			c.runtimeChanged(m.Path)
		}
	}
}
