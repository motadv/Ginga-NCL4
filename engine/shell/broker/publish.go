package broker

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"path"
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

// effectActions names on the wire each action the Kernel gives an effect element (A.4.8.1 p.190).
var effectActions = map[string]string{
	boundary.ActionPrepare: "prepare",
	boundary.ActionStart:   "start",
	boundary.ActionPause:   "pause",
	boundary.ActionResume:  "resume",
	boundary.ActionStop:    "stop",
	boundary.ActionAbort:   "abort",
	boundary.ActionSet:     "set",
}

// PublishEffects sends each instruction for an effect element, in order, on the app's effects topic, not retained.
func (a Adapter) PublishEffects(app boundary.AppID, effects []boundary.SensoryEffect) error {
	topic := wire.NewTopics(app.Service, app.ID).EffectsTopic()
	var errs []error
	for _, effect := range effects {
		action, ok := effectActions[effect.Action]
		if !ok {
			errs = append(errs, fmt.Errorf("effect %s: no wire action for %s", effect.Path, effect.Action))
			continue
		}
		properties := map[string]any(effect.Properties)
		if properties == nil {
			properties = map[string]any{}
		}
		message := wire.Effect{ID: path.Base(effect.Path), Type: effect.Type, Action: action, Properties: properties}
		payload, err := json.Marshal(message)
		if err != nil {
			errs = append(errs, fmt.Errorf("encode %s: %w", topic, err))
			continue
		}
		if err := await(topic, a.transport.Publish(topic, payload, wire.RetainNotification, 1)); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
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
