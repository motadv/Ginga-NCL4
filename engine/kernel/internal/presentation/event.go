package presentation

import (
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

var wholePresentation = presentationKey(document.LambdaAnchor)

func presentationKey(anchor document.Anchor) document.EventKey {
	return document.EventKey{Anchor: anchor, EventType: document.EventTypePresentation}
}

func preparationKey(anchor document.Anchor) document.EventKey {
	return document.EventKey{Anchor: anchor, EventType: document.EventTypePreparation}
}

type eventSM struct {
	Key document.EventKey

	boundary.EventState
	// begun tells apart an Event that ran from one never started: an abort leaves both sleeping with no occurrence (A.3.9 p.129).
	begun bool
	// gradual is an attribution whose value changes over a duration, so it occurs until the change completes (A.4.2.6 p.182).
	gradual bool
}

func (sm *eventSM) fireThrough() bool {
	return (sm.Key.EventType == document.EventTypeSelection || sm.Key.EventType == document.EventTypeAttribution) && !sm.Lasting && !sm.gradual
}

func (sm *eventSM) Apply(a document.Action) (transition string, changed bool) {
	if sm.fireThrough() {
		if a == document.Start {
			sm.Occurrences++
			sm.begun = true
			return document.TransitionStarts, true
		}
		return "", false
	}

	switch sm.State {
	case document.StateSleeping:
		if a == document.Start {
			sm.State = document.StateOccurring
			sm.begun = true
			return document.TransitionStarts, true
		}
	case document.StateOccurring:
		switch a {
		case document.Stop:
			sm.State = document.StateSleeping
			sm.Occurrences++
			return document.TransitionStops, true
		case document.Abort:
			sm.State = document.StateSleeping
			return document.TransitionAborts, true
		case document.Pause:
			sm.State = document.StatePaused
			return document.TransitionPauses, true
		}
	case document.StatePaused:
		switch a {
		case document.Resume:
			sm.State = document.StateOccurring
			return document.TransitionResumes, true
		case document.Stop:
			sm.State = document.StateSleeping
			sm.Occurrences++
			return document.TransitionStops, true
		case document.Abort:
			sm.State = document.StateSleeping
			return document.TransitionAborts, true
		}
	}
	return "", false
}
