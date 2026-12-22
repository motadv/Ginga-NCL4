package kernel

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/internal/presentation"
)

// session is one Kernel call's Reaction session: the State it owns, the Reaction it is recording, and the children it has stepped.
type session struct {
	state State
	// A nested step runs on the child's session, so this composer is never re-entered.
	composer composer
	// Built on first use and kept, as every module call in a Reaction would otherwise build its own.
	views   *sessionViews
	control *presentation.Control
	// react sets out before the first drain and keeps it, because the composer's before hook writes into it.
	out *boundary.Output
	// The composer is built once, so what differs between drains lives here.
	followUps    []boundary.Request
	runFollowUps bool
	current      currentReaction
	// Their States are written back into state.children after each step, as nextTimer reads them there.
	children map[string]*session
}

// currentReaction lasts one Reaction, so the call resets it whenever a Reaction is sealed.
type currentReaction struct {
	record       *boundary.Batch
	depth        int
	quiet        bool
	publishNodes bool
	withdraw     bool
	// catchUp is the body start in the past this Reaction runs to the present.
	catchUp *boundary.RunCatchUp
	// backOffered says Interaction offered BACK to the selection of the presented media.
	backOffered bool
}

// newSession takes s as this call's own, so a child opens over the copy its parent already holds.
func newSession(s State) *session {
	call := &session{state: s}
	call.composer = composer{
		rows:    modulesFor,
		before:  func(req boundary.Request) bool { return carry(call.out, req) },
		handler: call.handler,
	}
	return call
}

// openSession is the one place a Kernel call copies the State it was given.
func openSession(s State) *session { return newSession(s.owned()) }

// child reuses the child session already opened for media, or opens one over the State this call already owns.
func (call *session) child(media string) *session {
	if _, ok := call.state.children[media]; !ok {
		return nil
	}
	if child, ok := call.children[media]; ok {
		return child
	}
	if call.children == nil {
		call.children = map[string]*session{}
	}
	child := newSession(call.state.children[media])
	call.children[media] = child
	return child
}

// commit is the call's one exit for the State, including the one Loaded or Clear replaced.
func (call *session) commit() State { return call.state }

// replace makes s the State this call commits, as Loaded and Clear return a different one.
func (call *session) replace(s State) {
	call.state = s
	call.children = nil
	call.views, call.control = nil, nil
	call.current = currentReaction{}
}

// finish writes a stepped child back, so the next step and nextTimer read what this one did.
func (call *session) finish(media string, child *session) {
	call.state.children[media] = child.state
}
