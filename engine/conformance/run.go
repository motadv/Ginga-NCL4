package conformance

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

type Driver interface {
	Open(Case) (Session, error)
}

type Session interface {
	Step(at float64, in Input) (map[string]any, error)
	State(path string, e Event) string
	Occurrences(path string, e Event) int
	Property(path, name string) string
	Focus() map[string]any
	Nodes() any
	StepDiagnostics() []map[string]any
	StepEditResults() []map[string]any
	Close()
}

// Benchmarks time one Reaction many times from one load, as each Kernel call works on its own copy of the State.
type Forkable interface {
	Fork() (Session, error)
}

func Run(c Case, d Driver) error {
	s, err := d.Open(c)
	if err != nil {
		return fmt.Errorf("%s: open: %w", c.Dir, err)
	}
	defer s.Close()
	at := 0.0
	for i, step := range c.Steps {
		if step.At != nil {
			if *step.At < at {
				return fmt.Errorf("%s step %d: at %g is before the last step's %g", c.Dir, i+1, *step.At, at)
			}
			at = *step.At
		}
		outputs, err := s.Step(at, step.Input)
		if err != nil {
			return fmt.Errorf("%s step %d: input %s: %w", c.Dir, i+1, describe(step.Input), err)
		}
		if diffs, err := step.check(s, outputs); err != nil || len(diffs) > 0 {
			if err != nil {
				return fmt.Errorf("%s step %d: %w", c.Dir, i+1, err)
			}
			return fmt.Errorf("%s step %d, after %s:\n  %s", c.Dir, i+1, describe(step.Input), strings.Join(diffs, "\n  "))
		}
	}
	return nil
}

func Check(c Case, d Driver) (pending string, err error) {
	err = Run(c, d)
	switch {
	case c.Pending == "":
		return "", err
	case err == nil:
		return "", fmt.Errorf("%s passes: remove its pending mark on %s in this commit", c.Dir, c.Pending)
	}
	return fmt.Sprintf("pending on %s: %v", c.Pending, err), nil
}

func (step Step) check(s Session, outputs map[string]any) ([]string, error) {
	var diffs []string
	for _, path := range slices.Sorted(maps.Keys(step.State)) {
		var want map[string]any
		if err := json.Unmarshal(step.State[path], &want); err != nil {
			return nil, fmt.Errorf("state of %s: %w", path, err)
		}
		got, err := nodeState(s, path, want)
		if err != nil {
			return nil, err
		}
		diffs = append(diffs, match(path, want, got)...)
	}
	if step.Focus != nil {
		want, err := decode(step.Focus)
		if err != nil {
			return nil, fmt.Errorf("focus: %w", err)
		}
		var got any
		if f := s.Focus(); f != nil {
			got = f
		}
		diffs = append(diffs, match("focus", want, got)...)
	}
	for _, path := range slices.Sorted(maps.Keys(step.Outputs)) {
		want, err := decode(step.Outputs[path])
		if err != nil {
			return nil, fmt.Errorf("outputs of %s: %w", path, err)
		}
		diffs = append(diffs, match("outputs "+path, want, outputs[path])...)
	}
	for _, listed := range []struct {
		name, verb string
		wants      []json.RawMessage
		got        []map[string]any
	}{
		{"diagnostics", "raised", step.Diagnostics, s.StepDiagnostics()},
		{"editResults", "answered", step.EditResults, s.StepEditResults()},
	} {
		missing, err := eachMatchesOne(listed.name, listed.verb, listed.wants, listed.got)
		if err != nil {
			return nil, err
		}
		diffs = append(diffs, missing...)
	}
	return diffs, nil
}

func eachMatchesOne(name, verb string, wants []json.RawMessage, got []map[string]any) ([]string, error) {
	var gotOrNone any
	if len(got) > 0 {
		gotOrNone = got
	}
	var diffs []string
	for _, raw := range wants {
		want, err := decode(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if !slices.ContainsFunc(got, func(g map[string]any) bool { return len(match("", want, g)) == 0 }) {
			diffs = append(diffs, fmt.Sprintf("%s: %s not %s; %s %s", name, show(want), verb, verb, show(gotOrNone)))
		}
	}
	return diffs, nil
}

func nodeState(s Session, path string, want map[string]any) (map[string]any, error) {
	got := map[string]any{}
	for key, w := range want {
		switch key {
		case "state":
			got[key] = s.State(path, Event{Type: "presentation"})
		case "events", "occurrences", "properties":
			names, ok := w.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("state of %s: %s is not an object", path, key)
			}
			read := map[string]any{}
			for name := range names {
				if key == "properties" {
					read[name] = s.Property(path, name)
					continue
				}
				e, err := ParseEvent(name)
				if err != nil {
					return nil, fmt.Errorf("state of %s: %w", path, err)
				}
				if key == "events" {
					read[name] = s.State(path, e)
				} else {
					read[name] = float64(s.Occurrences(path, e))
				}
			}
			got[key] = read
		default:
			return nil, fmt.Errorf("state of %s: no such key %q (state, events, occurrences, properties)", path, key)
		}
	}
	return got, nil
}

func decode(raw json.RawMessage) (any, error) {
	var v any
	err := json.Unmarshal(raw, &v)
	return v, err
}

func match(at string, want, got any) []string {
	w, isObject := want.(map[string]any)
	if !isObject {
		if want == nil && got == nil || reflect.DeepEqual(want, got) {
			return nil
		}
		return []string{fmt.Sprintf("%s = %s, want %s", at, show(got), show(want))}
	}
	g, ok := got.(map[string]any)
	if !ok && got != nil {
		return []string{fmt.Sprintf("%s = %s, want %s", at, show(got), show(want))}
	}
	var diffs []string
	for _, k := range slices.Sorted(maps.Keys(w)) {
		diffs = append(diffs, match(at+"."+k, w[k], g[k])...)
	}
	return diffs
}

func show(v any) string {
	if v == nil {
		return "none"
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func describe(in Input) string {
	b, _ := json.Marshal(in)
	if string(b) == "{}" {
		return "time alone"
	}
	return string(b)
}
