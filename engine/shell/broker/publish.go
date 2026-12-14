package broker

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/wire"
)

type Receipt interface {
	Wait() bool
	Error() error
}

type Transport interface {
	Publish(topic string, payload []byte, retain bool, qos byte) Receipt
}

// Adapter hands every user of an app's Topics the same node list, as Decode reads it on the broker's goroutine while PublishBatch sets it on the Shell loop.
type Adapter struct {
	transport Transport
	trees     *sync.Map
}

func New(transport Transport) Adapter { return Adapter{transport: transport, trees: &sync.Map{}} }

func (a Adapter) Topics(service, app string) Topics {
	topics := ForApp(service, app)
	tree, _ := a.trees.LoadOrStore(topics.app, topics.tree)
	topics.tree = tree.(*atomic.Pointer[wire.Tree])
	return topics
}

func (a Adapter) PublishBatch(b boundary.Batch) error {
	topics := a.Topics(b.App.Service, b.App.ID)
	type pending struct {
		topic   string
		receipt Receipt
	}
	var sent []pending
	var errs []error
	for _, m := range slices.SortedStableFunc(slices.Values(b.Messages), func(a, b boundary.Message) int {
		return cmp.Compare(publishRank(a), publishRank(b))
	}) {
		if r, retained := m.(boundary.Retained); retained {
			topics.follow(r)
		}
		p, err := topics.Encode(m)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		sent = append(sent, pending{p.Topic, a.transport.Publish(p.Topic, p.Payload, p.Retain, p.QoS)})
	}
	for _, p := range sent {
		if err := await(p.topic, p.receipt); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (a Adapter) PublishMetric(service string, metric boundary.Metric) error {
	topic := MetricsTopic(service)
	payload, err := json.Marshal(metricOf(metric))
	if err != nil {
		return fmt.Errorf("encode %s: %w", topic, err)
	}
	return await(topic, a.transport.Publish(topic, payload, false, 1))
}

func await(topic string, receipt Receipt) error {
	receipt.Wait()
	if err := receipt.Error(); err != nil {
		return fmt.Errorf("publish to %s: %w", topic, err)
	}
	return nil
}

func (a Adapter) PublishCanvas(app boundary.AppID, message boundary.Message) error {
	p, err := a.Topics(app.Service, app.ID).Encode(message)
	if err != nil {
		return err
	}
	return a.transport.Publish(p.Topic, p.Payload, p.Retain, p.QoS).Error()
}
