package conformance_test

import (
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

// A.3.6 p.119 and A.3.9 p.132: a Link reads a property through the selected Switch member.
func TestKernelLinkReadsTheSwitchMemberChosenEarlierInTheReaction(t *testing.T) {
	s := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="start"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
<causalConnector id="read"><simpleCondition role="onBegin"/><simpleAction role="set" value="$source"/></causalConnector>
</connectorBase></head><body id="main"><media id="go" src="go.png"/><media id="out" src="out.png"><property name="answer" value="0"/></media>
<switch id="sw"><switchPort id="sp"><mapping component="chosen" interface="value"/></switchPort><media id="chosen" src="chosen.png"><property name="value" value="42"/></media><defaultComponent component="chosen"/></switch>
<link xconnector="start"><bind role="onBegin" component="go"/><bind role="start" component="sw"/></link>
<link xconnector="read"><bind role="onBegin" component="sw"/><bind role="source" component="sw" interface="sp"/><bind role="set" component="out" interface="answer"/></link>
</body></ncl>`)
	s, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Action: boundary.Start, Path: "go"}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	if got := s.Property("out", "answer"); got != "42" {
		t.Fatalf("answer = %q, want 42", got)
	}
}

// A.3.10 p.136 and A.3.22 p.169: a restarted document resolves its Switch afresh, even one whose member never presented.
func TestKernelRestartForgetsASwitchChoiceThatNothingReleased(t *testing.T) {
	s := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>
<ruleBase><rule id="isA" var="which" comparator="eq" value="a"/></ruleBase>
<connectorBase><causalConnector id="start"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector></connectorBase>
</head><body id="main"><media id="settings" type="application/x-ginga-settings"><property name="which" value="b"/></media><media id="go" src="go.png"/>
<switch id="sw"><bindRule rule="isA" constituent="shown"/><defaultComponent component="idle"/><media id="shown" src="shown.png"/><context id="idle"/></switch>
<link xconnector="start"><bind role="onBegin" component="go"/><bind role="start" component="sw"/></link>
</body></ncl>`)
	s = handled(t, s, contractEpoch, boundary.Act{Action: boundary.Start, Path: "go"})
	s = handled(t, s, contractEpoch, boundary.Act{Action: boundary.Stop, Path: "main"})
	s, out := editInput(t, s, contractEpoch, `{"command":"startDocument"}`)
	wantOutcome(t, out, boundary.OutcomeApplied)
	s = handled(t, s, contractEpoch, boundary.Act{Action: boundary.Set, Path: "settings", Interface: "which", Value: "a"})
	_, out = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Action: boundary.Start, Path: "sw"}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	if !occurring(out, "main/sw/shown") {
		t.Fatal("the restarted Switch kept the member it chose before the restart")
	}
}

func handled(t *testing.T, s kernel.State, at time.Time, act boundary.Act) kernel.State {
	t.Helper()
	s, out := kernel.Handle(s, boundary.Input{At: at, Body: act})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	return s
}

func occurring(out boundary.Output, path string) bool {
	for _, batch := range out.Batches {
		for _, message := range batch.Messages {
			if value, ok := message.(boundary.Retained); ok && value.At.Path == path && value.At.Leaf == boundary.LeafState && value.At.Event == boundary.PresentationEvent && value.Value == "occurring" {
				return true
			}
		}
	}
	return false
}
