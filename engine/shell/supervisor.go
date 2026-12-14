package shell

import (
	"fmt"
	"log/slog"
	"sync/atomic"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/shell/broker"
	"ncl4/engine/shell/bundle"
)

type subscriptions interface {
	OnArrival(func(string, []byte))
	Subscribe(string) error
	Unsubscribe(string) error
}

type activeTopics struct {
	broker.Topics
	path string
}

// The supervisor subscribes from the Shell loop, as paho deadlocks when its handler waits on a Subscribe.
type supervisor struct {
	broker     subscriptions
	shell      *Shell
	app        App
	selection  *bundle.Selection
	topics     atomic.Pointer[activeTopics]
	subscribed chan struct{}
}

func (sh *Shell) Follow(b subscriptions, app App) error {
	s := &supervisor{broker: b, shell: sh, app: app, subscribed: make(chan struct{})}
	if !sh.inbox.Put(queuedInput{resolve: func() queuedInput { sh.supervisor = s; return queuedInput{} }}) {
		return fmt.Errorf("cannot follow currentApp after the Shell has stopped")
	}
	defer close(s.subscribed)
	b.OnArrival(s.arrive)
	currentApp := broker.CurrentAppTopic(app.Service)
	if err := b.Subscribe(currentApp); err != nil {
		return fmt.Errorf("subscribing to %s: %w", currentApp, err)
	}
	slog.Info("Waiting for currentApp", "topic", currentApp)
	return nil
}

func (s *supervisor) arrive(topic string, payload []byte) {
	if topic == broker.CurrentAppTopic(s.app.Service) {
		s.shell.inbox.Put(queuedInput{resolve: func() queuedInput { return s.selectApp(string(payload)) }})
		return
	}
	if topics := s.topics.Load(); topics != nil {
		if topic != topics.path {
			s.shell.Arrive(topics.Decode(topic, payload))
		}
		return
	}
	s.shell.inbox.Put(queuedInput{resolve: func() queuedInput {
		if sel := s.selection; sel != nil && topic == broker.AppPathTopic(s.app.Service, sel.App) {
			sel.Path(string(payload))
			s.loadNext(sel)
		}
		return queuedInput{}
	}})
}

func (s *supervisor) selectApp(id string) queuedInput {
	if s.selection != nil && s.selection.App == id {
		return queuedInput{}
	}
	var input queuedInput
	if topics := s.topics.Swap(nil); topics != nil {
		input.body = boundary.Clear{}
		for _, p := range topics.InboundPatterns() {
			s.broker.Unsubscribe(p)
		}
	}
	if s.selection != nil {
		s.broker.Unsubscribe(broker.AppPathTopic(s.app.Service, s.selection.App))
	}
	s.selection = nil
	if id != "" {
		s.selection = &bundle.Selection{App: id}
		s.subscribe(broker.AppPathTopic(s.app.Service, id))
	}
	return input
}

func (s *supervisor) stop() {
	<-s.subscribed
	s.selectApp("")
	s.broker.Unsubscribe(broker.CurrentAppTopic(s.app.Service))
}

func (s *supervisor) subscribe(topic string) {
	if err := s.broker.Subscribe(topic); err != nil {
		slog.Error("Subscribe", "topic", topic, "error", err)
	}
}

func (s *supervisor) loadNext(sel *bundle.Selection) {
	location := sel.NextPath()
	if location == "" {
		return
	}
	app := s.app
	app.ID, app.Location = sel.App, location
	go func() {
		input, diagnostics, err := s.shell.read(app)
		LogDiagnostics(diagnostics)
		if err != nil {
			slog.Error("Load app", "app", app.ID, "location", location, "error", LoadError(location, err))
		}
		var run, follow queuedInput
		if err == nil {
			run = queuedInput{body: boundary.Run{}, scriptHost: input.load.scripts}
			follow = queuedInput{resolve: func() queuedInput {
				if topics := s.topics.Load(); sel == s.selection && topics != nil {
					for _, p := range topics.InboundPatterns() {
						s.subscribe(p)
					}
				}
				return queuedInput{}
			}}
		}
		// The App's topics are subscribed after Run, so its retained inputs find it running.
		s.shell.inbox.Put(queuedInput{resolve: func() queuedInput {
			if sel != s.selection {
				return queuedInput{}
			}
			sel.Complete(err == nil)
			if err != nil {
				s.loadNext(sel)
				return queuedInput{}
			}
			s.shell.incoming.Store(input.load)
			s.topics.Store(&activeTopics{Topics: s.shell.Topics(app.Service, app.ID), path: broker.AppPathTopic(app.Service, app.ID)})
			return input
		}}, run, follow)
	}()
}
