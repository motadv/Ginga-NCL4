package conformance_test

import (
	"reflect"
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

const contentDoc = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="main">
<media id="v" src="v.mp4"><area id="seg" begin="5s" end="8s"/></media>
</body></ncl>`

func actAt(t *testing.T, s kernel.State, seconds float64, a boundary.Act) kernel.State {
	t.Helper()
	s, out := kernel.Handle(s, boundary.Input{At: at(seconds), Body: a})
	if out.Err != nil {
		t.Fatal(out.Err)
	}
	return s
}

func playing(t *testing.T) kernel.State {
	t.Helper()
	return actAt(t, openContractBundle(t, contentDoc), 0, boundary.Act{Action: boundary.Start, Path: "v"})
}

func segState(s kernel.State) string {
	return s.Runtime().StateOfEvent("v", kernel.Event{Interface: "seg", Type: "presentation"})
}

func wantContentDue(t *testing.T, s kernel.State, want time.Time) {
	t.Helper()
	if got := s.NextDue(); !got.Equal(want) {
		t.Fatalf("next due = %v, want %v", got, want)
	}
}

// A.3.6 pp.117–118: an area's begin is a position on the playhead, so the Kernel wakes when the playhead reaches it.
func TestKernelContentEdgeIsDueWhenThePlayheadReachesIt(t *testing.T) {
	s := playing(t)
	wantContentDue(t, s, at(5))
	s, _ = kernel.AdvanceTo(s, at(5))
	if got := segState(s); got != "occurring" {
		t.Fatalf("seg = %s at its begin", got)
	}
	wantContentDue(t, s, at(8))
}

// A.4.2.5–6: a pause stops the playhead, so nothing on it is due; a resume moves it on from where it stopped.
func TestKernelPauseHoldsTheEdgesAResumeMovesThemOn(t *testing.T) {
	s := playing(t)
	s = actAt(t, s, 2, boundary.Act{Action: boundary.Pause, Path: "v"})
	wantContentDue(t, s, time.Time{})
	s = actAt(t, s, 10, boundary.Act{Action: boundary.Resume, Path: "v"})
	wantContentDue(t, s, at(13))
}

// A.4.2.11: currentTime reads the playhead, which stands still while paused and after a stop.
func TestKernelCurrentTimeFollowsThePlayhead(t *testing.T) {
	s := playing(t)
	currentTime := func(s kernel.State, seconds float64) string {
		s, _ = kernel.AdvanceTo(s, at(seconds))
		return s.Property("v", "currentTime")
	}
	if got := currentTime(s, 3); got != "3" {
		t.Fatalf("currentTime at 3s = %s", got)
	}
	s, _ = kernel.AdvanceTo(s, at(3))
	s = actAt(t, s, 3, boundary.Act{Action: boundary.Pause, Path: "v"})
	if got := currentTime(s, 30); got != "3" {
		t.Fatalf("paused currentTime = %s, want 3", got)
	}
	s = actAt(t, s, 30, boundary.Act{Action: boundary.Resume, Path: "v"})
	s = actAt(t, s, 31, boundary.Act{Action: boundary.Stop, Path: "v"})
	if got := currentTime(s, 40); got != "4" {
		t.Fatalf("stopped currentTime = %s, want 4", got)
	}
}

// A.4.2.11: a seek while paused moves the playhead but keeps it still; the edges ahead fall due once it moves again.
func TestKernelSeekWhilePausedKeepsTheEdgesHeld(t *testing.T) {
	s := playing(t)
	s = actAt(t, s, 1, boundary.Act{Action: boundary.Pause, Path: "v"})
	s = actAt(t, s, 2, boundary.Act{Action: boundary.Set, Path: "v", Interface: "currentTime", Value: "4"})
	wantContentDue(t, s, time.Time{})
	s = actAt(t, s, 20, boundary.Act{Action: boundary.Resume, Path: "v"})
	wantContentDue(t, s, at(21))
}

// A.4.2.11: a seek back out of an area stops it, and the area starts again when the playhead reaches its begin once more.
func TestKernelSeekBackStopsTheAreaAndArmsItsBeginAgain(t *testing.T) {
	s := playing(t)
	s, _ = kernel.AdvanceTo(s, at(6))
	s = actAt(t, s, 6, boundary.Act{Action: boundary.Set, Path: "v", Interface: "currentTime", Value: "2"})
	if got := segState(s); got != "sleeping" {
		t.Fatalf("seg = %s after the seek left it", got)
	}
	wantContentDue(t, s, at(9))
	s, _ = kernel.AdvanceTo(s, at(9))
	if got := segState(s); got != "occurring" {
		t.Fatalf("seg = %s at its begin again", got)
	}
}

// Content time is State: reaching an edge from an equal copy repeats it exactly and leaves the copy as it was.
func TestKernelContentEdgeReplaysFromACopy(t *testing.T) {
	s := playing(t)
	before := s.Snapshot()
	next, out := kernel.AdvanceTo(s, at(8))
	if !s.Same(before) {
		t.Fatalf("AdvanceTo changed the State it was given, at %s", s.Diff(before))
	}
	again, outAgain := kernel.AdvanceTo(before.Copy(), at(8))
	if !next.Same(again) || !reflect.DeepEqual(out, outAgain) {
		t.Fatalf("replay differs, at %s", next.Diff(again))
	}
	if got := timerCauses(out); !reflect.DeepEqual(got, []string{"content v", "content v"}) {
		t.Fatalf("timer Reactions = %q, want seg's begin and end", got)
	}
}

// A.4.2.9: an abort of the media aborts every monitored event with it, whatever its end.
func TestKernelAbortAbortsEveryMonitoredArea(t *testing.T) {
	s := playing(t)
	s, _ = kernel.AdvanceTo(s, at(6))
	s = actAt(t, s, 6, boundary.Act{Action: boundary.Abort, Path: "v"})
	if got := segState(s); got != "sleeping" {
		t.Fatalf("seg = %s after the abort", got)
	}
	if got := s.Occurrences("v", kernel.Event{Interface: "seg", Type: "presentation"}); got != 0 {
		t.Fatalf("seg occurrences = %d, want 0: an abort ends no occurrence", got)
	}
	wantContentDue(t, s, time.Time{})
}

// A.4.2.11: a seek before presenting is the Offset-time the next start begins at, so the edges ahead are timed from it.
func TestKernelSeekWhileSleepingIsTheNextStartsOffsetTime(t *testing.T) {
	s := openContractBundle(t, contentDoc)
	s = actAt(t, s, 0, boundary.Act{Action: boundary.Set, Path: "v", Interface: "currentTime", Value: "4"})
	s = actAt(t, s, 10, boundary.Act{Action: boundary.Start, Path: "v"})
	if got := s.Property("v", "currentTime"); got != "4" {
		t.Fatalf("currentTime at the start = %s, want 4", got)
	}
	wantContentDue(t, s, at(11))
}

const boundedDoc = `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
<head><descriptorBase><descriptor id="d10s" explicitDur="10s"/></descriptorBase></head>
<body id="main"><media id="v" src="v.mp4" descriptor="d10s"><area id="seg" begin="5s" end="8s"/></media></body></ncl>`

// A.4.2.11 p.185: a value that is not a real time within the duration ignores the set, so the playhead and its edges stay.
func TestKernelSeekToNoTimeOfTheMediaIsIgnored(t *testing.T) {
	for _, value := range []string{"abc", "-1", "+Inf", "NaN", "11", "5s"} {
		s := actAt(t, openContractBundle(t, boundedDoc), 0, boundary.Act{Action: boundary.Start, Path: "v"})
		s = actAt(t, s, 2, boundary.Act{Action: boundary.Set, Path: "v", Interface: "currentTime", Value: value})
		if got := s.Property("v", "currentTime"); got != "2" {
			t.Errorf("currentTime after set %q = %s, want 2", value, got)
		}
		if got := s.Occurrences("v", kernel.Event{Interface: "currentTime", Type: "attribution"}); got != 0 {
			t.Errorf("set %q notified %d attribution occurrences, want 0", value, got)
		}
		wantContentDue(t, s, at(5))
	}
}

// A seek is Content time's State: the same set on an equal copy classifies the same and leaves the copy as it was.
func TestKernelSeekReplaysFromACopy(t *testing.T) {
	s := playing(t)
	s, _ = kernel.AdvanceTo(s, at(6))
	before := s.Snapshot()
	seek := boundary.Input{At: at(6), Body: boundary.Act{Action: boundary.Set, Path: "v", Interface: "currentTime", Value: "2"}}
	next, out := kernel.Handle(s, seek)
	if !s.Same(before) {
		t.Fatalf("Handle changed the State it was given, at %s", s.Diff(before))
	}
	again, outAgain := kernel.Handle(before.Copy(), seek)
	if !next.Same(again) || !reflect.DeepEqual(out, outAgain) {
		t.Fatalf("replay differs, at %s", next.Diff(again))
	}
}

// A.4.2.11 p.185: the duration's exact endpoint is in range and ends the presentation at once.
func TestKernelSeekToTheExactDurationEndsThePresentation(t *testing.T) {
	s := actAt(t, openContractBundle(t, boundedDoc), 0, boundary.Act{Action: boundary.Start, Path: "v"})
	s = seekV(t, s, 2, "10")
	s, _ = kernel.AdvanceTo(s, at(2))
	wantPresentationOfV(t, s, "sleeping", "at the duration endpoint")
	if got := s.Occurrences("v", kernel.Event{Interface: "currentTime", Type: "attribution"}); got != 1 {
		t.Fatalf("attribution occurrences = %d, want 1", got)
	}
}

// A.4.2.11: a sleeping seek changes only the next start's Offset-time, and not the currentTime property bag.
func TestKernelSleepingSeekTravelsInTheStart(t *testing.T) {
	s := openContractBundle(t, contentDoc)
	s, out := kernel.Handle(s, boundary.Input{At: at(0), Body: boundary.Act{Action: boundary.Set, Path: "v", Interface: "currentTime", Value: "4"}})
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			if r, ok := m.(boundary.Retained); ok && r.At.Leaf == boundary.LeafValue && r.At.Interface == "currentTime" {
				t.Fatal("sleeping seek published currentTime before the start")
			}
		}
	}
	s, out = kernel.Handle(s, boundary.Input{At: at(1), Body: boundary.Act{Action: boundary.Start, Path: "v"}})
	found := false
	for _, b := range out.Batches {
		for _, m := range b.Messages {
			if a, ok := m.(boundary.PlayerAction); ok && a.At.Path == "main/v" && a.At.Event == "presentationEvent" && a.Action == "start" {
				found = true
				if a.From != 4 {
					t.Fatalf("start from = %g, want 4", a.From)
				}
			}
		}
	}
	if !found {
		t.Fatal("no start action")
	}
	if got := s.Property("v", "currentTime"); got != "4" {
		t.Fatalf("currentTime = %s, want 4", got)
	}
}

// A.3.11 p.136, A.3.6 pp.117–118: unreadable times act as absent and cannot create a deadline.
func TestKernelUnreadableTimesLeaveContentUnbounded(t *testing.T) {
	for i, doc := range []string{
		`<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><descriptorBase><descriptor id="d" explicitDur="10f"/></descriptorBase></head><body id="main"><media id="v" src="v.mp4" descriptor="d"/></body></ncl>`,
		`<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="main"><media id="v" src="v.mp4"><area id="seg" begin="5s" end="x"/></media></body></ncl>`,
	} {
		s := actAt(t, openContractBundle(t, doc), 0, boundary.Act{Action: boundary.Start, Path: "v"})
		s = seekV(t, s, 0, "7")
		s, _ = kernel.AdvanceTo(s, at(100))
		wantPresentationOfV(t, s, "occurring", "with no readable duration")
		if i == 1 {
			if got := segState(s); got != "occurring" {
				t.Fatalf("unbounded seg = %s, want occurring", got)
			}
		}
		if got := s.Property("v", "currentTime"); got != "107" {
			t.Fatalf("currentTime = %s, want 107", got)
		}
	}
}
