package displayhold

import (
	"fmt"
	"math"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/kernel/view"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
	"time"
)

func (s *State) timing(v view.Presentation, kernel view.Kernel, k boundary.DisplayTiming) []boundary.Request {
	event, report := k.Event, k.Report
	if event.EventClass != boundary.PresentationEvent || event.InterfaceID != "" {
		return nil
	}
	object := event.ComponentPath
	if report.Occurrence != v.OccurrencesOfEvent(object, document.EventKey{EventType: document.EventTypePresentation}) {
		return []boundary.Request{boundary.Diagnosed{Diagnostic: diagnostic.DisplayReportIgnored.New(object, fmt.Sprintf("%s of occurrence %d ignored: its presentation has another occurrence", report.Report, report.Occurrence))}}
	}
	switch report.Report {
	case boundary.DisplayBegan:
		return Handle(v, kernel, s, boundary.PendingStartReported{Object: object, Report: report})
	case boundary.Stalled:
		if _, waiting := s.held[object]; waiting || !s.PlayerLoads(v, object) || !s.holdable(v, object) {
			return nil
		}
		_, raised := s.await(v, boundary.ShownAwaited{Object: object, Report: boundary.Playing})
		return append(raised, boundary.CauseReached{Object: object})
	case boundary.Seeked, boundary.Resumed, boundary.Playing:
		return Handle(v, kernel, s, boundary.ShownReported{Object: object, Report: report})
	}
	return nil
}
func (s *State) position(v view.Presentation, kernel view.Kernel, object string, report boundary.DisplayReport, start bool, raised []boundary.Request) (*float64, []boundary.Request) {
	raised = append(raised, boundary.CauseReached{Object: object})
	if report.CurrentTime == nil {
		return nil, raised
	}
	shown := *report.CurrentTime
	delay := v.Now().Sub(time.UnixMilli(report.ShownAt))
	if delay < 0 || delay > time.Second {
		raised = append(raised, boundary.Diagnosed{Diagnostic: diagnostic.DisplayClockSkew.New(object, fmt.Sprintf("%s arrived %v after it was shown; timing it from its arrival", report.Report, delay))})
	} else {
		shown += delay.Seconds()
	}
	authored := kernel.Playhead(object, v.Now()).Position
	what := report.Report
	if start {
		p := s.starts[object]
		authored = kernel.StartFrom(object, boundary.ContentFacts{Path: p.Path, Main: v.MainEvent(p.Path), ExplicitDur: v.Property(p.Path, "explicitDur")})
		what = "START"
	}
	if (start || report.Report != boundary.Playing) && math.Abs(shown-authored) > 0.1 {
		raised = append(raised, boundary.Diagnosed{Diagnostic: diagnostic.DisplayPositionGap.New(object, fmt.Sprintf("shows %.3fs for its %s at %.3fs", shown, what, authored))})
	}
	return &shown, raised
}
