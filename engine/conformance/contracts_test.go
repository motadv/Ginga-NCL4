package conformance_test

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell"
	"ncl4/engine/shell/bundle"
)

var contractEpoch = time.Unix(1700000000, 0)

func openContractBundle(t *testing.T, text string) kernel.State {
	t.Helper()
	return openContractBundleWith(t, text, false)
}

// openContractBundleExpectingPlayer opens a bundle that names the Player its display waits for.
func openContractBundleExpectingPlayer(t *testing.T, text string) kernel.State {
	t.Helper()
	return openContractBundleWith(t, text, true)
}

func openContractBundleWith(t *testing.T, text string, expectPlayer bool) kernel.State {
	t.Helper()
	result, err := bundle.LoadApp("", map[string]string{"main.ncl": text}, "")
	if err != nil {
		t.Fatal(err)
	}
	loaded := result.TakeLoaded()
	loaded.Epoch, loaded.ExpectPlayer = contractEpoch, expectPlayer
	state, err := kernel.Open(loaded)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

const timedContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>
<connectorBase><causalConnector id="next"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector></connectorBase>
</head><body id="main"><port id="p" component="m"/>
<media id="m" src="m.mp4"><area id="cue" begin="1s" end="2s"/></media>
<media id="n" src="n.png"/>
<link xconnector="next"><bind role="onBegin" component="m" interface="cue"/><bind role="start" component="n"/></link>
</body></ncl>`

// A.3.6 pp.117–118; the one-ordered-reaction ADR fixes the interleaving and Kernel timer-before-input ties.
func TestKernelTimedReactionCompatibility(t *testing.T) {
	for _, path := range []string{"handle", "advance", "expire"} {
		t.Run(path, func(t *testing.T) {
			s := openContractBundle(t, timedContract)
			s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
			s, _ = kernel.AdvanceTo(s, contractEpoch)
			if got := s.NextDue(); !got.Equal(contractEpoch.Add(time.Second)) {
				t.Fatalf("next due = %v, want cue at 1s", got)
			}
			var out boundary.Output
			switch path {
			case "handle":
				s, out = kernel.Handle(s, boundary.Input{At: contractEpoch.Add(time.Second), Body: boundary.KeyReport{Key: "RED", Type: "press"}})
			case "advance":
				s, out = kernel.AdvanceTo(s, contractEpoch.Add(time.Second))
			case "expire":
				s, out = kernel.ExpireNext(s)
			}
			if out.Err != nil {
				t.Fatal(out.Err)
			}
			want := boundary.Batch{Reaction: &boundary.Reaction{
				Now:   contractEpoch.Add(time.Second),
				Cause: boundary.Cause{Timer: &boundary.TimerRef{Timer: "content", Owner: "m"}},
				Work:  boundary.Work{LinksChecked: 1, LinksFired: 1, Transitions: 4, FollowUps: 3},
			}, Messages: []boundary.Message{
				boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafPrepared, Path: "main/n", Event: "preparationEvent"}, Value: true},
				boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafState, Path: "main/m", Interface: "cue", Event: "presentationEvent"}, Value: "occurring"},
				boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafState, Path: "main/n", Event: "preparationEvent"}, Value: "sleeping"},
				boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafState, Path: "main/n", Event: "presentationEvent"}, Value: "occurring"},
				boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafOccurrences, Path: "main/m", Interface: "cue", Event: "presentationEvent"}, Value: 0},
				boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafOccurrences, Path: "main/n", Event: "preparationEvent"}, Value: 1},
				boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafOccurrences, Path: "main/n", Event: "presentationEvent"}, Value: 0},
				boundary.PlayerAction{At: boundary.Projected{Path: "main/n", Event: "preparationEvent"}, Action: "start"},
				boundary.PlayerAction{At: boundary.Projected{Path: "main/n", Event: "presentationEvent"}, Action: "start"},
			}}
			// Captured through the production Kernel at 23faff7, before changing timer payloads.
			if len(out.Batches) == 0 || !reflect.DeepEqual(out.Batches[0], want) {
				t.Fatalf("timer output = %#v, want %#v", out.Batches, want)
			}
			wantBatches := 1
			if path == "handle" {
				wantBatches = 2
				if len(out.Batches) != 2 || out.Batches[1].Reaction.Cause.Input != "RED" ||
					out.Batches[1].Reaction.Work != (boundary.Work{Transitions: 2}) {
					t.Fatalf("input must follow the timer with both media presented: %#v", out.Batches)
				}
			}
			if len(out.Batches) != wantBatches || !out.NextDue.Equal(contractEpoch.Add(2*time.Second)) {
				t.Fatalf("batches = %d, next due = %v", len(out.Batches), out.NextDue)
			}
			if got := s.Runtime().StateOfEvent("m", kernel.Event{Interface: "cue", Type: "presentation"}); got != "occurring" {
				t.Fatalf("cue state = %s", got)
			}
		})
	}
}

// A.4.2.1–5 pp.179–182 and A.3.9 Table A.22: reads must preserve transitions and occurrences.
func TestKernelRuntimeViewFollowsPresentation(t *testing.T) {
	s := openContractBundle(t, oneMedia)
	event := kernel.Event{Type: "presentation"}
	for _, step := range []struct {
		action boundary.Action
		state  string
		ends   int
	}{
		{boundary.Start, "occurring", 0},
		{boundary.Pause, "paused", 0},
		{boundary.Resume, "occurring", 0},
		{boundary.Stop, "sleeping", 1},
	} {
		var out boundary.Output
		s, out = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Action: step.action, Path: "m"}})
		if out.Err != nil {
			t.Fatal(out.Err)
		}
		v := s.Runtime()
		if got := v.StateOfEvent("m", event); got != step.state {
			t.Fatalf("state = %s, want %s", got, step.state)
		}
		if got := v.OccurrencesOfEvent("m", event); got != step.ends {
			t.Fatalf("occurrences = %d, want %d", got, step.ends)
		}
		if got := v.Property("m", "level"); got != "1" {
			t.Fatalf("level = %q, want 1", got)
		}
	}
}

// A.4.2.3–5 pp.181–182: pause holds content progression; abort cancels its remaining edges.
func TestKernelHeldContentWorkResumesAndCancels(t *testing.T) {
	s := openContractBundle(t, timedContract)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	s, _ = kernel.AdvanceTo(s, contractEpoch)
	s, out := kernel.Handle(s, boundary.Input{At: contractEpoch.Add(500 * time.Millisecond), Body: boundary.Act{Action: boundary.Pause, Path: "m"}})
	if out.Err != nil || !s.NextDue().IsZero() {
		t.Fatalf("pause: err = %v, next due = %v", out.Err, s.NextDue())
	}
	s, out = kernel.AdvanceTo(s, contractEpoch.Add(2*time.Second))
	if len(out.Batches) != 0 || s.Runtime().StateOfEvent("n", kernel.Event{Type: "presentation"}) != "sleeping" {
		t.Fatal("held cue fired while paused")
	}
	s, out = kernel.Handle(s, boundary.Input{At: contractEpoch.Add(2 * time.Second), Body: boundary.Act{Action: boundary.Resume, Path: "m"}})
	if out.Err != nil || !out.NextDue.Equal(contractEpoch.Add(2500*time.Millisecond)) {
		t.Fatalf("resume: err = %v, next due = %v", out.Err, out.NextDue)
	}
	s, out = kernel.ExpireNext(s)
	if out.Err != nil || s.Runtime().StateOfEvent("n", kernel.Event{Type: "presentation"}) != "occurring" {
		t.Fatal("resumed cue did not start n")
	}
	s, out = kernel.Handle(s, boundary.Input{At: contractEpoch.Add(3 * time.Second), Body: boundary.Act{Action: boundary.Abort, Path: "m"}})
	if out.Err != nil || !s.NextDue().IsZero() {
		t.Fatalf("abort: err = %v, next due = %v", out.Err, s.NextDue())
	}
	_, out = kernel.AdvanceTo(s, contractEpoch.Add(5*time.Second))
	if len(out.Batches) != 0 {
		t.Fatalf("aborted content work ran: %#v", out.Batches)
	}
}

const editedContract = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head/>
<body id="main"><port id="p" component="m"/><media id="m" src="m.png"><property name="level" value="1"/></media></body></ncl>`

func editInput(t *testing.T, s kernel.State, at time.Time, text string) (kernel.State, boundary.Output) {
	t.Helper()
	var e boundary.Edit
	if err := json.Unmarshal([]byte(text), &e); err != nil {
		t.Fatal(err)
	}
	return kernel.Handle(s, boundary.Input{At: at, Body: shell.CheckEdit(e)})
}

func wantOutcome(t *testing.T, out boundary.Output, outcome string) {
	t.Helper()
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			if r, ok := m.(boundary.EditResult); ok {
				if r.Outcome != outcome {
					t.Fatalf("edit outcome = %s (%s), want %s", r.Outcome, r.Reason, outcome)
				}
				return
			}
		}
	}
	t.Fatalf("no edit result in %#v", out.Batches)
}

// D.5.6 pp.386–387, A.3.22.2: scope picks which document values an edit replaces; earlier values stay as they were.
func TestKernelEditScopeMakesNewDocumentValues(t *testing.T) {
	for _, tc := range []struct {
		scope string
		kept  string
	}{{boundary.ScopeDocument, "2"}, {boundary.ScopePresentation, "1"}} {
		t.Run(tc.scope, func(t *testing.T) {
			s := openContractBundle(t, editedContract)
			s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
			keptBefore, presentedBefore := s.Kept(), s.Presented()
			s, out := editInput(t, s, contractEpoch, `{"command":"addNode","scope":"`+tc.scope+`","xmlNode":"<media id=\"extra\" src=\"extra.png\"/>"}`)
			wantOutcome(t, out, boundary.OutcomeApplied)
			if !s.Presented().HasNode("extra") || s.Kept().HasNode("extra") != (tc.scope == boundary.ScopeDocument) {
				t.Fatalf("extra in presented/kept = %v/%v", s.Presented().HasNode("extra"), s.Kept().HasNode("extra"))
			}
			if keptBefore.HasNode("extra") || presentedBefore.HasNode("extra") {
				t.Fatal("an earlier document value changed")
			}
			keptAfterAdd := s.Kept()
			s, out = editInput(t, s, contractEpoch, `{"command":"setPropertyValue","scope":"`+tc.scope+`","nodeId":"m","propertyId":"level","value":"2"}`)
			wantOutcome(t, out, boundary.OutcomeApplied)
			if got := s.Presented().Property("m", "level"); got != "2" {
				t.Fatalf("presented level = %q, want 2", got)
			}
			if got := s.Kept().Property("m", "level"); got != tc.kept {
				t.Fatalf("kept level = %q, want %q", got, tc.kept)
			}
			if got := keptAfterAdd.Property("m", "level"); got != "1" {
				t.Fatalf("earlier kept level = %q, want 1", got)
			}
		})
	}
}

// A.3.22.2: a rejected command changes neither document nor runtime state.
func TestKernelRejectedEditChangesNothing(t *testing.T) {
	s := openContractBundle(t, editedContract)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	keptBefore, presentedBefore := s.Kept(), s.Presented()
	for _, text := range []string{
		`{"command":"setPropertyValue","nodeId":"m","propertyId":"missing","value":"2"}`,
		`{"command":"addNode","xmlNode":"<media id=\"m\" src=\"x.png\"/>"}`,
	} {
		var out boundary.Output
		s, out = editInput(t, s, contractEpoch, text)
		wantOutcome(t, out, boundary.OutcomeIgnored)
	}
	if s.Kept().HasNode("extra") || s.Kept().Property("m", "level") != "1" || s.Presented().Property("m", "level") != "1" {
		t.Fatal("a rejected edit changed a document")
	}
	if keptBefore.Property("m", "level") != "1" || presentedBefore.Property("m", "level") != "1" {
		t.Fatal("an earlier document value changed")
	}
	if got := s.Runtime().StateOfEvent("m", kernel.Event{Type: "presentation"}); got != "occurring" {
		t.Fatalf("m = %s after rejected edits", got)
	}
}

// D.5.6: a restart presents the kept document, dropping presentation-only edits and runtime state.
func TestKernelRestartKeepsDocumentScopedEditsOnly(t *testing.T) {
	s := openContractBundle(t, editedContract)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
	for _, text := range []string{
		`{"command":"addNode","scope":"document","xmlNode":"<media id=\"kept\" src=\"k.png\"/>"}`,
		`{"command":"addNode","scope":"presentation","xmlNode":"<media id=\"gone\" src=\"g.png\"/>"}`,
		`{"command":"setPropertyValue","scope":"presentation","nodeId":"m","propertyId":"level","value":"9"}`,
		`{"command":"stopDocument"}`,
		`{"command":"startDocument"}`,
	} {
		var out boundary.Output
		s, out = editInput(t, s, contractEpoch, text)
		wantOutcome(t, out, boundary.OutcomeApplied)
	}
	p := s.Presented()
	if !p.HasNode("kept") || p.HasNode("gone") || p.Property("m", "level") != "1" {
		t.Fatalf("restart presented kept=%v gone=%v level=%q", p.HasNode("kept"), p.HasNode("gone"), p.Property("m", "level"))
	}
	if got := s.Runtime().Property("m", "level"); got != "1" {
		t.Fatalf("fresh runtime level = %q, want 1", got)
	}
}

// one-ordered-reaction ADR; a call returns a new State and leaves the one it was given as it was, on every path into the Kernel.
func TestKernelCallsLeaveTheirStateAsItWasAndRepeatExactly(t *testing.T) {
	s := openContractBundle(t, timedContract)
	calls := map[string]func(kernel.State) (kernel.State, boundary.Output){
		"Handle": func(s kernel.State) (kernel.State, boundary.Output) {
			return kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Run{}})
		},
		"AdvanceTo": func(s kernel.State) (kernel.State, boundary.Output) {
			return kernel.AdvanceTo(s, contractEpoch.Add(time.Second))
		},
		"ExpireNext": kernel.ExpireNext,
	}
	s, _ = calls["Handle"](s)
	for _, name := range []string{"AdvanceTo", "ExpireNext"} {
		before := s.Snapshot()
		next, out := calls[name](s)
		if !s.Same(before) {
			t.Errorf("%s changed the State it was given, at %s", name, s.Diff(before))
		}
		again, outAgain := calls[name](before)
		if !next.Same(again) || !reflect.DeepEqual(out, outAgain) {
			t.Errorf("%s from an equal State gave a different result, at %s", name, next.Diff(again))
		}
		s = next
	}
}
