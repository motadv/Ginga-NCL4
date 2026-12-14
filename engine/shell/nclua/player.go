package nclua

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	lua "github.com/yuin/gopher-lua"

	"ncl4/engine/kernel/boundary"
)

const DefaultDeadline = 500 * time.Millisecond

type Config struct {
	Object     string
	Src        string
	Code       []byte
	Read       func(name string) ([]byte, error)
	Timers     Timers
	Deadline   time.Duration
	Send       func(Out)
	Log        func(level slog.Level, line string)
	Settings   func() map[string]string
	Canvas     *CanvasSize
	CanvasRead func(read boundary.CanvasRead) (answers <-chan CanvasReply, done func())
}

type Event map[string]any

func presentation(action, label string) Event {
	return Event{"class": "ncl", "type": "presentation", "action": action, "label": label}
}

type Monitored = boundary.MonitoredEvent

type Timers interface {
	After(float64, func(func() bool)) func()
	Uptime() float64
	Close()
}

type Out struct {
	Event  Event
	Error  *boundary.ScriptError
	Canvas *boundary.CanvasBatch
}

type Player struct {
	cfg    Config
	cancel context.CancelFunc

	mu      sync.Mutex
	idle    *sync.Cond
	done    chan struct{}
	inbox   []func(*lua.LState)
	running bool
	ending  bool
	closed  bool
	exited  bool
	failed  bool

	monitored []Monitored

	handlers []handler
}

func Launch(cfg Config) *Player {
	if cfg.Deadline <= 0 {
		cfg.Deadline = DefaultDeadline
	}
	if cfg.Settings == nil {
		cfg.Settings = func() map[string]string { return nil }
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &Player{cfg: cfg, cancel: cancel, running: true, done: make(chan struct{})}
	p.idle = sync.NewCond(&p.mu)
	go p.run(ctx)
	return p
}

func (p *Player) Start(label string, monitored []Monitored) {
	p.mu.Lock()
	p.monitored = slices.Clone(monitored)
	p.mu.Unlock()
	p.instruct(presentation("start", label))
}

func (p *Player) Stop(label string) { p.deliverEnding(presentation("stop", label)) }

func (p *Player) Abort(label string) { p.deliverEnding(presentation("abort", label)) }

func (p *Player) Pause(label string) { p.instruct(presentation("pause", label)) }

func (p *Player) Resume(label string) { p.instruct(presentation("resume", label)) }

func (p *Player) Set(name, value string) {
	p.instruct(Event{"class": "ncl", "type": "attribution", "action": "start", "name": name, "value": value})
}

func (p *Player) Key(keyType, key string) {
	p.instruct(Event{"class": "key", "type": keyType, "key": key})
}

func (p *Player) AddEvent(m Monitored) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !slices.Contains(p.monitored, m) {
		p.monitored = append(p.monitored, m)
	}
}

func (p *Player) RemoveEvent(m Monitored) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.monitored = slices.DeleteFunc(p.monitored, func(o Monitored) bool { return o == m })
}

func (p *Player) Monitored() []Monitored {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.monitored)
}

func (p *Player) Assess(name string) (string, bool) {
	type answer struct {
		value string
		ok    bool
	}
	answers := make(chan answer, 1)
	job := func(L *lua.LState) {
		v := L.GetGlobal(name)
		if fn, ok := v.(*lua.LFunction); ok {
			v = p.call(L, fn)
		}
		if v == lua.LNil {
			answers <- answer{}
			return
		}
		answers <- answer{lua.LVAsString(L.ToStringMeta(v)), true}
	}
	p.mu.Lock()
	if p.ending {
		p.mu.Unlock()
		return "", false
	}
	p.inbox = append([]func(*lua.LState){job}, p.inbox...)
	p.idle.Broadcast()
	p.mu.Unlock()
	select {
	case a := <-answers:
		return a.value, a.ok
	case <-p.done:
		return "", false
	case <-time.After(min(p.cfg.Deadline, DefaultDeadline)):
		p.log(slog.LevelWarn, fmt.Sprintf("assessment of %q missed its %v deadline", name, min(p.cfg.Deadline, DefaultDeadline)))
		return "", false
	}
}

func (p *Player) instruct(evt Event) {
	p.enqueue(func(L *lua.LState) { p.dispatch(L, evt) })
}

func (p *Player) deliverEnding(evt Event) {
	if evt["label"] == "" {
		p.end(evt)
		return
	}
	p.instruct(evt)
}

func (p *Player) end(evt Event) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ending {
		return
	}
	p.ending = true
	p.cfg.Timers.Close()
	p.inbox = append(p.inbox, func(L *lua.LState) {
		time.AfterFunc(p.cfg.Deadline, p.cancel)
		p.dispatch(L, evt)
		p.closeQueue()
	})
	p.idle.Broadcast()
}

func (p *Player) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.ending {
		p.cfg.Timers.Close()
	}
	p.ending = true
	p.closeQueueLocked()
}

func (p *Player) Closed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

func (p *Player) Settle() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for !p.exited && (p.running || len(p.inbox) > 0) {
		p.idle.Wait()
	}
}

func (p *Player) enqueue(job func(*lua.LState)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ending {
		return
	}
	p.inbox = append(p.inbox, job)
	p.idle.Broadcast()
}

func (p *Player) closeQueue() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closeQueueLocked()
}

func (p *Player) closeQueueLocked() {
	p.closed = true
	p.inbox = nil
	p.idle.Broadcast()
}

func (p *Player) run(ctx context.Context) {
	L := newState(p)
	L.SetContext(ctx)
	defer func() {
		L.Close()
		p.cancel()
		p.mu.Lock()
		p.exited, p.running = true, false
		close(p.done)
		p.idle.Broadcast()
		p.mu.Unlock()
	}()
	fn, err := L.Load(strings.NewReader(string(p.cfg.Code)), p.cfg.Src)
	if err == nil {
		L.Push(fn)
		err = L.PCall(0, 0, nil)
	}
	if err != nil {
		p.fail(err)
	}
	for {
		job, ok := p.next()
		if !ok {
			return
		}
		job(L)
	}
}

func (p *Player) next() (func(*lua.LState), bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.running = false
	p.idle.Broadcast()
	for !p.closed && len(p.inbox) == 0 {
		p.idle.Wait()
	}
	if p.closed {
		return nil, false
	}
	job := p.inbox[0]
	p.inbox = p.inbox[1:]
	p.running = true
	return job, true
}

func (p *Player) call(L *lua.LState, fn *lua.LFunction, args ...lua.LValue) lua.LValue {
	err := L.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}, args...)
	if err != nil {
		p.fail(err)
		return lua.LNil
	}
	ret := L.Get(-1)
	L.Pop(1)
	return ret
}

func (p *Player) abort(err error) {
	p.fail(err)
	p.cancel()
}

func (p *Player) fail(err error) {
	scriptErr := &boundary.ScriptError{Message: err.Error()}
	if apiErr, ok := err.(*lua.ApiError); ok {
		scriptErr.Message = apiErr.Object.String()
		scriptErr.Traceback = apiErr.StackTrace
		if apiErr.Cause != nil {
			scriptErr.Message = apiErr.Cause.Error()
		}
	}
	p.mu.Lock()
	if p.failed {
		p.mu.Unlock()
		return
	}
	p.failed = true
	ending := p.ending
	p.ending = true
	p.closeQueueLocked()
	p.mu.Unlock()
	p.cfg.Timers.Close()
	p.log(slog.LevelWarn, fmt.Sprintf("error: %s\n%s", scriptErr.Message, scriptErr.Traceback))
	if !ending {
		p.cfg.Send(Out{Error: scriptErr})
	}
}

func (p *Player) isEnding() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.ending
}

func (p *Player) log(level slog.Level, line string) {
	p.cfg.Log(level, fmt.Sprintf("[NCLUA %s] %s", p.cfg.Object, line))
}
