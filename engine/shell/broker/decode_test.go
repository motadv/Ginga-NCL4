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

// A.3.20.3: the RDM's list of a class decodes in its order, an empty payload is a class with no device, and the RDM's report on
// a remote copy is heard only from the copy's device, as the Player's is only on a node of the Base device.
func TestDeviceListsAndReportsOnRemoteCopies(t *testing.T) {
	adapter := broker.New(&capturingTransport{})
	err := adapter.PublishBatch(boundary.Batch{App: boundary.AppID{Service: "svc", ID: "app"}, Messages: []boundary.Message{
		boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafNodes}, Value: []boundary.NodeEntry{
			{Path: "show", Type: "body"}, {Path: "m", Type: "media", MIME: "image/png"},
			{Path: "mRD00", Type: "media", MIME: "image/png", Device: "vr(1)", DeviceID: "d1"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	topics := adapter.Topics("svc", "app")

	list := `[{"id":"d1","supportedTypes":["image/png"],"screenSize":"1920,1080"},{"id":"d2","supportedTypes":[]}]`
	got := topics.Decode(topics.DevicesTopic("vr"), []byte(list))
	want := boundary.DevicesChanged{Class: "vr", Devices: []boundary.RemoteDevice{
		{ID: "d1", SupportedTypes: []string{"image/png"}, ScreenSize: "1920,1080"}, {ID: "d2", SupportedTypes: []string{}}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Decode(list) = %#v, want %#v", got, want)
	}
	if got := topics.Decode(topics.DevicesTopic("vr"), nil); !reflect.DeepEqual(got, boundary.DevicesChanged{Class: "vr"}) {
		t.Fatalf("Decode(empty list) = %#v, want the class with no device", got)
	}

	copyEnd := "aop/svc/app/doc/show/mRD00/presentationEvent/eventNotification"
	baseEnd := "aop/svc/app/doc/show/m/presentationEvent/eventNotification"
	cases := []struct {
		name, topic, payload string
		heard                bool
	}{
		{"the copy's device on the copy", copyEnd, `{"transition":"stops","device":"d1"}`, true},
		{"another device on the copy", copyEnd, `{"transition":"stops","device":"d2"}`, false},
		{"the Player on the copy", copyEnd, `{"transition":"stops"}`, false},
		{"the Player on the Base device", baseEnd, `{"transition":"stops"}`, true},
		{"a device on the Base device", baseEnd, `{"transition":"stops","device":"d1"}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if heard := topics.Decode(c.topic, []byte(c.payload)) != nil; heard != c.heard {
				t.Fatalf("heard = %v, want %v", heard, c.heard)
			}
		})
	}
}
