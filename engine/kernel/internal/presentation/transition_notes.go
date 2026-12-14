package presentation

import (
	"fmt"
	"slices"
	"strings"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

// transitionNotes carry a transition from its Apply to its Applied, which run in one Reaction, so the State never holds them.
type transitionNotes struct {
	members map[*document.Node]*memberNote
	// held is keyed by the shared Presentation instance, as every member's area reports wait on the changer's Applied.
	held map[*presentationInstance][]heldReport
}

type memberNote struct {
	changedInstance bool
	changedShared   bool
	following       []followingMember
	closing         mainEventClose
}

// The main event takes a pause or an end only after the member's areas, so the action waits here until then.
type mainEventClose struct {
	main   document.Anchor
	action document.Action
}

func (m *memberNote) empty() bool {
	return !m.changedInstance && !m.changedShared && len(m.following) == 0 && m.closing.main == document.LambdaAnchor
}

func (n *transitionNotes) member(node *document.Node) *memberNote {
	if n.members == nil {
		n.members = make(map[*document.Node]*memberNote)
	}
	m := n.members[node]
	if m == nil {
		m = &memberNote{}
		n.members[node] = m
	}
	return m
}

func (n *transitionNotes) forget(node *document.Node) { delete(n.members, node) }

func (n *transitionNotes) holdReports(p *presentationInstance) {
	if n.held == nil {
		n.held = make(map[*presentationInstance][]heldReport)
	}
	if _, holding := n.held[p]; !holding {
		n.held[p] = nil
	}
}

func (n *transitionNotes) hold(p *presentationInstance, r heldReport) (held bool) {
	if _, holding := n.held[p]; !holding {
		return false
	}
	n.held[p] = append(n.held[p], r)
	return true
}

func (n *transitionNotes) releaseReports(p *presentationInstance) []heldReport {
	held := n.held[p]
	delete(n.held, p)
	return held
}

func (n *transitionNotes) unconsumed() error {
	var paths []string
	for node, m := range n.members {
		if !m.empty() {
			paths = append(paths, node.Path)
		}
	}
	slices.Sort(paths)
	if len(paths) == 0 && len(n.held) == 0 {
		return nil
	}
	return fmt.Errorf("a Reaction settled with transition notes no Applied consumed: members [%s], %d holding instance(s)", strings.Join(paths, " "), len(n.held))
}

func (c *Control) settleIfQuiet() {
	if c.unsettled == 0 {
		c.settle()
	}
}

// A note left now would act in no later call, so it fails the call instead of vanishing with the control.
func (c *Control) settle() {
	c.fail(c.notes.unconsumed())
	c.notes = transitionNotes{}
	c.publish(boundary.Settled{})
}
