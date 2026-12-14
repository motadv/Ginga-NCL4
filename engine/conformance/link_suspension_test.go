package conformance_test

import (
	"fmt"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

const laterConnector = `<connectorBase><causalConnector id="later"><simpleCondition role="onBegin"/><simpleAction role="start" delay="5s"/></causalConnector></connectorBase>`

const delayedContextContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>` + laterConnector + `</head>
<body id="main"><port id="p" component="ctx"/>
<context id="ctx"><port id="pA" component="A"/><media id="A" src="a.mp4"/><media id="B" src="b.png"/>
<link id="l" xconnector="later"><bind role="onBegin" component="A"/><bind role="start" component="B"/></link></context>
</body></ncl>`

func at(seconds float64) time.Time {
	return contractEpoch.Add(time.Duration(seconds * float64(time.Second)))
}

func step(t *testing.T, s kernel.State, seconds float64, in boundary.InputBody) kernel.State {
	t.Helper()
	s, out := kernel.Handle(s, boundary.Input{At: at(seconds), Body: in})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	return s
}

func act(action boundary.Action, path string) boundary.Act {
	return boundary.Act{Action: action, Path: path}
}

func wantPresentation(t *testing.T, s kernel.State, path, want string) {
	t.Helper()
	if got := s.EventState(path, kernel.Event{Type: "presentation"}); got != want {
		t.Fatalf("%s = %s, want %s", path, got, want)
	}
}

func wantNextDue(t *testing.T, s kernel.State, seconds float64) {
	t.Helper()
	if got := s.NextDue(); !got.Equal(at(seconds)) {
		t.Fatalf("next due = %v, want %v", got, at(seconds))
	}
}

func runDelayedContext(t *testing.T) kernel.State {
	t.Helper()
	return step(t, openContractBundle(t, delayedContextContract), 0, boundary.Run{})
}

// A.4.3.4–7 p.186: only a stop, abort or pause of the context reaches its Links, so one ending by derivation keeps their delays.
func TestKernelContextEndingByDerivationKeepsItsLinksDelay(t *testing.T) {
	s := step(t, runDelayedContext(t), 2, act(boundary.Stop, "ctx/A"))
	wantPresentation(t, s, "ctx", "sleeping")
	s, _ = kernel.AdvanceTo(s, at(5))
	wantPresentation(t, s, "ctx/B", "occurring")
}

// A.4.3.4–5 p.186: a stop or abort instructed on a context drops its Links' delays.
func TestKernelContextStoppedOrAbortedByInstructionDropsItsLinksDelay(t *testing.T) {
	for name, action := range map[string]boundary.Action{"stop": boundary.Stop, "abort": boundary.Abort} {
		t.Run(name, func(t *testing.T) {
			s := step(t, runDelayedContext(t), 2, act(action, "ctx"))
			if !s.NextDue().IsZero() {
				t.Fatalf("next due = %v after the context's %s", s.NextDue(), name)
			}
		})
	}
}

// A.4.3.6–7 p.186: a pause holds the delay until the context is no longer paused, however it comes to leave the pause.
func TestKernelPausedContextLeftThroughItsChildReleasesItsLinksDelay(t *testing.T) {
	for name, exit := range map[string]boundary.Action{"occurring": boundary.Resume, "sleeping": boundary.Stop} {
		t.Run(name, func(t *testing.T) {
			s := step(t, runDelayedContext(t), 2, act(boundary.Pause, "ctx"))
			s = step(t, s, 12, act(exit, "ctx/A"))
			wantNextDue(t, s, 15)
			s, _ = kernel.AdvanceTo(s, at(15))
			wantPresentation(t, s, "ctx/B", "occurring")
		})
	}
}

// A.4.3.6 p.186: each pause holds what is left of the delay, so a second one holds it again.
func TestKernelContextPausedAgainHoldsItsLinksDelayAgain(t *testing.T) {
	s := step(t, runDelayedContext(t), 2, act(boundary.Pause, "ctx"))
	s = step(t, s, 12, act(boundary.Resume, "ctx/A"))
	s = step(t, s, 13, act(boundary.Pause, "ctx"))
	if !s.NextDue().IsZero() {
		t.Fatalf("next due = %v while ctx is paused again", s.NextDue())
	}
	s = step(t, s, 23, act(boundary.Resume, "ctx"))
	wantNextDue(t, s, 25)
}

// A.4.3.4 p.186: stopping a context drops its Links' delays, even those a paused context around it is holding.
func TestKernelStopUnderAPausedContextDropsTheDelayItsPauseHeld(t *testing.T) {
	s := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>`+laterConnector+`</head>
<body id="main"><port id="p" component="outer"/><context id="outer"><port id="pi" component="inner"/>
<context id="inner"><port id="pA" component="A"/><media id="A" src="a.mp4"/><media id="B" src="b.png"/>
<link xconnector="later"><bind role="onBegin" component="A"/><bind role="start" component="B"/></link></context>
</context></body></ncl>`)
	s = step(t, s, 0, boundary.Run{})
	s = step(t, s, 2, act(boundary.Pause, "outer"))
	s = step(t, s, 3, act(boundary.Stop, "outer/inner"))
	s = step(t, s, 4, act(boundary.Resume, "outer"))
	if !s.NextDue().IsZero() {
		t.Fatalf("next due = %v: the resume revived a delay the stop dropped", s.NextDue())
	}
}

// A.4.3.6 p.186: a paused context's Links hear nothing, and hear again once it resumes.
func TestKernelPausedContextsLinksHearNothingUntilResumed(t *testing.T) {
	s := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="next"><simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/><simpleAction role="start"/></causalConnector>
</connectorBase></head>
<body id="main"><port id="p" component="ctx"/>
<context id="ctx"><port id="pA" component="A"/><media id="A" src="a.png"><property name="level" value="0"/></media><media id="B" src="b.png"/>
<link xconnector="next"><bind role="onEndAttribution" component="A" interface="level"/><bind role="start" component="B"/></link></context>
</body></ncl>`)
	set := boundary.Act{Action: boundary.Set, Path: "ctx/A", Interface: "level", Value: "1"}
	s = step(t, s, 0, boundary.Run{})
	s = step(t, s, 1, act(boundary.Pause, "ctx"))
	s = step(t, s, 1, set)
	s = step(t, s, 2, act(boundary.Resume, "ctx"))
	wantPresentation(t, s, "ctx/B", "sleeping")
	set.Value = "2"
	s = step(t, s, 2, set)
	wantPresentation(t, s, "ctx/B", "occurring")
}

// A.4.3.4 p.186: a body Link stopping ctx mid-Trigger keeps ctx's own Link, checked after it, from firing.
func TestKernelLinkStoppedByAnEarlierLinkOfTheSameTriggerDoesNotFire(t *testing.T) {
	s := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="stopIt"><simpleCondition role="onBegin"/><simpleAction role="stop"/></causalConnector>
<causalConnector id="next"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector></connectorBase></head>
<body id="main">
<context id="ctx"><port id="pA" component="A"/><port id="pX" component="X"/><media id="A" src="a.png"/><media id="X" src="x.png"/><media id="Y" src="y.png"/>
<link xconnector="next"><bind role="onBegin" component="X"/><bind role="start" component="Y"/></link></context>
<link xconnector="stopIt"><bind role="onBegin" component="ctx" interface="pX"/><bind role="stop" component="ctx"/></link>
</body></ncl>`)
	s = step(t, s, 0, boundary.Act{Action: boundary.Start, Path: "ctx", Interface: "pA"})
	s = step(t, s, 1, act(boundary.Start, "ctx/X"))
	wantPresentation(t, s, "ctx", "sleeping")
	wantPresentation(t, s, "ctx/Y", "sleeping")
}

const twoDelayedLinks = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>` + laterConnector + `</head>
<body id="main"><port id="p" component="go"/><media id="go" src="a.mp4"/><media id="t" src="t.png"/><media id="u" src="u.png"/>
<link %s xconnector="later"><bind role="onBegin" component="go"/><bind role="start" component="t"/></link>
<link xconnector="later"><bind role="onBegin" component="go"/><bind role="start" component="u"/></link>
</body></ncl>`

// A.3.22.2 p.174: an edit removing a Link, or the node a Link binds, cancels that Link's delay and no other's.
func TestKernelRemovingALinkLeavesTheOtherLinksDelays(t *testing.T) {
	for name, tc := range map[string]struct{ id, edit string }{
		"removeLink": {`id="l1"`, `{"command":"removeLink","linkId":"l1"}`},
		// The second Link is unnamed, so removing the first renumbers it; its delay must follow it.
		"removeNode": {"", `{"command":"removeNode","nodeId":"t"}`},
	} {
		t.Run(name, func(t *testing.T) {
			s := step(t, openContractBundle(t, fmt.Sprintf(twoDelayedLinks, tc.id)), 0, boundary.Run{})
			s, out := editInput(t, s, at(1), tc.edit)
			wantOutcome(t, out, "applied")
			wantNextDue(t, s, 5)
			s, _ = kernel.AdvanceTo(s, at(5))
			wantPresentation(t, s, "u", "occurring")
			if name == "removeLink" {
				wantPresentation(t, s, "t", "sleeping")
			}
			if !s.NextDue().IsZero() {
				t.Fatalf("next due = %v after the surviving delay ran", s.NextDue())
			}
		})
	}
}

// A.3.22.2 p.174: removing a context cancels its Links' delays and leaves a sibling context's.
func TestKernelRemovingAContextLeavesASiblingsLinksDelay(t *testing.T) {
	ctx := func(id string) string {
		return `<context id="` + id + `"><port id="p` + id + `" component="` + id + `A"/><media id="` + id + `A" src="a.mp4"/><media id="` + id + `B" src="b.png"/>
<link xconnector="later"><bind role="onBegin" component="` + id + `A"/><bind role="start" component="` + id + `B"/></link></context>`
	}
	s := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>`+laterConnector+`</head>
<body id="main"><port id="p1" component="c1"/><port id="p2" component="c2"/>`+ctx("c1")+ctx("c2")+`</body></ncl>`)
	s = step(t, s, 0, boundary.Run{})
	s, out := editInput(t, s, at(1), `{"command":"removeNode","nodeId":"c1"}`)
	wantOutcome(t, out, "applied")
	wantNextDue(t, s, 5)
	s, _ = kernel.AdvanceTo(s, at(5))
	wantPresentation(t, s, "c2/c2B", "occurring")
	if !s.NextDue().IsZero() {
		t.Fatalf("next due = %v: the removed context's delay is still waiting", s.NextDue())
	}
}

// A.4.3.4 p.186: a stop reaches nested contexts' Links; B goes first so a start the cascade fired would outlast it.
func TestKernelStopsCascadeFiresNoLinkOfANestedContext(t *testing.T) {
	s := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="after"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector></connectorBase></head>
<body id="main"><port id="p" component="outer"/><context id="outer"><port id="pi" component="inner"/>
<context id="inner"><port id="pA" component="A"/><media id="B" src="b.png"/><media id="A" src="a.png"/>
<link xconnector="after"><bind role="onEnd" component="A"/><bind role="start" component="B"/></link></context>
</context></body></ncl>`)
	s = step(t, s, 0, boundary.Run{})
	s = step(t, s, 1, act(boundary.Stop, "outer"))
	wantPresentation(t, s, "outer/inner/B", "sleeping")
}

// A.4.3.4–6 p.186: a pause holds, and a stop drops, every bind's delay of a Link at once.
func TestKernelEveryBindDelayOfALinkIsHeldAndDroppedTogether(t *testing.T) {
	bind := func(component, d string) string {
		return `<bind role="start" component="` + component + `"><bindParam name="d" value="` + d + `"/></bind>`
	}
	open := func() kernel.State {
		s := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="later"><connectorParam name="d"/><simpleCondition role="onBegin"/><simpleAction role="start" delay="$d" max="unbounded" qualifier="seq"/></causalConnector>
</connectorBase></head><body id="main"><port id="p" component="ctx"/>
<context id="ctx"><port id="pA" component="A"/><media id="A" src="a.mp4"/><media id="t" src="t.png"/><media id="u" src="u.png"/>
<link xconnector="later"><bind role="onBegin" component="A"/>`+bind("t", "2s")+bind("u", "3s")+`</link></context>
</body></ncl>`)
		return step(t, s, 0, boundary.Run{})
	}
	s := step(t, open(), 1, act(boundary.Pause, "ctx"))
	if !s.NextDue().IsZero() {
		t.Fatalf("next due = %v while ctx is paused", s.NextDue())
	}
	s = step(t, s, 11, act(boundary.Resume, "ctx"))
	wantNextDue(t, s, 12)
	s, _ = kernel.AdvanceTo(s, at(13))
	wantPresentation(t, s, "ctx/t", "occurring")
	wantPresentation(t, s, "ctx/u", "occurring")

	s = step(t, open(), 1, act(boundary.Stop, "ctx"))
	if !s.NextDue().IsZero() {
		t.Fatalf("next due = %v after ctx stopped", s.NextDue())
	}
}
