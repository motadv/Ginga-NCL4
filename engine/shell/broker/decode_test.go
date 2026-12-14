package broker_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/broker"
	"ncl4/engine/wire"
)

type reportTopics struct{ Service, App, Node, End, Preparation, Display, Key, Recognition string }

func readReportTopics(t *testing.T) reportTopics {
	t.Helper()
	var example reportTopics
	if err := json.Unmarshal(golden(t, "report-topics.json"), &example); err != nil {
		t.Fatal(err)
	}
	return example
}

func golden(t *testing.T, file string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "wire", "testdata", file))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// publishedNodeList is the adapter after it sent the example's node list, which report topics parse against.
func publishedNodeList(t *testing.T, example reportTopics) broker.Adapter {
	t.Helper()
	adapter := broker.New(&capturingTransport{})
	err := adapter.PublishBatch(boundary.Batch{App: boundary.AppID{Service: example.Service, ID: example.App}, Messages: []boundary.Message{
		boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafNodes}, Value: []boundary.NodeEntry{
			{Path: "show", Type: "body"}, {Path: "menu", Type: "context"}, {Path: "menu/video1", Type: "media", MIME: "video/mp4"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return adapter
}

func TestEveryReportDecodesOnItsTopic(t *testing.T) {
	example := readReportTopics(t)
	topics := publishedNodeList(t, example).Topics(example.Service, example.App)
	presentation := boundary.AutonomousEvent{ComponentPath: "menu/video1", EventClass: boundary.PresentationEvent}
	preparation := boundary.AutonomousEvent{ComponentPath: "menu/video1", EventClass: boundary.PreparationEvent}
	shown := func(report string, currentTime float64) boundary.DisplayTiming {
		return boundary.DisplayTiming{Event: presentation, Report: boundary.DisplayReport{Report: report, Occurrence: 2,
			CurrentTime: &currentTime, ShownAt: 1767225600310, SentAt: 1767225600312}}
	}
	cases := []struct {
		file, topic string
		want        boundary.InputBody
	}{
		{"report.json", example.End, boundary.PlayerReport{Event: presentation,
			Report: boundary.Report{State: boundary.StateSleeping, Transition: "stops"}}},
		{"preparation.json", example.Preparation, boundary.PlayerReport{Event: preparation,
			Report: boundary.Report{State: boundary.StateSleeping, Transition: "stops"}}},
		{"preparation-aborts.json", example.Preparation, boundary.PlayerReport{Event: preparation,
			Report: boundary.Report{State: boundary.StateSleeping, Transition: boundary.TransitionAborts}}},
		{"display-began.json", example.Display, shown(boundary.DisplayBegan, 2.5)},
		{"seeked.json", example.Display, shown(boundary.Seeked, 12.5)},
		{"resumed.json", example.Display, shown(boundary.Resumed, 4.25)},
		{"stalled.json", example.Display, shown(boundary.Stalled, 6)},
		{"playing.json", example.Display, shown(boundary.Playing, 6)},
		{"key-press.json", example.Key, boundary.KeyReport{Key: "CURSOR_DOWN", Type: boundary.KeyPress}},
		{"key-release.json", example.Key, boundary.KeyReport{Key: "CURSOR_DOWN", Type: boundary.KeyRelease}},
		{"recognition.json", example.Recognition, boundary.Recognition{Class: boundary.HandPoseRecognitionEvent, Key: "wave",
			Transition: boundary.TransitionStarts}},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			got := topics.Decode(c.topic, golden(t, c.file))
			want := boundary.Received{App: boundary.AppID{Service: example.Service, ID: example.App}, Ref: c.topic, Event: c.want}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Decode(%s) = %+v, want %+v", c.topic, got, want)
			}
		})
	}
}

func TestAReportOutsideThePublishedNodeListIsDropped(t *testing.T) {
	example := readReportTopics(t)
	adapter := broker.New(&capturingTransport{})
	if got := adapter.Topics(example.Service, example.App).Decode(example.End, golden(t, "report.json")); got != nil {
		t.Errorf("Decode before any node list = %+v, want nothing", got)
	}
	topics := publishedNodeList(t, example).Topics(example.Service, example.App)
	for _, topic := range []string{
		"aop/" + example.Service + "/" + example.App + "/doc/show/ghost/clip/presentationEvent/eventNotification",
		"aop/" + example.Service + "/" + example.App + "/doc/show/menu/video1/presentationEvent/state",
		"aop/" + example.Service + "/" + example.App + "/doc/show/menu/video1/selectionEvent/ENTER/eventNotification",
	} {
		if got := topics.Decode(topic, golden(t, "report.json")); got != nil {
			t.Errorf("Decode(%s) = %+v, want nothing", topic, got)
		}
	}
	if got := topics.Decode(example.End, []byte(`{"transition":"flies"}`)); got != nil {
		t.Errorf("Decode of an unknown transition = %+v, want nothing", got)
	}
	if got := topics.Decode(example.Recognition, []byte(`not json`)); got != nil {
		t.Errorf("Decode of a malformed Recognition = %+v, want nothing", got)
	}
}

func TestWithdrawingTheNodeListStopsItsReports(t *testing.T) {
	example := readReportTopics(t)
	adapter := publishedNodeList(t, example)
	app := boundary.AppID{Service: example.Service, ID: example.App}
	err := adapter.PublishBatch(boundary.Batch{App: app, Messages: []boundary.Message{
		boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafNodes}}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := adapter.Topics(example.Service, example.App).Decode(example.End, golden(t, "report.json")); got != nil {
		t.Errorf("Decode after the node list was withdrawn = %+v, want nothing", got)
	}
}

func TestPublishedInterfacesDisambiguateReportsAfterANodeListEdit(t *testing.T) {
	example := readReportTopics(t)
	adapter := publishedNodeList(t, example)
	app := boundary.AppID{Service: example.Service, ID: example.App}
	err := adapter.PublishBatch(boundary.Batch{App: app, Messages: []boundary.Message{
		boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafInterfaces, Path: example.Node}, Value: []boundary.InterfaceEntry{
			{ID: "selectionEvent", Kind: boundary.InterfaceArea},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	assertReport := func() {
		t.Helper()
		topics := adapter.Topics(example.Service, example.App)
		topic := topics.Of(wire.NodeTopic{Node: example.Node, Interface: "selectionEvent", Event: wire.PresentationEvent, Leaf: wire.LeafEventNotification})
		got := topics.Decode(topic, golden(t, "report.json"))
		want := boundary.Received{App: app, Ref: topic, Event: boundary.PlayerReport{
			Event:  boundary.AutonomousEvent{ComponentPath: "menu/video1", InterfaceID: "selectionEvent", EventClass: boundary.PresentationEvent},
			Report: boundary.Report{State: boundary.StateSleeping, Transition: boundary.TransitionStops},
		}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("declared interface report = %#v, want %#v", got, want)
		}
	}
	assertReport()
	err = adapter.PublishBatch(boundary.Batch{App: app, Messages: []boundary.Message{
		boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafNodes}, Value: []boundary.NodeEntry{
			{Path: "show", Type: "body"}, {Path: "menu", Type: "context"},
			{Path: "menu/video1", Type: "media", MIME: "video/mp4"}, {Path: "added", Type: "context"},
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	assertReport()
}
