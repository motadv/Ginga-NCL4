package conformance_test

import (
	"reflect"
	"testing"

	"ncl4/engine/conformance"
)

const focusedMedia = `<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><descriptorBase><descriptor id="d" focusIndex="1"/></descriptorBase></head>
<body id="main"><port id="p" component="m"/><media id="m" src="m.png" descriptor="d"><property name="level" value="1"/></media></body></ncl>`

func fork(t *testing.T, s conformance.Session) conformance.Session {
	t.Helper()
	forkable, ok := s.(conformance.Forkable)
	if !ok {
		t.Fatalf("%T cannot fork", s)
	}
	forked, err := forkable.Fork()
	if err != nil {
		t.Fatal(err)
	}
	return forked
}

func outputsOfStep(t *testing.T, s conformance.Session, in conformance.Input) map[string]any {
	t.Helper()
	out, err := s.Step(0, in)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func runFocusedMedia(t *testing.T) conformance.Session {
	t.Helper()
	s, err := conformance.KernelDriver{}.Open(conformance.Case{Files: map[string]string{"main.ncl": focusedMedia}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	outputsOfStep(t, s, conformance.Input{Run: true})
	return s
}

func TestAForkSteppedLeavesTheSessionItCameFromAsItWas(t *testing.T) {
	s := runFocusedMedia(t)
	focus := s.Focus()
	if focus == nil {
		t.Fatal("m has no focus once running")
	}
	stopped := fork(t, s)
	outputsOfStep(t, stopped, conformance.Input{Stop: "m"})
	outputsOfStep(t, stopped, conformance.Input{Set: "m", Interface: "level", Value: "2"})
	outputsOfStep(t, stopped, conformance.Input{Edit: []byte(`{"id": "e1", "command": "noSuchCommand"}`)})

	if got := stopped.State("m", conformance.Event{Type: "presentation"}); got != "sleeping" {
		t.Fatalf("the fork's m = %s, want sleeping", got)
	}
	if got := len(stopped.StepEditResults()); got != 1 {
		t.Fatalf("the fork answered %d edits, want 1", got)
	}
	if got := s.State("m", conformance.Event{Type: "presentation"}); got != "occurring" {
		t.Errorf("m = %s after its fork stopped it, want occurring", got)
	}
	if got := s.Property("m", "level"); got != "1" {
		t.Errorf("level = %s after its fork set it, want 1", got)
	}
	if got := s.StepEditResults(); len(got) != 0 {
		t.Errorf("edit results = %v after its fork's edit, want none", got)
	}
	if got := s.Focus(); !reflect.DeepEqual(got, focus) {
		t.Errorf("focus = %v after its fork stopped m, want %v", got, focus)
	}
}

func TestForksSteppedAlikeObserveAsTheSessionItself(t *testing.T) {
	inputs := []conformance.Input{{Set: "m", Interface: "left", Value: "10%"}, {Stop: "m"}, {Start: "m"}}
	unforked := runFocusedMedia(t)
	var want []map[string]any
	var wantFocus []map[string]any
	for _, in := range inputs {
		want = append(want, outputsOfStep(t, unforked, in))
		wantFocus = append(wantFocus, unforked.Focus())
	}
	s := runFocusedMedia(t)
	// A stop resets m's properties and takes its focus, so one fork keeps a value set while m runs and the other loses the focus.
	paused := fork(t, s)
	outputsOfStep(t, paused, conformance.Input{Set: "m", Interface: "top", Value: "20%"})
	outputsOfStep(t, paused, conformance.Input{Pause: "m"})
	outputsOfStep(t, fork(t, s), conformance.Input{Stop: "m"})
	for i := range 2 {
		forked := fork(t, s)
		for j, in := range inputs {
			if got := outputsOfStep(t, forked, in); !reflect.DeepEqual(got, want[j]) {
				t.Errorf("fork %d's step %d sent %v, want %v as from an unforked session", i+1, j+1, got, want[j])
			}
			if got := forked.Focus(); !reflect.DeepEqual(got, wantFocus[j]) {
				t.Errorf("fork %d's focus after step %d = %v, want %v as in an unforked session", i+1, j+1, got, wantFocus[j])
			}
		}
	}
}
