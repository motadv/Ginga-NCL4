package broker_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/broker"
)

type publication struct {
	Topic   string `json:"topic"`
	Retain  bool   `json:"retain"`
	Payload any    `json:"payload,omitempty"`
	qos     byte
}

type capturingTransport struct{ published []publication }

func (t *capturingTransport) Publish(topic string, payload []byte, retain bool, qos byte) broker.Receipt {
	p := publication{Topic: topic, Retain: retain, qos: qos}
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p.Payload); err != nil {
			p.Payload = "not JSON: " + string(payload)
		}
	}
	t.published = append(t.published, p)
	return recordedReceipt{transport: &recordedTransport{}}
}

func video(leaf boundary.Leaf, iface, event, key string) boundary.Projected {
	return boundary.Projected{Leaf: leaf, Path: "show/menu/video1", Interface: iface, Event: event, Key: key}
}

// The batch lists its messages out of the Wire contract's publish order, which the adapter restores.
var oneReaction = []boundary.Message{
	boundary.EditResult{ID: "7", Scope: boundary.ScopeDocument, Command: boundary.CommandSetPropertyValue, Outcome: boundary.OutcomeApplied},
	boundary.PlayerAction{At: video(0, "chorus", boundary.PresentationEvent, ""), Action: boundary.ActStart, From: 4.2},
	boundary.Retained{At: video(boundary.LeafFocus, "", "", ""), Value: boundary.FocusSelected},
	boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafFocus, Path: "show/menu/old"}},
	boundary.PlayerAction{At: video(0, "", boundary.PresentationEvent, ""), Action: boundary.ActStop, Freeze: true},
	boundary.Retained{At: video(boundary.LeafState, "", boundary.PresentationEvent, ""), Value: "occurring"},
	boundary.Retained{At: video(boundary.LeafState, "chorus", boundary.PresentationEvent, ""), Value: "sleeping"},
	boundary.Retained{At: video(boundary.LeafOccurrences, "", boundary.PresentationEvent, ""), Value: 3},
	boundary.Retained{At: video(boundary.LeafUser, "", boundary.SelectionEvent, "ENTER"), Value: boundary.AnonymousUser},
	boundary.PlayerAction{At: video(0, "", boundary.PreparationEvent, ""), Action: boundary.ActPause},
	boundary.Retained{At: video(boundary.LeafPrepared, "", boundary.PreparationEvent, ""), Value: true},
	boundary.Retained{At: video(boundary.LeafValue, "left", "", ""), Value: boundary.Length{Fraction: 0.1, Px: 20}},
	boundary.Retained{At: video(boundary.LeafValue, "zIndex", "", ""), Value: 2},
	boundary.Retained{At: video(boundary.LeafValue, "visible", "", ""), Value: true},
	boundary.Retained{At: video(boundary.LeafValue, "focusBorderColor", "", ""), Value: "blue"},
	boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafValue, Path: "show/settings", Interface: "application.currentFocus"}, Value: 1.0},
	boundary.Retained{At: video(boundary.LeafValue, "currentTime", "", ""), Value: 12.5},
	boundary.Retained{At: video(boundary.LeafInterfaces, "", "", ""), Value: []boundary.InterfaceEntry{
		{ID: "chorus", Kind: boundary.InterfaceArea}, {ID: "left", Kind: boundary.InterfaceProperty}}},
	boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafHead}, Value: []boundary.FontFace{
		{Family: "Tiresias", Src: "fonts/tiresias.ttf", Style: "normal", Weight: "bold"}}},
	boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafNodes}, Value: []boundary.NodeEntry{
		{Path: "show", Type: "body"},
		{Path: "settings", Type: "media", MIME: "application/x-ginga-settings"},
		{Path: "menu", Type: "context"},
		{Path: "menu/video1", Type: "media", MIME: "video/mp4", Src: "media/clip.mp4"},
		{Path: "menu/video1RD00", Type: "media", MIME: "video/mp4", Src: "media/clip.mp4", Device: "class_id(1)", DeviceID: "d1"}}},
}

func TestAReactionPublishesItsExampleInTheWireContractsOrder(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "wire", "testdata", "reaction.json"))
	if err != nil {
		t.Fatal(err)
	}
	var example struct {
		Service, App string
		Published    []publication
	}
	if err := json.Unmarshal(raw, &example); err != nil {
		t.Fatal(err)
	}
	transport := &capturingTransport{}
	err = broker.New(transport).PublishBatch(boundary.Batch{
		App: boundary.AppID{Service: example.Service, ID: example.App}, Messages: oneReaction,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(transport.published) != len(example.Published) {
		t.Fatalf("published %d messages, want %d: %+v", len(transport.published), len(example.Published), transport.published)
	}
	for i, got := range transport.published {
		want := example.Published[i]
		if got.Topic != want.Topic || got.Retain != want.Retain || !reflect.DeepEqual(got.Payload, want.Payload) {
			t.Errorf("message %d = %s retain=%v %v, want %s retain=%v %v", i, got.Topic, got.Retain, got.Payload, want.Topic, want.Retain, want.Payload)
		}
		if got.qos != 1 {
			t.Errorf("message %d on %s at QoS %d, want 1", i, got.Topic, got.qos)
		}
	}
}
