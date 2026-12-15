package conformance_test

import (
	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"testing"
)

const shownDoc = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4">
      <area id="segY" begin="1s" end="1.95s"/>
      <area id="segX" begin="1.9s" end="3s"/>
      <area id="segA" begin="2s" end="4s"/>
    </media>
    <media id="markY" src="markY.png"/>
    <media id="markX" src="markX.png"/>
    <media id="markA" src="markA.png"/>
    <link xconnector="onBeginStart">
      <bind role="onBegin" component="v" interface="segY"/>
      <bind role="start" component="markY"/>
    </link>
    <link xconnector="onBeginStart">
      <bind role="onBegin" component="v" interface="segX"/>
      <bind role="start" component="markX"/>
    </link>
    <link xconnector="onBeginStart">
      <bind role="onBegin" component="v" interface="segA"/>
      <bind role="start" component="markA"/>
    </link>
  </body>
</ncl>`

func startAtShownPosition(t *testing.T, position, delay float64) kernel.State {
	t.Helper()
	s := step(t, openContractBundle(t, shownDoc), 0, boundary.DisplayPresent{ID: "player-1", Screen: boundary.Screen{Width: 1280, Height: 720}})
	s = actAt(t, s, 0, boundary.Act{Action: boundary.Start, Path: "v", Interface: "segA"})
	s = step(t, s, 0.3, shownReport(boundary.DisplayBegan, position, 0.3-delay))
	s, _ = kernel.AdvanceTo(s, at(0.3))
	return s
}

// A.4.2.1 pp.179–180, main-player-timing: classify from the authored offset, time edges from the screen.
func TestKernelDisplayClassifiesFromOffsetAndTimesFromShownPosition(t *testing.T) {
	s := startAtShownPosition(t, 1.7, 0)
	for area, want := range map[string]string{"segA": "occurring", "segX": "occurring", "segY": "sleeping"} {
		if got := s.EventState("v", kernel.Event{Interface: area, Type: "presentation"}); got != want {
			t.Fatalf("%s = %s, want %s", area, got, want)
		}
	}
	if got := s.Occurrences("v", kernel.Event{Interface: "segY", Type: "presentation"}); got != 0 {
		t.Fatalf("segY, ending before the Main event, occurrences = %d, want 0", got)
	}
	// Only the authored Main event starts its Link; in-progress and passed anchors remain silent.
	wantPresentation(t, s, "markA", "sleeping")
	s = step(t, s, 0.3, displayFor("markA", 0))
	wantPresentation(t, s, "markA", "occurring")
	for _, path := range []string{"markX", "markY"} {
		s = step(t, s, 0.3, displayFor(path, 0))
		wantPresentation(t, s, path, "sleeping")
	}
	s, _ = kernel.AdvanceTo(s, at(2.55))
	wantPresentationOfV(t, s, "occurring", "before the shown position reaches segA's end")
	if got := s.EventState("v", kernel.Event{Interface: "segX", Type: "presentation"}); got != "sleeping" {
		t.Fatalf("segX past 3s = %s, want sleeping", got)
	}
	s, _ = kernel.AdvanceTo(s, at(2.65))
	wantPresentationOfV(t, s, "sleeping", "after the shown position reaches segA's end")
}

func displayFor(path string, occurrence int) boundary.DisplayTiming {
	r := displayBegan(occurrence)
	r.Event.ComponentPath = path
	return r
}

// main-player-timing: plausible delay advances shown content; implausible delay uses arrival.
func TestKernelDisplayDelayTimesTheMainEventEnd(t *testing.T) {
	for _, tc := range []struct{ delay, end float64 }{{0.04, 2.26}, {-0.05, 2.3}, {1.5, 2.3}} {
		s := startAtShownPosition(t, 2, tc.delay)
		s, _ = kernel.AdvanceTo(s, at(tc.end-0.005))
		wantPresentationOfV(t, s, "occurring", "before its end")
		s, _ = kernel.AdvanceTo(s, at(tc.end+0.005))
		wantPresentationOfV(t, s, "sleeping", "after its end")
	}
}

// A.4.2.11, main-player-timing: currentTime settles on content shown without reclassifying already passed edges.
func TestKernelShownPositionSettlesWithoutReclassifyingOnRearm(t *testing.T) {
	s := startAtShownPosition(t, 1.7, 0.04)
	if got := s.Property("v", "currentTime"); got != "1.74" {
		t.Fatalf("currentTime = %s, want 1.74", got)
	}
	s = actAt(t, s, 0.35, boundary.Act{Action: boundary.Set, Path: "v", Interface: "explicitDur", Value: "9s"})
	s, _ = kernel.AdvanceTo(s, at(1.35))
	for _, path := range []string{"markX", "markY"} {
		s = step(t, s, 1.35, displayFor(path, 0))
		wantPresentation(t, s, path, "sleeping")
	}
	if got := s.EventState("v", kernel.Event{Interface: "segX", Type: "presentation"}); got != "occurring" {
		t.Fatalf("segX after rearm = %s, want occurring", got)
	}
	if got := s.Occurrences("v", kernel.Event{Interface: "segY", Type: "presentation"}); got != 0 {
		t.Fatalf("segY occurrences = %d, want still 0", got)
	}
}
