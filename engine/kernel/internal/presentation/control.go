package presentation

import (
	"errors"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/document"
)

// Control is Presentation control's working object for one Kernel call: the session holds it and hands it each request.
type Control struct {
	state    *State
	root     *document.Node
	clock    clock
	switches switchResolver
	// addressing is built on a request's first Addressing, as most requests address nothing.
	addressing document.ActingAddressing

	kernel view.Kernel
	read   *reading
	raised []boundary.Request

	failure error
	now     time.Time

	reactionDepth int
	// An Apply's Applied waits behind what its facts raise, so Settled waits on every stepped Applied, not on reactionDepth.
	unsettled int
	cascading map[string]int
	notes     transitionNotes
}

// Begin builds the control a Kernel call keeps for Presentation control's requests.
func Begin(s *State, kernel view.Kernel) *Control {
	c := &Control{state: s, clock: clock{clockState: &s.clock}, kernel: kernel}
	if s.bound != nil {
		c.root = s.bound.Body
	}
	c.switches = c.resolverOver(&s.switches)
	return c
}

// rebound drops what the control built from the bound document, so its next read builds it from the new one.
func (c *Control) rebound() {
	c.root = c.state.bound.Body
	c.read = nil
}

// reindexed drops the control's read after a structural edit, whose rebuilt root keeps the surviving node identities.
func (c *Control) reindexed(root *document.Node) {
	c.root = root
	c.read = nil
}

func (c *Control) actingAddressing() document.ActingAddressing {
	if c.addressing == nil {
		c.addressing = document.NewActingAddressing(switchMembers{&c.switches}, startingDeclared)
	}
	return c.addressing
}

// markCascading names a composite commanding its children, so a parent's pause waits for the cascade to end.
func (c *Control) markCascading(path string) {
	if c.cascading == nil {
		c.cascading = map[string]int{}
	}
	c.cascading[path]++
}

func (c *Control) unmarkCascading(path string) {
	if c.cascading[path] <= 1 {
		delete(c.cascading, path)
		return
	}
	c.cascading[path]--
}

func (c *Control) cascadingNow(path string) bool { return c.cascading[path] > 0 }

// Handle applies one request to the State and returns what it raised, refreshing what belongs to one request.
func (c *Control) Handle(req boundary.Request) []boundary.Request {
	// A failed request must not report its failure again when the next request is handed this same control.
	c.raised, c.failure, c.now = nil, nil, c.clock.now
	facts := boundary.ActionContext{}
	var err error
	switch r := req.(type) {
	case boundary.Advance:
		c.AdvanceTo(r.To)
	case boundary.CatchUpBegan:
		c.setBack(r.From)
	case boundary.InputArrived:
		switch body := r.Body.(type) {
		case boundary.Run:
			err = c.run()
		case boundary.Act:
			err = actOn(c, facts, body)
		case boundary.PlayerReport:
			c.handleAutonomousEvent(facts, body.Event, body.Report)
		}
	case boundary.ReserveWork:
		c.clock.reserve()
	case boundary.Apply:
		c.applyRequest(r)
	case boundary.Applied:
		c.applied(r)
	case boundary.TransitionDone:
		c.transitionDone()
	case boundary.Transitioned:
		c.deriveAfterTransition(r)
	case boundary.Present:
		c.presentRequest(r)
	case boundary.PresentMember:
		c.presentMember(r)
	case boundary.StartArea:
		c.startArea(r)
	case boundary.BodyStartReleased:
		c.fail(c.startBody(facts, r.Interface))
	case boundary.PendingStartHeld:
		c.awaitDisplay(r.Object, r.Start)
	case boundary.TakeStart:
		c.takeStart(r)
	case boundary.SettleShown:
		c.settleShown(r)
	case boundary.Derive:
		c.deriveRequest(r)
	case boundary.ChildrenCommanded:
		c.childrenCommanded(r)
	case boundary.RemoveNode:
		if n := c.state.nodes[r.Path]; n != nil {
			c.removeNode(n)
		}
	case boundary.DropInterface:
		c.dropInterfaceAt(r.Path, r.ID)
	case boundary.NodesRemoved:
		c.nodesRemoved(r)
	case boundary.RemoteCopyAdd:
		c.addRemoteCopy(r)
	case boundary.RemoteCopyRemove:
		c.removeRemoteCopy(facts, r)
	case boundary.DocumentCommanded:
		c.answer(boundary.EditSettled{Err: c.commandDocument(facts, r)})
	case boundary.PropertyEdited:
		c.answer(boundary.EditSettled{Err: c.editProperty(facts, r)})
	case boundary.PropertyChecked:
		c.answer(boundary.EditSettled{Err: c.checkProperty(r)})
	case boundary.EditRevised:
		c.answer(boundary.EditSettled{Err: c.applyRevision(facts, r)})
	case boundary.PreparationTransition:
		c.makePreparationTransition(facts, r)
	case boundary.PreparationBuffer:
		if rt := c.existingHandle(c.state.nodes[r.Path]); rt != nil {
			rt.changedBuffer = r.Changed
		}
	case boundary.PreparationChoiceReleased:
		c.releasePreparationChoice(r.Path, r.Held, r.Emptied)
	case boundary.PreparationLoadFailed:
		if pending, ok := c.kernel.Pending(r.Object); ok {
			c.dropPendingStart(pending.Path, document.Abort)
		}
	case boundary.PreparationCompleted:
		c.completePreparation(facts, r)
	case boundary.ContentTransition:
		if rt := c.existingHandle(c.state.nodes[r.Path]); rt != nil {
			c.takeContent(rt, r)
		}
	case boundary.ContentOutlasted:
		if rt := c.existingHandle(c.state.nodes[r.Path]); rt != nil {
			rt.lambdaSilent = true
		}
	case boundary.EndGradualAttribution:
		c.endGradual(r)
	case boundary.ContentRestart:
		c.restart(facts, r)
	case boundary.ContentSeekTaken:
		if rt := c.existingHandle(c.state.nodes[r.Path]); rt != nil && r.Offset {
			rt.mainEvent = document.LambdaAnchor
		}
		c.notifyAttribution(facts, r.Path, currentTimeProperty)
	case boundary.ActionRequest:
		err = c.applyActionRequest(r)
	case boundary.RemoteRouted:
		c.remoteRouted(r)
	case boundary.KeySelected:
		c.selectByKey(r.Key, r.Focused)
	case boundary.SettingAttributed:
		c.setSetting(facts, r)
	case boundary.Clear:
		c.StopAll(facts)
	}

	if err = errors.Join(err, c.failure); err != nil {
		// A failure goes to the Shell, not to a module, so it takes neither send nor step.
		c.raised = append(c.raised, boundary.Failed{Err: err})
	}
	raised := c.raised
	// The composer iterates the slice it was handed while it delivers it, so this call must not reuse it.
	c.raised = nil
	return raised
}
