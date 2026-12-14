package conformance_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

// The Kernel/Shell net-change contract sends stop+start as one start; every occurrence still counts (#533).
func TestKernelOutputRestartsWithOneStart(t *testing.T) {
	s := openContractBundle(t, restartDoc)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	before := s.Snapshot()
	next, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "trig", Action: boundary.Start}})
	want := []boundary.PlayerAction{{At: boundary.Projected{Path: "main/m", Event: boundary.PresentationEvent}, Action: boundary.ActStart}}
	if got := presentationActions(out, "main/m"); !reflect.DeepEqual(got, want) {
		t.Fatalf("restart actions = %+v, want %+v", got, want)
	}
	if next.Occurrences("m", kernel.Event{Type: "presentation"}) != 1 {
		t.Fatal("restart lost an occurrence")
	}
	if !s.Same(before) {
		t.Fatal("output changed the State it was given")
	}
}

func presentationActions(out boundary.Output, path string) []boundary.PlayerAction {
	var actions []boundary.PlayerAction
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			if a, ok := m.(boundary.PlayerAction); ok && a.At.Path == path && a.At.Event == boundary.PresentationEvent {
				actions = append(actions, a)
			}
		}
	}
	return actions
}

// The net change of a start ended in its own Reaction leaves no presentation to show (#533).
func TestKernelOutputDropsATransientPresentation(t *testing.T) {
	text := strings.NewReplacer(`<simpleAction role="stop"/><simpleAction role="start"/>`, `<simpleAction role="start"/><simpleAction role="stop"/>`, `<port id="p" component="m"/>`, ``).Replace(restartDoc)
	s := openContractBundle(t, text)
	next, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "trig", Action: boundary.Start}})
	if got := presentationActions(out, "main/m"); len(got) != 0 {
		t.Fatalf("transient presentation actions = %+v, want none", got)
	}
	if next.Occurrences("m", kernel.Event{Type: "presentation"}) != 1 {
		t.Fatal("transient presentation lost its occurrence")
	}
}

// A.4.2.5 p.181: resuming a presentation the Player reported paused must still reach that Player.
func TestKernelOutputResumesAfterAnAutonomousPause(t *testing.T) {
	s := openContractBundle(t, oneMedia)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.PlayerReport{Event: boundary.AutonomousEvent{ComponentPath: "m", EventClass: boundary.PresentationEvent}, Report: boundary.Report{State: boundary.StatePaused}}})
	if got := s.EventState("m", kernel.Event{Type: "presentation"}); got != "paused" {
		t.Fatalf("reported state = %s, want paused", got)
	}
	_, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "m", Action: boundary.Resume}})
	want := []boundary.PlayerAction{{At: boundary.Projected{Path: "main/m", Event: boundary.PresentationEvent}, Action: boundary.ActResume}}
	if got := presentationActions(out, "main/m"); !reflect.DeepEqual(got, want) {
		t.Fatalf("resume actions = %+v, want %+v", got, want)
	}
}

// A.3.11 p.136: a retained frozen frame must be cleared when a transient new presentation ends (#533).
func TestKernelOutputClearsAFrozenFrameAfterATransientStart(t *testing.T) {
	text := strings.NewReplacer(
		`<descriptor id="d" explicitDur="2s"/>`, `<descriptor id="d" explicitDur="2s"/><descriptor id="f" explicitDur="0.1s" freeze="true"/>`,
		`<simpleAction role="stop"/><simpleAction role="start"/>`, `<simpleAction role="start"/><simpleAction role="stop"/>`,
		`<media id="m" src="m.png"/>`, `<media id="m" src="m.png" descriptor="f"/><media id="keep" src="keep.png"/>`,
		`<port id="p" component="m"/>`, `<port id="p" component="m"/><port id="keepP" component="keep"/>`,
	).Replace(restartDoc)
	s := openContractBundle(t, text)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	s, frozen := kernel.AdvanceTo(s, contractEpoch.Add(time.Second))
	actions := presentationActions(frozen, "main/m")
	if len(actions) != 1 || !actions[0].Freeze {
		t.Fatalf("freeze actions = %+v, want frozen frame", actions)
	}
	_, out := kernel.Handle(s, boundary.Input{At: contractEpoch.Add(time.Second), Body: boundary.Act{Path: "trig", Action: boundary.Start}})
	want := []boundary.PlayerAction{{At: boundary.Projected{Path: "main/m", Event: boundary.PresentationEvent}, Action: boundary.ActStop}}
	if got := presentationActions(out, "main/m"); !reflect.DeepEqual(got, want) {
		t.Fatalf("clear frame actions = %+v, want %+v", got, want)
	}
}

// The Output contract sends a property's net change; Links still observe both sets (A.3.9 Table A.26 p.132).
func TestKernelOutputOmitsAPropertyRestoredInTheReaction(t *testing.T) {
	text := `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="set"><simpleCondition role="onBegin"/><simpleAction role="set" value="0.5"/></causalConnector>
<causalConnector id="reset"><compoundCondition operator="and">
<simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/>
<assessmentStatement comparator="eq"><attributeAssessment role="current" eventType="attribution" attributeType="nodeProperty"/><valueAssessment value="0.5"/></assessmentStatement>
</compoundCondition><simpleAction role="set" value="0"/></causalConnector>
</connectorBase></head><body id="main"><port id="p" component="m"/>
<media id="m" src="m.png"><property name="transparency" value="0"/></media><media id="trig" src="trig.png"/>
<link xconnector="set"><bind role="onBegin" component="trig"/><bind role="set" component="m" interface="transparency"/></link>
<link xconnector="reset"><bind role="onEndAttribution" component="m" interface="transparency"/><bind role="current" component="m" interface="transparency"/><bind role="set" component="m" interface="transparency"/></link>
</body></ncl>`
	s := openContractBundle(t, text)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	next, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "trig", Action: boundary.Start}})
	if got := next.Property("m", "transparency"); got != "0" {
		t.Fatalf("final transparency = %s, want 0", got)
	}
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			if r, ok := m.(boundary.Retained); ok && r.At.Leaf == boundary.LeafValue && r.At.Path == "main/m" && r.At.Interface == "transparency" {
				t.Fatalf("unchanged final property leaked intermediate value: %+v", r)
			}
		}
	}
	if got := next.Occurrences("m", kernel.Event{Type: "attribution", Interface: "transparency"}); got != 2 {
		t.Fatalf("attribution occurrences = %d, want both sets counted", got)
	}
}

// A.3.6 p.119: a restarted media takes its start values; an earlier set must not override the final projection (#533).
func TestKernelOutputUsesTheValueAfterARestart(t *testing.T) {
	text := strings.NewReplacer(
		`<simpleAction role="stop"/><simpleAction role="start"/>`, `<simpleAction role="set" value="0.5"/><simpleAction role="stop"/><simpleAction role="start"/>`,
		`<bind role="stop" component="m"/>`, `<bind role="set" component="m" interface="transparency"/><bind role="stop" component="m"/>`,
		`<media id="m" src="m.png"/>`, `<media id="m" src="m.png"><property name="transparency" value="0"/></media>`,
	).Replace(restartDoc)
	s := openContractBundle(t, text)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	next, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Path: "trig", Action: boundary.Start}})
	if got := next.Property("m", "transparency"); got != "0" {
		t.Fatalf("restarted transparency = %q, want 0", got)
	}
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			if r, ok := m.(boundary.Retained); ok && r.At.Leaf == boundary.LeafValue && r.At.Path == "main/m" && r.At.Interface == "transparency" && r.Value != float64(0) {
				t.Fatalf("restart sent intermediate transparency: %+v", r)
			}
		}
	}
}
