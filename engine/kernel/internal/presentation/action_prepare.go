package presentation

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

func (c *Control) preparationVerb(action document.Action) (string, func(document.AddressedAnchor) error) {
	if action == document.Stop {
		return "", nil
	}
	return actionName(action) + "Preparation", func(a document.AddressedAnchor) error { return c.askPreparation(a, action) }
}

func (c *Control) askPreparation(a document.AddressedAnchor, action document.Action) error {
	c.askScheduled(boundary.ActOnPreparation{Path: a.Node().Path, Anchor: a.Anchor(), Action: action, ByRole: true})
	return nil
}

func (c *Control) drivePreparationStart(componentPath string, anchor document.Anchor) {
	if isNested(mediaAt(c.state.nodes, componentPath)) {
		return
	}
	c.askScheduled(boundary.ActOnPreparation{Path: componentPath, Anchor: anchor, Action: document.Start})
}

// A.4.2.10 needs the runtime Main event when requesting its preparation transition.
func (c *Control) mainEvent(componentPath string) document.Anchor {
	if rt := c.handleAt(componentPath); rt != nil {
		return rt.MainEvent()
	}
	return document.LambdaAnchor
}

func (c *Control) releasePreparation(componentPath string) {
	c.askScheduled(boundary.ReleasePreparations{Path: componentPath})
}

func (c *Control) makePreparationTransition(facts boundary.ActionContext, r boundary.PreparationTransition) {
	origin := Commanded
	if !r.Commanded {
		origin = Invalidated
	}
	if n := mediaAt(c.state.nodes, r.Path); n != nil && r.Action == document.Start {
		c.freezeDescriptor(n)
		c.freezeDescriptor(mediaAt(c.state.nodes, c.objectPath(r.Path)))
	}
	c.apply(facts, r.Path, preparationKey(r.Anchor), r.Action, origin)
}

func (c *Control) completePreparation(facts boundary.ActionContext, r boundary.PreparationCompleted) {
	origin := Timed
	if r.Reported {
		origin = Reported
	}
	c.apply(facts, r.Path, preparationKey(r.Anchor), document.Stop, origin)
}
