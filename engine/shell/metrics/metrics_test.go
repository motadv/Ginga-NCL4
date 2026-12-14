package metrics_test

import (
	"reflect"
	"testing"
	"time"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/shell/metrics"
)

func TestReactionCountsDebugDiagnosticsByCodeAndKeepsTheShellsStamps(t *testing.T) {
	now := time.UnixMilli(123)
	ignored := diagnostic.TransitionIgnored.New("video", "no transition from sleeping")
	r := boundary.Reaction{
		Now: now, Cause: boundary.Cause{Input: "CURSOR_DOWN"},
		Work: boundary.Work{Transitions: 3}, Diagnostics: []diagnostic.Diagnostic{ignored, ignored},
	}
	m := metrics.Reaction("app", r, 2, now.Add(time.Millisecond), now.Add(3*time.Millisecond), now.Add(5*time.Millisecond))
	if m.App != "app" || m.Ref != "CURSOR_DOWN" || m.Now != 123 || m.StartedAt != 124 || m.SteppedAt != 126 ||
		m.EndedAt != 128 || m.Messages != 2 || m.Transitions != 3 {
		t.Errorf("Metric = %+v, want the given app, cause, stamps and counts", m)
	}
	want := &boundary.MetricDiagnostics{Debug: map[string]int{"transition-ignored": 2}}
	if !reflect.DeepEqual(m.Diagnostics, want) {
		t.Errorf("Diagnostics = %+v, want %+v", m.Diagnostics, want)
	}
}
