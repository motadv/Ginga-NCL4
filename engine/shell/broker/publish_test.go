package broker_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/broker"
	"ncl4/engine/wire"
)

type recordedTransport struct {
	events []string
	err    error
}

type recordedReceipt struct {
	transport *recordedTransport
	topic     string
	err       error
}

func (t *recordedTransport) Publish(topic string, _ []byte, _ bool, _ byte) broker.Receipt {
	t.events = append(t.events, "publish "+topic)
	err := t.err
	t.err = nil
	return recordedReceipt{transport: t, topic: topic, err: err}
}

func (r recordedReceipt) Wait() bool {
	r.transport.events = append(r.transport.events, "wait "+r.topic)
	return true
}

func (r recordedReceipt) Error() error { return r.err }

func TestPublishBatchSendsEverythingBeforeWaitingForEveryReceipt(t *testing.T) {
	failure := errors.New("lost connection")
	transport := &recordedTransport{err: failure}
	adapter := broker.New(transport)
	topics := broker.ForApp("service", "app")
	err := adapter.PublishBatch(boundary.Batch{
		App: boundary.AppID{Service: "service", ID: "app"},
		Messages: []boundary.Message{
			boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafNodes}, Value: []boundary.NodeEntry{{Path: "video"}}},
			boundary.Retained{At: boundary.Projected{Leaf: boundary.LeafHead}, Value: boundary.Fonts{}},
		},
	})
	if !errors.Is(err, failure) {
		t.Fatalf("PublishBatch error = %v, want %v", err, failure)
	}
	want := []string{
		"publish " + topics.NodesTopic(), "publish " + topics.HeadTopic(),
		"wait " + topics.NodesTopic(), "wait " + topics.HeadTopic(),
	}
	if !slices.Equal(transport.events, want) {
		t.Errorf("broker events = %v, want %v", transport.events, want)
	}
}

type payloadTransport struct {
	topics   []string
	payloads [][]byte
	retained []bool
}

func (t *payloadTransport) Publish(topic string, payload []byte, retain bool, _ byte) broker.Receipt {
	t.topics = append(t.topics, topic)
	t.payloads = append(t.payloads, payload)
	t.retained = append(t.retained, retain)
	return recordedReceipt{transport: &recordedTransport{}, topic: topic}
}

// A.4.8.1 p.190: each instruction for an effect element goes out, in order and not retained, on the app's effects
// topic, named by the element's id.
func TestEffectsGoOutOnTheAppEffectsTopic(t *testing.T) {
	transport := &payloadTransport{}
	err := broker.New(transport).PublishEffects(boundary.AppID{Service: "svc", ID: "app"}, []boundary.SensoryEffect{
		{Path: "scene/wind", Type: "WindType", Action: boundary.ActionStart, Properties: boundary.Properties{"intensityValue": "5"}},
		{Path: "scene/wind", Type: "WindType", Action: boundary.ActionAbort},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []wire.Effect{
		{ID: "wind", Type: "WindType", Action: "start", Properties: map[string]any{"intensityValue": "5"}},
		{ID: "wind", Type: "WindType", Action: "abort", Properties: map[string]any{}},
	}
	if len(transport.payloads) != len(want) {
		t.Fatalf("published %d effects, want %d", len(transport.payloads), len(want))
	}
	for i, payload := range transport.payloads {
		if transport.topics[i] != "aop/svc/app/doc/effects" || transport.retained[i] {
			t.Errorf("effect %d on %s retained %v, want aop/svc/app/doc/effects not retained", i, transport.topics[i],
				transport.retained[i])
		}
		var got wire.Effect
		if err := json.Unmarshal(payload, &got); err != nil {
			t.Fatal(err)
		}
		if got.ID != want[i].ID || got.Type != want[i].Type || got.Action != want[i].Action ||
			len(got.Properties) != len(want[i].Properties) || got.Properties["intensityValue"] != want[i].Properties["intensityValue"] {
			t.Errorf("effect %d = %+v, want %+v", i, got, want[i])
		}
	}
}
