package conformance_test

import (
	"testing"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

const displayDoc = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="main">
<media id="v" src="v.mp4"/>
</body></ncl>`

// A.3.9 p.127, main-player-timing: the body's start waits for an expected Player with the <body> port it names.
func TestKernelBodyStartedAtAPortBeforeThePlayerStartsThereWhenItConnects(t *testing.T) {
	doc := `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="main">
<port id="p" component="v"/>
<port id="q" component="x"/>
<media id="v" src="v.mp4"/>
<media id="x" src="x.png"/>
</body></ncl>`
	s := openContractBundleExpectingPlayer(t, doc)
	s = step(t, s, 0, boundary.Run{})
	wantPresentationOfV(t, s, "sleeping", "while the Player is expected")
	s, out := editInput(t, s, contractEpoch, `{"command":"startDocument","interfaceId":"p"}`)
	wantOutcome(t, out, boundary.OutcomeApplied)
	wantPresentationOfV(t, s, "sleeping", "before the Player connected")
	wantPresentation(t, s, "x", "sleeping")

	s = step(t, s, 1, boundary.DisplayPresent{ID: "player-1", Screen: boundary.Screen{Width: 1280, Height: 720}})
	wantPresentationOfV(t, s, "sleeping", "while its display waits")
	s = step(t, s, 2, displayBegan(0))
	wantPresentationOfV(t, s, "occurring", "once its display began")
	s, _ = kernel.AdvanceTo(s, at(10))
	wantPresentation(t, s, "x", "sleeping")
}

func presentationOfV(s kernel.State) string {
	return s.Runtime().StateOfEvent("v", kernel.Event{Type: "presentation"})
}

func wantPresentationOfV(t *testing.T, s kernel.State, want, when string) {
	t.Helper()
	if got := presentationOfV(s); got != want {
		t.Fatalf("v is %s %s, want %s", got, when, want)
	}
}

func displayBegan(occurrence int) boundary.DisplayTiming {
	return boundary.DisplayTiming{
		Event:  boundary.AutonomousEvent{ComponentPath: "v", EventClass: boundary.PresentationEvent},
		Report: boundary.DisplayReport{Report: boundary.DisplayBegan, Occurrence: occurrence},
	}
}

// startedBeforeThePlayer's Display record exists, so the start of v waits for its display (main-player-timing).
func startedBeforeThePlayer(t *testing.T) kernel.State {
	t.Helper()
	s := step(t, openContractBundle(t, displayDoc), 0, boundary.DisplayPresent{ID: "player-1", Screen: boundary.Screen{Width: 1280, Height: 720}})
	return actAt(t, s, 0, boundary.Act{Action: boundary.Start, Path: "v"})
}

// A.3.9 p.127: with no Display record nothing waits, so a start presents at once.
func TestKernelStartWithNoDisplayRecordPassesThrough(t *testing.T) {
	s := actAt(t, openContractBundle(t, displayDoc), 0, boundary.Act{Action: boundary.Start, Path: "v"})
	wantPresentationOfV(t, s, "occurring", "with no Display record")
}

// A.3.9 p.127: the presentation occurs when its display begins, which the Player's displayBegan says.
func TestKernelPendingStartWaitsForItsDisplayBegan(t *testing.T) {
	s := startedBeforeThePlayer(t)
	wantPresentationOfV(t, s, "sleeping", "before its display began")
	s = step(t, s, 1, displayBegan(0))
	wantPresentationOfV(t, s, "occurring", "once its display began")
}

// main-player-timing: a report of another occurrence is stale and leaves the start waiting.
func TestKernelPendingStartIgnoresAReportOfAnotherOccurrence(t *testing.T) {
	s := startedBeforeThePlayer(t)
	s = step(t, s, 1, displayBegan(3))
	wantPresentationOfV(t, s, "sleeping", "after a stale report")
}

// main-player-timing: a stop drops the Pending start with no transition, so a late report starts nothing.
func TestKernelStopDropsThePendingStart(t *testing.T) {
	s := startedBeforeThePlayer(t)
	s = actAt(t, s, 1, boundary.Act{Action: boundary.Stop, Path: "v"})
	s = step(t, s, 2, displayBegan(0))
	wantPresentationOfV(t, s, "sleeping", "after a report of a dropped start")
	s, _ = kernel.AdvanceTo(s, at(10))
	wantPresentationOfV(t, s, "sleeping", "past the dropped start's backstop")
}

// main-player-timing: an abort drops the Pending start as a stop does.
func TestKernelAbortDropsThePendingStart(t *testing.T) {
	s := startedBeforeThePlayer(t)
	s = actAt(t, s, 1, boundary.Act{Action: boundary.Abort, Path: "v"})
	s = step(t, s, 2, displayBegan(0))
	wantPresentationOfV(t, s, "sleeping", "after a report of an aborted start")
}

// main-player-timing: the settings node shows nothing, so its start never waits for a display.
func TestKernelSettingsNodeStartNeverWaits(t *testing.T) {
	doc := `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="main">
<media id="settings" type="application/x-ncl-settings"/>
</body></ncl>`
	s := step(t, openContractBundle(t, doc), 0, boundary.DisplayPresent{ID: "player-1", Screen: boundary.Screen{Width: 1280, Height: 720}})
	s = actAt(t, s, 0, boundary.Act{Action: boundary.Start, Path: "settings"})
	if got := s.Runtime().StateOfEvent("settings", kernel.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("settings is %s with a Player present, want occurring", got)
	}
}

// main-player-timing: with no report, the backstop starts it on the Engine's clock.
func TestKernelPendingStartBackstopStartsIt(t *testing.T) {
	s := startedBeforeThePlayer(t)
	s, _ = kernel.AdvanceTo(s, at(4.9))
	wantPresentationOfV(t, s, "sleeping", "before the backstop")
	s, _ = kernel.AdvanceTo(s, at(5))
	wantPresentationOfV(t, s, "occurring", "at the backstop")
}

// main-player-timing: once the Player leaves, the Engine runs on its own clock, so nothing waits.
func TestKernelPlayerDepartureReleasesTheWaitingStart(t *testing.T) {
	s := startedBeforeThePlayer(t)
	s = step(t, s, 1, boundary.DisplayLeft{ID: "player-1"})
	wantPresentationOfV(t, s, "occurring", "once the Player left")
}

// A copy keeps the Pending start, so stepping one leaves the other waiting.
func TestKernelPendingStartStaysOnItsSideOfACopy(t *testing.T) {
	s := startedBeforeThePlayer(t)
	c := s.Copy()
	c = step(t, c, 1, displayBegan(0))
	wantPresentationOfV(t, c, "occurring", "in the copy stepped")
	wantPresentationOfV(t, s, "sleeping", "in the State copied")
	s = step(t, s, 1, displayBegan(0))
	if !s.Same(c) {
		t.Fatalf("the two differ at %s", s.Diff(c))
	}
}

// A.3.9 p.127, main-player-timing: cancelling a pending start tells the Player to stop without completing an occurrence.
func TestKernelCancellingPendingStartEmitsThePlayerAction(t *testing.T) {
	for _, tc := range []struct {
		action boundary.Action
		verb   string
	}{{boundary.Stop, "stop"}, {boundary.Abort, "abort"}} {
		s := startedBeforeThePlayer(t)
		s, out := kernel.Handle(s, boundary.Input{At: at(1), Body: boundary.Act{Action: tc.action, Path: "v"}})
		found := false
		for _, b := range out.Batches {
			for _, m := range b.Messages {
				if a, ok := m.(boundary.PlayerAction); ok && a.At.Path == "main/v" && a.At.Event == "presentationEvent" && a.Action == tc.verb {
					found = true
				}
			}
		}
		if !found {
			t.Fatalf("no %s action for the pending start", tc.verb)
		}
		s = step(t, s, 2, displayBegan(0))
		s, _ = kernel.AdvanceTo(s, at(10))
		wantPresentationOfV(t, s, "sleeping", "after cancelling its pending start")
		if got := s.Occurrences("v", kernel.Event{Type: "presentation"}); got != 0 {
			t.Fatalf("cancelled start completed %d occurrences", got)
		}
	}
}

const pendingCascadeDoc = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pCtx" component="ctx"/>
    <context id="ctx">
      <port id="pVideo" component="video"/>
      <media id="video" src="video.mp4">
        <area id="seg" begin="2s" end="4s"/>
      </media>
      <media id="afterVideo" src="afterVideo.png"/>
      <media id="afterSeg" src="afterSeg.png"/>
      <media id="afterEnd" src="afterEnd.png"/>
      <link xconnector="onBeginStart">
        <bind role="onBegin" component="video"/>
        <bind role="start" component="afterVideo"/>
      </link>
      <link xconnector="onBeginStart">
        <bind role="onBegin" component="video" interface="seg"/>
        <bind role="start" component="afterSeg"/>
      </link>
      <link xconnector="onEndStart">
        <bind role="onEnd" component="video"/>
        <bind role="start" component="afterEnd"/>
      </link>
    </context>
    <media id="afterCtx" src="afterCtx.png"/>
    <link xconnector="onBeginStart">
      <bind role="onBegin" component="ctx"/>
      <bind role="start" component="afterCtx"/>
    </link>
  </body>
</ncl>`

// A.3.9 p.127, main-player-timing: cancelling before display begins fires neither onBegin nor onEnd cascades.
func TestKernelCancelledPendingStartNotifiesNoPresentationCascade(t *testing.T) {
	for _, action := range []boundary.Action{boundary.Stop, boundary.Abort} {
		s := step(t, openContractBundle(t, pendingCascadeDoc), 0, boundary.DisplayPresent{ID: "player-1", Screen: boundary.Screen{Width: 1280, Height: 720}})
		s = step(t, s, 0, boundary.Run{})
		s, out := kernel.Handle(s, boundary.Input{At: at(1), Body: boundary.Act{Action: action, Path: "ctx/video"}})
		outputs := []boundary.Output{out}
		r := displayFor("ctx/video", 0)
		s, out = kernel.Handle(s, boundary.Input{At: at(2), Body: r})
		outputs = append(outputs, out)
		s, out = kernel.AdvanceTo(s, at(10))
		outputs = append(outputs, out)
		for _, out := range outputs {
			for _, b := range out.Batches {
				for _, m := range b.Messages {
					if a, ok := m.(boundary.PlayerAction); ok && a.Action == "start" && a.At.Event == "presentationEvent" {
						t.Fatalf("cancelled start caused %s to start", a.At.Path)
					}
				}
			}
		}
		for _, path := range []string{"ctx/video", "ctx"} {
			wantPresentation(t, s, path, "sleeping")
		}
		if got := s.Occurrences("ctx/video", kernel.Event{Type: "presentation"}); got != 0 {
			t.Fatalf("cancelled start completed %d occurrences", got)
		}
	}
}

// A.4.2.10 p.184 and one-ordered-reaction: cancelling a start from its preparation must leave no START for the Player.
func TestKernelPreparationCanCancelTheStartBeforeItsDisplayCommand(t *testing.T) {
	doc := `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
 <causalConnector id="cancel"><simpleCondition role="onBeginPreparation"/><simpleAction role="stop"/></causalConnector>
 </connectorBase></head><body id="main"><media id="v" src="v.mp4"/>
 <link xconnector="cancel"><bind role="onBeginPreparation" component="v"/><bind role="stop" component="v"/></link>
 </body></ncl>`
	w := onTheWire(t, doc).withPlayer().start("v", "")
	wantPresentationOfV(t, w.s, "sleeping", "after its preparation cancelled the start")
	if got := w.actions("v", boundary.PresentationEvent, boundary.ActStart); len(got) != 0 {
		t.Fatalf("cancelled start sent START: %v", got)
	}
}

// A.4.2.11 p.185: an Offset-time at the duration boundary wraps to the beginning, including the pending Player seek.
func TestKernelPendingSeekAtTheDurationBoundarySendsTheWrappedPosition(t *testing.T) {
	w := onTheWire(t, boundedDoc).withPlayer().start("v", "")

	out := w.inputOut(0, boundary.Act{Action: boundary.Set, Path: "v", Interface: "currentTime", Value: "10"})
	var positions []any
	for _, b := range out.Batches {
		for _, message := range b.Messages {
			if r, ok := message.(boundary.Retained); ok && r.At.Path == "main/v" && r.At.Leaf == boundary.LeafValue && r.At.Interface == "currentTime" {
				positions = append(positions, r.Value)
			}
		}
	}
	if len(positions) != 1 || positions[0] != float64(0) {
		t.Fatalf("pending SEEK positions = %v, want one zero", positions)
	}
}

// kernel-and-shell: a broker input addressed to another application opens no Reaction in this one.
func TestKernelAnInputForAnotherApplicationProducesNoReaction(t *testing.T) {
	s := step(t, openContractBundle(t, displayDoc), 0, boundary.Run{})
	_, out := kernel.Handle(s, boundary.Input{At: at(0), Body: boundary.Received{App: boundary.AppID{ID: "another"}, Event: boundary.KeyReport{Key: "ENTER"}}})
	if len(out.Batches) != 0 {
		t.Fatalf("foreign input produced %d batches", len(out.Batches))
	}
}
