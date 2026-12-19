package shell

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"ncl4/engine/kernel"
	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/shell/broker"
	"ncl4/engine/shell/bundle"
	"ncl4/engine/shell/edit"
	"ncl4/engine/shell/inbox"
	"ncl4/engine/shell/metrics"
	"ncl4/engine/shell/nclua"
	"ncl4/engine/shell/persistentmedia"
	"ncl4/engine/shell/sensoryeffect"
	"ncl4/engine/shell/timer"
)

type Shell struct {
	state          kernel.State
	incoming       atomic.Pointer[loadedApp]
	inbox          *inbox.Inbox[queuedInput]
	broker         broker.Adapter
	publishMetrics bool
	done           chan struct{}
	canvas         *nclua.CanvasRelay
	scripts        *ScriptHost
	supervisor     *supervisor
	effects        sensoryeffect.Adapter
	persistent     persistentmedia.Adapter
	unhandledBack  func(service, app string)
}

// effectsOnBroker carries the instructions for effect elements to the broker (A.4.8.1 p.190).
type effectsOnBroker struct{ broker broker.Adapter }

func (e effectsOnBroker) Carry(app boundary.AppID, effects []boundary.SensoryEffect) error {
	return e.broker.PublishEffects(app, effects)
}

type queuedInput struct {
	resolve    func() queuedInput
	body       boundary.InputBody
	load       *loadedApp
	scriptHost *ScriptHost
}

type loadedApp struct {
	startedAt time.Time
	info      boundary.LoadInfo
	bundle    *bundle.Result
	scripts   *ScriptHost
}

func New(transport broker.Transport, publishMetrics bool) *Shell {
	adapter := broker.New(transport)
	return &Shell{
		inbox: inbox.New[queuedInput](), broker: adapter, canvas: nclua.NewCanvasRelay(adapter.PublishCanvas),
		publishMetrics: publishMetrics, done: make(chan struct{}),
		effects: effectsOnBroker{broker: adapter}, persistent: persistentmedia.Discard{}, unhandledBack: func(string, string) {},
	}
}

// WithSensoryEffect wires the Sensory Effect Renderer adapter, which by default publishes every instruction on the
// app's effects topic.
func (s *Shell) WithSensoryEffect(a sensoryeffect.Adapter) *Shell {
	s.effects = a
	return s
}

// WithPersistentMedia wires the Persistent Media Player adapter, whose stand-in drops every instruction.
func (s *Shell) WithPersistentMedia(a persistentmedia.Adapter) *Shell {
	s.persistent = a
	return s
}

// WithUnhandledBack wires what the platform does with a BACK the App left to it (A.3.9), which by default is nothing.
func (s *Shell) WithUnhandledBack(take func(service, app string)) *Shell {
	s.unhandledBack = take
	return s
}

type App struct {
	Location       string
	Files          map[string]string
	Main           string
	Service, ID    string
	Epoch          time.Time
	ExpectPlayer   bool
	ScriptDeadline time.Duration
}

// Load reads the App off the loop and queues it with Run, so later inputs find it running.
func (s *Shell) Load(app App) ([]diagnostic.Diagnostic, error) {
	input, diagnostics, err := s.read(app)
	if err == nil {
		s.incoming.Store(input.load)
		s.inbox.Put(input, queuedInput{body: boundary.Run{}, scriptHost: input.load.scripts})
		// The Context Manager's stand-in reports one anonymous user at load.
		s.inbox.Put(queuedInput{body: boundary.UsersChanged{Users: []string{boundary.AnonymousUser}}})
	}
	return diagnostics, err
}

func (s *Shell) read(app App) (queuedInput, []diagnostic.Diagnostic, error) {
	startedAt := time.Now()
	result, err := bundle.LoadApp(app.Location, app.Files, app.Main)
	if err != nil {
		return queuedInput{}, result.Diagnostics(), err
	}
	id := boundary.AppID{Service: app.Service, ID: app.ID}
	var scripts *ScriptHost
	scripts = newScriptHost(id, app.Epoch, app.ScriptDeadline, s.canvas, result.Read, func(post boundary.ScriptPosted) {
		s.inbox.Put(queuedInput{body: result.PrepareScripts(edit.Check(post)), scriptHost: scripts})
	})
	loaded := result.TakeLoaded()
	loaded.App, loaded.Epoch, loaded.ExpectPlayer, loaded.Assessment = id, app.Epoch, app.ExpectPlayer, scripts.Assess
	return queuedInput{body: loaded, load: &loadedApp{startedAt: startedAt, info: result.Info, bundle: result, scripts: scripts}}, result.Diagnostics(), nil
}

// Topics are the app's topics, sharing the node list the Shell publishes, which its report topics parse against.
func (s *Shell) Topics(service, app string) broker.Topics { return s.broker.Topics(service, app) }

func (s *Shell) Clear() {
	s.inbox.Put(queuedInput{body: boundary.Clear{}})
}

func (s *Shell) Arrive(input boundary.InputBody) {
	if received, ok := input.(boundary.Received); ok {
		if answer, ok := received.Event.(boundary.CanvasAnswered); ok {
			s.canvas.Answer(received.App, answer.Path, answer.Answer)
			return
		}
	}
	if input != nil {
		queued := queuedInput{body: edit.Check(input)}
		if app := s.incoming.Load(); app != nil {
			queued.body = app.bundle.PrepareScripts(queued.body)
			queued.scriptHost = app.scripts
		}
		s.inbox.Put(queued)
	}
}

func (s *Shell) Start() {
	go s.loop()
}

// Stop waits for the loop, so a caller sees every output of what it queued before stopping.
func (s *Shell) Stop() {
	s.inbox.Close(queuedInput{body: boundary.Clear{}})
	<-s.done
}

func (s *Shell) loop() {
	defer close(s.done)
	var wakeup timer.Wakeup
	defer wakeup.Stop()
	var nextDue time.Time
	for {
		entry, ok := s.inbox.Take(wakeup.Until(nextDue))
		if !ok {
			if s.supervisor != nil {
				s.supervisor.stop()
			}
			return
		}
		for !nextDue.IsZero() && !nextDue.After(entry.At) {
			startedAt := time.Now()
			var out boundary.Output
			s.state, out = kernel.ExpireNext(s.state)
			nextDue = out.NextDue
			s.carryOutput(out, startedAt, time.Now())
		}
		queued := entry.Value
		if queued.resolve != nil {
			queued = queued.resolve()
		}
		if queued.body == nil || (queued.scriptHost != nil && queued.scriptHost != s.scripts) {
			continue
		}
		in := boundary.Input{At: entry.At, Body: queued.body}
		if _, run := in.Body.(boundary.Run); run && s.scripts != nil && s.scripts.epoch.IsZero() {
			s.scripts.epoch = in.At
		}
		startedAt := time.Now()
		var out boundary.Output
		s.state, out = kernel.Handle(s.state, in)
		nextDue = out.NextDue
		steppedAt := time.Now()
		s.carryOutput(out, startedAt, steppedAt)
		if queued.load != nil && out.Err == nil {
			s.scripts = queued.load.scripts
			if s.publishMetrics {
				loaded := in.Body.(boundary.Loaded)
				s.publishMetric(loaded.App.Service, metrics.Load(loaded.App.ID, queued.load.info, queued.load.startedAt, steppedAt))
			}
		} else if _, clear := in.Body.(boundary.Clear); clear {
			s.scripts = nil
		}
		if out.Err != nil {
			slog.Error(fmt.Sprintf("[SHELL] %T: %v", in.Body, out.Err))
		}
	}
}

func (s *Shell) carryOutput(out boundary.Output, startedAt, steppedAt time.Time) {
	for _, b := range out.Batches {
		if s.scripts != nil {
			s.scripts.CloseCanvases(b.Scripts)
		}
		err := s.broker.PublishBatch(b)
		endedAt := time.Now()
		if len(b.Effects) != 0 {
			err = errors.Join(err, s.effects.Carry(b.App, b.Effects))
		}
		if len(b.PersistentMedia) != 0 {
			err = errors.Join(err, s.persistent.Carry(b.PersistentMedia))
		}
		if s.scripts != nil && len(b.Scripts) != 0 {
			s.scripts.Carry(b.Scripts)
		}
		if b.BackUnhandled {
			s.unhandledBack(b.App.Service, b.App.ID)
		}
		if b.Reaction != nil {
			LogDiagnostics(b.Reaction.Diagnostics)
		}
		if err != nil {
			slog.Error("Publish batch", "error", err)
			continue
		}
		if b.Reaction == nil || !s.publishMetrics {
			continue
		}
		s.publishMetric(b.App.Service, metrics.Reaction(b.App.ID, *b.Reaction, len(b.Messages), startedAt, steppedAt, endedAt))
	}
}

func (s *Shell) publishMetric(service string, metric boundary.Metric) {
	if err := s.broker.PublishMetric(service, metric); err != nil {
		slog.Error("Publish Metric", "error", err)
	}
}

func LoadError(path string, err error) error { return bundle.LoadError(path, err) }

func LogDiagnostics(ds []diagnostic.Diagnostic) {
	for _, d := range ds {
		level := slog.LevelError
		switch d.Severity {
		case diagnostic.Debug:
			level = slog.LevelDebug
		case diagnostic.Warn:
			level = slog.LevelWarn
		}
		slog.Log(context.Background(), level, d.String())
	}
}
