package metrics

import (
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
)

func Reaction(app string, r boundary.Reaction, messages int, startedAt, steppedAt, endedAt time.Time) boundary.ReactionMetric {
	var ref any = r.Cause.Input
	if r.Cause.Timer != nil {
		ref = r.Cause.Timer
	}
	return boundary.ReactionMetric{
		App: app, Kind: boundary.MetricReaction, Ref: ref, Now: r.Now.UnixMilli(), StartedAt: startedAt.UnixMilli(),
		SteppedAt: steppedAt.UnixMilli(), EndedAt: endedAt.UnixMilli(), Messages: messages, Work: r.Work,
		Diagnostics: summarize(r.Diagnostics),
	}
}

func summarize(ds []diagnostic.Diagnostic) *boundary.MetricDiagnostics {
	var result boundary.MetricDiagnostics
	for _, d := range ds {
		switch d.Severity {
		case diagnostic.Warn:
			result.Warn = append(result.Warn, boundary.MetricDiagnostic{
				Code: d.Code.String(), Severity: d.Severity.String(), Norm: d.Norm, Subject: d.Subject,
				Source: d.Source, Message: d.Message, Rule: d.Rule,
			})
		case diagnostic.Debug:
			if result.Debug == nil {
				result.Debug = make(map[string]int)
			}
			result.Debug[d.Code.String()]++
		}
	}
	if len(result.Warn) == 0 && len(result.Debug) == 0 {
		return nil
	}
	return &result
}

func Load(app string, load boundary.LoadInfo, startedAt, endedAt time.Time) boundary.LoadMetric {
	return boundary.LoadMetric{
		App: app, Kind: boundary.MetricLoad, Ref: load.Main, StartedAt: startedAt.UnixMilli(), FetchedAt: load.FetchedAt.UnixMilli(),
		ParsedAt: load.ParsedAt.UnixMilli(), ValidatedAt: load.ValidatedAt.UnixMilli(),
		BoundAt: load.BoundAt.UnixMilli(), EndedAt: endedAt.UnixMilli(),
	}
}
