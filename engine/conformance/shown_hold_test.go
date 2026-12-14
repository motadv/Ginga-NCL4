package conformance_test

import (
	"testing"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
)

// shownOnThePlayer starts v while the Player is there, and its display begins at 0, so v occurs from position 0.
func shownOnThePlayer(t *testing.T) kernel.State {
	t.Helper()
	s := step(t, openContractBundle(t, contentDoc), 0, boundary.DisplayPresent{ID: "player-1", Screen: boundary.Screen{Width: 1280, Height: 720}})
	s = actAt(t, s, 0, boundary.Act{Action: boundary.Start, Path: "v"})
	s = step(t, s, 0, displayBegan(0))
	wantPresentationOfV(t, s, "occurring", "once its display began")
	return s
}

// shownReport is the Player's report that v shows position at the instant shown, at occurrence 0.
func shownReport(report string, position, shown float64) boundary.DisplayTiming {
	return boundary.DisplayTiming{
		Event:  boundary.AutonomousEvent{ComponentPath: "v", EventClass: boundary.PresentationEvent},
		Report: boundary.DisplayReport{Report: report, CurrentTime: &position, ShownAt: at(shown).UnixMilli(), SentAt: at(shown).UnixMilli()},
	}
}

func seekV(t *testing.T, s kernel.State, seconds float64, to string) kernel.State {
	t.Helper()
	return actAt(t, s, seconds, boundary.Act{Action: boundary.Set, Path: "v", Interface: "currentTime", Value: to})
}

func wantSegAt(t *testing.T, s kernel.State, seconds float64, want string) kernel.State {
	t.Helper()
	s, _ = kernel.AdvanceTo(s, at(seconds))
	if got := segState(s); got != want {
		t.Fatalf("seg is %s at %gs, want %s", got, seconds, want)
	}
	return s
}

// A.4.2.11, main-player-timing: a seek places the playhead at the authored target, which holds until the Player shows it.
func TestKernelSeekHoldsThePlayheadUntilSeeked(t *testing.T) {
	s := seekV(t, shownOnThePlayer(t), 1, "4")
	wantContentDue(t, s, at(6))
	s = wantSegAt(t, s, 5.9, "sleeping")
	if got := s.Property("v", "currentTime"); got != "4" {
		t.Fatalf("currentTime while the seek is held = %s, want 4", got)
	}
	s = step(t, s, 5.9, shownReport(boundary.Seeked, 4, 5.9))
	wantSegAt(t, s, 6.85, "sleeping")
	wantSegAt(t, s, 6.9, "occurring")
}

// main-player-timing: a report of a later position times the area's begin from it, and classifies nothing on its own.
func TestKernelShownPositionTimesTheEdgesWithoutStartingThem(t *testing.T) {
	s := seekV(t, shownOnThePlayer(t), 1, "4")
	s = step(t, s, 2, shownReport(boundary.Seeked, 6, 2))
	if got := segState(s); got != "sleeping" {
		t.Fatalf("seg is %s once the Player shows a position inside it, want sleeping: only the playhead starts it", got)
	}
	wantSegAt(t, s, 2, "occurring")
}

// main-player-timing: a report the wait does not name, or of another occurrence, times nothing.
func TestKernelShownWaitIgnoresAStaleReport(t *testing.T) {
	s := seekV(t, shownOnThePlayer(t), 1, "4")
	s = step(t, s, 2, shownReport(boundary.Resumed, 4, 2))
	stale := shownReport(boundary.Seeked, 4, 2)
	stale.Report.Occurrence = 3
	s = step(t, s, 2, stale)
	wantSegAt(t, s, 5.9, "sleeping")
}

// main-player-timing: with no seeked, the backstop runs the playhead on the Engine's clock from the target.
func TestKernelShownWaitBackstopRunsThePlayhead(t *testing.T) {
	s := seekV(t, shownOnThePlayer(t), 1, "4")
	s = wantSegAt(t, s, 6.9, "sleeping")
	wantSegAt(t, s, 7, "occurring")
}

// main-player-timing: once the Player leaves, the held playhead runs on the Engine's clock at once.
func TestKernelPlayerDepartureReleasesTheHeldPlayhead(t *testing.T) {
	s := seekV(t, shownOnThePlayer(t), 1, "4")
	s = step(t, s, 2, boundary.DisplayLeft{ID: "player-1"})
	wantContentDue(t, s, at(3))
}

// main-player-timing: a resume holds the playhead until the Player says the content plays again.
func TestKernelResumeHoldsThePlayheadUntilResumed(t *testing.T) {
	s := shownOnThePlayer(t)
	s = actAt(t, s, 1, boundary.Act{Action: boundary.Pause, Path: "v"})
	s = actAt(t, s, 2, boundary.Act{Action: boundary.Resume, Path: "v"})
	wantContentDue(t, s, at(7))
	s = step(t, s, 3, shownReport(boundary.Resumed, 1, 3))
	wantContentDue(t, s, at(7))
}

// main-player-timing: a stall holds the playhead with no backstop, until the content plays again.
func TestKernelStallHoldsThePlayheadUntilPlaying(t *testing.T) {
	s := shownOnThePlayer(t)
	s = step(t, s, 1, shownReport(boundary.Stalled, 1, 1))
	wantContentDue(t, s, time.Time{})
	s = wantSegAt(t, s, 30, "sleeping")
	s = step(t, s, 30, shownReport(boundary.Playing, 1, 30))
	wantContentDue(t, s, at(34))
}

// main-player-timing: a pause ends the wait, so a late seeked does not move the paused playhead.
func TestKernelPauseDropsTheShownWait(t *testing.T) {
	s := seekV(t, shownOnThePlayer(t), 1, "4")
	s = actAt(t, s, 2, boundary.Act{Action: boundary.Pause, Path: "v"})
	s = step(t, s, 3, shownReport(boundary.Seeked, 4, 3))
	s = wantSegAt(t, s, 20, "sleeping")
	if got := s.Property("v", "currentTime"); got != "4" {
		t.Fatalf("paused currentTime after a late seeked = %s, want 4", got)
	}
	s = actAt(t, s, 20, boundary.Act{Action: boundary.Resume, Path: "v"})
	s = step(t, s, 21, shownReport(boundary.Resumed, 4, 21))
	wantContentDue(t, s, at(22))
}

// A copy keeps the held playhead, so releasing one leaves the other held.
func TestKernelShownWaitStaysOnItsSideOfACopy(t *testing.T) {
	s := seekV(t, shownOnThePlayer(t), 1, "4")
	c := s.Copy()
	c = step(t, c, 2, shownReport(boundary.Seeked, 4, 2))
	wantContentDue(t, c, at(3))
	wantContentDue(t, s, at(6))
	s = step(t, s, 2, shownReport(boundary.Seeked, 4, 2))
	if !s.Same(c) {
		t.Fatalf("the two differ at %s", s.Diff(c))
	}
}

// A.3.9 p.127, main-player-timing: reports from a completed occurrence cannot time the next one.
func TestKernelCompletedOccurrencesCannotReleaseDisplayHolds(t *testing.T) {
	for _, kind := range []string{boundary.Stalled, boundary.Seeked, boundary.Resumed, boundary.Playing} {
		t.Run(kind, func(t *testing.T) {
			s := shownOnThePlayer(t)
			s = actAt(t, s, 0, boundary.Act{Action: boundary.Stop, Path: "v"})
			s = actAt(t, s, 0, boundary.Act{Action: boundary.Start, Path: "v"})
			s = step(t, s, 0, displayBegan(1))
			want := "1"
			switch kind {
			case boundary.Seeked:
				s = seekV(t, s, 1, "4")
				want = "4"
			case boundary.Resumed:
				s = actAt(t, s, 1, boundary.Act{Action: boundary.Pause, Path: "v"})
				s = actAt(t, s, 1, boundary.Act{Action: boundary.Resume, Path: "v"})
			case boundary.Playing:
				r := shownReport(boundary.Stalled, 1, 1)
				r.Report.Occurrence = 1
				s = step(t, s, 1, r)
			}
			s = step(t, s, 2, shownReport(kind, 3, 2))
			s, _ = kernel.AdvanceTo(s, at(3))
			if kind == boundary.Stalled {
				want = "3"
			}
			if got := s.Property("v", "currentTime"); got != want {
				t.Fatalf("after stale %s: %s, want %s", kind, got, want)
			}
			if kind != boundary.Stalled {
				position := 1.0
				if kind == boundary.Seeked {
					position = 4
				}
				r := shownReport(kind, position, 3)
				r.Report.Occurrence = 1
				s = step(t, s, 3, r)
				s, _ = kernel.AdvanceTo(s, at(4))
				want = "2"
				if kind == boundary.Seeked {
					want = "5"
				}
				if got := s.Property("v", "currentTime"); got != want {
					t.Fatalf("after current %s: %s, want %s", kind, got, want)
				}
			}
		})
	}
}

// main-player-timing: discrete content's explicitDur keeps running through resume without waiting for a media clock.
func TestKernelDiscreteMediaResumeDoesNotHoldItsDeadline(t *testing.T) {
	doc := `<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><body id="main"><media id="v" src="v.png"/></body></ncl>`
	s := step(t, openContractBundle(t, doc), 0, boundary.DisplayPresent{ID: "player-1", Screen: boundary.Screen{Width: 1280, Height: 720}})
	s = actAt(t, s, 0, boundary.Act{Action: boundary.Start, Path: "v"})
	s = step(t, s, 0, displayBegan(0))
	s = actAt(t, s, 0, boundary.Act{Action: boundary.Set, Path: "v", Interface: "explicitDur", Value: "3s"})
	s = actAt(t, s, 0, boundary.Act{Action: boundary.Pause, Path: "v"})
	s = actAt(t, s, 0, boundary.Act{Action: boundary.Resume, Path: "v"})
	s, _ = kernel.AdvanceTo(s, at(3.01))
	wantPresentationOfV(t, s, "sleeping", "after its resumed deadline")
}
