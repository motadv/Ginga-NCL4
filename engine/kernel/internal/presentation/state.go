package presentation

import (
	"errors"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

type State struct {
	bound    *document.Document
	nodes    map[string]*document.Node
	app      boundary.AppID
	model    runtimeModel
	clock    clockState
	switches switchState
}

func (s State) Copy() State {
	c := s
	c.model, c.clock, c.switches = s.model.copy(), s.clock.copy(), s.switches.copy()
	return c
}

func (s *State) storeNode(n *document.Node, d *nodeRuntime) { s.model.storeNode(n, d) }

func (s *State) storeGroup(g *document.ReuseGroup, p *presentationInstance) { s.model.storeGroup(g, p) }

func (s *State) forgetNode(n *document.Node) { s.model.forgetNode(n) }

func (s State) settingsNode() *document.Node {
	if s.bound == nil {
		return nil
	}
	return s.bound.Settings
}

// Fonts are the document's head font faces, which the parent's head also carries for a Nested document.
func (s State) Fonts() []document.Font {
	if s.bound == nil {
		return nil
	}
	return s.bound.Fonts
}

func OpenState(loaded boundary.Loaded) (State, error) {
	if loaded.Document == nil {
		return State{}, errors.New("the bundle has no document to present")
	}
	s := State{app: loaded.App}
	c := Begin(&s, view.EmptyKernel{})
	c.presentBound(loaded.Document)
	c.clock.initialize(loaded.Epoch)
	return s, nil
}
