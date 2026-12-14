package broker_test

import (
	"errors"
	"slices"
	"testing"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/broker"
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
