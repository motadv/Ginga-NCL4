package conformance_test

import (
	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"testing"
)

func wantTimingDiagnostic(t *testing.T, out boundary.Output, code string, level diagnostic.Severity, subject string) {
	t.Helper()
	for _, b := range out.Batches {
		if b.Reaction == nil {
			continue
		}
		for _, d := range b.Reaction.Diagnostics {
			if d.Code.String() == code && d.Severity == level && d.Subject == subject {
				return
			}
		}
	}
	t.Fatalf("no %s %s Diagnostic for %s in %#v", level, code, subject, out.Batches)
}

// A.4.2.11 p.185: an out-of-range attribution is ignored and explained to the author.
func TestKernelIgnoredSeekIsDiagnosed(t *testing.T) {
	s := actAt(t, openContractBundle(t, boundedDoc), 0, boundary.Act{Action: boundary.Start, Path: "v"})
	_, out := kernel.Handle(s, boundary.Input{At: at(2), Body: boundary.Act{Action: boundary.Set, Path: "v", Interface: "currentTime", Value: "11"}})
	wantTimingDiagnostic(t, out, "seek-ignored", diagnostic.Warn, "v.currentTime")
}

// main-player-timing: unmatched reports are Debug, missing reports use Warn backstops.
func TestKernelDisplayReportsAndBackstopsAreDiagnosed(t *testing.T) {
	s := startedBeforeThePlayer(t)
	_, out := kernel.Handle(s, boundary.Input{At: at(1), Body: displayBegan(3)})
	wantTimingDiagnostic(t, out, "display-report-ignored", diagnostic.Debug, "v")
	_, out = kernel.AdvanceTo(s, at(5))
	wantTimingDiagnostic(t, out, "display-backstop", diagnostic.Warn, "v")
	s = seekV(t, shownOnThePlayer(t), 1, "4")
	_, out = kernel.Handle(s, boundary.Input{At: at(2), Body: shownReport(boundary.Resumed, 4, 2)})
	wantTimingDiagnostic(t, out, "display-report-ignored", diagnostic.Debug, "v")
	_, out = kernel.AdvanceTo(s, at(6))
	wantTimingDiagnostic(t, out, "display-backstop", diagnostic.Warn, "v")
}

// main-player-timing: implausible clock gaps use arrival; the author's position still classifies anchors.
func TestKernelDisplayClockSkewIsDiagnosedAndUsesArrival(t *testing.T) {
	for _, shownAt := range []float64{2.05, 0.5} {
		s := startedBeforeThePlayer(t)
		r := shownReport(boundary.DisplayBegan, 2, shownAt)
		s, out := kernel.Handle(s, boundary.Input{At: at(2), Body: r})
		wantTimingDiagnostic(t, out, "display-clock-skew", diagnostic.Warn, "v")
		if got := s.Property("v", "currentTime"); got != "2" {
			t.Fatalf("currentTime = %s, want 2", got)
		}
	}
}

// main-player-timing: only a displayed gap larger than 100 ms warrants a warning.
func TestKernelDisplayPositionGapThreshold(t *testing.T) {
	for _, tc := range []struct {
		shown float64
		warns bool
	}{{1.7, true}, {2.15, true}, {1.95, false}, {2.08, false}} {
		s := actAt(t, startedBeforeThePlayer(t), 0, boundary.Act{Action: boundary.Set, Path: "v", Interface: "currentTime", Value: "2"})
		_, out := kernel.Handle(s, boundary.Input{At: at(1), Body: shownReport(boundary.DisplayBegan, tc.shown, 1)})
		found := false
		for _, b := range out.Batches {
			if b.Reaction != nil {
				for _, d := range b.Reaction.Diagnostics {
					found = found || d.Code.String() == "display-position-gap"
				}
			}
		}
		if found != tc.warns {
			t.Errorf("shown %g: warning = %v, want %v", tc.shown, found, tc.warns)
		}
	}
}
