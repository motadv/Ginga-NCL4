package nclua_test

import (
	"log/slog"
	. "ncl4/engine/shell/nclua"
	"sync"
	"testing"
	"time"

	"ncl4/engine/kernel/boundary"
)

type harness struct {
	t     *testing.T
	sched *testScriptClock
	mu    sync.Mutex
	outs  []Out
	logs  []string
	p     *Player
}

func start(t *testing.T, src string, files map[string]string) *harness {
	t.Helper()
	return startWithSettings(t, nil, src, files)
}

func startWithSettings(t *testing.T, settings func() map[string]string, src string, files map[string]string) *harness {
	t.Helper()
	return launch(t, Config{Src: src, Code: []byte(files[src]), Settings: settings}, files)
}

func launch(t *testing.T, cfg Config, files map[string]string) *harness {
	t.Helper()
	h := &harness{t: t, sched: &testScriptClock{pending: make(map[uint64]testScriptTimer)}}
	cfg.Object = "lua"
	cfg.Read = func(name string) ([]byte, error) {
		text, ok := files[name]
		if !ok {
			return nil, errNotFound(name)
		}
		return []byte(text), nil
	}
	cfg.Timers = h.sched
	cfg.Deadline = 200 * time.Millisecond
	cfg.Send = func(o Out) {
		h.mu.Lock()
		h.outs = append(h.outs, o)
		h.mu.Unlock()
	}
	cfg.Log = func(_ slog.Level, line string) {
		h.mu.Lock()
		h.logs = append(h.logs, line)
		h.mu.Unlock()
	}
	h.p = Launch(cfg)
	t.Cleanup(h.p.Close)
	return h
}

type errNotFound string

func (e errNotFound) Error() string { return string(e) + ": not found" }

func (h *harness) settled() []Out {
	h.t.Helper()
	h.p.Settle()
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]Out(nil), h.outs...)
}

func (h *harness) printed() []string {
	h.p.Settle()
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.logs...)
}

func posts(outs []Out) []Event {
	var events []Event
	for _, o := range outs {
		if o.Event != nil {
			events = append(events, o.Event)
		}
	}
	return events
}

func errorsOf(outs []Out) []*boundary.ScriptError {
	var errs []*boundary.ScriptError
	for _, o := range outs {
		if o.Error != nil {
			errs = append(errs, o.Error)
		}
	}
	return errs
}

func TestTopLevelRunsOnceThenTheStartReachesTheHandler(t *testing.T) {
	h := start(t, "app/main.lua", map[string]string{"app/main.lua": `
		local runs = (runs or 0) + 1
		event.register(function(evt)
			event.post('out', {class='user', seen=evt.type..'/'..evt.action..'/'..evt.label, runs=runs})
		end)
	`})
	h.p.Start("", nil)
	got := posts(h.settled())
	if len(got) != 1 || got[0]["seen"] != "presentation/start/" || got[0]["runs"] != float64(1) {
		t.Fatalf("posts = %v, want one user post seeing presentation/start/ after one top-level run", got)
	}
}

func TestTheScriptsOwnStopIsPostedOut(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.register(function(evt)
			if evt.action == 'start' then
				local ok = event.post('out', {class='ncl', type='presentation', action='stop'})
				event.post('out', {class='user', ok=ok})
			end
		end)
	`})
	h.p.Start("", nil)
	got := posts(h.settled())
	if len(got) != 2 || got[0]["class"] != "ncl" || got[0]["action"] != "stop" || got[1]["ok"] != true {
		t.Fatalf("posts = %v, want the ncl stop then ok=true", got)
	}
}

func TestAnInvalidNCLPostReturnsFalseAndAMessage(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		local ok, err = event.post({class='ncl', type='presentation', action='jump'})
		event.post({class='user', ok=ok, err=err})
	`})
	got := posts(h.settled())
	if len(got) != 1 || got[0]["ok"] != false || got[0]["err"] != "invalid value at event table field action" {
		t.Fatalf("posts = %v, want only the user post with ok=false and the D.5.2 message", got)
	}
}

func TestAPostInComesBackThroughTheInbox(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.register(function(evt)
			if evt.class == 'user' then event.post('out', {class='user', echoed=evt.n}) end
		end)
		event.post('in', {class='user', n=7})
	`})
	got := posts(h.settled())
	if len(got) != 1 || got[0]["echoed"] != float64(7) {
		t.Fatalf("posts = %v, want the in post handled once", got)
	}
}

func TestRegisterFiltersByClassAndFieldsAndATrueReturnStopsTheChain(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.register(function(evt) event.post({class='user', h='stops-only'}) end, 'ncl', 'presentation', nil, 'stop')
		event.register(function(evt) event.post({class='user', h='first'}) return true end, 'ncl')
		event.register(function(evt) event.post({class='user', h='never'}) end)
	`})
	h.p.Start("", nil)
	got := posts(h.settled())
	if len(got) != 1 || got[0]["h"] != "first" {
		t.Fatalf("posts = %v, want only the first unfiltered ncl handler", got)
	}
}

func TestAKeyReachesTheHandlersFilteredByTypeAndKey(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.register(function(evt) event.post({class='user', h=evt.type .. '/' .. evt.key}) end, 'key', 'press', 'ENTER')
	`})
	h.p.Key("press", "CURSOR_UP")
	h.p.Key("release", "ENTER")
	h.p.Key("press", "ENTER")
	got := posts(h.settled())
	if len(got) != 1 || got[0]["h"] != "press/ENTER" {
		t.Fatalf("posts = %v, want only press/ENTER", got)
	}
}

func TestEndDeliversTheStopLastAndDropsItsNCLPosts(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.register(function(evt)
			event.post({class='user', seen=evt.action})
			if evt.action == 'stop' then
				event.post({class='ncl', type='presentation', action='abort'})
			end
		end)
	`})
	h.p.Pause("")
	h.p.Stop("")
	got := posts(h.settled())
	if len(got) != 2 || got[0]["seen"] != "pause" || got[1]["seen"] != "stop" {
		t.Fatalf("posts = %v, want pause then stop seen, and no ncl post from the last handler", got)
	}
	if !h.p.Closed() {
		t.Fatal("the state is still open after its last event")
	}
}

func TestEndCutsALastHandlerThatRunsPastTheDeadline(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.register(function(evt) while true do end end)
	`})
	h.p.Stop("")
	done := make(chan struct{})
	go func() { h.p.Settle(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the last handler was not cut at the deadline")
	}
	if !h.p.Closed() || len(errorsOf(h.settled())) != 0 {
		t.Fatalf("closed=%v outs=%v, want closed with no error record: the object already sleeps", h.p.Closed(), h.settled())
	}
}

func TestAnErrorInAHandlerIsSentWithItsTracebackAndDropsWhatIsQueued(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.register(function(evt)
			if evt.action == 'start' then error('boom') end
			event.post({class='user', after=evt.action})
		end)
	`})
	h.p.Start("", nil)
	h.p.Pause("")
	outs := h.settled()
	errs := errorsOf(outs)
	if len(errs) != 1 || len(posts(outs)) != 0 {
		t.Fatalf("outs = %v, want one error and no handler run after it", outs)
	}
	if want := "main.lua:3: boom"; errs[0].Message != want || errs[0].Traceback == "" {
		t.Fatalf("error = %+v, want message %q with a traceback", errs[0], want)
	}
	if !h.p.Closed() {
		t.Fatal("the state is still open after an uncaught error")
	}
}

func TestATopLevelErrorIsSent(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `local x = nil; x.y = 1`})
	if errs := errorsOf(h.settled()); len(errs) != 1 {
		t.Fatalf("errors = %v, want the top-level error", errs)
	}
}

func TestASyntaxErrorIsSent(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `function (`})
	if errs := errorsOf(h.settled()); len(errs) != 1 {
		t.Fatalf("errors = %v, want the syntax error", errs)
	}
}

func TestATimerFiresOnTheSchedulerThroughTheInbox(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.timer(500, function() event.post({class='user', fired=event.uptime()}) end)
		local cancel = event.timer(500, function() event.post({class='user', fired='cancelled'}) end)
		cancel()
	`})
	h.settled()
	h.sched.Advance(0.4)
	if got := posts(h.settled()); len(got) != 0 {
		t.Fatalf("posts = %v before the timer is due", got)
	}
	h.sched.Advance(0.1)
	got := posts(h.settled())
	if len(got) != 1 || got[0]["fired"] != float64(500) {
		t.Fatalf("posts = %v, want one firing at uptime 500 ms", got)
	}
}

func TestATimerErrorIsSent(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `event.timer(0, function() error('late') end)`})
	h.settled()
	h.sched.Advance(0)
	if errs := errorsOf(h.settled()); len(errs) != 1 {
		t.Fatalf("errors = %v, want the timer callback's error", errs)
	}
}

func TestNoTimerFiresOnceTheStopIsQueued(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.timer(0, function() event.post({class='user', fired=true}) end)
	`})
	h.settled()
	h.p.Stop("")
	h.sched.Advance(1)
	if got := posts(h.settled()); len(got) != 0 {
		t.Fatalf("posts = %v, want no timer firing after the stop", got)
	}
}

func TestTheD31ExclusionsAndIOAreAbsent(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		local present = {}
		for _, name in ipairs({'io', 'debug', 'channel'}) do
			if _G[name] ~= nil then table.insert(present, name) end
		end
		if package.loadlib ~= nil then table.insert(present, 'package.loadlib') end
		if string.dump ~= nil then table.insert(present, 'string.dump') end
		for _, name in ipairs({'clock', 'execute', 'exit', 'getenv', 'remove', 'rename', 'tmpname', 'setlocale'}) do
			if os[name] ~= nil then table.insert(present, 'os.'..name) end
		end
		event.post({class='user', present=table.concat(present, ','), time=type(os.time())})
	`})
	got := posts(h.settled())
	if len(got) != 1 || got[0]["present"] != "" || got[0]["time"] != "number" {
		t.Fatalf("posts = %v, want none of the excluded functions and os.time kept", got)
	}
}

func TestLoadersResolveAgainstSrcInsideTheBundle(t *testing.T) {
	h := start(t, "app/main.lua", map[string]string{
		"app/main.lua": `
			local m = require('lib.mod')
			local d = dofile('data.lua')
			local f = loadfile('data.lua')
			local ok, err = pcall(require, '..secret')
			local escaped = pcall(dofile, '../../etc/passwd')
			event.post({class='user', m=m.name, d=d, f=f(), escaped=escaped})
		`,
		"app/lib/mod.lua": `return {name='mod'}`,
		"app/data.lua":    `return 42`,
	})
	got := posts(h.settled())
	if len(got) != 1 || got[0]["m"] != "mod" || got[0]["d"] != float64(42) || got[0]["f"] != float64(42) || got[0]["escaped"] != false {
		t.Fatalf("posts = %v, errors = %v, want require/dofile/loadfile read beside src and nothing outside the bundle", got, errorsOf(h.settled()))
	}
}

func TestPrintGoesToTheLogTaggedWithTheObject(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `print('hello', 1)`})
	logs := h.printed()
	if len(logs) != 1 || logs[0] != "[NCLUA lua] hello\t1" {
		t.Fatalf("logs = %q, want the printed line tagged with the object", logs)
	}
}

func TestATimerAlreadyQueuedDoesNotFireOnceTheStopIsQueued(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.register(function(evt)
			if evt.action == 'pause' then
				local t = os.time()
				while os.time() - t < 1 do end
			end
		end)
		event.timer(0, function() event.post({class='user', fired=true}) end)
	`})
	h.settled()
	h.p.Pause("")
	h.sched.Advance(0)
	h.p.Stop("")
	if got := posts(h.settled()); len(got) != 0 {
		t.Fatalf("posts = %v, want the queued timer dropped by the stop", got)
	}
}

func TestAnEditPostWithNoCommandReturnsFalseAndAMessage(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		local ok, err = event.post({class='edit', nodeId='box'})
		event.post({class='user', ok=ok, err=err})
	`})
	got := posts(h.settled())
	if len(got) != 1 || got[0]["ok"] != false || got[0]["err"] != "invalid type at event table field command" {
		t.Fatalf("posts = %v, want only the user post with ok=false and the D.5.2 message", got)
	}
}

func TestEndSendsTheLastHandlersEditPosts(t *testing.T) {
	h := start(t, "main.lua", map[string]string{"main.lua": `
		event.register(function(evt)
			if evt.action == 'stop' then event.post({class='edit', command='removeNode', nodeId='x'}) end
		end)
	`})
	h.p.Stop("")
	got := posts(h.settled())
	if len(got) != 1 || got[0]["class"] != "edit" || got[0]["command"] != "removeNode" {
		t.Fatalf("posts = %v, want the last handler's edit", got)
	}
}

type testScriptClock struct {
	mu      sync.Mutex
	now     time.Duration
	next    uint64
	pending map[uint64]testScriptTimer
	closed  bool
}

type testScriptTimer struct {
	at      time.Duration
	enqueue func(func() bool)
	queued  bool
}

func (c *testScriptClock) After(ms float64, enqueue func(func() bool)) func() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return func() {}
	}
	c.next++
	token := c.next
	c.pending[token] = testScriptTimer{at: c.now + time.Duration(max(ms, 0)*float64(time.Millisecond)), enqueue: enqueue}
	return func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		delete(c.pending, token)
	}
}

func (c *testScriptClock) Uptime() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now.Seconds() * 1000
}

func (c *testScriptClock) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	c.pending = nil
}

func (c *testScriptClock) Advance(seconds float64) {
	c.mu.Lock()
	c.now += time.Duration(seconds * float64(time.Second))
	var due []uint64
	for token := uint64(1); token <= c.next; token++ {
		if t, ok := c.pending[token]; ok && !t.queued && t.at <= c.now {
			t.queued = true
			c.pending[token] = t
			due = append(due, token)
		}
	}
	c.mu.Unlock()
	for _, token := range due {
		c.mu.Lock()
		t, ok := c.pending[token]
		c.mu.Unlock()
		if ok {
			t.enqueue(func() bool {
				c.mu.Lock()
				defer c.mu.Unlock()
				_, active := c.pending[token]
				delete(c.pending, token)
				return active
			})
		}
	}
}
