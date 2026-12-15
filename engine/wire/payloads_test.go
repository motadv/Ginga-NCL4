package wire

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPayloadsMarshalToTheirExamples(t *testing.T) {
	cases := map[string]any{
		"report.json":             EventNotification{Transition: TransitionStops},
		"preparation.json":        EventNotification{Transition: TransitionStops},
		"preparation-aborts.json": EventNotification{Transition: TransitionAborts},
		"display-began.json":      shownReport(DisplayBegan, 2.5),
		"seeked.json":             shownReport(Seeked, 12.5),
		"resumed.json":            shownReport(Resumed, 4.25),
		"stalled.json":            shownReport(Stalled, 6),
		"playing.json":            shownReport(Playing, 6),
		"key-press.json":          EventNotification{Transition: TransitionStarts, Key: "CURSOR_DOWN"},
		"key-release.json":        EventNotification{Transition: TransitionStops, Key: "CURSOR_DOWN"},
		"recognition.json":        EventNotification{Transition: TransitionStarts, Key: "wave"},
		"edit-result.json":        EditResult{ID: "7", Scope: ScopeDocument, Command: CommandSetPropertyValue, Outcome: OutcomeScheduled, At: 1767225602500},
		"change.json": Change{From: map[string]any{"fraction": 0.02, "px": 0}, To: map[string]any{"fraction": 0.51, "px": 0},
			StartedAt: 1767225600000, Duration: 2, Steps: []float64{0.25}},
		"display.json": DisplayRecord{ID: "player-1", Screen: Screen{Width: 1280, Height: 720}},
		"canvas.json": CanvasBatch{Width: 300, Height: 100, Ops: []CanvasOp{
			{Canvas: 0, Op: CanvasAttrColor, Args: []any{255, 0, 0, 255}},
			{Canvas: 0, Op: CanvasDrawRect, Args: []any{"fill", 0, 0, 300, 100}},
			{Canvas: 1, Op: CanvasNew, Args: []any{40, 20}},
			{Canvas: 0, Op: CanvasCompose, Args: []any{10, 10, 1, 0, 0, 40, 20}},
		}},
		"canvas-read.json": CanvasRead{ID: "3", Width: 300, Height: 100, Canvas: 0, Op: CanvasMeasureText, Args: []any{"Hello"},
			Ops: []CanvasOp{{Canvas: 0, Op: CanvasAttrFont, Args: []any{"Tiresias", 20, ""}}}},
		"canvas-answer.json": CanvasAnswer{ID: "3", Values: []any{48, 23}},
		"reaction-metric.json": ReactionMetric{App: "app-video-01", Kind: MetricReaction, Ref: "CURSOR_DOWN",
			Now: 1767225600000, StartedAt: 1767225600001, SteppedAt: 1767225600003, EndedAt: 1767225600004, Messages: 3,
			Work: Work{LinksChecked: 2, LinksFired: 1, Transitions: 2, FollowUps: 1}},
		"timer-metric.json": ReactionMetric{App: "app-video-01", Kind: MetricReaction,
			Ref: TimerRef{Timer: "link-delay", Owner: "menu/l3"},
			Now: 1767225602000, StartedAt: 1767225602002, SteppedAt: 1767225602003, EndedAt: 1767225602005, Messages: 1,
			Work: Work{Transitions: 1}},
		"load-metric.json": LoadMetric{App: "app-video-01", Kind: MetricLoad, Ref: "main.ncl",
			StartedAt: 1767225599000, FetchedAt: 1767225599020, ParsedAt: 1767225599030, ValidatedAt: 1767225599045,
			BoundAt: 1767225599047, EndedAt: 1767225599050},
	}
	for file, payload := range cases {
		t.Run(file, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", file))
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.MarshalIndent(payload, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if string(got)+"\n" != string(want) {
				t.Errorf("%s marshals to\n%s\nwant\n%s", file, got, want)
			}
		})
	}
}

func shownReport(report string, currentTime float64) DisplayNotification {
	return DisplayNotification{Report: report, Occurrence: 2, CurrentTime: ptrTo(currentTime),
		ShownAt: 1767225600310, SentAt: 1767225600312}
}

func ptrTo[T any](v T) *T { return &v }
