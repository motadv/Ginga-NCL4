package wire

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDisplayTopicNamesItsPlayer(t *testing.T) {
	topics := NewTopics("svc", "app")
	topic := topics.DisplayTopic("player-1")
	if want := "aop/svc/display/player-1"; topic != want {
		t.Errorf("DisplayTopic = %q, want %q", topic, want)
	}
	if id, ok := topics.ParseDisplayTopic(topic); !ok || id != "player-1" {
		t.Errorf("ParseDisplayTopic(%q) = %q, %v, want player-1", topic, id, ok)
	}
	for _, other := range []string{"aop/svc/display", "aop/svc/display/a/b", "aop/other/display/player-1", "aop/svc/display/player-1/screen"} {
		if _, ok := topics.ParseDisplayTopic(other); ok {
			t.Errorf("ParseDisplayTopic accepted %q", other)
		}
	}
}

func TestCanvasTopicsFollowThePerNodeGolden(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "canvas-topics.json"))
	if err != nil {
		t.Fatal(err)
	}
	var example struct{ Service, App, Path, Drawing, Read, Answer string }
	if err := json.Unmarshal(raw, &example); err != nil {
		t.Fatal(err)
	}
	topics := NewTopics(example.Service, example.App)
	for got, want := range map[string]string{
		topics.CanvasTopic(example.Path):       example.Drawing,
		topics.CanvasReadTopic(example.Path):   example.Read,
		topics.CanvasAnswerTopic(example.Path): example.Answer,
	} {
		if got != want {
			t.Errorf("canvas topic = %q, want %q", got, want)
		}
	}
	if path, ok := topics.ParseCanvasAnswer(example.Answer); !ok || path != example.Path {
		t.Errorf("ParseCanvasAnswer = %q, %v, want %q", path, ok, example.Path)
	}
	if !heard(topics.InboundPatterns(), example.Answer) {
		t.Error("InboundPatterns lacks nested canvas answers")
	}
	for _, topic := range []string{example.Drawing, example.Read, "aop/svc/app/doc/menu%2Flua/canvas/answer", "aop/svc/app/doc/show//lua/canvas/answer"} {
		if topics.IsCanvasAnswer(topic) {
			t.Errorf("accepted canvas answer %q", topic)
		}
	}
}

func TestTopicsAreScopedToIdentity(t *testing.T) {
	a := NewTopics("svcA", "app")
	b := NewTopics("svcB", "app")
	if a.Of(NodeTopic{Node: "m1", Event: PresentationEvent, Leaf: LeafActionNotification}) == b.Of(NodeTopic{Node: "m1", Event: PresentationEvent, Leaf: LeafActionNotification}) {
		t.Errorf("topics for different services collide: %q", a.Of(NodeTopic{Node: "m1", Event: PresentationEvent, Leaf: LeafActionNotification}))
	}
	if got, want := b.Of(NodeTopic{Node: "m1", Event: PresentationEvent, Leaf: LeafActionNotification}), "aop/svcB/app/doc/m1/presentationEvent/actionNotification"; got != want {
		t.Errorf("CommandTopic = %q, want %q", got, want)
	}
}

func TestMultimodalPrefixIsServiceScoped(t *testing.T) {
	topics := NewTopics("svc", "app")

	if got, want := topics.MultimodalPrefix(), "aop/svc/multimodal"; got != want {
		t.Errorf("MultimodalPrefix() = %q, want %q", got, want)
	}

	sameService := NewTopics("svc", "otherApp")
	if got, want := sameService.MultimodalPrefix(), topics.MultimodalPrefix(); got != want {
		t.Errorf("MultimodalPrefix() varies with app: %q vs %q", got, want)
	}
	for _, pattern := range sameService.MultimodalPatterns() {
		if strings.Contains(pattern, "otherApp") {
			t.Errorf("MultimodalPatterns() leaks app_id: %q", pattern)
		}
	}

	otherService := NewTopics("svcB", "app")
	if otherService.MultimodalPrefix() == topics.MultimodalPrefix() {
		t.Errorf("multimodal prefixes for different services collide: %q", topics.MultimodalPrefix())
	}
}

func TestNotificationsAreNeverRetained(t *testing.T) {
	if RetainNotification {
		t.Error("RetainNotification = true; a recognition is an instant, not durable state")
	}
}

func TestMetricsTopicIsServiceScopedAndNotInbound(t *testing.T) {
	if got, want := MetricsTopic("svc"), "aop/svc/metrics"; got != want {
		t.Errorf("MetricsTopic(svc) = %q, want %q", got, want)
	}
	topics := NewTopics("svc", "app")
	if _, ok := topics.ParseRecognitionTopic(MetricsTopic("svc")); ok {
		t.Error("ParseRecognitionTopic accepted the metrics topic")
	}
	if slices.Contains(topics.InboundPatterns(), MetricsTopic("svc")) {
		t.Error("InboundPatterns() holds the metrics topic")
	}
}

func TestInboundPatternsHearThePlayersDisplayRecord(t *testing.T) {
	topics := NewTopics("svc", "app")
	if inbound := topics.InboundPatterns(); !slices.Contains(inbound, topics.DisplayPattern()) {
		t.Errorf("InboundPatterns() = %q, want the Player's Display record", inbound)
	}
}

func TestLaunchTopicsMatchTheirExample(t *testing.T) {
	var example struct{ Service, App, CurrentApp, Path, Doc, Edit string }
	raw, err := os.ReadFile(filepath.Join("testdata", "launch-topics.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &example); err != nil {
		t.Fatal(err)
	}
	if got := CurrentAppTopic(example.Service); got != example.CurrentApp {
		t.Errorf("CurrentAppTopic(%q) = %q, want %q", example.Service, got, example.CurrentApp)
	}
	if got := AppPathTopic(example.Service, example.App); got != example.Path {
		t.Errorf("AppPathTopic(%q, %q) = %q, want %q", example.Service, example.App, got, example.Path)
	}
	topics := NewTopics(example.Service, example.App)
	if got := topics.Prefix(); got != example.Doc {
		t.Errorf("Prefix() = %q, want %q", got, example.Doc)
	}
	if got := topics.EditTopic(); got != example.Edit {
		t.Errorf("EditTopic() = %q, want %q", got, example.Edit)
	}
}

func TestReportPatternsHearEveryDepthUpToTheCap(t *testing.T) {
	topics := NewTopics("svc", "app")
	patterns := topics.ReportPatterns()
	for _, leaf := range []string{LeafEventNotification, LeafDisplayNotification} {
		for depth := 3; depth <= ReportDepth; depth++ {
			topic := "aop/svc/app/doc" + strings.Repeat("/n", depth-1) + "/" + leaf
			if !heard(patterns, topic) {
				t.Errorf("no report pattern hears %q", topic)
			}
		}
		if deeper := "aop/svc/app/doc" + strings.Repeat("/n", ReportDepth) + "/" + leaf; heard(patterns, deeper) {
			t.Errorf("a report pattern hears %q, past the cap of %d levels", deeper, ReportDepth)
		}
	}
	for _, echo := range []string{"aop/svc/app/doc/show/v/presentationEvent/state", "aop/svc/app/doc/show/v/presentationEvent/actionNotification",
		"aop/svc/app/doc/nodes", "aop/svc/app/doc/keyEvent/eventNotification"} {
		if heard(patterns, echo) {
			t.Errorf("a report pattern hears %q", echo)
		}
	}
}

func TestReportTopicsMatchTheirExample(t *testing.T) {
	var example struct{ Service, App, Node, End, Preparation, Display, Key, Recognition string }
	raw, err := os.ReadFile(filepath.Join("testdata", "report-topics.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &example); err != nil {
		t.Fatal(err)
	}
	topics := NewTopics(example.Service, example.App)
	built := map[string]string{
		example.End:         topics.Of(NodeTopic{Node: example.Node, Event: PresentationEvent, Leaf: LeafEventNotification}),
		example.Preparation: topics.Of(NodeTopic{Node: example.Node, Event: PreparationEvent, Leaf: LeafEventNotification}),
		example.Display:     topics.Of(NodeTopic{Node: example.Node, Event: PresentationEvent, Leaf: LeafDisplayNotification}),
		example.Key:         topics.KeyEventTopic(),
		example.Recognition: topics.RecognitionTopic(HandPoseRecognitionEvent),
	}
	for want, got := range built {
		if got != want {
			t.Errorf("built %q, want %q", got, want)
		}
		if !heard(topics.InboundPatterns(), want) {
			t.Errorf("InboundPatterns() do not hear %q", want)
		}
	}
	if class, ok := topics.ParseRecognitionTopic(example.Recognition); !ok || class != HandPoseRecognitionEvent {
		t.Errorf("ParseRecognitionTopic(%q) = %q, %v; want %q", example.Recognition, class, ok, HandPoseRecognitionEvent)
	}
}

func TestParseRecognitionTopicRejects(t *testing.T) {
	topics := NewTopics("svc", "app")
	cases := map[string]string{
		"a document topic":       "aop/svc/app/doc/videoMain/presentationEvent/eventNotification",
		"another service":        "aop/other/multimodal/handPoseRecognitionEvent/eventNotification",
		"an unknown event class": "aop/svc/multimodal/eyeGazeEvent/eventNotification",
		"an app-scoped topic":    "aop/svc/app/multimodal/handPoseRecognitionEvent/eventNotification",
		"today's leaf":           "aop/svc/multimodal/handPoseRecognitionEvent/stateNotification",
		"a missing segment":      "aop/svc/multimodal/handPoseRecognitionEvent",
		"an extra segment":       "aop/svc/multimodal/handPoseRecognitionEvent/extra/eventNotification",
		"the bare branch":        "aop/svc/multimodal",
	}
	for name, topic := range cases {
		if class, ok := topics.ParseRecognitionTopic(topic); ok {
			t.Errorf("ParseRecognitionTopic(%q) accepted %s, decoding to %q", topic, name, class)
		}
	}
}

func TestInboundPatternsHearKeysAndNotTheFocus(t *testing.T) {
	topics := NewTopics("svc", "app")
	if got, want := topics.KeyEventTopic(), "aop/svc/app/doc/keyEvent/eventNotification"; got != want {
		t.Errorf("KeyEventTopic() = %q, want %q", got, want)
	}
	inbound := topics.InboundPatterns()
	if !slices.Contains(inbound, topics.KeyEventTopic()) || heard(inbound, topics.Of(NodeTopic{Node: "show/video", Leaf: LeafFocus})) {
		t.Errorf("InboundPatterns() = %q, want the keyEvent topic and not the focus", inbound)
	}
	if len(inbound) != len(topics.ReportPatterns())+4+len(topics.CanvasAnswerPatterns())+len(topics.MultimodalPatterns()) {
		t.Errorf("InboundPatterns() = %q, want reports, keys, Display records, edits, device lists, canvas answers and recognitions", inbound)
	}
}

// heard matches a topic against MQTT filters with single-level wildcards (MQTT 3.1.1 §4.7.1.3).
func heard(patterns []string, topic string) bool {
	return slices.ContainsFunc(patterns, func(pattern string) bool {
		filter, levels := strings.Split(pattern, "/"), strings.Split(topic, "/")
		if len(filter) != len(levels) {
			return false
		}
		for i, f := range filter {
			if f != "+" && f != levels[i] {
				return false
			}
		}
		return true
	})
}
