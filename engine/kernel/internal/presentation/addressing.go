package presentation

import (
	"fmt"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

func (c *Control) commandMedia(facts boundary.ActionContext, componentPath string, action document.Action) error {
	if c.handleAt(componentPath) == nil {
		return fmt.Errorf("%s on unknown component %q", actionName(action), componentPath)
	}
	c.publishScheduled(boundary.ActionInstructed{Node: c.state.nodes[componentPath], Action: action})
	c.apply(facts, componentPath, wholePresentation, action, facts.Origin)
	return nil
}

func (c *Control) actAt(facts boundary.ActionContext, componentPath, name string, action document.Action) error {
	n, err := c.node(componentPath)
	if err != nil {
		return err
	}
	return c.reading(n, name, actionName(action), func(a document.AddressedAnchor) error { return c.act(facts, a, action) })
}

func (c *Control) node(componentPath string) (*document.Node, error) {
	if n, ok := c.state.nodes[componentPath]; ok {
		return n, nil
	}
	return nil, fmt.Errorf("component %q not found", componentPath)
}

func (c *Control) acting(node *document.Node, name, verb string, do func(document.AddressedAnchor) error) error {
	return c.addressed(c.actingAddressing().Acting, node, name, verb, do)
}

func (c *Control) reading(node *document.Node, name, verb string, do func(document.AddressedAnchor) error) error {
	return c.addressed(c.actingAddressing().ReadingPath, node, name, verb, do)
}

func (c *Control) addressed(address func(*document.Node, string) (document.AddressedAnchor, *document.PathFailure), node *document.Node, name, verb string, do func(document.AddressedAnchor) error) error {
	a, failure := address(node, name)
	if failure != nil {
		c.raisePathFailure(diagnostic.PathEndsNowhere, verb+" ignored", failure)
		return nil
	}
	return do(a)
}

func (c *Control) raisePathFailure(code diagnostic.Code, outcome string, failure *document.PathFailure) {
	d := code.New(failure.Path+"."+failure.Interface, outcome+": "+failure.Message)
	d.Source = failure.Source
	c.raise(d)
}

func (c *Control) actedArea(a document.AddressedAnchor, action document.Action) *document.Area {
	if action == document.Start || c.isImperative(a.Node().Path) {
		return a.Area()
	}
	return nil
}

func (c *Control) act(facts boundary.ActionContext, a document.AddressedAnchor, action document.Action) error {
	return c.performAct(facts, a, action, true)
}

func (c *Control) performAct(facts boundary.ActionContext, a document.AddressedAnchor, action document.Action, route bool) error {
	n := a.Node()
	if route && action != document.Start && c.routeRemote(boundary.ActionRequest{Address: boundary.Address{Path: n.Path, Interface: string(a.Anchor())},
		Action: action, EventType: document.EventTypePresentation, ActionContext: boundary.ActionContext{Origin: facts.Origin, Mirrored: facts.Mirrored,
			Woken: facts.Woken}}) {
		return nil
	}
	if area := c.actedArea(a, action); area != nil {
		if action == document.Start {
			return c.performStartAnchor(facts, n, area, route)
		}
		return c.actOnCodeArea(facts, n, area, action)
	}
	switch action {
	case document.Start:
		return c.performStartNode(facts, n, route)
	case document.Stop:
		return c.stopNode(facts, n)
	case document.Pause:
		return c.pauseNode(facts, n)
	case document.Resume:
		return c.resumeNode(facts, n)
	case document.Abort:
		return c.abortNode(facts, n)
	}
	return fmt.Errorf("act: unhandled action %d", action)
}

func (c *Control) applyActionRequest(request boundary.ActionRequest) error {
	facts := request.ActionContext

	node, err := c.node(request.Address.Path)
	if err != nil {
		return err
	}
	// A routed request already has its destination, so only its own action skips asking again.
	route := !request.Routed
	name := request.Address.Interface
	switch request.EventType {
	case document.EventTypePresentation:
		if request.Action == document.Start {
			return c.acting(node, name, "start", func(a document.AddressedAnchor) error {
				return c.performStart(facts, a, request.Repetitions, request.RepeatDelay, route)
			})
		}
		return c.reading(node, name, actionName(request.Action), func(a document.AddressedAnchor) error {
			return c.performAct(facts, a, request.Action, route)
		})
	case document.EventTypeSelection:
		return c.reading(node, name, "start", func(a document.AddressedAnchor) error {
			return c.transitionOn(facts, a, request.EventType, document.Start)
		})
	case document.EventTypePreparation:
		if verb, prepare := c.preparationVerb(request.Action); prepare != nil {
			return c.reading(node, name, verb, prepare)
		}
	case document.EventTypeAttribution:
		if request.Action == document.Start {
			value, read := c.assignedValue(request)
			if !read {
				return nil
			}
			return c.reading(node, name, "set", func(a document.AddressedAnchor) error {
				c.performSetLogged(facts, a, value, request.Repetitions, request.RepeatDelay, changeSpan{request.Duration, request.By}, route)
				return nil
			})
		}
		return c.reading(node, name, actionName(request.Action), func(a document.AddressedAnchor) error {
			return c.transitionOn(facts, a, request.EventType, request.Action)
		})
	}
	return fmt.Errorf("no %s action on a %s event", actionName(request.Action), request.EventType)
}

func (c *Control) transitionOn(facts boundary.ActionContext, a document.AddressedAnchor, eventType string, action document.Action) error {
	key := document.EventKey{Anchor: a.Anchor(), EventType: eventType}
	if c.apply(facts, a.Node().Path, key, action, facts.Origin) {
		return nil
	}
	c.raise(diagnostic.TransitionIgnored.New(a.Node().Path, fmt.Sprintf("%s ignored: no transition from %s (Table A.22)", actionName(action), c.readView().stateOfKey(a.Node().Path, key))))
	return nil
}

func (c *Control) routeRemote(req boundary.ActionRequest) bool {
	if req.Routed {
		return false
	}
	c.ask(boundary.RouteRemoteAction{Request: req})
	return true
}

// remoteRouted raises one routed action per node Remote devices named, so each stays local.
func (c *Control) remoteRouted(r boundary.RemoteRouted) {
	if r.Request.EventType == document.EventTypePresentation && r.Request.Action == document.Start {
		// A class Placement leaves the authored node sleeping, so A.3.10 holds its descriptor choice only for this start.
		c.switches.ReleaseIfIdle(r.Request.Address.Path)
	}
	for _, t := range r.Targets {
		req := routed(r.Request)
		req.Address = boundary.Address{Path: t.Path, Interface: t.Interface}
		c.step(req)
	}
}

func routed(req boundary.ActionRequest) boundary.ActionRequest {
	req.Routed = true
	return req
}
