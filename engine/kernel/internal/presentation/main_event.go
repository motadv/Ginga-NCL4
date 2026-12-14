package presentation

import (
	"slices"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

func (c *Control) chooseMainEvent(rt *nodeHandle, anchor *document.Area) bool {
	if rt.media() == nil || rt.StateOf(wholePresentation) != document.StateSleeping {
		return false
	}
	rt.mainEvent = anchor.Anchor()
	c.publishScheduled(boundary.MainEventChosen{Instance: instanceName(rt.node), Path: rt.node.Path, Main: rt.mainEvent})
	return true
}

func (rt *nodeHandle) MainEvent() document.Anchor { return rt.mainEvent }

func (rt *nodeHandle) FollowMainEvent(starter *nodeHandle) {
	rt.mainEvent = document.LambdaAnchor
	rm := rt.media()
	if rm != nil && slices.ContainsFunc(rm.Areas, func(a document.Area) bool { return a.Anchor() == starter.mainEvent }) {
		rt.mainEvent = starter.mainEvent
	}
}

func (c *Control) closeMainEvent(rt *nodeHandle) {
	note := c.notes.member(rt.node)
	closing := note.closing
	if closing.main == document.LambdaAnchor {
		return
	}
	note.closing = mainEventClose{}
	c.fire(rt, presentationKey(closing.main), closing.action)
}
