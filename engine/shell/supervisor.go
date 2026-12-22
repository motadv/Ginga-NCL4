package shell

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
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
	// chosen is the App given to Choose: its service and main document.
	chosen App
	// loading are the topics of the App being read, whose device lists, by topic, are kept to be given before Run
	// (A.3.20.4).
	loading *broker.Topics
	devices map[string][]byte
}

func (sh *Shell) Follow(b subscriptions, app App) error {
	s, err := sh.supervise(b, app)
	if err != nil {
		return err
	}
	defer close(s.subscribed)
	currentApp := broker.CurrentAppTopic(app.Service)
	if err := b.Subscribe(currentApp); err != nil {
		return fmt.Errorf("subscribing to %s: %w", currentApp, err)
	}
	slog.Info("Waiting for currentApp", "topic", currentApp)
	return nil
}

// Supervise lets Choose replace the App, in place of following currentApp.
func (sh *Shell) Supervise(b subscriptions, app App) error {
	s, err := sh.supervise(b, app)
	if err != nil {
		return err
	}
	close(s.subscribed)
	return nil
}

// Choose replaces the App with app, read from app.Location with app.Main as
// its main document in app.Service; an app without ID only clears the App.
func (sh *Shell) Choose(app App) bool {
	return sh.inbox.Put(queuedInput{resolve: func() queuedInput { return sh.supervisor.choose(app) }})
}

func (sh *Shell) supervise(b subscriptions, app App) (*supervisor, error) {
	s := &supervisor{broker: b, shell: sh, app: app, subscribed: make(chan struct{})}
	if !sh.inbox.Put(queuedInput{resolve: func() queuedInput { sh.supervisor = s; return queuedInput{} }}) {
		return nil, fmt.Errorf("cannot supervise the App after the Shell has stopped")
	}
	b.OnArrival(s.arrive)
	return s, nil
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
		if s.loading != nil {
			if _, ok := s.loading.ParseDevicesTopic(topic); ok {
				s.devices[topic] = payload
				return queuedInput{}
			}
		}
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
	if s.loading != nil {
		s.broker.Unsubscribe(s.loading.DevicesPattern())
		s.loading, s.devices = nil, nil
	}
	s.selection = nil
	if id != "" {
		s.selection = &bundle.Selection{App: id}
		s.subscribe(broker.AppPathTopic(s.app.Service, id))
	}
	return input
}

func (s *supervisor) choose(app App) queuedInput {
	input := s.selectApp("")
	s.chosen = app
	if app.ID != "" {
		s.selection = &bundle.Selection{App: app.ID}
		s.selection.Path(app.Location)
		s.loadNext(s.selection)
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
	if sel.App == s.chosen.ID {
		app.Service, app.Main = s.chosen.Service, s.chosen.Main
	}
	loading := s.shell.Topics(app.Service, app.ID)
	s.loading, s.devices = &loading, map[string][]byte{}
	s.subscribe(loading.DevicesPattern())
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
		// The App's other topics are subscribed after Run, so its retained inputs find it running; the device lists heard while
		// it was read go before Run, so its document starts with them (A.3.20.4).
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
			// Run publishes the node list, which tells an edit's sender that the document takes edits.
			s.subscribe(s.topics.Load().EditTopic())
			s.shell.inbox.Put(append(s.devicesAhead(input.load.scripts), run, follow)...)
			s.loading, s.devices = nil, nil
			return input
		}})
	}()
}

// devicesAhead are the device lists heard while the App was read, as inputs of its scripts' load.
func (s *supervisor) devicesAhead(scripts *ScriptHost) []queuedInput {
	topics := s.topics.Load()
	var ahead []queuedInput
	for _, topic := range slices.Sorted(maps.Keys(s.devices)) {
		if body := topics.Decode(topic, s.devices[topic]); body != nil {
			ahead = append(ahead, queuedInput{body: body, scriptHost: scripts})
		}
	}
	return ahead
}
