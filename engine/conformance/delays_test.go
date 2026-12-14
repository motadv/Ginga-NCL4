package conformance_test

import (
	"reflect"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

// The binds' order decides whether t's delay or u's cue edge, both due 2s after go begins, is scheduled first.
func delayedContract(binds string) string {
	return `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="later"><connectorParam name="d"/><simpleCondition role="onBegin"/><simpleAction role="start" delay="$d" max="unbounded" qualifier="seq"/></causalConnector>
</connectorBase></head><body id="main">
<media id="go" src="a.mp4"/><media id="t" src="t.png"/><media id="u" src="u.mp4"><area id="cue" begin="2s" end="3s"/></media>
<link id="l" xconnector="later"><bind role="onBegin" component="go"/>` + binds + `</link>
</body></ncl>`
}

const (
	delayedT   = `<bind role="start" component="t"><bindParam name="d" value="2s"/></bind>`
	nowU       = `<bind role="start" component="u"><bindParam name="d" value="0s"/></bind>`
	delayFirst = delayedT + nowU
	timerFirst = nowU + delayedT
)

func startGo(t *testing.T, seq string) kernel.State {
	t.Helper()
	s := openContractBundle(t, delayedContract(seq))
	s, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Action: boundary.Start, Path: "go"}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	return s
}

func timerCauses(out boundary.Output) []string {
	var causes []string
	for _, b := range out.Batches {
		if b.Reaction != nil && b.Reaction.Cause.Timer != nil {
			causes = append(causes, b.Reaction.Cause.Timer.Timer+" "+b.Reaction.Cause.Timer.Owner)
		}
	}
	return causes
}

// A.3.9 p.133: an action's delay holds it back for its time, so the Kernel must wake then and run it as its own Reaction.
func TestKernelDelayedLinkActionRunsWhenDue(t *testing.T) {
	due := contractEpoch.Add(2 * time.Second)
	for _, path := range []string{"handle", "advance", "expire"} {
		t.Run(path, func(t *testing.T) {
			s := startGo(t, delayedT)
			if got := s.NextDue(); !got.Equal(due) {
				t.Fatalf("next due = %v, want the delay at 2s", got)
			}
			var out boundary.Output
			switch path {
			case "handle":
				s, out = kernel.Handle(s, boundary.Input{At: due, Body: boundary.KeyReport{Key: "RED", Type: "press"}})
			case "advance":
				s, out = kernel.AdvanceTo(s, due)
			case "expire":
				s, out = kernel.ExpireNext(s)
			}
			if out.Err != nil {
				t.Fatal(out.Err)
			}
			if len(out.Batches) == 0 || out.Batches[0].Reaction == nil {
				t.Fatalf("no Reaction for the delay: %#v", out.Batches)
			}
			r := out.Batches[0].Reaction
			want := boundary.Reaction{Now: due, Cause: boundary.Cause{Timer: &boundary.TimerRef{Timer: "link-delay", Owner: "main/l"}},
				Work: r.Work}
			if !reflect.DeepEqual(*r, want) || r.Work.Transitions == 0 {
				t.Fatalf("delay Reaction = %#v", *r)
			}
			if got := s.Runtime().StateOfEvent("t", kernel.Event{Type: "presentation"}); got != "occurring" {
				t.Fatalf("t = %s after its delay", got)
			}
			if !s.NextDue().IsZero() {
				t.Fatalf("next due = %v after the only delay ran", s.NextDue())
			}
		})
	}
}

// The one-ordered-reaction ADR: work due at one instant runs in the order it was scheduled, a Link's delay among the other timers.
func TestKernelDelayKeepsItsScheduledPlaceAmongTimersDueWithIt(t *testing.T) {
	for name, tc := range map[string]struct {
		seq  string
		want []string
	}{
		"delay first": {delayFirst, []string{"link-delay main/l", "content u"}},
		"timer first": {timerFirst, []string{"content u", "link-delay main/l"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, out := kernel.AdvanceTo(startGo(t, tc.seq), contractEpoch.Add(2*time.Second))
			if got := timerCauses(out); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("timer Reactions = %q, want %q", got, tc.want)
			}
		})
	}
}

// The one-ordered-reaction ADR orders all work due together by its scheduling token.
func TestKernelTwoContentEdgesAndDelayKeepTheirScheduledOrder(t *testing.T) {
	s := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="later"><connectorParam name="d"/><simpleCondition role="onBegin"/><simpleAction role="start" delay="$d" max="unbounded" qualifier="seq"/></causalConnector>
</connectorBase></head><body id="main"><media id="go" src="a.mp4"/><media id="t" src="t.png"/>
<media id="u" src="u.mp4"><area id="cue" begin="2s" end="3s"/></media><media id="v" src="v.mp4"><area id="cueV" begin="2s" end="3s"/></media>
<link id="l" xconnector="later"><bind role="onBegin" component="go"/>`+nowU+delayedT+`<bind role="start" component="v"><bindParam name="d" value="0s"/></bind></link></body></ncl>`)
	s, out := kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Action: boundary.Start, Path: "go"}})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	_, out = kernel.AdvanceTo(s, contractEpoch.Add(2*time.Second))
	if got, want := timerCauses(out), []string{"content u", "link-delay main/l", "content v"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("timer Reactions = %q, want %q", got, want)
	}
}

// A.4.3.6 p.186: a pause holds a Link's delay for its remaining time, and a resume runs it that long after.
func TestKernelPausedContextHoldsItsLinksDelay(t *testing.T) {
	s := startGo(t, delayedT)
	s, out := kernel.Handle(s, boundary.Input{At: contractEpoch.Add(time.Second), Body: boundary.Act{Action: boundary.Pause, Path: "main"}})
	if out.Err != nil || !s.NextDue().IsZero() {
		t.Fatalf("pause: err = %v, next due = %v", out.Err, s.NextDue())
	}
	s, out = kernel.Handle(s, boundary.Input{At: contractEpoch.Add(5 * time.Second), Body: boundary.Act{Action: boundary.Resume, Path: "main"}})
	if want := contractEpoch.Add(6 * time.Second); out.Err != nil || !s.NextDue().Equal(want) {
		t.Fatalf("resume: err = %v, next due = %v, want %v", out.Err, s.NextDue(), want)
	}
	_, out = kernel.ExpireNext(s)
	if got := timerCauses(out); !reflect.DeepEqual(got, []string{"link-delay main/l"}) {
		t.Fatalf("timer Reactions = %q", got)
	}
}

// A.4.3.4 p.186: a stop drops a context's Links' delays.
func TestKernelStoppedContextCancelsItsLinksDelay(t *testing.T) {
	s := startGo(t, delayedT)
	s, out := kernel.Handle(s, boundary.Input{At: contractEpoch.Add(time.Second), Body: boundary.Act{Action: boundary.Stop, Path: "main"}})
	if out.Err != nil || !s.NextDue().IsZero() {
		t.Fatalf("stop: err = %v, next due = %v", out.Err, s.NextDue())
	}
}

// A Link's delay is State: running it from an equal copy repeats it exactly and leaves the copy as it was.
func TestKernelDelayReplaysFromACopy(t *testing.T) {
	s := startGo(t, delayFirst)
	before := s.Snapshot()
	next, out := kernel.AdvanceTo(s, contractEpoch.Add(2*time.Second))
	if !s.Same(before) {
		t.Fatalf("AdvanceTo changed the State it was given, at %s", s.Diff(before))
	}
	again, outAgain := kernel.AdvanceTo(before.Copy(), contractEpoch.Add(2*time.Second))
	if !next.Same(again) || !reflect.DeepEqual(out, outAgain) {
		t.Fatalf("replay differs, at %s", next.Diff(again))
	}
}

// Scheduling a delay ahead of others must not shift the delays of the State it was given.
func TestKernelSchedulingADelayLeavesTheGivenStateAsItWas(t *testing.T) {
	bind := func(component, d string) string {
		return `<bind role="start" component="` + component + `"><bindParam name="d" value="` + d + `"/></bind>`
	}
	s := openContractBundle(t, `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
<causalConnector id="later"><connectorParam name="d"/><simpleCondition role="onBegin"/><simpleAction role="start" delay="$d" max="unbounded" qualifier="seq"/></causalConnector>
</connectorBase></head><body id="main">
<media id="go" src="a.mp4"/><media id="h" src="h.mp4"/><media id="t" src="t.png"/><media id="u" src="u.png"/><media id="v" src="v.png"/>
<link xconnector="later"><bind role="onBegin" component="go"/>`+bind("t", "3s")+bind("u", "4s")+bind("v", "5s")+`</link>
<link xconnector="later"><bind role="onBegin" component="h"/>`+bind("t", "1s")+`</link>
</body></ncl>`)
	s, _ = kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Action: boundary.Start, Path: "go"}})
	before := s.Snapshot()
	kernel.Handle(s, boundary.Input{At: contractEpoch, Body: boundary.Act{Action: boundary.Start, Path: "h"}})
	if !s.Same(before) {
		t.Fatalf("scheduling a delay changed the State it was given, at %s", s.Diff(before))
	}
}
