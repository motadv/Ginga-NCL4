package presentation

import (
	"slices"

	"ncl4/engine/ncl/document"
)

type groupHandle struct {
	instance *presentationInstance

	state *State
	group *document.ReuseGroup
}

func (g *groupHandle) Presented() bool { return g != nil && g.instance.presented() }

func (g *groupHandle) Paused() bool { return g != nil && g.instance.paused() }

func (g *groupHandle) PresentedMembers() []*document.Node {
	var presented []*document.Node
	for _, m := range g.group.Members {
		if d := g.state.nodeData(m); d != nil && d.StateOf(wholePresentation) != document.StateSleeping {
			presented = append(presented, m)
		}
	}
	return presented
}

func (g *groupHandle) OtherPresentedDefining(member *document.Node, name document.Anchor) []*document.Node {
	var defining []*document.Node
	for _, m := range g.PresentedMembers() {
		if m != member && slices.ContainsFunc(m.DeclaredProperties(), func(p document.Property) bool { return p.Anchor() == name }) {
			defining = append(defining, m)
		}
	}
	return defining
}

type followingMember struct {
	Node       *document.Node
	Transition string
}

func (c *Control) applyToOthers(g *groupHandle, member *document.Node, a document.Action) []followingMember {
	var following []followingMember
	for _, m := range g.group.Members {
		if m == member {
			continue
		}
		d := c.state.nodeData(m)
		if d == nil {
			continue
		}
		if transition, changed := c.applyTo(c.handle(m, d), wholePresentation, a); changed {
			following = append(following, followingMember{m, transition})
		}
	}
	return following
}

func groupInitialValues(g *document.ReuseGroup, members []*document.Node, forecast descriptorForecast) map[string]writtenValue {
	return withDescriptorValues(g.Object(), groupStartingDeclared(g, members), forecast)
}

func groupStartingDeclared(g *document.ReuseGroup, members []*document.Node) []document.Property {
	props := expandLists(g.Inherited)
	if g.Referent != nil {
		props = startingDeclared(g.Referent)
	}
	props = slices.Clone(props)
	for _, m := range g.Members {
		if m == g.Referent || !slices.Contains(members, m) {
			continue
		}
		for _, p := range startingDeclared(m) {
			if p.Name != focusIndexProperty && !slices.ContainsFunc(props, func(q document.Property) bool { return q.Name == p.Name }) {
				props = append(props, p)
			}
		}
	}
	return props
}
