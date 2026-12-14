package conformance_test

import (
	"reflect"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

const repeatingDoc = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>
<descriptorBase><descriptor id="d1s" explicitDur="1s"/></descriptorBase>
<connectorBase><causalConnector id="onBeginStartOnceMore"><simpleCondition role="onBegin"/><simpleAction role="start" repeat="1" repeatDelay="2s"/></causalConnector></connectorBase>
</head>
<body id="main">
<media id="go" src="card.png"/>
<media id="loop" src="card.png" descriptor="d1s"/>
<link xconnector="onBeginStartOnceMore"><bind role="onBegin" component="go"/><bind role="start" component="loop"/></link>
</body></ncl>`

var loopPresentation = kernel.Event{Type: "presentation"}

// waitingToRepeat has loop's first run ended at 1s, its one restart due after the 2s repeatDelay.
func waitingToRepeat(t *testing.T) kernel.State {
	t.Helper()
	s := actAt(t, openContractBundle(t, repeatingDoc), 0, boundary.Act{Action: boundary.Start, Path: "go"})
	s, _ = kernel.AdvanceTo(s, at(1))
	if got := s.EventState("loop", loopPresentation); got != "sleeping" {
		t.Fatalf("loop = %s after its explicitDur", got)
	}
	return s
}

// A.3.9 p.127: the stop consumes a repetition and the restart waits repeatDelay, then runs as a timer Reaction of its node.
func TestKernelRepetitionRestartsAfterItsDelay(t *testing.T) {
	s := waitingToRepeat(t)
	wantContentDue(t, s, at(3))
	s, out := kernel.AdvanceTo(s, at(3))
	if got := timerCauses(out); !reflect.DeepEqual(got, []string{"repeat loop"}) {
		t.Fatalf("timer Reactions = %q, want loop's restart", got)
	}
	if got := s.EventState("loop", loopPresentation); got != "occurring" {
		t.Fatalf("loop = %s after its restart", got)
	}
	s, _ = kernel.AdvanceTo(s, at(4))
	wantContentDue(t, s, time.Time{})
	if got := s.Occurrences("loop", loopPresentation); got != 2 {
		t.Fatalf("loop occurrences = %d, want 2: no restart is left", got)
	}
}

// A.4.2.5–6: a pause holds the restart's delay where it stood, and a resume runs what it had left.
func TestKernelPauseHoldsARepetitionsDelay(t *testing.T) {
	s := waitingToRepeat(t)
	s = actAt(t, s, 2, boundary.Act{Action: boundary.Pause, Path: "loop"})
	wantContentDue(t, s, time.Time{})
	s = actAt(t, s, 10, boundary.Act{Action: boundary.Resume, Path: "loop"})
	wantContentDue(t, s, at(11))
}

// A.4.2.2–3: a stop or an abort during the delay drops the restart.
func TestKernelStopOrAbortDropsAPendingRestart(t *testing.T) {
	for _, action := range []boundary.Action{boundary.Stop, boundary.Abort} {
		s := actAt(t, waitingToRepeat(t), 2, boundary.Act{Action: action, Path: "loop"})
		wantContentDue(t, s, time.Time{})
	}
}

// A repetition is Content time's State: its restart from an equal copy runs the same and leaves the copy as it was.
func TestKernelRepetitionReplaysFromACopy(t *testing.T) {
	s := waitingToRepeat(t)
	before := s.Snapshot()
	next, out := kernel.AdvanceTo(s, at(3))
	if !s.Same(before) {
		t.Fatalf("AdvanceTo changed the State it was given, at %s", s.Diff(before))
	}
	again, outAgain := kernel.AdvanceTo(before.Copy(), at(3))
	if !next.Same(again) || !reflect.DeepEqual(out, outAgain) {
		t.Fatalf("replay differs, at %s", next.Diff(again))
	}
}

const repeatingSetDoc = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head>
<connectorBase><causalConnector id="onBeginSetOnceMore"><simpleCondition role="onBegin"/><simpleAction role="set" value="0.5" repeat="1" repeatDelay="2s"/></causalConnector></connectorBase>
</head>
<body id="main">
<media id="go" src="card.png"><property name="transparency"/></media>
<link xconnector="onBeginSetOnceMore"><bind role="onBegin" component="go"/><bind role="set" component="go" interface="transparency"/></link>
</body></ncl>`

// A.3.9 p.133: a set's repeat assigns again after repeatDelay, as a timer Reaction of the property it sets.
func TestKernelAttributionRepetitionAssignsAgainAfterItsDelay(t *testing.T) {
	s := actAt(t, openContractBundle(t, repeatingSetDoc), 0, boundary.Act{Action: boundary.Start, Path: "go"})
	transparency := kernel.Event{Interface: "transparency", Type: "attribution"}
	if got := s.Occurrences("go", transparency); got != 1 {
		t.Fatalf("transparency set %d times at the start, want 1", got)
	}
	s, out := kernel.AdvanceTo(s, at(2))
	if got := timerCauses(out); !reflect.DeepEqual(got, []string{"set-repeat go#transparency"}) {
		t.Fatalf("timer Reactions = %q, want the set's repetition", got)
	}
	if got := s.Occurrences("go", transparency); got != 2 {
		t.Fatalf("transparency set %d times, want 2", got)
	}
}
