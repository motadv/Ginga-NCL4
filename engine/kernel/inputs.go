package kernel

import (
	"ncl4/engine/kernel/boundary"
)

func (call *session) openRequest(req boundary.Request) (boundary.Request, boundary.Cause, bool, []boundary.Request) {
	cause := boundary.Cause{}
	reserve := false
	var at = call.reads().presentation.Now()
	switch r := req.(type) {
	case boundary.NestedInput:
		child := call.state.children[r.MediaPath]
		cause = child.composeCause(r.MediaPath, true, boundary.Cause{Input: inputPath(r.Input.Body)})
	case boundary.Deliver:
		body := r.Input.Body
		if received, ok := body.(boundary.Received); ok {
			body = received.Event
			cause.Input = received.Ref
		}
		switch typed := body.(type) {
		case boundary.Run:
			cause.Input = call.reads().presentation.DocumentID()
			call.current.publishNodes = true
		case boundary.Act:
			cause.Input = typed.Path
			return boundary.InputArrived{Body: body}, cause, true, nil
		case boundary.KeyReport:
			cause.Input = typed.Key
		case boundary.ScriptPosted:
			cause.Input = typed.Instance.Path
		case boundary.PlayerReport:
			cause.Input = typed.Event.ComponentPath
			reserve = typed.Event.EventClass == boundary.PreparationEvent
		case boundary.DisplayTiming:
			reserve = true
		case boundary.Edit, boundary.MalformedEdit:
			reserve = true
		case boundary.Recognition:
			if _, ok := boundary.EventTypeOfClass[typed.Class]; ok && typed.Transition == boundary.TransitionStarts {
				cause.Input = typed.Key
			}
		}
		req = boundary.InputArrived{Body: body}
	case boundary.LinkDue:
		at = r.Due
		cause.Timer = &boundary.TimerRef{Timer: "link-delay", Owner: r.Link}
		req = boundary.LinkDelayElapsed{}
	case boundary.GradualDue:
		at = r.Due
		cause.Timer = &boundary.TimerRef{Timer: "gradual-attribution", Owner: r.Path + "#" + string(r.Property)}
		req = boundary.GradualAttributionElapsed{}
	case boundary.ContentDue:
		at = r.Due
		cause.Timer = &boundary.TimerRef{Timer: r.Timer, Owner: r.Owner}
		req = boundary.ContentElapsed{}
		reserve = true
	case boundary.DisplayDue:
		at = r.Due
		cause.Timer = &boundary.TimerRef{Timer: r.Timer, Owner: r.Owner}
		req = boundary.DisplayElapsed{}
		reserve = true
	case boundary.PreparationDue:
		at = r.Due
		cause.Timer = &boundary.TimerRef{Timer: "preparation", Owner: r.Owner}
		req = boundary.PreparationElapsed{}
		reserve = true
	case boundary.EditDue:
		at = r.Due
		cause.Timer = &boundary.TimerRef{Timer: "edit"}
		req = boundary.EditElapsed{}
		reserve = true
	}
	before := []boundary.Request{boundary.Advance{To: at}}
	if reserve {
		before = append(before, boundary.ReserveWork{})
	}
	return req, cause, false, before
}
